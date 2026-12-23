package handlers

import (
	"context"
	"testing"
	"time"

	"github.com/routatic/proxy/internal/config"
	"github.com/routatic/proxy/internal/router"
	"github.com/routatic/proxy/internal/status"
)

// The statusline's models.skipped_fallbacks was declared but nothing ever
// published it. The capacity filter's skip list and the Responses adapter's
// dropped entries now reach the snapshot, and a request with no skips must
// clear the list a previous request left behind.
func TestPublishStatusReportsSkippedFallbacks(t *testing.T) {
	cfg := &config.Config{
		Models: map[string]config.ModelConfig{
			"default": {Provider: "opencode-go", ModelID: "kimi-k2.6"},
		},
		Fallbacks: map[string][]config.ModelConfig{
			"default": {
				{Provider: "opencode-go", ModelID: "glm-5.2"},
				{Provider: "opencode-go", ModelID: "qwen3.6-plus"},
			},
		},
	}
	h := newTestMessagesHandler(t, cfg)
	h.statusStore = status.NewStore(time.Minute)

	// glm-5.2 is known text-only, so an image request skips it and keeps the rest.
	chain, skipped, _, err := h.buildModelChain(context.Background(), "", nil, 100, false, 4096, true, false)
	if err != nil {
		t.Fatalf("buildModelChain: %v", err)
	}
	if len(chain) != 2 {
		t.Fatalf("chain = %v, want the two vision-capable entries", chainIDs(chain))
	}
	h.publishStatus("req-1", false, router.ScenarioDefault, chain, 100, skipped)

	snap := h.statusStore.Snapshot()
	if len(snap.Models.SkippedFallbacks) != 1 || snap.Models.SkippedFallbacks[0].ModelID != "glm-5.2" ||
		snap.Models.SkippedFallbacks[0].Reason != "vision_not_supported" {
		t.Fatalf("skipped_fallbacks = %+v, want glm-5.2 vision_not_supported", snap.Models.SkippedFallbacks)
	}

	// A text request skips nothing; the previous list must not linger.
	chain, skipped, _, err = h.buildModelChain(context.Background(), "", nil, 100, false, 4096, false, false)
	if err != nil {
		t.Fatalf("buildModelChain: %v", err)
	}
	if len(skipped) != 0 {
		t.Fatalf("text request skipped = %+v, want none", skipped)
	}
	h.publishStatus("req-2", false, router.ScenarioDefault, chain, 100, skipped)
	if got := h.statusStore.Snapshot().Models.SkippedFallbacks; len(got) != 0 {
		t.Fatalf("skipped_fallbacks = %+v, want cleared by the next request", got)
	}
}
