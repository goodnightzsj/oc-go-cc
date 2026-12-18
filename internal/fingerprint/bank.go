// Package fingerprint implements the Dubias model-fingerprint detector
// (lm.ikale.io / lmfpd, MIT): a model is asked to write ~300 integers from 1
// to 355 on first instinct, the reply's value/position/last-digit distribution
// is scored against a reference bank of models, and the closest candidates are
// ranked with a closed-set confidence.
//
// The reference bank and the fitted detector are upstream artifacts
// (unified_bank.json and shared_detector.bin from the lmfpd npm package). This
// package mirrors the detector math so the dashboard can run detection without
// a Node.js runtime, and keeps the upstream files on disk beside a small meta
// record for version/refresh tracking.
package fingerprint

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const (
	// data files inside the fingerprint directory
	bankFile     = "unified_bank.json"
	detectorFile = "shared_detector.bin"
	metaFile     = "meta.json"
)

// Bank is the subset of unified_bank.json the detector reads.
type Bank struct {
	Schema          string      `json:"schema"`
	BuiltAt         string      `json:"built_at"`
	ReferenceSHA256 string      `json:"reference_sha256"`
	Models          []BankModel `json:"models"`
	Robust          BankRobust  `json:"robust"`
}

// BankModel is one reference model. Only the fields the ranking and the
// display read are decoded; the rest of the upstream file stays on disk.
type BankModel struct {
	ID            string `json:"id"`
	DisplayName   string `json:"display_name"`
	Family        string `json:"family"`
	FamilyName    string `json:"family_name"`
	ResponseCount int    `json:"response_count"`
}

// BankRobust is the bank-side sibling of the detector ranker. The detector
// carries its own copy inside shared_detector.bin; the bank copy is decoded
// only to check the two files belong together.
type BankRobust struct {
	ModelOrder   []string        `json:"model_order"`
	RobustReady  bool            `json:"robust_ready"`
	Hellinger    json.RawMessage `json:"hellinger"`
	OrderedBlock json.RawMessage `json:"ordered_blocks"`
}

// Meta records which upstream package version the stored files came from.
type Meta struct {
	Version        string    `json:"version"`
	DownloadedAt   time.Time `json:"downloaded_at"`
	BankSHA256     string    `json:"bank_sha256"`
	DetectorSHA256 string    `json:"detector_sha256"`
	BuiltAt        string    `json:"built_at"`
	Models         int       `json:"models"`
}

// LoadBankFrom is an alias of LoadBank kept for call sites that read better
// with the explicit suffix.
func LoadBankFrom(dir string) (*Bank, error) { return LoadBank(dir) }

// LoadBank reads unified_bank.json from dir.
func LoadBank(dir string) (*Bank, error) {
	raw, err := os.ReadFile(filepath.Join(dir, bankFile))
	if err != nil {
		return nil, err
	}
	var b Bank
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

// LoadMeta reads meta.json from dir; a missing file returns a zero Meta.
func LoadMeta(dir string) (Meta, error) {
	raw, err := os.ReadFile(filepath.Join(dir, metaFile))
	if os.IsNotExist(err) {
		return Meta{}, nil
	}
	if err != nil {
		return Meta{}, err
	}
	var m Meta
	if err := json.Unmarshal(raw, &m); err != nil {
		return Meta{}, err
	}
	return m, nil
}

// HasBank reports whether the data directory holds both artifacts.
func HasBank(dir string) bool {
	_, errB := os.Stat(filepath.Join(dir, bankFile))
	_, errD := os.Stat(filepath.Join(dir, detectorFile))
	return errB == nil && errD == nil
}
