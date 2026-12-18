package fingerprint

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// Output is one answer to analyze: the reply text and the challenge's
// requested count. Empty text marks an invalid sample.
type Output struct {
	Text          string `json:"text"`
	ExpectedCount int    `json:"expected_count"`
}

// Diagnostic explains how one answer was parsed and whether it was accepted.
type Diagnostic struct {
	Index              int  `json:"index"`
	ParsedNumbers      int  `json:"parsed_numbers"`
	MinimumNumbers     int  `json:"minimum_numbers"`
	Accepted           bool `json:"accepted"`
	RawOutOfRangeCount int  `json:"raw_out_of_range_count"`
}

type Calibration struct {
	Method string  `json:"method"`
	Run    string  `json:"run"`
	Tau    float64 `json:"tau"`
	SHA256 string  `json:"sha256,omitempty"`
}

type Evidence struct {
	Insufficient bool   `json:"insufficient"`
	Label        string `json:"label"`
	Reason       string `json:"reason"`
	Method       string `json:"method"`
}

// Candidate is one ranked model with its score and calibrated probability.
type Candidate struct {
	Model       string   `json:"model"`
	DisplayName string   `json:"display_name"`
	Family      string   `json:"family"`
	FamilyName  string   `json:"family_name"`
	Score       float64  `json:"score"`
	Probability *float64 `json:"probability"`
}

// Analysis is the scoring result for one round of three answers.
type Analysis struct {
	Probability          *float64       `json:"probability"`
	ProbabilityStatus    string         `json:"probability_status"`
	ProbabilityScope     string         `json:"probability_scope,omitempty"`
	UsedOutputs          int            `json:"used_outputs"`
	Diagnostics          []Diagnostic   `json:"diagnostics"`
	Sequence             *SequenceShape `json:"sequence"`
	Method               string         `json:"method"`
	Prediction           string         `json:"prediction"`
	PredictionName       string         `json:"prediction_name"`
	FamilyPrediction     string         `json:"family_prediction,omitempty"`
	FamilyPredictionName string         `json:"family_prediction_name,omitempty"`
	Results              []Candidate    `json:"results"`
	RankingScore         float64        `json:"ranking_score,omitempty"`
	Calibration          *Calibration   `json:"calibration"`
	Evidence             Evidence       `json:"evidence"`
	Decision             string         `json:"decision,omitempty"`
	ModelVersion         ModelVersion   `json:"model_version"`
}

type ModelVersion struct {
	BaseSHA256 string `json:"base_sha256"`
}

// SupportsDetector mirrors upstream supportsSharedDetector: the bank and the
// detector must be the pair that was fitted together.
func SupportsDetector(bank *Bank, det *Detector) bool {
	if det.Schema != "shared-detector-v2" || bank.BuiltAt != det.BankBuiltAt {
		return false
	}
	if len(bank.Models) != len(det.ModelIDs) || len(bank.Models) != len(det.ResponseCounts) {
		return false
	}
	for i, m := range bank.Models {
		if m.ID != det.ModelIDs[i] || m.ResponseCount != det.ResponseCounts[i] {
			return false
		}
	}
	return true
}

// Calibrate applies the ranking-temperature softmax to the scores. Returns
// nil when the calibration binding does not match the detector.
func Calibrate(ranking []float64, det *Detector) []float64 {
	head := det.Calibration
	if head.Schema != "shared-confidence-v2" || head.Method != "ranking-temperature" {
		return nil
	}
	tau := head.Tau
	if det.Rerank != nil {
		tau = head.RerankTau
	}
	if !(tau >= 0.001 && tau <= 1000) || len(ranking) != len(det.ModelIDs) {
		return nil
	}
	for _, s := range ranking {
		if math.IsNaN(s) || math.IsInf(s, 0) {
			return nil
		}
	}
	logits := make([]float64, len(ranking))
	maximum := math.Inf(-1)
	for i, s := range ranking {
		logits[i] = tau * s
		if logits[i] > maximum {
			maximum = logits[i]
		}
	}
	weights := make([]float64, len(ranking))
	sum := 0.0
	for i, v := range logits {
		weights[i] = math.Exp(v - maximum)
		sum += weights[i]
	}
	for i := range weights {
		weights[i] /= sum
	}
	return weights
}

// Analyze is the port of analyzeSharedOutputs(outputs, bank, artifact,
// {allowPartial: true}): parse each answer, require at least
// max(80, ceil(0.55*expected)) valid numbers, check the reply does not look
// program-generated when there are three answers, rank the models, and
// calibrate the closed-set probabilities.
func Analyze(outputs []Output, bank *Bank, det *Detector) (*Analysis, error) {
	if !SupportsDetector(bank, det) {
		return nil, errors.New("fingerprint: reference bank does not match the detector")
	}
	n := len(outputs)
	parsed := make([][]int, n)
	diagnostics := make([]Diagnostic, n)
	used := 0
	for i, o := range outputs {
		parsed[i] = ParseNumbers(o.Text)
		minimum := 80
		if v := int(math.Ceil(float64(o.ExpectedCount) * 0.55)); v > minimum {
			minimum = v
		}
		rawOutOfRange := 0
		for _, m := range regexpInts(o.Text) {
			if m < 1 || m > 355 {
				rawOutOfRange++
			}
		}
		accepted := len(parsed[i]) >= minimum
		if accepted {
			used++
		}
		diagnostics[i] = Diagnostic{
			Index: i, ParsedNumbers: len(parsed[i]), MinimumNumbers: minimum,
			Accepted: accepted, RawOutOfRangeCount: rawOutOfRange,
		}
	}
	requested := make([][]int, n)
	for i := range outputs {
		requested[i] = RequestedNumbers(parsed[i], outputs[i].ExpectedCount)
	}
	acceptedRuns := make([][]int, 0, used)
	for i := range requested {
		if diagnostics[i].Accepted {
			acceptedRuns = append(acceptedRuns, requested[i])
		}
	}
	var seq *SequenceShape
	if used > 0 {
		s := sequenceShape(acceptedRuns, det.Rerank != nil)
		seq = &s
	}
	result := &Analysis{
		ProbabilityStatus: "unavailable",
		UsedOutputs:       used,
		Diagnostics:       diagnostics,
		Sequence:          seq,
		Method:            "shared-detector-v2",
		ModelVersion:      ModelVersion{BaseSHA256: det.BaseSHA256},
	}
	// Partial or unscorable: only rank when fewer than three valid answers but
	// at least one, and the replies do not look program-generated.
	if used > 0 && used < 3 && n <= 3 {
		if !seq.ModelLike {
			return markNotModel(result), nil
		}
		ranking, err := rankShared(acceptedRuns, det)
		if err != nil {
			return nil, err
		}
		order := orderByScore(ranking)
		result.Decision = "partial"
		result.Method = "shared-ranker-partial-v1"
		result.Results = buildCandidates(order, ranking, nil, bank, det)
		first := order[0]
		result.Prediction = det.ModelIDs[first]
		result.PredictionName = bank.Models[first].DisplayName
		result.FamilyPrediction = bank.Models[first].Family
		result.FamilyPredictionName = bank.Models[first].FamilyName
		result.RankingScore = ranking[first]
		result.Evidence = Evidence{Insufficient: true, Label: "Partial sample ranking",
			Reason: fmt.Sprintf("Ranked %d valid answers. Confidence requires three valid answers.", used),
			Method: "partial-sample-ranking"}
		return result, nil
	}
	if n != 3 || used != 3 {
		result.Decision = "unscorable"
		result.PredictionName = "Not scored"
		result.Evidence = Evidence{Insufficient: true, Label: "Not enough valid samples",
			Reason: fmt.Sprintf("Received %d/%d valid samples. Three valid samples are required.", used, n),
			Method: "complete-three-answers"}
		return result, nil
	}
	if !seq.ModelLike {
		return markNotModel(result), nil
	}
	ranking, err := rankShared(requested, det)
	if err != nil {
		return nil, err
	}
	probs := Calibrate(ranking, det)
	order := orderByScore(ranking)
	result.Results = buildCandidates(order, ranking, probs, bank, det)
	first := order[0]
	result.Prediction = det.ModelIDs[first]
	result.PredictionName = bank.Models[first].DisplayName
	result.FamilyPrediction = bank.Models[first].Family
	result.FamilyPredictionName = bank.Models[first].FamilyName
	result.RankingScore = ranking[first]
	if probs != nil {
		p := probs[first]
		result.Probability = &p
		result.ProbabilityStatus = "reference_calibrated"
		result.ProbabilityScope = "reference-closed-set"
		tau := det.Calibration.Tau
		if det.Rerank != nil {
			tau = det.Calibration.RerankTau
		}
		result.Calibration = &Calibration{Method: det.Calibration.Method, Run: det.Calibration.Run, Tau: tau, SHA256: det.CalibrationSHA256}
		result.Evidence = Evidence{Insufficient: true, Label: "Calibrated ranking",
			Reason: "Confidence is a closed-set probability within the reference bank.",
			Method: "reference-calibrated-ranking"}
	} else {
		result.Evidence = Evidence{Insufficient: true, Label: "Uncalibrated ranking",
			Reason: "The confidence calibration does not match this detector. Confidence is unavailable.",
			Method: "uncalibrated-ranking"}
	}
	return result, nil
}

func markNotModel(result *Analysis) *Analysis {
	result.Decision = "not_model"
	result.Prediction = ""
	result.PredictionName = "Not a language model reply"
	result.Evidence = Evidence{Insufficient: true, Label: "Not like a language model reply",
		Reason: "Consecutive numbers change differently from the language-model replies in the reference bank. Program-generated, sorted or shuffled numbers often do this. No ranking was produced.",
		Method: "sequence-shape"}
	return result
}

// rankShared is the port of rankSharedNumbers: base ranking plus the shortlist
// rerank kernel when three answers of >=80 values are present.
func rankShared(numbers [][]int, det *Detector) ([]float64, error) {
	scores := baseRanking(numbers, &det.Ranker)
	if det.Rerank == nil {
		return scores, nil
	}
	// The upstream kernel indexes references by model position; its rerank
	// groups align with model_ids order. Use the detector's own group data.
	return rerank(scores, numbers, det.Rerank)
}

func orderByScore(ranking []float64) []int {
	order := make([]int, len(ranking))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return ranking[order[a]] > ranking[order[b]] })
	return order
}

func buildCandidates(order []int, ranking []float64, probs []float64, bank *Bank, det *Detector) []Candidate {
	out := make([]Candidate, 0, len(order))
	for _, i := range order {
		c := Candidate{
			Model: det.ModelIDs[i], DisplayName: bank.Models[i].DisplayName,
			Family: bank.Models[i].Family, FamilyName: bank.Models[i].FamilyName,
			Score: ranking[i],
		}
		if probs != nil {
			p := probs[i]
			c.Probability = &p
		}
		out = append(out, c)
	}
	return out
}

// regexpInts returns all signed integer matches in text (upstream uses
// /-?\d+/g to count out-of-range values).
func regexpInts(text string) []int {
	var out []int
	i := 0
	for i < len(text) {
		c := text[i]
		if c >= '0' && c <= '9' {
			start := i
			if start > 0 && text[start-1] == '-' {
				start--
			}
			for i < len(text) && text[i] >= '0' && text[i] <= '9' {
				i++
			}
			v := 0
			for _, d := range text[start:i] {
				if d == '-' {
					continue
				}
				v = v*10 + int(d-'0')
			}
			if start < len(text) && text[start] == '-' {
				v = -v
			}
			out = append(out, v)
			continue
		}
		i++
	}
	return out
}
