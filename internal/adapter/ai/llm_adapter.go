package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"specforge/internal/domain"
)

type LLMAdapter struct {
	httpClient   *http.Client
	apiKey       string
	apiURL       string
	allowedHosts map[string]struct{}
}

func NewLLMAdapter(apiURL, apiKey string, allowedHosts map[string]struct{}) *LLMAdapter {
	return &LLMAdapter{
		httpClient:   &http.Client{Timeout: 20 * time.Second},
		apiKey:       apiKey,
		apiURL:       apiURL,
		allowedHosts: allowedHosts,
	}
}

// TranslateVibeToSpec envia o input em linguagem natural para o provedor de
// LLM configurado e espera um JSON estruturado com arquitetura e stack
// sugeridas. A URL de destino é sempre validada contra SSRF antes de
// qualquer chamada de rede ser disparada.
func (a *LLMAdapter) TranslateVibeToSpec(ctx context.Context, rawInput string) (*domain.Spec, error) {
	if err := ValidateOutboundURL(a.apiURL, a.allowedHosts); err != nil {
		return nil, fmt.Errorf("blocked outbound request: %w", err)
	}

	body, _ := json.Marshal(map[string]string{"input": rawInput})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.apiURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+a.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling LLM provider: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("LLM provider returned status %d", resp.StatusCode)
	}

	var parsed struct {
		Architecture string `json:"architecture"`
		StackJSON    string `json:"stack_json"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decoding LLM response: %w", err)
	}

	return &domain.Spec{
		RawInput:     rawInput,
		Architecture: parsed.Architecture,
		StackJSON:    parsed.StackJSON,
		Status:       domain.SpecStatusDraft,
	}, nil
}
