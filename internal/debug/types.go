// Package debug provides request/response capture functionality for debugging.
package debug

import (
	"encoding/json"
	"strings"
	"time"
)

// Capture phase constants.
const (
	PhaseOriginal         = "original"
	PhaseNormalized       = "normalized"
	PhaseUpstreamRequest  = "upstream-request"
	PhaseUpstreamResponse = "upstream-response"
)

// CaptureEntry represents a single captured request/response phase.
// Data is a string because upstream SSE streams are not a single JSON document
// and cannot be embedded as json.RawMessage (its MarshalJSON validates and
// rejects multi-document payloads).
type CaptureEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Phase     string    `json:"phase"`
	Provider  string    `json:"provider"`
	RequestID string    `json:"request_id"`
	Data      string    `json:"data"`

	// raw carries body bytes queued by Capture* until the worker turns them
	// into Data. Never marshaled. Capture* used to convert to string here,
	// copying and allocating 0.5-1 MB per phase on the request goroutine.
	raw []byte

	// deferred, when set, produces raw on the background worker instead of
	// the request goroutine (see CaptureNormalizedDeferred). Unexported and
	// omitted from the JSON line.
	deferred func() ([]byte, error)
}

// RedactSensitive redacts sensitive fields (api_key, api-key, authorization) from JSON data.
// It replaces values with "[REDACTED]".
func RedactSensitive(data []byte) []byte {
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		// If we can't parse as JSON, return original data
		return data
	}

	redactObject(obj)

	redacted, err := json.Marshal(obj)
	if err != nil {
		return data
	}
	return redacted
}

// redactObject recursively redacts sensitive keys in a map.
func redactObject(obj map[string]interface{}) {
	for key, value := range obj {
		lowerKey := strings.ToLower(key)
		if lowerKey == "api_key" || lowerKey == "api-key" || lowerKey == "authorization" {
			obj[key] = "[REDACTED]"
		} else if nested, ok := value.(map[string]interface{}); ok {
			redactObject(nested)
		} else if arr, ok := value.([]interface{}); ok {
			redactArray(arr)
		}
	}
}

// redactArray recursively redacts sensitive keys in array elements.
func redactArray(arr []interface{}) {
	for _, value := range arr {
		if nested, ok := value.(map[string]interface{}); ok {
			redactObject(nested)
		} else if arr2, ok := value.([]interface{}); ok {
			redactArray(arr2)
		}
	}
}
