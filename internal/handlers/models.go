package handlers

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"

	"github.com/routatic/proxy/internal/config"
	"github.com/routatic/proxy/internal/router"
)

// ModelsHandler serves the OpenAI-compatible model listing endpoint.
//
// Tools that manage Claude Code providers — notably CC-Switch's "Fetch Models"
// button — call GET /v1/models to populate a model picker. The proxy answers
// with every model identifier a client may put in the request "model" field:
// config aliases, model_overrides keys, and catalog canonical names.
type ModelsHandler struct {
	modelRouter *router.ModelRouter
}

// NewModelsHandler creates a new models listing handler.
func NewModelsHandler(modelRouter *router.ModelRouter) *ModelsHandler {
	return &ModelsHandler{modelRouter: modelRouter}
}

// openAIModel mirrors an entry in the OpenAI /v1/models response. Fields beyond
// "id" are informational; clients key off "id".
//
// display_name is included for Claude Code's gateway model discovery, which
// reads that field when it queries GET /v1/models?limit=1000. Note that Claude
// Code only surfaces discovered models whose id begins with "claude" or
// "anthropic"; other ids are silently filtered from its picker.
type openAIModel struct {
	ID                        string   `json:"id"`
	Object                    string   `json:"object"`
	OwnedBy                   string   `json:"owned_by,omitempty"`
	Name                      string   `json:"name,omitempty"`
	DisplayName               string   `json:"display_name,omitempty"`
	ReasoningSupportedEfforts []string `json:"reasoning_supported_efforts,omitempty"`
	ReasoningDefaultEffort    string   `json:"reasoning_default_effort,omitempty"`
	CanDisableThinking        *bool    `json:"can_disable_thinking,omitempty"`
}

// openAIModelList is the OpenAI /v1/models envelope: {"object":"list","data":[...]}.
type openAIModelList struct {
	Object string        `json:"object"`
	Data   []openAIModel `json:"data"`
}

// HandleListModels handles GET /v1/models.
func (h *ModelsHandler) HandleListModels(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeAnthropicError(w, http.StatusMethodNotAllowed, "method not allowed", nil)
		return
	}

	infos := h.modelRouter.ListModels(r.Context())
	slices.SortStableFunc(infos, func(a, b router.ModelInfo) int {
		return config.CompareProviderDisplay(a.Provider, b.Provider)
	})
	// Claude Code's gateway discovery asks for ?limit=1000. Honour a positive
	// limit so a client asking for fewer gets that many rather than the whole
	// roster; a missing, zero or unparseable value keeps the full listing.
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if limit, err := strconv.Atoi(raw); err == nil && limit > 0 && limit < len(infos) {
			infos = infos[:limit]
		}
	}
	data := make([]openAIModel, 0, len(infos))
	for _, info := range infos {
		model := openAIModel{
			ID:          info.ID,
			Object:      "model",
			OwnedBy:     info.Provider,
			Name:        info.DisplayName,
			DisplayName: info.DisplayName,
		}
		if info.Reasoning != nil {
			model.ReasoningSupportedEfforts = info.Reasoning.Levels
			model.ReasoningDefaultEffort = info.Reasoning.DefaultEffort
			model.CanDisableThinking = info.Reasoning.CanDisableThinking
		}
		data = append(data, model)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(openAIModelList{Object: "list", Data: data})
}
