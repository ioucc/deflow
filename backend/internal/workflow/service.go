package workflow

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
	ErrInvalid  = errors.New("invalid")
)

type Repository interface {
	CreateWorkflow(ctx context.Context, workflow WorkflowDetail) (WorkflowDetail, error)
	ListWorkflows(ctx context.Context) ([]WorkflowSummary, error)
	GetWorkflow(ctx context.Context, id string) (WorkflowDetail, error)
	ArchiveWorkflow(ctx context.Context, id string, now time.Time) error
	SaveDraft(ctx context.Context, workflowID string, expectedRevision int, schema WorkflowSchema, validation ValidationResult, now time.Time) (WorkflowDraft, error)
}

type Service struct {
	repo      Repository
	validator Validator
	now       func() time.Time
	newID     func(string) string
}

func NewService(repo Repository) *Service {
	return &Service{
		repo:      repo,
		validator: Validator{},
		now:       time.Now,
		newID:     newID,
	}
}

func (s *Service) CreateWorkflow(ctx context.Context, req CreateWorkflowRequest) (WorkflowDetail, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return WorkflowDetail{}, fmt.Errorf("%w: name is required", ErrInvalid)
	}
	if len(name) > 120 {
		return WorkflowDetail{}, fmt.Errorf("%w: name must be 120 characters or fewer", ErrInvalid)
	}
	if len(req.Description) > 1000 {
		return WorkflowDetail{}, fmt.Errorf("%w: description must be 1000 characters or fewer", ErrInvalid)
	}

	now := s.now()
	id := s.newID("wf")
	starter := starterWorkflowSchema()
	detail := WorkflowDetail{
		WorkflowSummary: WorkflowSummary{
			ID:          id,
			Name:        name,
			Description: req.Description,
			Status:      WorkflowStatusDraft,
			UpdatedAt:   now,
		},
		WorkspaceID: DefaultWorkspaceID,
		Draft: WorkflowDraft{
			WorkflowID: id,
			Revision:   0,
			Schema:     starter,
			UpdatedAt:  now,
			UpdatedBy:  DefaultActor,
		},
		CreatedAt: now,
		CreatedBy: DefaultActor,
		UpdatedBy: DefaultActor,
	}
	return s.repo.CreateWorkflow(ctx, detail)
}

func starterWorkflowSchema() WorkflowSchema {
	return WorkflowSchema{
		Nodes: []WorkflowNode{
			{
				ID:       "start",
				Type:     NodeTypeStart,
				Title:    "Start",
				Position: CanvasPosition{X: 80, Y: 120},
				Config:   map[string]any{"fields": []any{"message", "flag"}},
			},
			{
				ID:       "action",
				Type:     NodeTypeAction,
				Title:    "Action",
				Position: CanvasPosition{X: 300, Y: 120},
				Config:   map[string]any{"action": "echo", "output": "$input.message"},
			},
			{
				ID:       "end",
				Type:     NodeTypeEnd,
				Title:    "End",
				Position: CanvasPosition{X: 520, Y: 120},
				Config:   map[string]any{"outputs": map[string]any{"result": "$action.result"}},
			},
		},
		Edges: []WorkflowEdge{
			{ID: "edge_start_action", SourceNodeID: "start", TargetNodeID: "action"},
			{ID: "edge_action_end", SourceNodeID: "action", TargetNodeID: "end"},
		},
	}
}

func shouldBackfillStarterDraft(draft WorkflowDraft) bool {
	return draft.Revision == 0 && len(draft.Schema.Nodes) == 0 && len(draft.Schema.Edges) == 0
}

func (s *Service) ListWorkflows(ctx context.Context) ([]WorkflowSummary, error) {
	items, err := s.repo.ListWorkflows(ctx)
	if err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *Service) GetWorkflow(ctx context.Context, workflowID string) (WorkflowDetail, error) {
	detail, err := s.repo.GetWorkflow(ctx, workflowID)
	if err != nil {
		return WorkflowDetail{}, err
	}
	if shouldBackfillStarterDraft(detail.Draft) {
		schema := starterWorkflowSchema()
		draft, err := s.repo.SaveDraft(ctx, detail.ID, detail.Draft.Revision, schema, s.validator.Validate(schema), s.now())
		if err != nil {
			return WorkflowDetail{}, err
		}
		detail.Draft = draft
		detail.UpdatedAt = draft.UpdatedAt
		detail.UpdatedBy = draft.UpdatedBy
	}
	return detail, nil
}

func (s *Service) ArchiveWorkflow(ctx context.Context, workflowID string) error {
	return s.repo.ArchiveWorkflow(ctx, workflowID, s.now())
}

func (s *Service) SaveDraft(ctx context.Context, workflowID string, req SaveDraftRequest) (WorkflowDraft, error) {
	result := s.validator.Validate(req.Schema)
	return s.repo.SaveDraft(ctx, workflowID, req.Revision, normalizeSchema(req.Schema), result, s.now())
}

func normalizeSchema(schema WorkflowSchema) WorkflowSchema {
	if schema.Nodes == nil {
		schema.Nodes = []WorkflowNode{}
	}
	if schema.Edges == nil {
		schema.Edges = []WorkflowEdge{}
	}
	for i := range schema.Nodes {
		if schema.Nodes[i].Config == nil {
			schema.Nodes[i].Config = map[string]any{}
		}
	}
	return schema
}

func safeMap(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	return in
}

func newID(prefix string) string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(b[:])
}
