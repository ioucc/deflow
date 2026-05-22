package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"deflow/backend/internal/workflow"
)

func TestFileStorePersistsWorkflowDraftOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "store.json")
	repo, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	wf := workflow.WorkflowDetail{
		WorkflowSummary: workflow.WorkflowSummary{ID: "wf1", Name: "Test", Status: workflow.WorkflowStatusDraft, UpdatedAt: now},
		WorkspaceID:     workflow.DefaultWorkspaceID,
		Draft:           workflow.WorkflowDraft{WorkflowID: "wf1", Revision: 0, Schema: workflow.WorkflowSchema{Nodes: []workflow.WorkflowNode{}, Edges: []workflow.WorkflowEdge{}}, UpdatedAt: now},
		CreatedAt:       now,
	}
	if _, err := repo.CreateWorkflow(context.Background(), wf); err != nil {
		t.Fatal(err)
	}
	draft, err := repo.SaveDraft(context.Background(), "wf1", 0, workflow.WorkflowSchema{Nodes: []workflow.WorkflowNode{{ID: "start", Type: workflow.NodeTypeStart, Config: map[string]any{}}}, Edges: []workflow.WorkflowEdge{}}, workflow.ValidationResult{Valid: false}, now)
	if err != nil {
		t.Fatal(err)
	}
	if draft.Revision != 1 {
		t.Fatalf("expected rev 1, got %d", draft.Revision)
	}
	if _, err := repo.SaveDraft(context.Background(), "wf1", 0, draft.Schema, workflow.ValidationResult{Valid: true}, now); !errors.Is(err, workflow.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	reloaded, err := NewFileStore(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reloaded.GetWorkflow(context.Background(), "wf1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Draft.Revision != 1 {
		t.Fatalf("expected reloaded rev 1, got %d", got.Draft.Revision)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var disk map[string]any
	if err := json.Unmarshal(raw, &disk); err != nil {
		t.Fatal(err)
	}
	if _, ok := disk["versions"]; ok {
		t.Fatal("file store should not persist versions")
	}
	if _, ok := disk["runs"]; ok {
		t.Fatal("file store should not persist runs")
	}
}
