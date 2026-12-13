// Package subq is a minimal client for the SubQ chat completions API.
package subq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultBaseURL = "https://api.subq.ai/v1"
	DefaultModel   = "subq-savant-1.4"
	schemaName     = "auditverse_report"

	// errorBodyLimit caps how much of a failed response is echoed back.
	errorBodyLimit = 4096
)

// KnownModels are the model IDs offered by the interactive wizard.
var KnownModels = []string{DefaultModel}

type Client struct {
	BaseURL         string
	APIKey          string
	Model           string
	MaxTokens       int
	ReasoningEffort string
	HTTPClient      *http.Client
}

type Usage struct {
	PromptTokens     int
	CompletionTokens int
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type jsonSchema struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict"`
	Schema json.RawMessage `json:"schema"`
}

type responseFormat struct {
	Type       string     `json:"type"`
	JSONSchema jsonSchema `json:"json_schema"`
}

type request struct {
	Model           string         `json:"model"`
	Messages        []message      `json:"messages"`
	MaxTokens       int            `json:"max_tokens,omitempty"`
	ReasoningEffort string         `json:"reasoning_effort,omitempty"`
	ResponseFormat  responseFormat `json:"response_format"`
}

type response struct {
	Choices []struct {
		Message      message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

// CompleteJSON sends one system+user turn and returns the model's JSON content.
// temperature is never sent: the API fixes it at 1.
func (c *Client) CompleteJSON(ctx context.Context, system, user string, schema json.RawMessage) (string, Usage, error) {
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Minute}
	}
	body, err := json.Marshal(request{
		Model:           c.Model,
		Messages:        []message{{Role: "system", Content: system}, {Role: "user", Content: user}},
		MaxTokens:       c.MaxTokens,
		ReasoningEffort: c.ReasoningEffort,
		ResponseFormat: responseFormat{
			Type:       "json_schema",
			JSONSchema: jsonSchema{Name: schemaName, Strict: true, Schema: schema},
		},
	})
	if err != nil {
		return "", Usage{}, fmt.Errorf("subq: encode request: %w", err)
	}

	url := strings.TrimRight(c.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", Usage{}, fmt.Errorf("subq: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", Usage{}, fmt.Errorf("subq: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, errorBodyLimit))
		return "", Usage{}, fmt.Errorf("subq: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}

	var out response
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", Usage{}, fmt.Errorf("subq: decode response: %w", err)
	}
	if len(out.Choices) == 0 {
		return "", Usage{}, fmt.Errorf("subq: empty choices")
	}
	choice := out.Choices[0]
	if choice.Message.Content == "" {
		return "", Usage{}, fmt.Errorf("subq: empty content (finish_reason %q)", choice.FinishReason)
	}
	return choice.Message.Content, Usage{
		PromptTokens:     out.Usage.PromptTokens,
		CompletionTokens: out.Usage.CompletionTokens,
	}, nil
}
