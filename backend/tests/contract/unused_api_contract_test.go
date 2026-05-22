package contract

import (
	"encoding/json"
	"net/http"
	"testing"

	"deflow/backend/internal/workflow"
)

func TestUnusedWorkflowAPIsAreNotRegistered(t *testing.T) {
	router := newRouter(t)
	rec := doJSON(t, router, http.MethodPost, "/api/workflows", workflow.CreateWorkflowRequest{Name: "Contract"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create got %d %s", rec.Code, rec.Body.String())
	}
	var detail workflow.WorkflowDetail
	_ = json.Unmarshal(rec.Body.Bytes(), &detail)

	for _, item := range []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodPost, "/api/workflows/" + detail.ID + "/validate", map[string]any{}},
		{http.MethodPost, "/api/workflows/" + detail.ID + "/runs/test", map[string]any{"input": map[string]any{}}},
		{http.MethodPost, "/api/workflows/" + detail.ID + "/publish", map[string]any{"version": "v1", "changelog": "ship"}},
		{http.MethodGet, "/api/workflows/" + detail.ID + "/versions", nil},
		{http.MethodPost, "/api/workflows/" + detail.ID + "/versions/version1/restore", map[string]any{}},
		{http.MethodGet, "/api/workflows/" + detail.ID + "/runs", nil},
		{http.MethodPost, "/api/workflows/" + detail.ID + "/runs", map[string]any{"input": map[string]any{}}},
		{http.MethodGet, "/api/runs/run1", nil},
		{http.MethodPost, "/api/llm/v1/chat/completions", map[string]any{}},
	} {
		rec := doJSON(t, router, item.method, item.path, item.body)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s got %d %s", item.method, item.path, rec.Code, rec.Body.String())
		}
	}
}
