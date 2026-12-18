package fingerprint

import (
	"context"
	"sync"
	"time"
)

// Round is one round of three challenges: the challenges issued, the sampled
// replies, and the scoring result.
type Round struct {
	Index      int            `json:"index"`
	Challenges []Challenge    `json:"challenges"`
	Samples    []SampleResult `json:"samples"`
	Analysis   *Analysis      `json:"analysis,omitempty"`
	Error      string         `json:"error,omitempty"`
	StartedAt  int64          `json:"startedAt"`
	FinishedAt int64          `json:"finishedAt,omitempty"`
}

// Report is the result of a detection run for one model.
type Report struct {
	Model           string  `json:"model"`
	BankVersion     string  `json:"bank_version,omitempty"`
	BankModels      int     `json:"bank_models"`
	BankBuiltAt     string  `json:"bank_built_at,omitempty"`
	Rounds          []Round `json:"rounds"`
	SamplesPerRound int     `json:"samples_per_round"`
	// Summary across rounds: the most frequent first candidate and the
	// average confidence of rounds that named it, so the UI can show one
	// headline per model instead of a wall of rounds.
	TopModel      string  `json:"top_model,omitempty"`
	TopConfidence float64 `json:"top_confidence"`
	TopConsistent bool    `json:"top_consistent"`
	CompletedAt   int64   `json:"completed_at"`
}

// Options configures a detection run.
type Options struct {
	Endpoint         string // proxy base URL ending in /v1
	Model            string
	APIKey           string
	Rounds           int
	Count            int // challenges per round, 1..3; 3 for calibrated confidence
	Parallel         int // samples in flight per round
	Retries          int // retries per invalid sample
	TimeoutPerSample time.Duration
}

// Run executes a detection for one model against the given bank/detector and
// returns the report. Progress is reported via onRound when non-nil.
func Run(ctx context.Context, opts Options, bank *Bank, det *Detector, meta Meta, onRound func(Round)) (*Report, error) {
	if opts.Rounds < 1 {
		opts.Rounds = 1
	}
	if opts.Rounds > 5 {
		opts.Rounds = 5
	}
	if opts.Count < 1 || opts.Count > 3 {
		opts.Count = 3
	}
	if opts.Parallel < 1 || opts.Parallel > opts.Count {
		opts.Parallel = opts.Count
	}
	if opts.Retries < 0 {
		opts.Retries = 0
	}
	timeout := opts.TimeoutPerSample
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	sampler := &Sampler{Endpoint: opts.Endpoint, Model: opts.Model, APIKey: opts.APIKey, Timeout: timeout}
	report := &Report{
		Model: opts.Model, BankVersion: meta.Version, BankModels: len(bank.Models),
		BankBuiltAt: bank.BuiltAt, SamplesPerRound: opts.Count,
	}
	for i := 0; i < opts.Rounds; i++ {
		if ctx.Err() != nil {
			break
		}
		round := RunRound(ctx, sampler, bank, det, opts, GenerateChallenges(opts.Count), i+1)
		report.Rounds = append(report.Rounds, round)
		if onRound != nil {
			onRound(round)
		}
	}
	summarize(report)
	report.CompletedAt = time.Now().UnixMilli()
	return report, nil
}

// RunRound samples one round's challenges (in parallel, with per-sample
// retries) and scores the accepted replies.
func RunRound(ctx context.Context, sampler *Sampler, bank *Bank, det *Detector, opts Options, challenges []Challenge, index int) Round {
	round := Round{Index: index, Challenges: challenges, Samples: make([]SampleResult, len(challenges)), StartedAt: time.Now().UnixMilli()}
	parallel := opts.Parallel
	if parallel < 1 {
		parallel = 1
	}
	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	for i, ch := range challenges {
		wg.Add(1)
		go func(i int, ch Challenge) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			var last SampleResult
			for attempt := 0; attempt <= opts.Retries; attempt++ {
				if ctx.Err() != nil {
					last = SampleResult{ExpectedCount: ch.ExpectedCount, State: "error", Error: "cancelled"}
					break
				}
				sampleCtx, cancel := context.WithTimeout(ctx, samplerTimeout(sampler))
				res := sampler.Sample(sampleCtx, ch)
				cancel()
				last = res
				if res.State == "complete" || res.State == "truncated" {
					break
				}
				if attempt < opts.Retries {
					select {
					case <-ctx.Done():
					case <-time.After(time.Second):
					}
				}
			}
			round.Samples[i] = last
		}(i, ch)
	}
	wg.Wait()
	outputs := make([]Output, len(round.Samples))
	accepted := 0
	for i, s := range round.Samples {
		if s.State == "complete" || s.State == "truncated" {
			outputs[i] = Output{Text: s.Text, ExpectedCount: s.ExpectedCount}
			accepted++
		} else {
			outputs[i] = Output{Text: "", ExpectedCount: s.ExpectedCount}
		}
	}
	if accepted == 0 {
		round.Error = "no valid samples in this round"
	} else {
		analysis, err := Analyze(outputs, bank, det)
		if err != nil {
			round.Error = err.Error()
		} else {
			round.Analysis = analysis
		}
	}
	round.FinishedAt = time.Now().UnixMilli()
	return round
}

func samplerTimeout(s *Sampler) time.Duration {
	if s.Timeout > 0 {
		return s.Timeout
	}
	return 120 * time.Second
}

// summarize folds rounds into the headline candidate: the model that won
// most rounds and the mean confidence of the rounds it won. Consistent means
// every scored round named the same model.
func summarize(r *Report) {
	counts := map[string]int{}
	confSum := map[string]float64{}
	scored := 0
	for _, rd := range r.Rounds {
		if rd.Analysis == nil || rd.Analysis.Prediction == "" {
			continue
		}
		scored++
		counts[rd.Analysis.Prediction]++
		conf := 0.0
		if rd.Analysis.Probability != nil {
			conf = *rd.Analysis.Probability
		}
		confSum[rd.Analysis.Prediction] += conf
	}
	if scored == 0 {
		return
	}
	best, bestN := "", 0
	for m, n := range counts {
		if n > bestN || (n == bestN && m < best) {
			best, bestN = m, n
		}
	}
	r.TopModel = best
	r.TopConsistent = bestN == scored
	if bestN > 0 {
		r.TopConfidence = confSum[best] / float64(bestN)
	}
}

// Detection is the server-side job record for a running or finished run.
type Detection struct {
	Model     string  `json:"model"`
	Status    string  `json:"status"` // running | done | error
	Report    *Report `json:"report,omitempty"`
	Error     string  `json:"error,omitempty"`
	StartedAt int64   `json:"started_at"`
	UpdatedAt int64   `json:"updated_at"`
}

// RefreshState is what the UI shows about the upstream bank files.
type RefreshState struct {
	Installed      bool      `json:"installed"`
	Version        string    `json:"version,omitempty"`
	BuiltAt        string    `json:"built_at,omitempty"`
	Models         int       `json:"models,omitempty"`
	DownloadedAt   time.Time `json:"downloaded_at,omitempty"`
	BankSHA256     string    `json:"bank_sha256,omitempty"`
	LastCheck      time.Time `json:"last_check,omitempty"`
	LastError      string    `json:"last_error,omitempty"`
	NextCheckAfter time.Time `json:"next_check_after,omitempty"`
}

// DefaultRefreshInterval is how often the background loop checks the npm
// registry for a new lmfpd package.
const DefaultRefreshInterval = 24 * time.Hour
