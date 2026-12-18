package fingerprint

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// Detector is the decoded shared_detector.bin artifact. The file is a little-
// endian uint32 header length, the JSON header, then a flat float32 array the
// header references through {"$f32": offset, "n": length} leaves. It carries
// the fitted ranker (base ranking + shortlist rerank), the calibration, and a
// copy of the bank's robust artifacts used by the baseline term.
type Detector struct {
	Schema                string              `json:"schema"`
	SourceRun             string              `json:"source_run"`
	BaseSHA256            string              `json:"base_sha256"`
	SourceReferenceSHA256 string              `json:"source_reference_sha256"`
	BankBuiltAt           string              `json:"bank_built_at"`
	BankRobustSHA256      string              `json:"bank_robust_sha256"`
	ModelIDs              []string            `json:"model_ids"`
	ResponseCounts        []int               `json:"response_counts"`
	Rerank                [][]int             `json:"rerank"`
	Ranker                Ranker              `json:"ranker"`
	Calibration           DetectorCalibration `json:"calibration"`
	CalibrationSHA256     string              `json:"calibration_sha256"`
	ProbabilityStatus     string              `json:"probability_status"`
}

type Ranker struct {
	HeadParams []ParamBlock  `json:"head_params"`
	FullParams []ParamBlock  `json:"full_params"`
	LDAWeights [][]float64   `json:"lda_weights"`
	LDABias    []float64     `json:"lda_bias"`
	References [][][]float64 `json:"references"`
	Bank       BankArtifacts `json:"bank"`
	Blend      Blend         `json:"blend"`
	Positional Positional    `json:"positional"`
}

type Blend struct {
	Frequency  float64 `json:"frequency"`
	Positional float64 `json:"positional"`
}

type Positional struct {
	Params  []ParamBlock `json:"params"`
	Weights [][]float64  `json:"weights"`
	Bias    []float64    `json:"bias"`
}

// ParamBlock is one feature block's standardization table (mean/scale). The
// ranker holds a slice of them: one per feature block.
type ParamBlock struct {
	Mean  []float64 `json:"mean"`
	Scale []float64 `json:"scale"`
}

type BankArtifacts struct {
	ModelOrder    []string       `json:"model_order"`
	RobustReady   bool           `json:"robust_ready"`
	Hellinger     RobustArtifact `json:"hellinger"`
	OrderedBlocks RobustArtifact `json:"ordered_blocks"`
}

type RobustArtifact struct {
	Weight        float64     `json:"weight"`
	FeatureMean   []float64   `json:"feature_mean"`
	FeatureScale  []float64   `json:"feature_scale"`
	NuisanceBasis [][]float64 `json:"nuisance_basis"`
	Centroids     [][]float64 `json:"centroids"`
	// Hellinger has no environment_centroids; OrderedBlocks nests it as
	// [environment][model][feature] and the field is absent on Hellinger.
	EnvironmentCentroids [][][]float64 `json:"environment_centroids"`
}

type DetectorCalibration struct {
	Schema    string          `json:"schema"`
	Method    string          `json:"method"`
	Run       string          `json:"run"`
	Tau       float64         `json:"tau"`
	RerankTau float64         `json:"rerank_tau"`
	Binding   json.RawMessage `json:"binding"`
}

// LoadDetector decodes shared_detector.bin from dir.
func LoadDetector(dir string) (*Detector, error) {
	raw, err := os.ReadFile(filepath.Join(dir, detectorFile))
	if err != nil {
		return nil, err
	}
	return DecodeDetector(raw)
}

// DecodeDetector parses the upstream binary detector format.
func DecodeDetector(data []byte) (*Detector, error) {
	if len(data) < 4 {
		return nil, errors.New("detector: file too short")
	}
	headerLen := binary.LittleEndian.Uint32(data[:4])
	start := (int(headerLen) + 4 + 3) &^ 3
	if int(headerLen)+4 > len(data) || start > len(data) {
		return nil, errors.New("detector: header length out of range")
	}
	header := data[4 : 4+headerLen]
	count := (len(data) - start) / 4
	floats := make([]float32, count)
	for i := 0; i < count; i++ {
		// Byte-planar layout: byte j of every float sits in column j, so a
		// float is reassembled from four columns before reading little-endian.
		var b [4]byte
		for j := 0; j < 4; j++ {
			b[j] = data[start+j*count+i]
		}
		floats[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[:]))
	}
	var generic any
	if err := json.Unmarshal(header, &generic); err != nil {
		return nil, fmt.Errorf("detector header: %w", err)
	}
	var walk func(any) any
	walk = func(v any) any {
		switch t := v.(type) {
		case map[string]any:
			if off, ok := t["$f32"].(float64); ok {
				if n, ok := t["n"].(float64); ok {
					o, nn := int(off), int(n)
					if o >= 0 && nn >= 0 && o+nn <= len(floats) {
						out := make([]float64, nn)
						for i := range out {
							out[i] = float64(floats[o+i])
						}
						return out
					}
				}
			}
			for k, child := range t {
				t[k] = walk(child)
			}
			return t
		case []any:
			for i, child := range t {
				t[i] = walk(child)
			}
			return t
		}
		return v
	}
	generic = walk(generic)
	decoded, err := json.Marshal(generic)
	if err != nil {
		return nil, err
	}
	var det Detector
	if err := json.Unmarshal(decoded, &det); err != nil {
		return nil, fmt.Errorf("detector body: %w", err)
	}
	return &det, nil
}
