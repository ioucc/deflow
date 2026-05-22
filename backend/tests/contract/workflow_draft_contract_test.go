package contract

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
)

func newRouter(t *testing.T) http.Handler {
	t.Helper()
	repo, err := store.NewFileStore(filepath.Join(t.TempDir(), "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	return api.NewRouter(workflow.NewService(repo))
}

func doJSON(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func emptySchema() workflow.WorkflowSchema {
	return workflow.WorkflowSchema{Nodes: []workflow.WorkflowNode{}, Edges: []workflow.WorkflowEdge{}}
}

func TestWorkflowDraftContract(t *testing.T) {
	router := newRouter(t)
	rec := doJSON(t, router, http.MethodPost, "/api/workflows", workflow.CreateWorkflowRequest{Name: "Contract"})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create got %d %s", rec.Code, rec.Body.String())
	}
	var detail workflow.WorkflowDetail
	_ = json.Unmarshal(rec.Body.Bytes(), &detail)
	for _, item := range []struct {
		method, path string
		body         any
		want         int
	}{
		{http.MethodGet, "/api/workflows", nil, http.StatusOK},
		{http.MethodGet, "/api/workflows/" + detail.ID, nil, http.StatusOK},
		{http.MethodPut, "/api/workflows/" + detail.ID + "/draft", workflow.SaveDraftRequest{Revision: 0, Schema: emptySchema()}, http.StatusOK},
		{http.MethodDelete, "/api/workflows/" + detail.ID, nil, http.StatusNoContent},
	} {
		rec := doJSON(t, router, item.method, item.path, item.body)
		if rec.Code != item.want {
			t.Fatalf("%s %s got %d %s", item.method, item.path, rec.Code, rec.Body.String())
		}
	}
}
