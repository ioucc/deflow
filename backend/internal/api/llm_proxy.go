package api

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"deflow/backend/internal/workflow"
	"github.com/gin-gonic/gin"
)

var llmProxyHTTPClient = http.DefaultClient

func (h *Handlers) ProxyLLMChatCompletions(c *gin.Context) {
	base, err := llmProxyBaseURL()
	if err != nil {
		c.JSON(http.StatusBadRequest, workflow.ErrorResponse{Code: "invalid_llm_upstream", Message: err.Error()})
		return
	}

	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, workflow.ErrorResponse{Code: "bad_request", Message: err.Error()})
		return
	}

	target := *base
	target.Path = strings.TrimRight(base.Path, "/") + "/chat/completions"
	target.RawQuery = ""
	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodPost, target.String(), bytes.NewReader(raw))
	if err != nil {
		c.JSON(http.StatusBadRequest, workflow.ErrorResponse{Code: "bad_request", Message: err.Error()})
		return
	}
	copyLLMProxyHeader(req.Header, c.Request.Header)

	resp, err := llmProxyHTTPClient.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, workflow.ErrorResponse{Code: "llm_upstream_failed", Message: err.Error()})
		return
	}
	defer resp.Body.Close()

	for _, key := range []string{"Content-Type", "Cache-Control"} {
		if value := resp.Header.Get(key); value != "" {
			c.Header(key, value)
		}
	}
	c.Status(resp.StatusCode)
	_, _ = io.Copy(c.Writer, resp.Body)
}

func llmProxyBaseURL() (*url.URL, error) {
	raw := strings.TrimSpace(os.Getenv("DEFLOW_LLM_API_BASE"))
	if raw == "" {
		raw = "https://api.openai.com/v1"
	}
	base, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return nil, workflow.ErrInvalid
	}
	if base.Host == "" {
		return nil, workflow.ErrInvalid
	}
	return base, nil
}

func copyLLMProxyHeader(dst, src http.Header) {
	for _, key := range []string{
		"Authorization",
		"Content-Type",
		"Accept",
		"OpenAI-Organization",
		"OpenAI-Project",
		"X-API-Key",
	} {
		if value := src.Get(key); value != "" {
			dst.Set(key, value)
		}
	}
	if dst.Get("Content-Type") == "" {
		dst.Set("Content-Type", "application/json")
	}
}
