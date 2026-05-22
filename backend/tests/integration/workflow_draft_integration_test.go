package integration

import (
	"net/http"
	"testing"

	"deflow/backend/internal/workflow"
)

func TestCreateSaveReopenWorkflow(t *testing.T) {
	router := testRouter(t)
	detail := createAndSave(t, router)
	rec := requestJSON(t, router, http.MethodGet, "/api/workflows/"+detail.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get got %d %s", rec.Code, rec.Body.String())
	}
	reopened := decodeJSON[workflow.WorkflowDetail](t, rec)
	if len(reopened.Draft.Schema.Nodes) != len(validSchema().Nodes) {
		t.Fatalf("schema not persisted: %#v", reopened.Draft.Schema)
	}
}
