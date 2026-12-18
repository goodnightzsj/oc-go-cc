package gui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/routatic/proxy/internal/fingerprint"
)

// Model fingerprint detection: a probe that asks a model to write ~300 random
// integers and scores the reply against the upstream reference bank (lmfpd /
// lm.ikale.io, MIT). The bank files are downloaded from the npm registry into
// ~/.config/routatic-proxy/fingerprint and refreshed in the background when
// the package has a newer version.
//
// The tab is a diagnostic tool: requests go through the local proxy
// (/v1/chat/completions) like any client, so routing, keys and accounting are
// the proxy's usual ones.

const (
	fpRefreshCheckInterval = fingerprint.DefaultRefreshInterval
	fpRefreshDailyWindow   = 24 * time.Hour
	fpMaxDetectBody        = 4096
)

type fingerprintState struct {
	mu         sync.Mutex
	dir        string       // bank data directory
	registry   string       // npm registry URL with a default
	client     *http.Client // overridable in tests
	lastCheck  time.Time
	lastError  string
	refreshing bool
	// In-flight detection: one per model. A second request for the same model
	// while one is running gets the running record instead of starting a
	// duplicate (each round costs real tokens).
	detections map[string]*fpDetection
	// Cached decoded bank + detector, reloaded when the files change on disk.
	loadedAt  time.Time
	loadedVer string
	bank      *fingerprint.Bank
	detector  *fingerprint.Detector
	bankMeta  fingerprint.Meta
	loadErr   string
}

type fpDetection struct {
	mu     sync.Mutex
	record fingerprint.Detection
}

// fingerprintDir is where the bank files live: beside the catalog, under the
// same config directory the rest of the app uses.
func fingerprintDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".config", "routatic-proxy", "fingerprint")
	}
	return filepath.Join(home, ".config", "routatic-proxy", "fingerprint")
}

func (s *Server) fingerprint() *fingerprintState {
	s.fpOnce.Do(func() {
		s.fp = &fingerprintState{
			dir:        fingerprintDir(),
			registry:   fingerprint.DefaultRegistry,
			client:     fingerprint.DefaultHTTPClient(),
			detections: map[string]*fpDetection{},
		}
	})
	return s.fp
}

func (f *fingerprintState) setDir(dir string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dir = dir
	f.loadedAt = time.Time{}
	f.loadedVer = ""
	f.bank, f.detector = nil, nil
}

// snapshot returns the loaded bank/detector, loading from disk on first use
// or when the meta version changed.
func (f *fingerprintState) snapshot() (*fingerprint.Bank, *fingerprint.Detector, fingerprint.Meta, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.bank != nil && time.Since(f.loadedAt) < time.Minute {
		return f.bank, f.detector, f.bankMeta, nil
	}
	meta, err := fingerprint.LoadMeta(f.dir)
	if err != nil {
		return nil, nil, meta, err
	}
	bank, err := fingerprint.LoadBank(f.dir)
	if err != nil {
		return nil, nil, meta, err
	}
	det, err := fingerprint.LoadDetector(f.dir)
	if err != nil {
		return nil, nil, meta, err
	}
	if !fingerprint.SupportsDetector(bank, det) {
		return nil, nil, meta, errors.New("bank and detector files do not match; refresh the bank")
	}
	f.bank, f.detector, f.bankMeta = bank, det, meta
	f.loadedAt = time.Now()
	f.loadedVer = meta.Version
	f.loadErr = ""
	return bank, det, meta, nil
}

// refresh downloads the latest lmfpd package into the data directory. It is
// a no-op if the same version is already installed and force is false.
func (f *fingerprintState) refresh(ctx context.Context, force bool) (fingerprint.RefreshState, error) {
	f.mu.Lock()
	if f.refreshing {
		f.mu.Unlock()
		return f.state(), nil
	}
	f.refreshing = true
	dir := f.dir
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.refreshing = false
		f.lastCheck = time.Now()
		f.mu.Unlock()
	}()
	meta, err := fingerprint.LoadMeta(dir)
	if err == nil && meta.Version != "" && !force {
		// Ask the registry what the latest version is before downloading the
		// 30 MB tarball again.
		if info, ierr := fingerprint.FetchPackageInfo(ctx, f.client, f.registry); ierr == nil && info.Version == meta.Version {
			f.mu.Lock()
			f.lastError = ""
			f.mu.Unlock()
			return f.state(), nil
		}
	}
	newMeta, err := fingerprint.DownloadBank(ctx, f.client, dir, f.registry)
	if err != nil {
		f.mu.Lock()
		f.lastError = err.Error()
		f.mu.Unlock()
		return f.state(), err
	}
	f.mu.Lock()
	f.loadedAt = time.Time{}
	f.lastError = ""
	f.mu.Unlock()
	_ = newMeta
	return f.state(), nil
}

// state builds the UI-facing description of the bank files.
func (f *fingerprintState) state() fingerprint.RefreshState {
	f.mu.Lock()
	defer f.mu.Unlock()
	meta, _ := fingerprint.LoadMeta(f.dir)
	return fingerprint.RefreshState{
		Installed:      fingerprint.HasBank(f.dir),
		Version:        meta.Version,
		BuiltAt:        meta.BuiltAt,
		Models:         meta.Models,
		DownloadedAt:   meta.DownloadedAt,
		BankSHA256:     meta.BankSHA256,
		LastCheck:      f.lastCheck,
		LastError:      f.lastError,
		NextCheckAfter: f.lastCheck.Add(fpRefreshCheckInterval),
	}
}

// loop keeps the bank fresh: once at startup (when missing or older than a
// day), then checks daily. Failed checks keep the current files.
func (s *Server) fingerprintLoop(ctx context.Context) {
	f := s.fingerprint()
	check := func() {
		st := f.state()
		if !st.Installed || st.DownloadedAt.IsZero() || time.Since(st.DownloadedAt) > fpRefreshDailyWindow {
			if _, err := f.refresh(ctx, false); err != nil && ctx.Err() == nil {
				s.logger.Warn("fingerprint bank refresh failed; keeping current files", "err", err)
			}
		}
	}
	check()
	ticker := time.NewTicker(fpRefreshCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check()
		}
	}
}

// handleFingerprintStatus returns the bank state plus any recent detections.
func (s *Server) handleFingerprintStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	f := s.fingerprint()
	type statusResponse struct {
		fingerprint.RefreshState
		BankVersion string                  `json:"bank_version,omitempty"`
		Recent      []fingerprint.Detection `json:"recent"`
	}
	f.mu.Lock()
	recent := make([]fingerprint.Detection, 0, len(f.detections))
	for _, d := range f.detections {
		d.mu.Lock()
		recent = append(recent, d.record)
		d.mu.Unlock()
	}
	f.mu.Unlock()
	st := f.state()
	writeJSON(w, statusResponse{RefreshState: st, BankVersion: st.Version, Recent: recent})
}

// handleFingerprintRefresh re-downloads the bank from the npm registry.
func (s *Server) handleFingerprintRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := http.NewCrossOriginProtection().Check(r); err != nil {
		http.Error(w, "cross-origin request denied", http.StatusForbidden)
		return
	}
	f := s.fingerprint()
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	st, err := f.refresh(ctx, r.URL.Query().Get("force") == "1")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error(), "state": st})
		return
	}
	f.mu.Lock()
	f.loadedAt = time.Time{}
	f.mu.Unlock()
	writeJSON(w, st)
}

// fingerprintDetectRequest is the POST body for a detection run.
type fingerprintDetectRequest struct {
	Model  string `json:"model"`
	Rounds int    `json:"rounds"`
	Count  int    `json:"count"`
	APIKey string `json:"api_key,omitempty"`
}

// handleFingerprintDetect starts (or resumes) a detection run for one model.
func (s *Server) handleFingerprintDetect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := http.NewCrossOriginProtection().Check(r); err != nil {
		http.Error(w, "cross-origin request denied", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, fpMaxDetectBody)
	var req fingerprintDetectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	req.Model = strings.TrimSpace(req.Model)
	if req.Model == "" {
		http.Error(w, "model is required", http.StatusBadRequest)
		return
	}
	if req.Rounds <= 0 {
		req.Rounds = 3
	}
	if req.Rounds > 5 {
		req.Rounds = 5
	}
	if req.Count <= 0 || req.Count > 3 {
		req.Count = 3
	}
	f := s.fingerprint()
	f.mu.Lock()
	var runningRecord *fingerprint.Detection
	if existing := f.detections[req.Model]; existing != nil {
		existing.mu.Lock()
		if existing.record.Status == "running" {
			running := existing.record
			runningRecord = &running
		}
		existing.mu.Unlock()
	}
	if runningRecord != nil {
		f.mu.Unlock()
		writeJSON(w, *runningRecord)
		return
	}
	record := &fpDetection{record: fingerprint.Detection{Model: req.Model, Status: "running", StartedAt: time.Now().UnixMilli(), UpdatedAt: time.Now().UnixMilli()}}
	f.detections[req.Model] = record
	f.mu.Unlock()

	bank, det, meta, err := f.snapshot()
	if err != nil {
		record.mu.Lock()
		record.record.Status = "error"
		record.record.Error = err.Error()
		record.mu.Unlock()
		writeJSONError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	endpoint := fmt.Sprintf("http://127.0.0.1:%d/v1", s.getProxyPort())
	opts := fingerprint.Options{
		Endpoint: endpoint, Model: req.Model, APIKey: req.APIKey,
		Rounds: req.Rounds, Count: req.Count, Parallel: req.Count, Retries: 1,
		TimeoutPerSample: 120 * time.Second,
	}
	// Run in the background: a round of 3 long replies takes tens of seconds
	// and the UI polls the record. The context is detached from the request
	// so navigating away does not cancel a paid detection.
	go func() {
		report, runErr := fingerprint.Run(context.Background(), opts, bank, det, meta, func(round fingerprint.Round) {
			record.mu.Lock()
			if record.record.Report == nil {
				record.record.Report = &fingerprint.Report{Model: opts.Model, BankVersion: meta.Version, BankModels: len(bank.Models), BankBuiltAt: bank.BuiltAt, SamplesPerRound: opts.Count}
			}
			record.record.Report.Rounds = append(record.record.Report.Rounds, round)
			record.record.UpdatedAt = time.Now().UnixMilli()
			record.mu.Unlock()
		})
		record.mu.Lock()
		defer record.mu.Unlock()
		if runErr != nil {
			record.record.Status = "error"
			record.record.Error = runErr.Error()
		} else {
			record.record.Status = "done"
			record.record.Report = report
		}
		record.record.UpdatedAt = time.Now().UnixMilli()
	}()
	writeJSON(w, record.record)
}

// handleFingerprintResult returns the latest record for a model, or 404.
func (s *Server) handleFingerprintResult(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	model := strings.TrimSpace(r.URL.Query().Get("model"))
	f := s.fingerprint()
	f.mu.Lock()
	record := f.detections[model]
	f.mu.Unlock()
	if record == nil {
		http.Error(w, "no detection for this model", http.StatusNotFound)
		return
	}
	record.mu.Lock()
	out := record.record
	record.mu.Unlock()
	writeJSON(w, out)
}

// handleFingerprintBank lists the reference bank models (for pickers and a
// quick look at what the detector can tell apart).
func (s *Server) handleFingerprintBank(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	bank, _, meta, err := s.fingerprint().snapshot()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	type bankRow struct {
		ID         string `json:"id"`
		Family     string `json:"family"`
		FamilyName string `json:"family_name"`
		Responses  int    `json:"responses"`
	}
	rows := make([]bankRow, 0, len(bank.Models))
	for _, m := range bank.Models {
		rows = append(rows, bankRow{ID: m.ID, Family: m.Family, FamilyName: m.FamilyName, Responses: m.ResponseCount})
	}
	writeJSON(w, map[string]any{"version": meta.Version, "built_at": bank.BuiltAt, "models": rows})
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
