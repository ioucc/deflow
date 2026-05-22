package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"deflow/backend/internal/store"
	"deflow/backend/internal/workflow"
)

func TestLLMProxyForwardsChatCompletions(t *testing.T) {
	var upstreamPath string
	var upstreamAuthorization string
	var upstreamBody map[string]any
	llmProxyHTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		upstreamPath = r.URL.Path
		upstreamAuthorization = r.Header.Get("Authorization")
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, err
		}
		upstreamBody = body
		return &http.Response{
			StatusCode: http.StatusCreated,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewBufferString(`{"choices":[{"message":{"content":"pong"}}]}`)),
		}, nil
	})}
	t.Cleanup(func() { llmProxyHTTPClient = http.DefaultClient })
	t.Setenv("DEFLOW_LLM_API_BASE", "https://example.test/v1")

	router := newLLMProxyTestRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/api/llm/chat/completions", strings.NewReader(`{"model":"gpt-test","messages":[{"role":"user","content":"ping"}]}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-key")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected upstream status, got %d %s", rec.Code, rec.Body.String())
	}
	if upstreamPath != "/v1/chat/completions" {
		t.Fatalf("unexpected upstream path %s", upstreamPath)
	}
	if upstreamAuthorization != "Bearer test-key" {
		t.Fatalf("authorization not forwarded: %q", upstreamAuthorization)
	}
	if upstreamBody["model"] != "gpt-test" {
		t.Fatalf("request body not forwarded: %#v", upstreamBody)
	}
	if !strings.Contains(rec.Body.String(), "pong") {
		t.Fatalf("expected upstream body, got %s", rec.Body.String())
	}
}

func TestLLMProxyRejectsInvalidUpstream(t *testing.T) {
	t.Setenv("DEFLOW_LLM_API_BASE", "file:///tmp/model")

	router := newLLMProxyTestRouter(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/llm/chat/completions", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got %d %s", rec.Code, rec.Body.String())
	}
}

func newLLMProxyTestRouter(t *testing.T) http.Handler {
	t.Helper()
	repo, err := store.NewFileStore(t.TempDir() + "/store.json")
	if err != nil {
		t.Fatal(err)
	}
	return NewRouter(workflow.NewService(repo))
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}
