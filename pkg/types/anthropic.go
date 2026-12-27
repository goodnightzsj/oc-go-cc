// Package types defines shared data structures and interfaces.
package types

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

// Anthropic API types for the Messages API.
// Reference: https://docs.anthropic.com/en/api/messages

// MessageRequest represents a request to the Anthropic Messages API.
type MessageRequest struct {
	Model          string          `json:"model"`
	MaxTokens      int             `json:"max_tokens"`
	System         json.RawMessage `json:"system,omitempty"`
	Messages       []Message       `json:"messages"`
	Stream         *bool           `json:"stream,omitempty"`
	Tools          []Tool          `json:"tools,omitempty"`
	ToolChoice     json.RawMessage `json:"tool_choice,omitempty"`
	OutputConfig   json.RawMessage `json:"output_config,omitempty"`
	Temperature    *float64        `json:"temperature,omitempty"`
	TopP           *float64        `json:"top_p,omitempty"`
	StopSequences  []string        `json:"stop_sequences,omitempty"`
	Metadata       *Metadata       `json:"metadata,omitempty"`
	Thinking       json.RawMessage `json:"thinking,omitempty"`
	PromptCacheKey string          `json:"-"` // Responses affinity, not Anthropic conversation state.
}

// SystemText extracts the system prompt text from the raw system field.
// Anthropic accepts system as either a string or an array of content blocks:
//
//	"system": "You are helpful"
//	"system": [{"type":"text","text":"You are helpful","cache_control":...}]
func (r *MessageRequest) SystemText() string {
	if len(r.System) == 0 {
		return ""
	}
	// Try string first
	var s string
	if err := json.Unmarshal(r.System, &s); err == nil {
		return s
	}
	// Try array of content blocks
	var blocks []SystemContentBlock
	if err := json.Unmarshal(r.System, &blocks); err == nil {
		var text string
		for _, b := range blocks {
			if b.Type == "text" {
				text += b.Text
			}
		}
		return text
	}
	return string(r.System)
}

// SystemContentBlock represents a content block in the system array.
type SystemContentBlock struct {
	Type         string        `json:"type"`
	Text         string        `json:"text,omitempty"`
	CacheControl *CacheControl `json:"cache_control,omitempty"`
}

// CacheControl represents cache control directives.
type CacheControl struct {
	Type string `json:"type"`
	TTL  string `json:"ttl,omitempty"`
}

// Metadata contains optional metadata for the request.
type Metadata struct {
	UserID string `json:"user_id,omitempty"`
}

// Message represents a single message in the conversation.
// Content can be a string or an array of content blocks.
type Message struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`

	// blocks caches the parsed Content. It is a pointer so that value copies
	// of Message share one parse; the handler's preprocess loop, routing, the
	// normalizer and the transformer each call ContentBlocks() on the same
	// conversation, and re-parsing a 1.5 MB body four times was ~100 ms of a
	// 150 ms request. raw remembers which Content bytes were parsed so a
	// reassigned Content (Responses bridge, tests) is re-parsed.
	blocks *cachedBlocks
}

type cachedBlocks struct {
	raw    []byte
	parsed []ContentBlock
}

// ContentBlocks parses the message content into content blocks.
// Handles both string content and array-of-blocks content:
//
//	"content": "hello"
//	"content": [{"type":"text","text":"hello"}]
//
// The parse is cached on the message (see Message.blocks). Each caller gets
// its own slice header over the shared array so a caller that reorders or
// overwrites elements (transformMessage clears CacheControl in place) cannot
// corrupt the cache; block contents are not deep-copied.
func (m *Message) ContentBlocks() []ContentBlock {
	if len(m.Content) == 0 {
		return nil
	}
	c := m.blocks
	if c == nil || !sameContentBytes(c.raw, m.Content) {
		parsed := parseContentBlocks(m.Content)
		// Remember the bytes we parsed: json.Unmarshal replaced m.Content with
		// a fresh slice, so it cannot change under the cache.
		c = &cachedBlocks{raw: m.Content, parsed: parsed}
		m.blocks = c
	}
	if c.parsed == nil {
		return nil
	}
	return slices.Clone(c.parsed)
}

// sameContentBytes reports whether two raw JSON values are the same bytes.
// Identity is enough in practice (the same slice is passed around); the byte
// compare only matters when a caller assigned an equal copy.
func sameContentBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	if len(a) == 0 {
		return true
	}
	return &a[0] == &b[0] || bytes.Equal(a, b)
}

func parseContentBlocks(content json.RawMessage) []ContentBlock {
	// Try string first
	var s string
	if err := json.Unmarshal(content, &s); err == nil {
		return []ContentBlock{{Type: "text", Text: s}}
	}

	// Try array of content blocks
	var blocks []ContentBlock
	if err := json.Unmarshal(content, &blocks); err == nil {
		return blocks
	}

	return nil
}

// ContentBlock represents a block of content within a message.
// The Type field determines which other fields are populated:
//   - "text": Text is populated
//   - "tool_use": ID, Name, Input are populated
//   - "tool_result": ToolUseID, Content, IsError are populated
//   - "thinking": Thinking, Signature are populated
//   - "image": Source is populated
type ContentBlock struct {
	Type         string          `json:"type"`
	Text         string          `json:"text"`
	ID           string          `json:"id,omitempty"`          // For tool_use (the tool call ID)
	ToolUseID    string          `json:"tool_use_id,omitempty"` // For tool_result (references the tool_use ID)
	Name         string          `json:"name,omitempty"`
	Input        json.RawMessage `json:"input,omitempty"`
	Output       json.RawMessage `json:"output,omitempty"`    // Deprecated: use Content
	Content      json.RawMessage `json:"content,omitempty"`   // For tool_result inner content
	IsError      *bool           `json:"is_error,omitempty"`  // For tool_result
	Thinking     string          `json:"thinking"`            // For thinking blocks
	Signature    string          `json:"signature,omitempty"` // For thinking blocks
	Source       *ImageSource    `json:"source,omitempty"`    // For image blocks
	CacheControl *CacheControl   `json:"cache_control,omitempty"`
}

// GetToolID returns the appropriate tool ID for this block type.
// For tool_use: returns ID. For tool_result: returns ToolUseID.
func (b *ContentBlock) GetToolID() string {
	if b.Type == "tool_result" {
		return b.ToolUseID
	}
	return b.ID
}

// TextContent extracts text from a tool_result's content field.
// The content field can be a string or an array of content blocks.
func (b *ContentBlock) TextContent() string {
	// For tool_result, content can be string or array
	if len(b.Content) > 0 {
		var s string
		if err := json.Unmarshal(b.Content, &s); err == nil {
			return s
		}
		var blocks []ContentBlock
		if err := json.Unmarshal(b.Content, &blocks); err == nil {
			var text string
			for _, inner := range blocks {
				if inner.Type == "text" {
					text += inner.Text
				}
			}
			return text
		}
	}
	// Fallback to Output field (deprecated but still used)
	if len(b.Output) > 0 {
		var s string
		if err := json.Unmarshal(b.Output, &s); err == nil {
			return s
		}
		return string(b.Output)
	}
	return ""
}

// MarshalJSON customizes JSON serialization of ContentBlock to conform strictly
// to the schema required by the Anthropic Messages API for each specific block type.
func (b ContentBlock) MarshalJSON() ([]byte, error) {
	switch b.Type {
	case "text":
		type TextBlock struct {
			Type         string        `json:"type"`
			Text         string        `json:"text"`
			CacheControl *CacheControl `json:"cache_control,omitempty"`
		}
		return json.Marshal(TextBlock{
			Type:         b.Type,
			Text:         b.Text,
			CacheControl: b.CacheControl,
		})
	case "tool_use":
		type ToolUseBlock struct {
			Type  string          `json:"type"`
			ID    string          `json:"id"`
			Name  string          `json:"name"`
			Input json.RawMessage `json:"input"`
		}
		input := b.Input
		if len(input) == 0 {
			input = json.RawMessage(`{}`)
		}
		return json.Marshal(ToolUseBlock{
			Type:  b.Type,
			ID:    b.ID,
			Name:  b.Name,
			Input: input,
		})
	case "tool_result":
		type ToolResultBlock struct {
			Type      string          `json:"type"`
			ToolUseID string          `json:"tool_use_id"`
			Content   json.RawMessage `json:"content,omitempty"`
			IsError   *bool           `json:"is_error,omitempty"`
		}
		return json.Marshal(ToolResultBlock{
			Type:      b.Type,
			ToolUseID: b.ToolUseID,
			Content:   b.Content,
			IsError:   b.IsError,
		})
	case "thinking":
		type ThinkingBlock struct {
			Type      string `json:"type"`
			Thinking  string `json:"thinking"`
			Signature string `json:"signature,omitempty"`
		}
		return json.Marshal(ThinkingBlock{
			Type:      b.Type,
			Thinking:  b.Thinking,
			Signature: b.Signature,
		})
	case "image":
		type ImageBlock struct {
			Type         string        `json:"type"`
			Source       *ImageSource  `json:"source"`
			CacheControl *CacheControl `json:"cache_control,omitempty"`
		}
		return json.Marshal(ImageBlock{
			Type:         b.Type,
			Source:       b.Source,
			CacheControl: b.CacheControl,
		})
	default:
		type Alias ContentBlock
		return json.Marshal(Alias(b))
	}
}

// ImageSource represents an image source for content blocks.
type ImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
	URL       string `json:"url,omitempty"`
}

// Tool represents a tool definition for function calling.
//
// Type distinguishes a client tool from an Anthropic server tool
// (web_search_20250305, computer_20250124, bash_20250124, text_editor_*):
// those have no input_schema because the provider executes them, not the
// client. Empty and "custom" both mean a client tool.
type Tool struct {
	Type        string          `json:"type,omitempty"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// MessageResponse represents a response from the Anthropic Messages API.
type MessageResponse struct {
	ID           string         `json:"id"`
	Type         string         `json:"type"`
	Role         string         `json:"role"`
	Content      []ContentBlock `json:"content"`
	Model        string         `json:"model"`
	StopReason   string         `json:"stop_reason,omitempty"`
	StopSequence string         `json:"stop_sequence,omitempty"`
	Usage        *Usage         `json:"usage"`
}

// Usage represents token usage information.
type Usage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
	// ReasoningTokens is how much of OutputTokens was spent thinking. It is a
	// breakdown of that figure, not an addition to it.
	//
	// Anthropic's own API does not publish this field; it is carried here so a
	// gateway that does report it (WorkBuddy answers with
	// completion_tokens_details.reasoning_tokens) does not lose the figure on
	// the way through. Omitted when zero, so a platform that never reports one
	// produces the same bytes it always did.
	ReasoningTokens int `json:"reasoning_tokens,omitempty"`
}

// Delta represents a partial update in a streaming response.
type Delta struct {
	Type        string `json:"type,omitempty"`
	Text        string `json:"text,omitempty"`
	Thinking    string `json:"thinking,omitempty"`
	Signature   string `json:"signature,omitempty"`
	PartialJSON string `json:"partial_json,omitempty"`
	StopReason  string `json:"stop_reason,omitempty"`
}

// MessageEvent represents a Server-Sent Event from the streaming API.
type MessageEvent struct {
	Type         string           `json:"type"`
	Message      *MessageResponse `json:"message,omitempty"`
	Index        *int             `json:"index,omitempty"`
	ContentBlock *ContentBlock    `json:"content_block,omitempty"`
	Delta        *Delta           `json:"delta,omitempty"`
	Usage        *Usage           `json:"usage,omitempty"`
	Error        *APIError        `json:"error,omitempty"`
}

// APIError represents an error from the Anthropic API.
type APIError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	// Proxy diagnostics for failures after HTTP headers have been committed.
	StatusCode int    `json:"status_code,omitempty"`
	RetryAfter string `json:"retry_after,omitempty"`
	RetryAt    string `json:"retry_at,omitempty"`
}

// Validate checks that the MessageRequest has required fields.
func (r *MessageRequest) Validate() error {
	if r.Model == "" {
		return fmt.Errorf("model is required")
	}
	if len(r.Messages) == 0 {
		return fmt.Errorf("messages is required")
	}
	return nil
}
