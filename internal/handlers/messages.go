// Package handlers contains HTTP request handlers for API endpoints.
package handlers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/routatic/proxy/internal/client"
	"github.com/routatic/proxy/internal/config"
	"github.com/routatic/proxy/internal/core"
	"github.com/routatic/proxy/internal/debug"
	"github.com/routatic/proxy/internal/history"
	"github.com/routatic/proxy/internal/metrics"
	"github.com/routatic/proxy/internal/middleware"
	"github.com/routatic/proxy/internal/router"
	"github.com/routatic/proxy/internal/sse"
	"github.com/routatic/proxy/internal/status"
	"github.com/routatic/proxy/internal/token"
	"github.com/routatic/proxy/internal/transformer"
	"github.com/routatic/proxy/pkg/types"
)

// MessagesHandler handles /v1/messages requests.
type MessagesHandler struct {
	client           *client.OpenCodeClient // provider timeout configuration
	providerRegistry *core.ProviderRegistry
	modelRouter      *router.ModelRouter
	fallbackHandler  *router.FallbackHandler
	streamProxy      *StreamProxy // SSE proxy by wire format
	tokenCounter     *token.Counter
	logger           *slog.Logger
	rateLimiter      *middleware.RateLimiter
	requestIDGen     *middleware.RequestIDGenerator
	metrics          *metrics.Metrics
	captureLogger    *debug.CaptureLogger
	storage          StorageWriter // optional: SQLite persistence for requests/latency
	statusStore      *status.Store // optional: /statusline feed

	// appliedRate is the rate limit setting last observed. It exists only to
	// tell "the setting just changed" from "the setting is 0 and always was":
	// zero means the default, and re-applying it when an explicit rate was in
	// force is what lets a hot reload return to the default. A limiter injected
	// by a test is left alone while the setting has never been non-zero.
	appliedRate atomic.Int64

	// Parsed trusted-proxy CIDRs, rebuilt only when the configured list
	// changes. Parsing on every request would put allocation on the hot path
	// for a value that changes when an operator edits the config.
	proxyNetsMu  sync.Mutex
	proxyNetsKey string
	proxyNets    []*net.IPNet

	// One warning per active site, not one per request: the condition is a
	// configuration fact that does not change between requests.
	fallbackWarnMu       sync.Mutex
	lastFallbackWarnSite string
}

// responseWriter wraps http.ResponseWriter to track if headers were written.
// It is safe for concurrent use: Write, WriteHeader, and Flush are serialized
// via an internal mutex so that concurrent goroutines (e.g. heartbeat and
// stream proxy) don't interleave SSE frames.
type responseWriter struct {
	http.ResponseWriter
	mu          sync.Mutex
	wroteHeader bool
	// payloadWritten records that something besides this proxy's own framing
	// reached the caller: an upstream event, or content this proxy generated.
	// Opening message_start and keepalive comment frames do not count - the
	// handler has to be able to tell "the caller has seen an answer" from "the
	// SSE status line has been committed", because an upstream that answers 200
	// and then sends nothing can still be replaced by the next model.
	payloadWritten bool
	sseDecoder     sse.Decoder
	messageStopped bool
	streamErr      error
	// sourceErrored records that the upstream's own terminal error event has
	// already reached the caller, so the handler does not append a second one.
	sourceErrored bool
	// frameWritten records that this attempt has written one body frame. It is
	// per attempt and reset by the loop: the status line is committed before any
	// attempt begins, so wroteHeader cannot tell an attempt's own first frame
	// from the next candidate's.
	frameWritten bool
	// passthrough records that this writer forwards raw upstream frames, so its
	// first frame is content rather than this proxy's opening message_start.
	passthrough bool
	// skippedProxyFrame records that the one frame this proxy writes on its own
	// ahead of upstream content has been passed over.
	skippedProxyFrame bool
	writeErr          error
	writeTimeout      time.Duration
	cancelWrites      context.CancelFunc
	sourceModel       string
	sourceAnthropic   bool
	nativeResponses   *transformer.ResponsesObservation
	nativeDecoder     sse.Decoder
	timing            streamTiming
	usage             struct {
		observed                 bool
		inputTokens              int
		outputTokens             int
		cacheReadInputTokens     int
		cacheCreationInputTokens int
		reasoningTokens          int
	}
}

func (w *responseWriter) WriteHeader(code int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.wroteHeader {
		w.wroteHeader = true
		_ = w.writeIO(w.writeTimeout, func() error {
			w.ResponseWriter.WriteHeader(code)
			return nil
		})
	}
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.writeErr != nil {
		return 0, w.writeErr
	}
	var observed streamMilestones
	if len(b) > 0 {
		// The transformed path opens every stream with the proxy's own
		// message_start, which does not mean the upstream produced anything; the
		// passthrough forwards the upstream's own first frame, which does. Only
		// the first is skipped. w.frameWritten rather than wroteHeader: the status
		// line is committed before any attempt begins.
		firstUpstreamFrame := w.frameWritten && !w.skippedProxyFrame
		if w.passthrough || firstUpstreamFrame {
			w.payloadWritten = w.payloadWritten || !keepaliveFrame(b)
		}
		if !w.frameWritten && !w.passthrough {
			// The transformed path's opening message_start is the proxy's own.
			w.skippedProxyFrame = true
		}
		w.frameWritten = true
		var err error
		if w.nativeResponses != nil {
			observed, err = w.observeNativeResponses(b)
		} else {
			observed, err = w.observeSSE(b)
		}
		if err != nil {
			w.streamErr = err
			return 0, err
		}
	}
	var n int
	err := w.writeIO(w.writeTimeout, func() error {
		if !w.wroteHeader {
			w.wroteHeader = true
			w.ResponseWriter.WriteHeader(http.StatusOK)
		}
		var err error
		n, err = w.ResponseWriter.Write(b)
		if err == nil && n != len(b) {
			err = io.ErrShortWrite
		}
		return err
	})
	if err == nil && n == len(b) {
		w.timing.record(observed)
	}
	return n, err
}

// keepaliveFrame reports whether b is nothing but SSE comments and blank lines,
// which is what startKeepaliveHeartbeat writes to hold a silent connection open.
func keepaliveFrame(b []byte) bool {
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, ":") {
			return false
		}
	}
	return true
}

// observeSSE reads complete events without changing forwarded bytes. Native
// streams may split any JSON token between writes and report input/cache usage
// only in message_start; message_delta updates only fields actually present.
// Write holds mu while calling this method.
func (w *responseWriter) observeSSE(b []byte) (streamMilestones, error) {
	var observed streamMilestones
	err := w.sseDecoder.Feed(b, func(name string, data []byte) error {
		event, err := w.observeSSEEvent(name, data, w.timing.firstContent.IsZero() && !observed.content)
		if err != nil {
			return err
		}
		observed.event = observed.event || event.event
		observed.content = observed.content || event.content
		observed.end = observed.end || event.end
		return nil
	})
	return observed, err
}

func (w *responseWriter) observeSSEEvent(name string, data []byte, needContent bool) (streamMilestones, error) {
	var event transformer.AnthropicStreamEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return streamMilestones{}, fmt.Errorf("invalid upstream SSE event: %w", err)
	}
	if event.Type == "" {
		event.Type = name
	}
	if err := event.ValidateAfterStop(w.messageStopped); err != nil {
		return streamMilestones{}, err
	}
	switch event.Type {
	case "message_delta":
		if event.Delta.StopReason != "" {
		}
	case "message_stop":
		w.messageStopped = true
	case "error":
		w.streamErr = errors.New("upstream reported an SSE error")
		w.sourceErrored = true
	}
	if event.Type == "content_block_start" || event.Type == "content_block_delta" {
	}
	usage := event.Usage
	if event.Type == "message_start" {
		usage = event.Message.Usage
		if w.sourceAnthropic && event.Message.Model != "" {
			w.sourceModel = event.Message.Model
		}
	}
	if usage != nil {
		w.usage.observed = true
	} else {
		usage = &transformer.AnthropicStreamUsage{}
	}
	if usage.InputTokens != nil {
		w.usage.inputTokens = *usage.InputTokens
	}
	if usage.OutputTokens != nil {
		w.usage.outputTokens = *usage.OutputTokens
	}
	if usage.CacheReadInputTokens != nil {
		w.usage.cacheReadInputTokens = *usage.CacheReadInputTokens
	}
	if usage.CacheCreationInputTokens != nil {
		w.usage.cacheCreationInputTokens = *usage.CacheCreationInputTokens
	}
	if usage.ReasoningTokens != nil && *usage.ReasoningTokens > 0 {
		w.usage.reasoningTokens = *usage.ReasoningTokens
	}
	return streamMilestones{
		event:   event.Type != "" && event.Type != "ping",
		content: needContent && hasTimingContent(data, event.Type),
		end:     event.Type == "message_stop",
	}, nil
}

func (w *responseWriter) sourceTerminalObserved() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.nativeResponses != nil {
		return w.nativeResponses.Done() && w.nativeDecoder.Finish() == nil
	}
	return w.messageStopped && w.sseDecoder.Finish() == nil
}

// finish checks the observed protocol terminal event before accounting. An
// output adapter may still fail while serializing its own terminal response.

func (w *responseWriter) finish() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.writeErr != nil {
		return w.writeErr
	}
	if w.streamErr != nil {
		return w.streamErr
	}
	if w.nativeResponses != nil {
		if err := w.nativeDecoder.Finish(); err != nil {
			return err
		}
		if !w.nativeResponses.Done() {
			return fmt.Errorf("responses stream ended without a terminal event: %w", io.ErrUnexpectedEOF)
		}
	} else if !w.messageStopped || w.sseDecoder.Finish() != nil {
		return fmt.Errorf("upstream stream ended before a complete message_stop: %w", io.ErrUnexpectedEOF)
	}
	if finisher, ok := w.ResponseWriter.(interface{ Finish() error }); ok {
		return w.writeIO(w.writeTimeout, finisher.Finish)
	}
	return nil
}

// SetPartialUsage retains the last reported cumulative usage if the stream fails.
func (w *responseWriter) SetPartialUsage(usage *types.Usage) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.setUsage(usage)
}

func (w *responseWriter) setUsage(usage *types.Usage) {
	if usage == nil {
		return
	}
	w.usage.observed = true
	w.usage.inputTokens = usage.InputTokens
	w.usage.outputTokens = usage.OutputTokens
	w.usage.cacheReadInputTokens = usage.CacheReadInputTokens
	w.usage.cacheCreationInputTokens = usage.CacheCreationInputTokens
	if usage.ReasoningTokens > 0 {
		w.usage.reasoningTokens = usage.ReasoningTokens
	}
}

// SetSourceModel records the wire's self-reported model without changing output.
func (w *responseWriter) SetSourceModel(model string) {
	if strings.TrimSpace(model) == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.sourceModel = model
}

func (w *responseWriter) recordedUpstreamModel(body io.ReadCloser, requested string) string {
	if model := client.UpstreamModelOf(body); model != "" {
		return model // Gateway routing metadata outranks a raw response model label.
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if history.RequestedModelDiffers(w.sourceModel, requested) {
		return w.sourceModel
	}
	return ""
}

func (w *responseWriter) recordedResponseModel(body io.ReadCloser) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.sourceModel != "" {
		return w.sourceModel
	}
	return client.ServedModelOf(body)
}

// headerWritten returns true if headers have been written to the response.
// Safe for concurrent use.
func (w *responseWriter) headerWritten() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.wroteHeader
}

// Flush implements http.Flusher for SSE streaming support.
// The mutex is held across the flush call to ensure Write, WriteHeader, and
// Flush remain serialized. Without this, a concurrent Flush and Write on the
// underlying http.ResponseWriter's *bufio.Writer would be a data race.
func (w *responseWriter) Flush() {
	_ = w.FlushError()
}

func (w *responseWriter) FlushError() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.writeIO(w.writeTimeout, http.NewResponseController(w.ResponseWriter).Flush)
}

const (
	defaultKeepaliveInterval = 3 * time.Second
	keepaliveWriteTimeout    = 5 * time.Second
)

// WriteKeepalive writes a keepalive comment frame (":keepalive\n\n") to the
// response. Unlike Write, it does NOT set payloadWritten — keepalives are not
// real SSE events and must not block fallback logic on idle timeout.
func (w *responseWriter) WriteKeepalive(writeTimeout time.Duration) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.writeIO(writeTimeout, func() error {
		if _, err := io.WriteString(w.ResponseWriter, ":keepalive\n\n"); err != nil {
			return fmt.Errorf("write keepalive: %w", err)
		}
		return http.NewResponseController(w.ResponseWriter).Flush()
	})
}

// startKeepaliveHeartbeat starts the streaming keepalive loop and returns a
// stop function that waits for the loop to exit. Waiting is important: canceling
// the context alone can race with a ticker event that is already flushing the
// response after the handler returns.
func startKeepaliveHeartbeat(ctx context.Context, rw *responseWriter, paused *int32, interval, writeTimeout time.Duration, logger *slog.Logger) func() {
	if interval <= 0 {
		interval = defaultKeepaliveInterval
	}
	if writeTimeout <= 0 {
		writeTimeout = keepaliveWriteTimeout
	}
	if logger == nil {
		logger = slog.Default()
	}

	heartbeatCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})

	go func() {
		defer close(done)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if atomic.LoadInt32(paused) == 0 {
					if err := rw.WriteKeepalive(writeTimeout); err != nil {
						logger.Debug("keepalive stopped after write failure", "error", err)
						return
					}
				}
			case <-heartbeatCtx.Done():
				return
			}
		}
	}()

	return func() {
		cancel()
		<-done
	}
}

// NewMessagesHandler creates a new messages handler.
func NewMessagesHandler(
	openCodeClient *client.OpenCodeClient,
	providerRegistry *core.ProviderRegistry,
	modelRouter *router.ModelRouter,
	fallbackHandler *router.FallbackHandler,
	tokenCounter *token.Counter,
	metrics *metrics.Metrics,
	captureLogger *debug.CaptureLogger,
	storage StorageWriter,
) *MessagesHandler {
	return &MessagesHandler{
		client:           openCodeClient,
		providerRegistry: providerRegistry,
		modelRouter:      modelRouter,
		fallbackHandler:  fallbackHandler,
		streamProxy:      NewStreamProxy(),
		tokenCounter:     tokenCounter,
		logger:           slog.Default(),
		rateLimiter:      middleware.NewRateLimiter(100, time.Minute),
		requestIDGen:     middleware.NewRequestIDGenerator(),
		metrics:          metrics,
		captureLogger:    captureLogger,
		storage:          storage,
	}
}

type admittedRequestKey struct{}

// SetStatusStore wires the /statusline feed. Optional: a handler without one
// simply never publishes.
func (h *MessagesHandler) SetStatusStore(store *status.Store) { h.statusStore = store }

// publishStatus records this request's routing decision for the status line.
// It reads the first entry of the final chain, not the pre-filter primary:
// capacity filtering can drop that primary, and the status line would then
// name a model that never runs.
func (h *MessagesHandler) publishStatus(requestID string, streaming bool, scenario router.Scenario, chain []config.ModelConfig, inputTokens int, skipped []router.SkippedModel) {
	if h.statusStore == nil || len(chain) == 0 {
		return
	}
	primary := chain[0]
	percent := 0
	if primary.ContextWindow > 0 {
		percent = inputTokens * 100 / primary.ContextWindow
	}
	h.statusStore.Publish(status.Snapshot{
		Request: status.RequestSnapshot{RequestID: requestID, Streaming: streaming},
		Routing: status.RoutingSnapshot{Scenario: string(scenario), ModelID: primary.ModelID},
		Context: status.ContextSnapshot{InputTokens: inputTokens, MaxTokens: primary.ContextWindow, Percent: percent},
		Models:  status.ModelsSnapshot{SkippedFallbacks: skipped},
	})
}

// rateLimitSetting returns the configured policy: 0 keeps the constructor's
// default (100/min), a positive value replaces it, and a negative value
// disables limiting.
func (h *MessagesHandler) rateLimitSetting() int {
	if h.modelRouter == nil {
		return 0
	}
	cfg := h.modelRouter.Config()
	if cfg == nil {
		return 0
	}
	return cfg.RateLimitPerMinute
}

// clientIPOptions reads the live config so a hot reload can turn the trusted
// reverse-proxy mode on or off without a restart.
func (h *MessagesHandler) clientIPOptions() middleware.ClientIPOptions {
	if h.modelRouter == nil {
		return middleware.ClientIPOptions{}
	}
	cfg := h.modelRouter.Config()
	if cfg == nil {
		return middleware.ClientIPOptions{}
	}
	opts := middleware.ClientIPOptions{TrustForwardedFor: cfg.TrustForwardedFor}
	if !cfg.TrustForwardedFor || len(cfg.TrustedProxies) == 0 {
		return opts
	}
	key := strings.Join(cfg.TrustedProxies, ",")
	h.proxyNetsMu.Lock()
	if h.proxyNetsKey != key {
		h.proxyNets = cfg.TrustedProxyNets()
		h.proxyNetsKey = key
	}
	opts.TrustedProxies = h.proxyNets
	h.proxyNetsMu.Unlock()
	return opts
}

// admitRequest is shared by protocol entry points. Only the internal adapter
// can carry this marker, so a Responses request consumes the same bucket once.
// Admit applies the per-client admission policy for a route that does not
// route inference itself, such as token counting.
func (h *MessagesHandler) Admit(w http.ResponseWriter, r *http.Request) (*http.Request, bool) {
	return h.admitRequest(w, r)
}

func (h *MessagesHandler) admitRequest(w http.ResponseWriter, r *http.Request) (*http.Request, bool) {
	if requestID, ok := r.Context().Value(admittedRequestKey{}).(string); ok {
		w.Header().Set("X-Request-ID", requestID)
		return r, true
	}

	// Generate or get request ID for correlation.
	// Cap externally-provided IDs at 256 bytes to prevent header abuse.
	requestID := r.Header.Get("X-Request-ID")
	if len(requestID) > 256 {
		requestID = requestID[:256]
	}
	if requestID == "" {
		requestID = h.requestIDGen.Generate()
	}
	w.Header().Set("X-Request-ID", requestID)

	// Rate limiting. The policy is live config: a negative value disables it,
	// zero keeps the constructor's default, and a positive value replaces the
	// rate. Configure is only called for an explicit rate so a test (or an
	// operator) that injected its own limiter is not silently reset.
	clientIP := middleware.GetClientIP(r, h.clientIPOptions())
	if setting := h.rateLimitSetting(); setting >= 0 {
		// Apply on change, including a change back to 0. Configure maps <=0 to
		// the default and is a no-op when the rate is already what it asks for,
		// so this costs nothing until an operator actually edits the field.
		// Skipping 0 was the bug: clearing the field after it had been set left
		// the old rate in force until a restart.
		if previous := h.appliedRate.Swap(int64(setting)); setting > 0 || previous > 0 {
			h.rateLimiter.Configure(setting, rateLimitWindow)
		}
		if !h.rateLimiter.Allow(clientIP) {
			h.metrics.RecordRateLimited()
			h.logger.Warn("rate limited", "client", clientIP, "request_id", requestID)
			// The bucket is a fixed one-minute window, so the wait is at most a
			// minute. Without this header a client's own retry logic has no hint
			// and either gives up or hammers.
			w.Header().Set("Retry-After", strconv.Itoa(int(rateLimitWindow/time.Second)))
			return r, false
		}
	}
	return r.WithContext(context.WithValue(r.Context(), admittedRequestKey{}, requestID)), true
}

// HandleMessages handles POST /v1/messages.
func (h *MessagesHandler) HandleMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeAnthropicError(w, http.StatusMethodNotAllowed, "method not allowed", nil)
		return
	}
	admitted, allowed := h.admitRequest(w, r)
	if !allowed {
		writeAnthropicError(w, http.StatusTooManyRequests, "rate limited", nil)
		return
	}
	r = admitted
	requestID := w.Header().Get("X-Request-ID")

	// Read the raw request body with a size limit to prevent memory exhaustion.
	// Read straight into one buffer: the previous Decoder.Decode(&rawBody)
	// grew a buffer, copied it into the RawMessage and then Unmarshal parsed
	// it again - three full-size copies and an extra 1-1.5 MB allocation per
	// request. Unmarshal once, straight from the bytes on the wire.
	const maxBodySize = 104857600 // 100 MB
	rawBody, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodySize))
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			h.sendError(w, http.StatusRequestEntityTooLarge, "request body too large", err)
			return
		}
		h.sendError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}

	if h.captureLogger != nil {
		h.captureLogger.CaptureOriginal(requestID, rawBody)
	}

	// Parse into Anthropic request
	var anthropicReq types.MessageRequest
	if err := json.Unmarshal(rawBody, &anthropicReq); err != nil {
		h.sendError(w, http.StatusBadRequest, "invalid request body", err)
		return
	}
	// Bound the client-supplied model once, here. From this point the string
	// reaches a SQLite column, a journal line, the circuit breaker's map key and
	// the history API response verbatim, so an unbounded value is unbounded
	// storage and unbounded memory in four places at once. The direct path and
	// the Responses bridge do the same to their own copies.
	anthropicReq.Model = truncateModelID(anthropicReq.Model)
	metadata := core.RequestMetadataFromContext(r.Context())
	if len(metadata.ResponsesBody) > 0 {
		var original struct {
			PromptCacheKey string `json:"prompt_cache_key"`
		}
		if err := json.Unmarshal(metadata.ResponsesBody, &original); err != nil {
			h.sendError(w, http.StatusBadRequest, "invalid original Responses request", err)
			return
		}
		anthropicReq.PromptCacheKey = original.PromptCacheKey
	}

	// Validate request
	if err := anthropicReq.Validate(); err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	sessionID := r.Header.Get("x-claude-code-session-id")
	if sessionID == "" {
		sessionID = uuid.NewString()
	}
	metadata.RequestID, metadata.SessionID, metadata.Body = requestID, sessionID, rawBody
	metadata.AnthropicVersion = r.Header.Get("anthropic-version")
	metadata.AnthropicBeta = strings.Join(r.Header.Values("anthropic-beta"), ",")
	r = r.WithContext(core.WithRequestMetadata(r.Context(), metadata))

	// Record metrics
	isStreaming := anthropicReq.Stream != nil && *anthropicReq.Stream
	h.metrics.RecordRequest(isStreaming)

	h.logger.Info("received request",
		"request_id", requestID,
		"model", anthropicReq.Model,
		"streaming", isStreaming,
		"messages", len(anthropicReq.Messages),
		"tools", len(anthropicReq.Tools),
		"max_tokens", anthropicReq.MaxTokens,
	)

	// Build message content for routing and token counting.
	var routerMessages []router.MessageContent
	var tokenMessages []token.MessageContent
	systemText := anthropicReq.SystemText()
	needsTools := len(anthropicReq.Tools) > 0

	for _, msg := range anthropicReq.Messages {
		blocks := msg.ContentBlocks()
		content := extractTextFromBlocks(blocks)
		imageHashes := imageHashesFromBlocks(blocks)
		mc := router.MessageContent{
			Role:          msg.Role,
			Content:       content,
			HasImage:      len(imageHashes) > 0,
			ToolsDeclared: needsTools,
			ImageHashes:   imageHashes,
		}
		routerMessages = append(routerMessages, mc)
		tokenMessages = append(tokenMessages, token.MessageContent{
			Role:        msg.Role,
			Content:     content,
			ExtraTokens: imageTokenEstimate(blocks),
		})
	}

	tokenCount := h.tokenCounter.CountMessages(systemText, tokenMessages)

	// Route to appropriate model and build fallback chain.
	facts := router.AnalyzeRequestFacts(routerMessages)
	modelChain, skippedByCapacity, routeResult, err := h.buildModelChain(r.Context(), anthropicReq.Model, routerMessages, tokenCount, isStreaming, anthropicReq.MaxTokens, facts.NeedsVision, needsTools)
	if err != nil {
		status := http.StatusInternalServerError
		message := "routing failed"
		if errors.Is(err, router.ErrUnknownProvider) {
			status = http.StatusBadRequest
			message = err.Error()
		}
		h.sendError(w, status, message, err)
		return
	}

	h.logger.Info("routing request",
		"request_id", requestID,
		"scenario", routeResult.Scenario,
		"model", routeResult.Primary.ModelID,
		"provider", routeResult.Primary.Provider,
		"tokens", tokenCount,
	)
	if metadata.ResponsesReplay {
		metadata.ResponsesSource = h.modelRouter.Config()
		r = r.WithContext(core.WithRequestMetadata(r.Context(), metadata))
	}
	modelChain, skippedByResponses, err := h.responsesChain(metadata, anthropicReq.Model, modelChain)
	if err != nil {
		h.sendError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	// Re-publish after the Responses adapter may have replaced the chain, so
	// the status line names the model this request will actually try first.
	skipped := append(skippedByCapacity, skippedByResponses...)
	h.publishStatus(requestID, isStreaming, routeResult.Scenario, modelChain, tokenCount, skipped)

	// The normalized form exists only for the debug capture; providers consume
	// the Anthropic request directly. Normalizing a long conversation and
	// marshaling it costs tens of milliseconds, so the capture worker builds
	// it after the request goroutine has moved on.
	if h.captureLogger != nil && len(modelChain) > 0 {
		h.captureLogger.CaptureNormalizedDeferred(requestID, modelChain[0].Provider, func() ([]byte, error) {
			normalized := core.NormalizeRequest(&anthropicReq)
			normalized.Stream = isStreaming
			return json.Marshal(normalized)
		})
	}

	if isStreaming {
		h.handleStreaming(w, r, &anthropicReq, modelChain, rawBody, routeResult.Scenario, requestID)
	} else {
		h.handleNonStreaming(w, r, &anthropicReq, modelChain, rawBody, routeResult.Scenario, requestID)
	}
}

// buildModelChain resolves the request to a model chain (primary + fallbacks),
// honoring model_overrides (with a deduplicated scenario safety-net) and
// respecting the streaming-scenario-routing toggle.
//
// Precedence:
//  1. If requestedModel matches an entry in model_overrides (exact) or
//     model_family_overrides (family keyword substring, e.g. "opus"), use that
//     as the primary and append the scenario chain as a deduplicated safety net.
//     Exact overrides win over family matches.
//  2. Otherwise, fall through to scenario-based routing via routeOnce.
//
// keepUsableFallbacks drops a fallback whose platform holds no credential.
//
// A cross-platform fallback is only a plan if this instance can actually reach
// that platform. Keeping a keyless entry would produce a chain that reads as
// protected and fails on the attempt that needed it, which is the same silent
// gap the fallback feature is supposed to close.
func (h *MessagesHandler) keepUsableFallbacks(fallbacks []config.ModelConfig) []config.ModelConfig {
	if len(fallbacks) == 0 {
		return fallbacks
	}
	cfg := h.modelRouter.Config()
	out := make([]config.ModelConfig, 0, len(fallbacks))
	for _, target := range fallbacks {
		if len(cfg.ProviderAPIKeys(client.Provider(target))) == 0 {
			h.logger.Info("fallback skipped: platform has no credential",
				"model", target.ModelID, "provider", client.Provider(target))
			continue
		}
		out = append(out, target)
	}
	return out
}

// The third return value names the chain entries the capacity filter dropped
// (context window, vision or tool support); publishStatus hands it to the
// status line so a fallback that fired can be told apart from a silent skip.
func (h *MessagesHandler) buildModelChain(
	ctx context.Context,
	requestedModel string,
	routerMessages []router.MessageContent,
	tokenCount int,
	isStreaming bool,
	requestedMaxTokens int,
	needsVision bool,
	needsTools bool,
) ([]config.ModelConfig, []router.SkippedModel, router.RouteResult, error) {
	var chain []config.ModelConfig
	var result router.RouteResult

	// The active site is the authority for its own model names, so a client that
	// picked a model from the listing gets exactly that model on that platform.
	// This runs before the override lookup on purpose: the listing is what the
	// client chose from, and re-mapping its choice through a configured alias
	// would send the request somewhere the client did not ask for.
	if primary, ok := h.modelRouter.PublishedByActiveSite(ctx, requestedModel); ok {
		// The scenario chain stays as a safety net, but only within the active
		// site: falling back to another platform is what the scope exists to
		// prevent.
		fallbacks, _ := h.routeOnce(routerMessages, tokenCount, "", isStreaming)
		configured := fallbacks.GetModelChain()
		net := router.RestrictToActiveSite(h.modelRouter.ActiveSite(), configured)
		if len(configured) > 0 && len(net) == 0 {
			// Configured but unreachable. Without this the operator sees a chain
			// in the dashboard and no fallback in practice, with nothing saying
			// why: the active site scopes routing, and every configured fallback
			// belonged to another platform. Once per site, not per request.
			activeSite := h.modelRouter.ActiveSite()
			h.fallbackWarnMu.Lock()
			warn := h.lastFallbackWarnSite != activeSite
			if warn {
				h.lastFallbackWarnSite = activeSite
			}
			h.fallbackWarnMu.Unlock()
			if warn {
				h.logger.Warn("configured fallbacks are outside the active site and cannot be used",
					"active_site", activeSite, "configured", len(configured))
			}
		}
		result = router.RouteResult{Primary: primary, Scenario: router.ScenarioOverride}
		chain = appendUniqueModels([]config.ModelConfig{primary}, net)
	} else if requestedModel != "" {
		overrideResult, ok := h.modelRouter.RouteWithOverride(requestedModel)
		if !ok {
			overrideResult, ok = h.modelRouter.RouteWithFamilyOverride(requestedModel)
		}
		if ok {
			scenarioResult, err := h.routeOnce(routerMessages, tokenCount, "", isStreaming)
			if err != nil {
				return overrideResult.GetModelChain(), nil, overrideResult, err
			}
			chain = appendUniqueModels(overrideResult.GetModelChain(), scenarioResult.GetModelChain())
			result = overrideResult
		}
	}

	if chain == nil {
		var err error
		result, err = h.routeOnce(routerMessages, tokenCount, requestedModel, isStreaming)
		if err != nil {
			return nil, nil, result, err
		}
		chain = result.GetModelChain()
	}

	// Required routing is request intent, not model health: validate the original
	// primary before filters can silently replace or skip it.
	if len(chain) > 0 && h.providerRegistry != nil {
		if prov, ok := h.providerRegistry.Get(client.Provider(chain[0])); ok {
			if policy, ok := prov.(core.RoutePolicyValidator); ok {
				if err := policy.ValidateRoute(); err != nil {
					return nil, nil, result, err
				}
			}
		}
	}
	decision, err := router.FilterByCapacity(chain, tokenCount, requestedMaxTokens, needsVision, needsTools)
	if err != nil {
		return nil, decision.Skipped, result, err
	}

	for _, s := range decision.Skipped {
		h.logger.Info("model skipped by capacity filter", "model", s.ModelID, "reason", s.Reason)
	}

	// The primary is scoped to the active site: sending the request to another
	// platform by default would not be a fallback, it would be a different
	// decision than the one the operator made. Fallbacks are not scoped - a
	// plan for "this platform cannot answer" that is limited to this platform
	// cannot do its job. Same-platform entries stay ahead of cross-platform
	// ones, so quota already paid for is spent first.
	if active := h.modelRouter.ActiveSite(); active != "" {
		if len(decision.Models) == 0 {
			return nil, decision.Skipped, result, fmt.Errorf("%w: active site %q has no routing target for this request; configure a model for it or switch the site", router.ErrWithinSiteNoTarget, active)
		}
		primary := decision.Models[0]
		if client.Provider(primary) != active {
			return nil, decision.Skipped, result, fmt.Errorf("%w: active site %q has no routing target for this request; the resolved primary belongs to %q", router.ErrWithinSiteNoTarget, active, client.Provider(primary))
		}
		fallbacks := h.keepUsableFallbacks(decision.Models[1:])
		crossCount, ordered := router.ClassifyChain(active, primary, fallbacks)
		if crossCount > 0 {
			// Recorded either way. With the switch off this is the only way to
			// learn whether the feature would ever fire - the count is measured,
			// nothing is spent, and the decision is made on data.
			enabled := h.modelRouter.Config().EnableCrossPlatformFallback
			h.logger.Info("cross-platform fallback candidates",
				"active_site", active, "candidates", crossCount, "enabled", enabled)
			if !enabled {
				// Keep only what stays inside the active site. The chain is
				// truncated rather than flagged so no execution path has to know
				// about the switch.
				ordered = router.RestrictToActiveSite(active, ordered)
			}
		}
		decision.Models = append([]config.ModelConfig{primary}, ordered...)
	}

	return h.modelRouter.ApplyPublishedReasoning(ctx, decision.Models), decision.Skipped, result, nil
}

// routeOnce performs scenario-based routing, honoring the streaming-scenario-routing
// toggle. Pass requestedModel="" to force scenario routing (used for the override
// safety-net chain), or a non-empty value to let resolveRequestedModel kick in
// (only when respect_requested_model is enabled and no override matched).
func (h *MessagesHandler) routeOnce(
	routerMessages []router.MessageContent,
	tokenCount int,
	requestedModel string,
	isStreaming bool,
) (router.RouteResult, error) {
	if isStreaming && !h.modelRouter.IsStreamingScenarioRoutingEnabled() {
		// Streaming: use faster models to minimize TTFT (time-to-first-token)
		return h.modelRouter.RouteForStreaming(routerMessages, tokenCount, requestedModel)
	}
	return h.modelRouter.Route(routerMessages, tokenCount, requestedModel)
}

// appendUniqueModels keeps the first target per provider/model pair. Models
// with the same ID on different providers remain independent fallbacks.
func appendUniqueModels(base, extra []config.ModelConfig) []config.ModelConfig {
	if len(extra) == 0 {
		return base
	}
	seen := make(map[string]struct{}, len(base))
	for _, m := range base {
		seen[config.ModelKey(m)] = struct{}{}
	}
	for _, m := range extra {
		if _, ok := seen[config.ModelKey(m)]; ok {
			continue
		}
		base = append(base, m)
		seen[config.ModelKey(m)] = struct{}{}
	}
	return base
}

// handleStreaming handles a streaming request with real-time SSE proxying.
func (h *MessagesHandler) handleStreaming(
	w http.ResponseWriter,
	r *http.Request,
	anthropicReq *types.MessageRequest,
	modelChain []config.ModelConfig,
	rawBody json.RawMessage,
	scenario router.Scenario,
	requestID string,
) {
	clientCtx, cancelWrites := context.WithCancel(h.metrics.WithUpstreamCounting(r.Context()))
	defer cancelWrites()
	// The model the client named, recorded alongside the one that served it so a
	// rerouted request can be told apart from a passthrough after the fact.
	requestedModel := anthropicReq.Model
	// A caller's correlation ID may be reused; each billed execution is distinct.
	recordID := uuid.NewString()

	rw := &responseWriter{ResponseWriter: w, cancelWrites: cancelWrites}

	// Set SSE headers immediately
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	rw.WriteHeader(http.StatusOK)
	rw.Flush()

	// Start heartbeat and wait for it to stop before the handler returns so the
	// HTTP server cannot finalize the response writer during a keepalive flush.
	var heartbeatPaused int32
	stopHeartbeat := startKeepaliveHeartbeat(clientCtx, rw, &heartbeatPaused, defaultKeepaliveInterval, keepaliveWriteTimeout, h.logger)
	defer stopHeartbeat()

	streamStart := time.Now()
	// What the client asked for, before any provider decides whether it can
	// honour it. Read once here so both record paths use one value.
	clientEffort := history.RequestedEffort(anthropicReq)
	blockedProviders := make(map[string]bool)
	// lastStreamErr keeps the last refusal so the terminal response can name the
	// cause. Without it every exhausted chain reads as "all streaming models
	// failed", which says nothing a client can act on.
	var lastStreamErr error
	// currentStream is the attempt's upstream body, held here so the failure
	// recorder can read the channel from it. The gateway names the channel in
	// its last frame, so this is only ever read after the stream has stopped -
	// which is exactly when a failure is recorded.
	var currentStream io.ReadCloser
	attempted := 0

	for candidateIndex, model := range modelChain {
		select {
		case <-clientCtx.Done():
			h.logger.Debug("client disconnected, stopping streaming fallbacks")
			return
		default:
		}
		providerName := client.Provider(model)
		if blockedProviders[providerName] {
			h.logger.Info("provider usage limit reached, skipping streaming model", "provider", providerName, "model", model.ModelID)
			continue
		}
		complete := h.fallbackHandler.AllowAttempt(model)
		if complete == nil {
			h.logger.Info("circuit breaker open, skipping streaming model", "provider", providerName, "model", model.ModelID)
			continue
		}
		attempted++
		attemptStart := time.Now()
		recordID = uuid.NewString()
		currentStream = nil
		// Each attempt starts with heartbeats allowed. The pause is cleared here
		// rather than after the proxy returns: that spot ran before the history
		// write and reopened a window in which a keepalive comment frame could
		// follow the stream's terminal event.
		atomic.StoreInt32(&heartbeatPaused, 0)
		// frameWritten is per attempt: the next candidate opens its own stream,
		// and this attempt's opening frame must not make it look delivered.
		rw.mu.Lock()
		rw.frameWritten = false
		rw.skippedProxyFrame = false
		rw.mu.Unlock()
		earlyRecord := history.RequestRecord{
			RequestID: requestID,
			Model:     model.ModelID, RequestedModel: requestedModel, Provider: providerName,
			Scenario: string(scenario), StartTime: attemptStart, Streaming: true,
			Attempt: attempted, ReasoningEffort: clientEffort,
			CandidatePosition: candidateIndex + 1,
		}

		h.logger.Info("attempting streaming model", "request_id", requestID, "model", model.ModelID, "provider", model.Provider)

		// Upstream context carries the streaming timeout configured for the model.
		timeout := h.client.StreamingTimeout(model)
		attemptCtx, cancelAttempt := context.WithTimeoutCause(clientCtx, timeout,
			fmt.Errorf("streaming timeout (%v) exceeded: %w", timeout, errAttemptTimeout))
		attemptCtx, cancelAttempt = transformer.WithIdleCancellation(attemptCtx, cancelAttempt)
		idleTimeout := h.client.StreamIdleTimeout(model)
		var generation *metrics.GenerationObservation

		// recordStreamSuccess records a successful stream completion and
		// marks the model attempt as done.
		//
		// The channel is read from the body rather than from a captured
		// variable: the gateway names it in the last frame, so the only correct
		// moment to ask is after the stream has ended. Reading it earlier would
		// record an empty channel for every request.
		recordStreamSuccess := func(model config.ModelConfig, upstreamChannel, upstreamModel string, keyHint string, firstByte time.Time) {
			cancelAttempt()
			complete(clientCtx, nil)
			latency := time.Since(streamStart)
			h.metrics.RecordSuccess(model.ModelID, latency)
			h.logger.Info("streaming completed",
				"request_id", requestID, "record_id", recordID,
				"model", model.ModelID,
				"upstream_model", upstreamModel,
				"latency", latency,
				"input_tokens", rw.usage.inputTokens,
				"output_tokens", rw.usage.outputTokens,
				"cache_read_input_tokens", rw.usage.cacheReadInputTokens,
				"cache_creation_input_tokens", rw.usage.cacheCreationInputTokens,
			)
			rec := history.RequestRecord{
				ID:                  recordID,
				RequestID:           requestID,
				Model:               model.ModelID,
				RequestedModel:      requestedModel,
				Provider:            providerName,
				Scenario:            string(scenario),
				StartTime:           streamStart,
				Duration:            latency,
				InputTokens:         rw.usage.inputTokens,
				OutputTokens:        rw.usage.outputTokens,
				CacheReadTokens:     rw.usage.cacheReadInputTokens,
				CacheCreationTokens: rw.usage.cacheCreationInputTokens,
				ReasoningTokens:     rw.usage.reasoningTokens,
				Streaming:           true,
				Success:             true,
				Attempt:             attempted,
				CandidatePosition:   candidateIndex + 1,
				PeakMultiplier:      history.ProviderPeakMultiplier(providerName, model.ModelID, streamStart),
				UpstreamChannel:     upstreamChannel,
				UpstreamModel:       upstreamModel,
				ResponseModel:       rw.recordedResponseModel(currentStream),
				KeyHint:             keyHint,
				FirstByte:           firstByteDuration(firstByte, streamStart),
				ReasoningEffort:     clientEffort,
				UsageUnobserved:     !rw.usage.observed,
			}
			rw.timing.applyTo(&rec)
			rec.GenerationSample = generation.Sample()
			if h.storage != nil {
				if err := h.storage.InsertRequest(rec); err != nil {
					h.logger.Warn("failed to insert request into storage", "error", err)
				}
			}
		}

		// Persist known attempt failures even before payload; only the final
		// request result changes metrics. Missing usage remains unpriced.
		recordStreamFailure := func(model config.ModelConfig, err error, action string, failed bool) {
			cancelAttempt()
			rw.mu.Lock()
			hasUsage := rw.usage.observed
			// A client may disconnect after receiving an upstream error frame.
			// Preserve that observed failure even if cancellation wins the read loop.
			failed = failed || rw.streamErr != nil
			var source *core.ResponseError
			if !isCallerCancellation(clientCtx, err) && (rw.writeErr == nil || errors.As(err, &source)) {
				failed = true
			}
			// Payload/usage retain the existing cancellation accounting; a known
			// source failure does not need either to be recorded.
			payloadWritten := rw.payloadWritten
			rw.mu.Unlock()
			if h.storage == nil {
				return
			}
			// A caller that canceled before payload/usage did not observe failure.
			if !failed && !hasUsage && !payloadWritten {
				h.logger.Warn(action+" streaming failed, no usage reported", "model", model.ModelID, "error", err)
				return
			}
			h.logger.Warn("recording interrupted stream", "request_id", requestID, "record_id", recordID, "error", err)
			// The same observations the success path records, read from the same
			// source. A stream that failed after producing usage was being stored
			// with these three empty, so a failed row could not say which model
			// actually ran, how long the first byte took, or what level the
			// client asked for - exactly the fields someone investigating the
			// failure needs. currentStream is the attempt's body, so it answers
			// for the attempt that failed.
			firstByte := client.FirstByteAtOf(currentStream)
			rec := history.RequestRecord{
				ID:             recordID,
				RequestID:      requestID,
				Model:          model.ModelID,
				RequestedModel: requestedModel,
				Provider:       providerName,
				Scenario:       string(scenario),
				// Request-relative, like the success path: the fallback rows
				// describe one timeline, and attempt-relative timing lives in
				// the generation sample.
				StartTime:           streamStart,
				Duration:            time.Since(streamStart),
				InputTokens:         rw.usage.inputTokens,
				OutputTokens:        rw.usage.outputTokens,
				CacheReadTokens:     rw.usage.cacheReadInputTokens,
				CacheCreationTokens: rw.usage.cacheCreationInputTokens,
				ReasoningTokens:     rw.usage.reasoningTokens,
				Streaming:           true,
				Success:             false,
				ErrorMsg:            err.Error(),
				Attempt:             attempted,
				CandidatePosition:   candidateIndex + 1,
				PeakMultiplier:      history.ProviderPeakMultiplier(providerName, model.ModelID, streamStart),
				UpstreamChannel:     client.UpstreamChannelOf(currentStream),
				UpstreamModel:       rw.recordedUpstreamModel(currentStream, model.ModelID),
				ResponseModel:       rw.recordedResponseModel(currentStream),
				KeyHint:             client.KeyHintOf(currentStream),
				FirstByte:           firstByteDuration(firstByte, streamStart),
				ReasoningEffort:     clientEffort,
				// Missing usage excludes pricing and throughput, not the observed failure.
				UsageUnobserved: !hasUsage,
			}
			rw.timing.applyTo(&rec)
			if err := h.storage.InsertRequest(rec); err != nil {
				h.logger.Warn("failed to insert failed request into storage", "error", err)
			}
		}

		// handleStreamError checks the error from a streaming attempt and
		// decides whether to retry the next model or abort. It returns true
		// if the caller should continue (fallback to next model), or false
		// if it should return.
		handleStreamError := func(err error, model config.ModelConfig, action string) bool {
			cancelAttempt()
			lastStreamErr = err
			// A caller that left is a neutral outcome for the breaker. Completing
			// after learning that is the point: the error handed to the breaker is
			// whatever the transport reported, and a caller cancellation can carry
			// an upstream status in its joined error - which would then be scored
			// against a model whose only fault was that nobody was listening.
			var canceled bool
			if clientCtx.Err() != nil {
				canceled = true
				complete(clientCtx, transformer.ErrClientDisconnected)
			} else if complete(clientCtx, err) {
				blockedProviders[providerName] = true
			}
			if canceled {
				h.logger.Debug("client disconnected during " + action + " stream")
				recordStreamFailure(model, err, action, false)
				if rw.usage.observed || rw.streamErr != nil {
					h.metrics.RecordFailureForModel(model.ModelID)
				}
				return false // abort
			}
			recordStreamFailure(model, err, action, true)
			if errors.Is(err, transformer.ErrStreamIdle) {
				h.logger.Warn("upstream "+action+" stream idle, trying next model",
					"model", model.ModelID, "idle_timeout", idleTimeout)
				if rw.payloadWritten {
					h.sendStreamError(rw, "stream idle after SSE payload started", err)
					h.metrics.RecordFailureForModel(model.ModelID)
					return false // abort
				}
				return true // continue to next model
			}
			if err == transformer.ErrEmptyStream {
				h.logger.Warn("upstream "+action+" stream empty, trying next model",
					"model", model.ModelID)
				if rw.payloadWritten {
					h.sendStreamError(rw, "empty stream after SSE payload started", err)
					h.metrics.RecordFailureForModel(model.ModelID)
					return false // abort
				}
				return true // continue to next model
			}
			// A rejected request is not a failing model. Every model in the chain
			// would refuse it identically, so the answer goes back to the client
			// now instead of costing quota on each remaining platform.
			if router.IsNonRetryableRequestError(err) {
				h.logger.Warn("request rejected as invalid, not falling back",
					"model", model.ModelID, "error", err)
				lastStreamErr = err
				h.sendStreamError(rw, streamFailureMessage(err), err)
				h.metrics.RecordFailureForModel(model.ModelID)
				return false
			}
			h.logger.Warn(action+" streaming failed", "model", model.ModelID, "error", err)
			if rw.payloadWritten {
				h.sendStreamError(rw, streamFailureMessage(err), err)
				h.metrics.RecordFailureForModel(model.ModelID)
				return false // abort — cannot fallback after SSE payload started
			}
			return true // continue to next model
		}
		finishStream := func(model config.ModelConfig, action string) bool {
			if err := rw.finish(); err != nil {
				return handleStreamError(err, model, action)
			}
			recordStreamSuccess(model, client.UpstreamChannelOf(currentStream), rw.recordedUpstreamModel(currentStream, model.ModelID), client.KeyHintOf(currentStream), client.FirstByteAtOf(currentStream))
			return false
		}

		prov, ok := h.providerRegistry.Get(providerName)
		if !ok {
			cancelAttempt()
			lastStreamErr = fmt.Errorf("provider %q is not registered", providerName)
			complete(clientCtx, lastStreamErr)
			h.recordFailedAttempt(clientCtx, earlyRecord, lastStreamErr)
			continue
		}
		wireFormat := core.ModelWireFormat(prov, model)
		metadata := core.RequestMetadataFromContext(attemptCtx)
		metadata.TargetFormat = wireFormat
		attemptCtx = core.WithRequestMetadata(attemptCtx, metadata)
		attemptCtx, generation = metrics.WithGenerationObservation(attemptCtx, streamStart, wireFormat)
		streamBody, err := prov.Stream(attemptCtx, anthropicReq, model)
		if err != nil {
			err = attemptFailure(attemptCtx, err)
			cancelAttempt()
			if complete(clientCtx, err) {
				blockedProviders[providerName] = true
			}
			h.recordFailedAttempt(clientCtx, earlyRecord, err)
			if clientCtx.Err() != nil {
				h.logger.Debug("client disconnected during upstream request")
				return
			}
			lastStreamErr = err
			h.logger.Warn("streaming request failed via provider", "model", model.ModelID, "provider", model.Provider, "error", err)
			if router.IsNonRetryableRequestError(err) {
				break
			}
			continue
		}

		// Bind body read to attemptCtx so streaming_timeout_ms aborts mid-stream.
		streamReader := transformer.NewCtxReadCloser(attemptCtx, streamBody)
		currentStream = streamReader

		// Raw passthrough forwards upstream bytes untouched, so a keepalive
		// comment written between two reads can land inside an upstream SSE
		// frame. Both formats that use it are covered: an Anthropic stream, and a
		// native Responses stream, which reaches the same copy loop.
		if wireFormat == core.WireFormatAnthropic ||
			(wireFormat == core.WireFormatOpenAIResponses && len(metadata.ResponsesBody) > 0) {
			atomic.StoreInt32(&heartbeatPaused, 1)
		}
		// The model to name in message_start. The provider peeked the first
		// upstream chunk, so this is what the gateway says it is running - not
		// the id we asked for. They differ whenever the gateway answers one id
		// by running a virtual model behind its own fallback chain, and naming
		// the request id there would describe a model that never ran.
		servedModel := client.ServedModelOf(streamReader)
		if servedModel == "" {
			servedModel = model.ModelID
		}
		native := len(metadata.ResponsesBody) > 0 && wireFormat == core.WireFormatOpenAIResponses
		rw.mu.Lock()
		rw.passthrough = wireFormat == core.WireFormatAnthropic || native
		rw.mu.Unlock()
		rw.setSourceFormat(wireFormat, native)
		var errProxy error
		if native {
			errProxy = h.streamProxy.proxyAnthropicPassthroughStream(rw, streamReader, idleTimeout, attemptCtx, cancelAttempt)
		} else {
			errProxy = h.streamProxy.ProxyStream(rw, streamReader, wireFormat, servedModel, attemptCtx, idleTimeout, cancelAttempt)
		}
		if errProxy != nil {
			errProxy = attemptFailure(attemptCtx, errProxy)
			// The attempt retains its first cause even if Close later cancels the
			// caller. Restore it before classifying the transport's generic sentinel.
			var sourceFailure *core.ResponseError
			if !errors.As(errProxy, &sourceFailure) && (errors.Is(errProxy, transformer.ErrStreamReadCanceled) || errors.Is(errProxy, transformer.ErrClientDisconnected) || errors.Is(errProxy, context.Canceled)) {
				if errors.Is(context.Cause(attemptCtx), transformer.ErrStreamIdle) {
					// Keep the classification: the bare sentinel is not
					// retryable, so restoring it dropped the breaker vote.
					errProxy = transformer.ErrStreamIdle
				}
			}
			if errProxy == transformer.ErrClientDisconnected {
				if clientCtx.Err() != nil {
					// Same rule as handleStreamError: a departure is neutral, so
					// the breaker sees the sentinel rather than the transport error.
					complete(clientCtx, transformer.ErrClientDisconnected)
					h.logger.Debug("client disconnected during stream")
					recordStreamFailure(model, errProxy, wireFormat.String(), false)
					if rw.usage.observed || rw.streamErr != nil {
						h.metrics.RecordFailureForModel(model.ModelID)
					}
					return
				}
				errProxy = fmt.Errorf("streaming timeout (%v) exceeded", timeout)
			}
			if !handleStreamError(errProxy, model, wireFormat.String()) {
				return
			}
			continue
		}

		if finishStream(model, wireFormat.String()) {
			continue
		}
		return
	}

	// One outcome per request: the attempt that failed already recorded its own
	// key, and this is the logical request.
	h.metrics.RecordFailure()
	if rw.payloadWritten {
		// SSE payload was already sent — do not attempt further writes
		// beyond the error event.  The client has a partial stream.
		return
	}
	if !rw.wroteHeader {
		h.sendError(w, http.StatusBadGateway, "all streaming models failed", lastStreamErr)
	} else {
		h.sendStreamError(rw, streamFailureMessage(lastStreamErr), lastStreamErr)
	}
}

// streamFailureMessage names the cause of an exhausted streaming chain for the
// SSE error event. Known status/retry metadata is also carried separately.
func streamFailureMessage(err error) string {
	if err == nil {
		return "all upstream models failed"
	}
	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		if body := strings.TrimSpace(apiErr.Body); body != "" {
			return truncateError(body)
		}
		return apiErr.Error()
	}
	return truncateError(err.Error())
}

// sendStreamError sends an error event in the SSE stream.
func (h *MessagesHandler) sendStreamError(w http.ResponseWriter, message string, cause error) {
	h.logger.Error("sending stream error", "message", message)
	if rw, ok := w.(*responseWriter); ok && rw.nativeResponses != nil {
		if err := rw.writeNativeError(message, cause); err != nil {
			h.logger.Debug("failed to write native stream error event", "error", err)
		}
		return
	}

	errorEvent := map[string]interface{}{
		"type":  "error",
		"error": streamErrorDetails(message, cause),
	}

	data, _ := json.Marshal(errorEvent)
	if rw, ok := w.(*responseWriter); ok {
		rw.mu.Lock()
		err := rw.writeErrorEvent(data)
		rw.mu.Unlock()
		if err != nil {
			h.logger.Debug("failed to write stream error event", "error", err, "message", message)
		}
		return
	}
	if _, err := fmt.Fprintf(w, "event: error\ndata: %s\n\n", string(data)); err != nil {
		h.logger.Debug("failed to write stream error event", "error", err, "message", message)
	}

	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

// handleNonStreaming handles a non-streaming request with fallback.
func decodeMessageUsage(responseBody []byte) *types.Usage {
	var response types.MessageResponse
	if err := json.Unmarshal(responseBody, &response); err != nil {
		return nil
	}
	return response.Usage
}

func (h *MessagesHandler) handleNonStreaming(
	w http.ResponseWriter,
	r *http.Request,
	anthropicReq *types.MessageRequest,
	modelChain []config.ModelConfig,
	rawBody json.RawMessage,
	scenario router.Scenario,
	requestID string,
) {
	ctx := h.metrics.WithUpstreamCounting(r.Context())
	startTime := time.Now()
	// See handleStreaming: kept for the same reason, from the same source.
	requestedModel := anthropicReq.Model
	recordID := uuid.NewString()

	// Set by the attempt that succeeds, then stored. Empty for every platform
	// whose upstream does not name a channel.
	var upstreamChannel, upstreamModel, responseModel, keyHint string
	var native bool
	clientEffort := history.RequestedEffort(anthropicReq)

	result, responseBody, err := h.fallbackHandler.ExecuteWithFallback(
		ctx,
		modelChain,
		func(ctx context.Context, model config.ModelConfig, attempt, candidatePosition int) (body []byte, execErr error) {
			attemptStart := time.Now()
			defer func() {
				if execErr != nil && len(body) == 0 {
					h.recordFailedAttempt(ctx, history.RequestRecord{
						RequestID: requestID,
						Model:     model.ModelID, RequestedModel: requestedModel, Provider: client.Provider(model),
						Scenario: string(scenario), StartTime: attemptStart, Attempt: attempt, ReasoningEffort: clientEffort,
						CandidatePosition: candidatePosition,
					}, execErr)
				}
			}()
			timeout := h.client.RequestTimeout(model)
			attemptCtx, cancel := context.WithTimeoutCause(ctx, timeout, errAttemptTimeout)
			defer cancel()

			prov, ok := h.providerRegistry.Get(client.Provider(model))
			if !ok {
				return nil, fmt.Errorf("provider %q is not registered", client.Provider(model))
			}
			metadata := core.RequestMetadataFromContext(attemptCtx)
			metadata.TargetFormat = core.ModelWireFormat(prov, model)
			attemptCtx = core.WithRequestMetadata(attemptCtx, metadata)
			execResult, execErr := prov.Execute(attemptCtx, anthropicReq, model)
			execErr = attemptFailure(attemptCtx, execErr)
			native = len(metadata.ResponsesBody) > 0 && metadata.TargetFormat == core.WireFormatOpenAIResponses
			var final *core.NativeResponseError
			if errors.As(execErr, &final) {
				upstreamChannel, upstreamModel, keyHint = final.Response.UpstreamChannel, final.Response.UpstreamModel, final.Response.KeyHint
				responseModel = final.Response.ResponseModel
				return final.Response.Body, execErr
			}
			if execErr != nil {
				return nil, execErr
			}
			// The upstream body has been drained by Execute, so the channel the
			// gateway named in its last frame is available now.
			upstreamChannel = execResult.UpstreamChannel
			upstreamModel = execResult.UpstreamModel
			responseModel = execResult.ResponseModel
			if metadata.TargetFormat == core.WireFormatAnthropic {
				var response types.MessageResponse
				if json.Unmarshal(execResult.Body, &response) == nil {
					responseModel = response.Model
				}
			}
			keyHint = execResult.KeyHint
			return execResult.Body, nil
		},
	)

	if err != nil && len(responseBody) == 0 {
		// An attempt's deadline can expire while the client is still waiting.
		// Only the parent request decides whether there is no response to send.
		if ctx.Err() != nil {
			h.logger.Info("request context canceled during non-streaming fallback", "error", err)
			return
		}
		// With every candidate skipped before execution there is no model to
		// blame; an empty key would add a phantom row to the per-model
		// distribution. The request still failed, so the global counter moves -
		// matching what the streaming exhaustion path does.
		if result.Attempted > 0 {
			h.metrics.RecordFailureForModel(result.ModelID)
		} else {
			h.metrics.RecordFailure()
		}
		h.sendError(w, http.StatusBadGateway, "all models failed", err)
		return
	}

	reported := decodeMessageUsage(responseBody)
	if native {
		reported = nativeResponseUsage(responseBody)
		if target, ok := w.(interface{ SetNativeResponses(bool) }); ok {
			target.SetNativeResponses(true)
		}
	}
	var usage types.Usage
	if reported != nil {
		usage = *reported
	}
	var writeErr error
	if err != nil && ctx.Err() != nil {
		// A confirmed source failure still needs its final record, not delivery.
		writeErr = ctx.Err()
	} else {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		var n int
		n, writeErr = w.Write(responseBody)
		if writeErr == nil && n != len(responseBody) {
			writeErr = io.ErrShortWrite
		}
		if writeErr == nil {
			if finisher, ok := w.(interface{ Finish() error }); ok {
				writeErr = finisher.Finish()
			}
		}
	}
	latency := time.Since(startTime)
	if err != nil {
		writeErr = errors.Join(err, writeErr)
	}
	if err != nil && ctx.Err() != nil {
		h.logger.Info("request canceled after source failure", "model", result.ModelID, "request_id", requestID, "record_id", recordID, "error", writeErr)
	} else if writeErr != nil {
		h.metrics.RecordFailureForModel(result.ModelID)
		h.logger.Warn("response delivery failed", "model", result.ModelID, "request_id", requestID, "record_id", recordID, "error", writeErr)
	} else {
		h.metrics.RecordSuccess(result.ModelID, latency)
		h.logger.Info("request completed", "model", result.ModelID, "request_id", requestID, "record_id", recordID, "attempts", result.Attempted, "latency", latency)
	}

	rec := history.RequestRecord{
		ID:                  recordID,
		RequestID:           requestID,
		Model:               result.ModelID,
		RequestedModel:      requestedModel,
		Provider:            result.Provider,
		Scenario:            string(scenario),
		StartTime:           startTime,
		Duration:            latency,
		InputTokens:         usage.InputTokens,
		OutputTokens:        usage.OutputTokens,
		CacheReadTokens:     usage.CacheReadInputTokens,
		CacheCreationTokens: usage.CacheCreationInputTokens,
		ReasoningTokens:     usage.ReasoningTokens,
		Streaming:           false,
		Success:             writeErr == nil,
		Attempt:             result.Attempted,
		CandidatePosition:   result.CandidatePosition,
		PeakMultiplier:      history.ProviderPeakMultiplier(result.Provider, result.ModelID, startTime),
		UpstreamChannel:     upstreamChannel,
		UpstreamModel:       upstreamModel,
		ResponseModel:       responseModel,
		KeyHint:             keyHint,
		ReasoningEffort:     clientEffort,
		UsageUnobserved:     reported == nil,
	}
	if writeErr != nil {
		rec.ErrorMsg = writeErr.Error()
	}
	if h.storage != nil {
		if err := h.storage.InsertRequest(rec); err != nil {
			h.logger.Warn("failed to insert request into storage", "error", err)
		}
	}
}

// firstByteDuration is the gap from the request's start to the upstream's first
// byte, or zero when that moment was never observed. A zero is stored as "not
// measured" rather than as a duration, so a provider that does not report it
// cannot look like an instant one.
func firstByteDuration(at, start time.Time) time.Duration {
	if at.IsZero() || start.IsZero() || at.Before(start) {
		return 0
	}
	return at.Sub(start)
}

// extractTextFromBlocks extracts plain text from Anthropic content blocks.
func extractTextFromBlocks(blocks []types.ContentBlock) string {
	var content strings.Builder
	for _, block := range blocks {
		switch block.Type {
		case "text":
			content.WriteString(block.Text)
		case "tool_use":
			content.WriteString("[Tool Use: ")
			content.WriteString(block.Name)
			content.WriteByte(']')
		case "tool_result":
			content.WriteString(block.TextContent())
		case "thinking":
			// Skip thinking blocks for text extraction
		case "image":
			content.WriteString("[Image]")
		}
	}
	return content.String()
}

func imageHashesFromBlocks(blocks []types.ContentBlock) []string {
	var hashes []string
	for _, image := range imageSourcesFromBlocks(blocks) {
		source := image.Type + "\x00" + image.MediaType + "\x00" + image.Data + "\x00" + image.URL
		sum := sha256.Sum256([]byte(source))
		hashes = append(hashes, hex.EncodeToString(sum[:]))
	}
	return hashes
}

// maxForwardedErrorBody bounds what a client sees of an upstream error body.
// The body is untrusted and can hold anything the platform chose to include, so
// only enough to identify the refusal is passed on.
const maxForwardedErrorBody = 4096

// clientError maps an internal failure to the status and message the client
// should see. Upstream refusals keep their own status and body: the proxy is a
// gateway for several platforms, and a client can only react to a failure the
// platform actually named. Rewriting every upstream error into a gateway status
// both hides the cause and lets an intermediary replace the body - Cloudflare
// substitutes its own page for a 502, so the reason never arrived at all.
func clientError(statusCode int, message string, err error) (int, string) {
	if errors.Is(err, core.ErrAllKeysCooling) {
		return http.StatusServiceUnavailable, truncateError(err.Error())
	}
	// Retained upstream refusal: this is the platform's own answer and already
	// maps to an Anthropic status, so pass it through unchanged.
	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		if body := strings.TrimSpace(apiErr.Body); body != "" {
			return apiErr.StatusCode, truncateError(body)
		}
		return apiErr.StatusCode, apiErr.Error()
	}
	// A local request rejection never reached the upstream; it is not a 502.
	var conversionErr *core.RequestConversionError
	if errors.As(err, &conversionErr) {
		return http.StatusBadRequest, truncateError(conversionErr.Error())
	}

	// The chain was scoped to the active platform and came up empty. That is a
	// configuration fault on this side, not an upstream failure.
	if errors.Is(err, router.ErrWithinSiteNoTarget) {
		return http.StatusServiceUnavailable, err.Error()
	}

	return statusCode, message
}

// truncateError returns the error text up to maxForwardedErrorBody bytes, cut on
// a rune boundary so the result stays valid UTF-8.
func truncateError(s string) string {
	if len(s) <= maxForwardedErrorBody {
		return s
	}
	cut := maxForwardedErrorBody
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "… (truncated)"
}

// rateLimitWindow is the bucket window for the per-client admission limit. It is
// named because the 429's Retry-After is derived from it: a refill granularity
// changed here without changing that header would tell clients to retry too
// early or too late.
const rateLimitWindow = time.Minute

// writeAnthropicError answers a request refused before routing with the error
// body this API documents. http.Error was the wrong shape on three counts: a
// plain-text body, no Retry-After beside a 429, and no Allow beside a 405 - and
// Claude Code parses the body, so a refusal it cannot read is one it reports
// generically. err may be nil when there is no cause to classify.
func writeAnthropicError(w http.ResponseWriter, status int, message string, err error) {
	if retry := streamErrorDetails(message, err).RetryAfter; retry != "" {
		w.Header().Set("Retry-After", retry)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(transformer.TransformErrorResponse(status, message))
}

// sendError sends an error response in Anthropic format.
func (h *MessagesHandler) sendError(w http.ResponseWriter, statusCode int, message string, err error) {
	clientStatus, clientMessage := clientError(statusCode, message, err)

	h.logger.Error("request error",
		"status", clientStatus,
		"message", clientMessage,
		"error", err,
	)

	if rw, ok := w.(*responseWriter); ok && rw.headerWritten() {
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if retry := streamErrorDetails(clientMessage, err).RetryAfter; retry != "" {
		w.Header().Set("Retry-After", retry)
	}
	w.WriteHeader(clientStatus)

	errorResp := transformer.TransformErrorResponse(clientStatus, clientMessage)
	_ = json.NewEncoder(w).Encode(errorResp)
}
