package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"deflow/backend/internal/api"
	"deflow/backend/internal/store"
	"deflow/backend/internal/workflow"
	"github.com/gin-gonic/gin"
)

func testRouter(t *testing.T) *gin.Engine {
	t.Helper()
	repo, err := store.NewFileStore(filepath.Join(t.TempDir(), "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	return api.NewRouter(workflow.NewService(repo))
}

func requestJSON(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func decodeJSON[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	return out
}

func validSchema() workflow.WorkflowSchema {
	return workflow.WorkflowSchema{
		Nodes: []workflow.WorkflowNode{
			{ID: "start", Type: workflow.NodeTypeStart, Title: "Start", Position: workflow.CanvasPosition{}, Config: map[string]any{"fields": []any{"message", "flag"}}},
			{ID: "transform", Type: workflow.NodeTypeTransform, Title: "Transform", Position: workflow.CanvasPosition{}, Config: map[string]any{"assignments": map[string]any{"message": "$input.message"}}},
			{ID: "condition", Type: workflow.NodeTypeCondition, Title: "Condition", Position: workflow.CanvasPosition{}, Config: map[string]any{"field": "flag", "operator": "equals", "value": true}},
			{ID: "action_true", Type: workflow.NodeTypeAction, Title: "Action", Position: workflow.CanvasPosition{}, Config: map[string]any{"action": "echo", "output": "$transform.message"}},
			{ID: "end", Type: workflow.NodeTypeEnd, Title: "End", Position: workflow.CanvasPosition{}, Config: map[string]any{"outputs": map[string]any{"result": "$action_true.result"}}},
		},
		Edges: []workflow.WorkflowEdge{
			{ID: "e1", SourceNodeID: "start", TargetNodeID: "transform"},
			{ID: "e2", SourceNodeID: "transform", TargetNodeID: "condition"},
			{ID: "e3", SourceNodeID: "condition", TargetNodeID: "action_true", Label: "true"},
			{ID: "e4", SourceNodeID: "action_true", TargetNodeID: "end"},
		},
	}
}

func createAndSave(t *testing.T, router http.Handler) workflow.WorkflowDetail {
	rec := requestJSON(t, router, http.MethodPost, "/api/workflows", workflow.CreateWorkflowRequest{Name: "Hello"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create got %d %s", rec.Code, rec.Body.String())
	}
	detail := decodeJSON[workflow.WorkflowDetail](t, rec)
	rec = requestJSON(t, router, http.MethodPut, "/api/workflows/"+detail.ID+"/draft", workflow.SaveDraftRequest{Revision: detail.Draft.Revision, Schema: validSchema()})
	if rec.Code != http.StatusOK {
		t.Fatalf("save got %d %s", rec.Code, rec.Body.String())
	}
	detail.Draft = decodeJSON[workflow.WorkflowDraft](t, rec)
	return detail
}
