package store

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"deflow/backend/internal/workflow"
)

type FileStore struct {
	path string
	mu   sync.Mutex
}

type diskState struct {
	Workflows map[string]workflow.WorkflowDetail `json:"workflows"`
}

func NewFileStore(path string) (*FileStore, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	fs := &FileStore{path: path}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := fs.write(diskState{Workflows: map[string]workflow.WorkflowDetail{}}); err != nil {
			return nil, err
		}
	}
	return fs, nil
}

func (s *FileStore) CreateWorkflow(_ context.Context, wf workflow.WorkflowDetail) (workflow.WorkflowDetail, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.read()
	if err != nil {
		return workflow.WorkflowDetail{}, err
	}
	state.Workflows[wf.ID] = wf
	return wf, s.write(state)
}

func (s *FileStore) ListWorkflows(_ context.Context) ([]workflow.WorkflowSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.read()
	if err != nil {
		return nil, err
	}
	items := make([]workflow.WorkflowSummary, 0, len(state.Workflows))
	for _, wf := range state.Workflows {
		if wf.Status != workflow.WorkflowStatusArchived {
			items = append(items, wf.WorkflowSummary)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items, nil
}

func (s *FileStore) GetWorkflow(_ context.Context, id string) (workflow.WorkflowDetail, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.read()
	if err != nil {
		return workflow.WorkflowDetail{}, err
	}
	wf, ok := state.Workflows[id]
	if !ok || wf.Status == workflow.WorkflowStatusArchived {
		return workflow.WorkflowDetail{}, workflow.ErrNotFound
	}
	return clone(wf), nil
}

func (s *FileStore) ArchiveWorkflow(_ context.Context, id string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.read()
	if err != nil {
		return err
	}
	wf, ok := state.Workflows[id]
	if !ok {
		return workflow.ErrNotFound
	}
	wf.Status = workflow.WorkflowStatusArchived
	wf.UpdatedAt = now
	state.Workflows[id] = wf
	return s.write(state)
}

func (s *FileStore) SaveDraft(_ context.Context, workflowID string, expectedRevision int, schema workflow.WorkflowSchema, validation workflow.ValidationResult, now time.Time) (workflow.WorkflowDraft, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.read()
	if err != nil {
		return workflow.WorkflowDraft{}, err
	}
	wf, ok := state.Workflows[workflowID]
	if !ok || wf.Status == workflow.WorkflowStatusArchived {
		return workflow.WorkflowDraft{}, workflow.ErrNotFound
	}
	if wf.Draft.Revision != expectedRevision {
		return workflow.WorkflowDraft{}, workflow.ErrConflict
	}
	wf.Draft.Revision++
	wf.Draft.Schema = schema
	wf.Draft.Validation = &validation
	wf.Draft.UpdatedAt = now
	wf.Draft.UpdatedBy = workflow.DefaultActor
	wf.UpdatedAt = now
	wf.UpdatedBy = workflow.DefaultActor
	state.Workflows[workflowID] = wf
	return clone(wf.Draft), s.write(state)
}

func (s *FileStore) read() (diskState, error) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return diskState{}, err
	}
	var state diskState
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &state); err != nil {
			return diskState{}, err
		}
	}
	if state.Workflows == nil {
		state.Workflows = map[string]workflow.WorkflowDetail{}
	}
	return state, nil
}

func (s *FileStore) write(state diskState) error {
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func clone[T any](in T) T {
	raw, _ := json.Marshal(in)
	var out T
	_ = json.Unmarshal(raw, &out)
	return out
}
