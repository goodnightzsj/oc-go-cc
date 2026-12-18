package fingerprint

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Sampler sends one challenge to one model through the local proxy and
// returns the reply text. It speaks the Anthropic Messages protocol
// (streaming), which is the endpoint the proxy exposes (/v1/messages); any
// model the proxy routes — catalog entries, overrides, aliases — accepts it.
//
// The upstream CLI's "stop as soon as the expected count was reached"
// behaviour is kept: the stream is cut once enough integers are present, so a
// chatty model cannot burn the whole budget.
type Sampler struct {
	// Endpoint is the proxy base URL ending in /v1, e.g. http://127.0.0.1:3456/v1
	Endpoint string
	// Model is the requested model id.
	Model string
	// APIKey is sent as x-api-key when set.
	APIKey string
	// Timeout covers the whole sample (first byte + stream), matching what
	// the stream scanner observes; the context may also be cancelled.
	Timeout time.Duration
	Client  *http.Client
}

// SampleResult is one reply after the sampler's truncation rule.
type SampleResult struct {
	Text          string `json:"text"`
	Count         int    `json:"count"`
	ExpectedCount int    `json:"expected_count"`
	ResponseModel string `json:"response_model,omitempty"`
	ResponseID    string `json:"response_id,omitempty"`
	FirstByteMs   int64  `json:"first_byte_ms,omitempty"`
	State         string `json:"state"` // complete | truncated | error
	Error         string `json:"error,omitempty"`
}

// Sample runs one challenge. A failed reply is recorded in the result so a
// round can show it; the caller decides whether to retry.
func (s *Sampler) Sample(ctx context.Context, ch Challenge) SampleResult {
	result := SampleResult{ExpectedCount: ch.ExpectedCount}
	base := strings.TrimRight(s.Endpoint, "/")
	url := base + "/messages"
	// The upstream detector sends no max_tokens for Chat Completions because
	// the prompt's own count bounds the reply; the Messages API requires it,
	// so a ceiling high enough for any 332-value answer is sent instead.
	body, _ := json.Marshal(map[string]any{
		"model":      s.Model,
		"max_tokens": 32768,
		"stream":     true,
		"messages":   []map[string]any{{"role": "user", "content": ch.Prompt}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		result.State, result.Error = "error", err.Error()
		return result
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("anthropic-version", "2023-06-01")
	if s.APIKey != "" {
		req.Header.Set("x-api-key", s.APIKey)
	}
	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 0}
	}
	started := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		result.State, result.Error = "error", err.Error()
		return result
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		result.State, result.Error = "error", fmt.Sprintf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
		return result
	}
	if !strings.Contains(strings.ToLower(resp.Header.Get("Content-Type")), "text/event-stream") {
		raw, rerr := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
		if rerr != nil {
			result.State, result.Error = "error", rerr.Error()
			return result
		}
		result.FirstByteMs = time.Since(started).Milliseconds()
		var msg struct {
			ID      string `json:"id"`
			Model   string `json:"model"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		}
		if err := json.Unmarshal(raw, &msg); err != nil {
			result.State, result.Error = "error", fmt.Sprintf("non-stream reply: %v", err)
			return result
		}
		result.ResponseID, result.ResponseModel = msg.ID, msg.Model
		var text strings.Builder
		for _, c := range msg.Content {
			if c.Type == "text" {
				text.WriteString(c.Text)
			}
		}
		return acceptContent(result, text.String(), ch.ExpectedCount)
	}
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 2<<20)
	var raw strings.Builder
	var firstByte int64
	for scanner.Scan() {
		line := scanner.Text()
		if firstByte == 0 && line != "" {
			firstByte = time.Since(started).Milliseconds()
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}
		var frame struct {
			Type    string `json:"type"`
			Message struct {
				ID    string `json:"id"`
				Model string `json:"model"`
			} `json:"message"`
			Delta struct {
				Type       string `json:"type"`
				Text       string `json:"text"`
				StopReason string `json:"stop_reason"`
			} `json:"delta"`
			Error *struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(payload), &frame); err != nil {
			continue
		}
		if frame.Error != nil {
			result.FirstByteMs = firstByte
			result.State, result.Error = "error", "upstream error: "+frame.Error.Message
			return result
		}
		switch frame.Type {
		case "message_start":
			result.ResponseID = frame.Message.ID
			result.ResponseModel = frame.Message.Model
		case "content_block_delta":
			if frame.Delta.Type == "text_delta" {
				raw.WriteString(frame.Delta.Text)
			}
		case "message_delta":
			if frame.Delta.StopReason == "refusal" {
				result.State, result.Error = "error", "the model refused the request"
				return result
			}
		}
		// Truncate as soon as enough valid numbers are present.
		text := raw.String()
		if nums := ParseNumbers(strings.TrimRight(text, "0123456789")); len(nums) >= ch.ExpectedCount {
			result.FirstByteMs = firstByte
			return acceptContent(result, text, ch.ExpectedCount)
		}
	}
	if err := scanner.Err(); err != nil && ctx.Err() == nil {
		result.State, result.Error = "error", err.Error()
		return result
	}
	result.FirstByteMs = firstByte
	return acceptContent(result, raw.String(), ch.ExpectedCount)
}

// acceptContent applies the acceptance rule: a naturally completed reply
// must hold at least max(80, ceil(0.55*expected)) valid numbers; a reply that
// reached the expected count was truncated at that count.
func acceptContent(result SampleResult, text string, expected int) SampleResult {
	nums := ParseNumbers(text)
	result.Text = text
	result.Count = len(nums)
	if result.Count >= expected && expected > 0 {
		result.Text = joinInts(nums[:expected])
		result.Count = expected
		result.State = "truncated"
		return result
	}
	minimum := 80
	if v := (expected*55 + 99) / 100; v > minimum {
		minimum = v
	}
	if result.Count >= minimum {
		result.State = "complete"
		return result
	}
	result.State = "error"
	if result.Error == "" {
		result.Error = fmt.Sprintf("too few valid numbers: %d, need at least %d", result.Count, minimum)
	}
	return result
}

func joinInts(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = itoa(n)
	}
	return strings.Join(parts, ", ")
}
