// Package debug provides request/response capture functionality for debugging.
package debug

import (
	"log/slog"
	"sync"
	"time"
)

// CaptureLogger handles async capture of request/response data for debugging.
// It uses a buffered channel and background worker to avoid blocking the main request flow.
type CaptureLogger struct {
	storage   *Storage
	enabled   bool
	entryChan chan CaptureEntry
	wg        sync.WaitGroup
	closeOnce sync.Once
	// mu serialises closing against sending. sync.Once only makes Close
	// idempotent; it does not stop a send that is already in flight from
	// landing on a closed channel, which is an unrecoverable panic.
	mu     sync.RWMutex
	closed bool
}

// NewCaptureLogger creates a new async capture logger.
// Returns nil if capture is not enabled or storage is nil.
// The logger starts a background worker goroutine that processes capture entries.
func NewCaptureLogger(storage *Storage, enabled bool) *CaptureLogger {
	if !enabled || storage == nil {
		return nil
	}

	cl := &CaptureLogger{
		storage:   storage,
		enabled:   enabled,
		entryChan: make(chan CaptureEntry, 100),
	}

	// Start background worker
	cl.wg.Add(1)
	go cl.worker()

	return cl
}

// maxCapturedEntry bounds one captured body, matching what the upstream capture
// wrapper applies to responses.
const maxCapturedEntry = 1 << 20

// worker is the background goroutine that processes capture entries.
// It reads from entryChan, redacts and writes to storage until the channel
// is closed.
func (c *CaptureLogger) worker() {
	defer c.wg.Done()

	for entry := range c.entryChan {
		// A deferred body is built here, not on the request goroutine:
		// normalization walks every message and re-marshals the whole
		// conversation (~30ms per ~1MB request on the production host), and
		// this phase exists only for debugging.
		if entry.deferred != nil {
			data, err := entry.deferred()
			if err != nil {
				slog.Warn("failed to build deferred capture entry",
					"error", err,
					"request_id", entry.RequestID,
					"phase", entry.Phase,
				)
				continue
			}
			if len(data) > maxCapturedEntry {
				data = data[:maxCapturedEntry]
			}
			entry.raw = data
		}
		// Redaction runs here, not in capture(): RedactSensitive parses and
		// re-encodes the whole (up to 1MB) body into a generic JSON tree,
		// which measured ~16-25ms per body on the production host and was
		// paid on the request goroutine once per captured phase. The queue
		// already holds the body as the request does, and nothing is written
		// before this step, so deferring it changes no guarantee. The string
		// conversion lives here too for the same reason: the worker converts
		// once, for the line it marshals, instead of every Capture* call
		// copying the body on the request goroutine.
		body := entry.raw
		if body == nil && entry.Data != "" {
			body = []byte(entry.Data)
		}
		entry.Data = redactIfNeeded(body, c.storage.config.RedactAPIKeys)
		entry.raw = nil
		if err := c.storage.WriteEntry(entry); err != nil {
			slog.Warn("failed to write capture entry",
				"error", err,
				"request_id", entry.RequestID,
				"phase", entry.Phase,
			)
		}
	}
}

// capture builds an entry for the given phase and hands it to the background
// worker. All Capture* methods differ only by phase.
func (c *CaptureLogger) capture(phase, requestID, provider string, data []byte) {
	if c == nil || !c.enabled {
		return
	}

	// Bound each entry. The queue was limited by entry count alone, and an
	// inbound request can be 100 MB: a burst of large requests parked ~10 GB in
	// memory whenever the disk writer fell behind, with capture enabled - which
	// is exactly when the proxy needs to stay up.
	if len(data) > maxCapturedEntry {
		data = data[:maxCapturedEntry]
	}
	c.sendEntry(CaptureEntry{
		Timestamp: time.Now(),
		Phase:     phase,
		Provider:  provider,
		RequestID: requestID,
		raw:       data,
	})
}

// CaptureOriginal captures the original incoming request, before any transform.
func (c *CaptureLogger) CaptureOriginal(requestID string, data []byte) {
	c.capture(PhaseOriginal, requestID, "", data)
}

// CaptureNormalized captures the request after normalization to the internal format.
func (c *CaptureLogger) CaptureNormalized(requestID, provider string, data []byte) {
	c.capture(PhaseNormalized, requestID, provider, data)
}

// CaptureNormalizedDeferred queues the normalized phase with its body built on
// the background worker: build returns the JSON to store, or an error to skip
// the entry. Normalizing and marshaling a long conversation costs tens of
// milliseconds on the request goroutine, and this phase is debug-only, so the
// encoder runs where the write already happens. build must only read state
// that will not change after this call returns.
func (c *CaptureLogger) CaptureNormalizedDeferred(requestID, provider string, build func() ([]byte, error)) {
	if c == nil || !c.enabled || build == nil {
		return
	}
	c.sendEntry(CaptureEntry{
		Timestamp: time.Now(),
		Phase:     PhaseNormalized,
		Provider:  provider,
		RequestID: requestID,
		deferred:  build,
	})
}

// CaptureUpstreamRequest captures the request as sent to the upstream provider.
func (c *CaptureLogger) CaptureUpstreamRequest(requestID, provider string, data []byte) {
	c.capture(PhaseUpstreamRequest, requestID, provider, data)
}

// CaptureUpstreamResponse captures the raw upstream response, before transforming
// it back to the Anthropic format.
func (c *CaptureLogger) CaptureUpstreamResponse(requestID, provider string, data []byte) {
	c.capture(PhaseUpstreamResponse, requestID, provider, data)
}

// sendEntry sends an entry to the background worker via the buffered channel.
// It uses a non-blocking select with default to avoid blocking if the channel is full.
func (c *CaptureLogger) sendEntry(entry CaptureEntry) {
	c.mu.RLock()
	if c.closed {
		c.mu.RUnlock()
		return
	}
	defer c.mu.RUnlock()
	select {
	case c.entryChan <- entry:
		// Entry queued successfully
	default:
		// Channel is full, log and drop the entry to avoid blocking
		slog.Warn("capture channel full, dropping entry",
			"request_id", entry.RequestID,
			"phase", entry.Phase,
		)
	}
}

// redactIfNeeded applies RedactSensitive to data if redaction is enabled.
func redactIfNeeded(data []byte, redactEnabled bool) string {
	if !redactEnabled {
		return string(data)
	}

	return string(RedactSensitive(data))
}

// Close shuts down the capture logger.
// It closes the entry channel and waits for the background worker to finish.
// Any entries still in the channel will be processed before Close returns.
// Safe to call multiple times - only the first call will have effect.
func (c *CaptureLogger) Close() error {
	if c == nil {
		return nil
	}

	c.closeOnce.Do(func() {
		// Take the write lock: it waits for every in-flight send, so the channel
		// cannot be closed under one.
		c.mu.Lock()
		c.closed = true
		close(c.entryChan)
		c.mu.Unlock()

		// Wait for the worker to finish processing remaining entries
		c.wg.Wait()
	})

	return nil
}
