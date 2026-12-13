package subq

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompleteJSON(t *testing.T) {
	var seen map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/chat/completions" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q", got)
		}
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &seen); err != nil {
			t.Errorf("body not JSON: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"message":{"role":"assistant","content":"{\"summary\":{\"overview\":\"ok\",\"services\":[]},\"findings\":[]}"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5}}`)
	}))
	defer srv.Close()

	c := &Client{
		BaseURL:         srv.URL,
		APIKey:          "test-key",
		Model:           DefaultModel,
		MaxTokens:       32000,
		ReasoningEffort: "high",
	}
	content, usage, err := c.CompleteJSON(context.Background(), "sys", "usr", json.RawMessage(`{"type":"object"}`))
	if err != nil {
		t.Fatalf("CompleteJSON: %v", err)
	}
	if !strings.Contains(content, `"findings":[]`) {
		t.Errorf("content = %q", content)
	}
	if usage != (Usage{PromptTokens: 10, CompletionTokens: 5}) {
		t.Errorf("usage = %+v", usage)
	}

	if seen["model"] != DefaultModel {
		t.Errorf("model = %v", seen["model"])
	}
	if seen["reasoning_effort"] != "high" {
		t.Errorf("reasoning_effort = %v", seen["reasoning_effort"])
	}
	if seen["max_tokens"] != float64(32000) {
		t.Errorf("max_tokens = %v", seen["max_tokens"])
	}
	if _, ok := seen["temperature"]; ok {
		t.Error("temperature must not be sent")
	}
	rf, _ := seen["response_format"].(map[string]any)
	if rf["type"] != "json_schema" {
		t.Errorf("response_format.type = %v", rf["type"])
	}
	js, _ := rf["json_schema"].(map[string]any)
	if js["strict"] != true {
		t.Errorf("json_schema.strict = %v", js["strict"])
	}
	if js["name"] != "auditverse_report" {
		t.Errorf("json_schema.name = %v", js["name"])
	}
	if _, ok := js["schema"]; !ok {
		t.Error("json_schema.schema missing")
	}
}

func TestCompleteJSONHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, "bad request")
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, Model: DefaultModel}
	_, _, err := c.CompleteJSON(context.Background(), "s", "u", json.RawMessage(`{}`))
	if err == nil || !strings.Contains(err.Error(), "400") || !strings.Contains(err.Error(), "bad request") {
		t.Fatalf("err = %v, want 400 and body", err)
	}
}

func TestCompleteJSONEmptyChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"choices":[]}`)
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, Model: DefaultModel}
	_, _, err := c.CompleteJSON(context.Background(), "s", "u", json.RawMessage(`{}`))
	if err == nil || !strings.Contains(err.Error(), "empty choices") {
		t.Fatalf("err = %v, want empty choices", err)
	}
}
