package fingerprint

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Upstream package that carries the reference bank and detector. Both files
// live inside the npm tarball under package/data/.
const (
	DefaultRegistry  = "https://registry.npmjs.org/lmfpd/latest"
	DefaultPackage   = "lmfpd"
	maxTarballBytes  = 64 << 20
	refreshUserAgent = "routatic-proxy-fingerprint"
)

// PackageInfo is the subset of the npm "latest" document we need.
type PackageInfo struct {
	Version string `json:"version"`
	Dist    struct {
		Tarball string `json:"tarball"`
	} `json:"dist"`
}

// DefaultHTTPClient is the client used for registry/tarball downloads.
func DefaultHTTPClient() *http.Client { return &http.Client{Timeout: 2 * time.Minute} }

// FetchPackageInfo asks the registry for the latest package document.
func FetchPackageInfo(ctx context.Context, client *http.Client, registryURL string) (*PackageInfo, error) {
	if registryURL == "" {
		registryURL = DefaultRegistry
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, registryURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", refreshUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry: HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var info PackageInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, fmt.Errorf("registry document: %w", err)
	}
	if info.Version == "" || info.Dist.Tarball == "" {
		return nil, errors.New("registry document lacks version or tarball")
	}
	return &info, nil
}

// DownloadBank downloads the lmfpd tarball, extracts unified_bank.json and
// shared_detector.bin, and stages them in dir (.tmp then rename). It returns
// the meta record for the staged files. Files land atomically: a failed
// download or a corrupt tarball leaves the old bank untouched.
func DownloadBank(ctx context.Context, client *http.Client, dir string, registryURL string) (*Meta, error) {
	if client == nil {
		client = &http.Client{Timeout: 2 * time.Minute}
	}
	info, err := FetchPackageInfo(ctx, client, registryURL)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, info.Dist.Tarball, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", refreshUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tarball: HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxTarballBytes))
	if err != nil {
		return nil, err
	}
	if len(data) >= maxTarballBytes {
		return nil, errors.New("tarball: exceeds size limit")
	}
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("tarball gzip: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var bankRaw, detectorRaw []byte
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("tarball entry: %w", err)
		}
		name := strings.TrimPrefix(hdr.Name, "./")
		switch name {
		case "package/data/unified_bank.json":
			bankRaw, err = io.ReadAll(tr)
			if err != nil {
				return nil, err
			}
		case "package/data/shared_detector.bin":
			detectorRaw, err = io.ReadAll(tr)
			if err != nil {
				return nil, err
			}
		}
	}
	if len(bankRaw) == 0 || len(detectorRaw) == 0 {
		return nil, errors.New("tarball lacks the bank or the detector")
	}
	// Validate before switching: the bank must decode and pair with the
	// detector, or the next detection run would fail outright.
	bank, err := decodeBank(bankRaw)
	if err != nil {
		return nil, fmt.Errorf("bank: %w", err)
	}
	det, err := DecodeDetector(detectorRaw)
	if err != nil {
		return nil, err
	}
	if !SupportsDetector(bank, det) {
		return nil, errors.New("bank and detector in the package do not match")
	}
	if err := writeFileAtomic(filepath.Join(dir, bankFile), bankRaw, 0o644); err != nil {
		return nil, err
	}
	if err := writeFileAtomic(filepath.Join(dir, detectorFile), detectorRaw, 0o644); err != nil {
		return nil, err
	}
	meta := &Meta{
		Version:        info.Version,
		DownloadedAt:   time.Now().UTC(),
		BankSHA256:     sha256Hex(bankRaw),
		DetectorSHA256: sha256Hex(detectorRaw),
		BuiltAt:        bank.BuiltAt,
		Models:         len(bank.Models),
	}
	metaRaw, _ := json.MarshalIndent(meta, "", "  ")
	if err := writeFileAtomic(filepath.Join(dir, metaFile), metaRaw, 0o644); err != nil {
		return nil, err
	}
	return meta, nil
}

func decodeBank(raw []byte) (*Bank, error) {
	var b Bank
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	if b.Schema == "" || len(b.Models) == 0 || b.BuiltAt == "" {
		return nil, errors.New("bank lacks schema, models or built_at")
	}
	return &b, nil
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// writeFileAtomic writes via a same-directory temp file and rename so a
// reader never sees a half-written bank.
func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-"+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
