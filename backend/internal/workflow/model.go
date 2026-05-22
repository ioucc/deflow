package workflow

import (
	"encoding/json"
	"time"
)

const (
	DefaultWorkspaceID = "local"
	DefaultActor       = "local-user"
)

type WorkflowStatus string

const (
	WorkflowStatusDraft    WorkflowStatus = "draft"
	WorkflowStatusArchived WorkflowStatus = "archived"
	WorkflowStatusDisabled WorkflowStatus = "disabled"
)

type TraceStatus string

const (
	TraceStatusRunning   TraceStatus = "running"
	TraceStatusSucceeded TraceStatus = "succeeded"
	TraceStatusFailed    TraceStatus = "failed"
	TraceStatusSkipped   TraceStatus = "skipped"
)

type NodeType string

const (
	NodeTypeStart     NodeType = "start"
	NodeTypeEnd       NodeType = "end"
	NodeTypeTransform NodeType = "transform"
	NodeTypeCondition NodeType = "condition"
	NodeTypeAction    NodeType = "action"
)

type IssueSeverity string

const (
	IssueSeverityError   IssueSeverity = "error"
	IssueSeverityWarning IssueSeverity = "warning"
)

type WorkflowSummary struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Status      WorkflowStatus `json:"status"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type WorkflowDetail struct {
	WorkflowSummary
	WorkspaceID string        `json:"workspace_id"`
	Draft       WorkflowDraft `json:"draft"`
	CreatedAt   time.Time     `json:"created_at"`
	CreatedBy   string        `json:"created_by,omitempty"`
	UpdatedBy   string        `json:"updated_by,omitempty"`
}

type WorkflowDraft struct {
	WorkflowID string            `json:"workflow_id"`
	Revision   int               `json:"revision"`
	Schema     WorkflowSchema    `json:"schema"`
	Validation *ValidationResult `json:"validation,omitempty"`
	UpdatedAt  time.Time         `json:"updated_at"`
	UpdatedBy  string            `json:"updated_by,omitempty"`
}

type WorkflowSchema struct {
	Nodes     []WorkflowNode `json:"nodes"`
	Edges     []WorkflowEdge `json:"edges"`
	Viewport  map[string]any `json:"viewport,omitempty"`
	Variables map[string]any `json:"variables,omitempty"`
	Extra     map[string]any `json:"-"`
}

type WorkflowNode struct {
	ID       string         `json:"id"`
	Type     NodeType       `json:"type"`
	Title    string         `json:"title"`
	Position CanvasPosition `json:"position"`
	Config   map[string]any `json:"config"`
	Inputs   map[string]any `json:"inputs,omitempty"`
	Outputs  map[string]any `json:"outputs,omitempty"`
	Meta     map[string]any `json:"meta,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
	Blocks   []WorkflowNode `json:"blocks,omitempty"`
	Edges    []WorkflowEdge `json:"edges,omitempty"`
	Extra    map[string]any `json:"-"`
}

type WorkflowEdge struct {
	ID           string         `json:"id"`
	SourceNodeID string         `json:"source_node_id"`
	SourcePort   string         `json:"source_port,omitempty"`
	TargetNodeID string         `json:"target_node_id"`
	TargetPort   string         `json:"target_port,omitempty"`
	Label        string         `json:"label,omitempty"`
	Extra        map[string]any `json:"-"`
}

func (s *WorkflowSchema) UnmarshalJSON(data []byte) error {
	type alias WorkflowSchema
	var typed alias
	if err := json.Unmarshal(data, &typed); err != nil {
		return err
	}
	*s = WorkflowSchema(typed)
	s.Extra = extraJSONFields(data, "nodes", "edges", "viewport", "variables")
	return nil
}

func (s WorkflowSchema) MarshalJSON() ([]byte, error) {
	out := copyExtraFields(s.Extra)
	out["nodes"] = s.Nodes
	out["edges"] = s.Edges
	if s.Viewport != nil {
		out["viewport"] = s.Viewport
	}
	if s.Variables != nil {
		out["variables"] = s.Variables
	}
	return json.Marshal(out)
}

func (n *WorkflowNode) UnmarshalJSON(data []byte) error {
	type alias WorkflowNode
	var typed alias
	if err := json.Unmarshal(data, &typed); err != nil {
		return err
	}
	*n = WorkflowNode(typed)
	n.Extra = extraJSONFields(data, "id", "type", "title", "position", "config", "inputs", "outputs", "meta", "data", "blocks", "edges")
	return nil
}

func (n WorkflowNode) MarshalJSON() ([]byte, error) {
	out := copyExtraFields(n.Extra)
	out["id"] = n.ID
	out["type"] = n.Type
	out["title"] = n.Title
	out["position"] = n.Position
	out["config"] = n.Config
	if n.Inputs != nil {
		out["inputs"] = n.Inputs
	}
	if n.Outputs != nil {
		out["outputs"] = n.Outputs
	}
	if n.Meta != nil {
		out["meta"] = n.Meta
	}
	if n.Data != nil {
		out["data"] = n.Data
	}
	if n.Blocks != nil {
		out["blocks"] = n.Blocks
	}
	if n.Edges != nil {
		out["edges"] = n.Edges
	}
	return json.Marshal(out)
}

func (e *WorkflowEdge) UnmarshalJSON(data []byte) error {
	type alias WorkflowEdge
	var typed alias
	if err := json.Unmarshal(data, &typed); err != nil {
		return err
	}
	*e = WorkflowEdge(typed)
	e.Extra = extraJSONFields(data, "id", "source_node_id", "source_port", "target_node_id", "target_port", "label")
	return nil
}

func (e WorkflowEdge) MarshalJSON() ([]byte, error) {
	out := copyExtraFields(e.Extra)
	out["id"] = e.ID
	out["source_node_id"] = e.SourceNodeID
	if e.SourcePort != "" {
		out["source_port"] = e.SourcePort
	}
	out["target_node_id"] = e.TargetNodeID
	if e.TargetPort != "" {
		out["target_port"] = e.TargetPort
	}
	if e.Label != "" {
		out["label"] = e.Label
	}
	return json.Marshal(out)
}

func extraJSONFields(data []byte, known ...string) map[string]any {
	var all map[string]any
	if err := json.Unmarshal(data, &all); err != nil {
		return nil
	}
	for _, key := range known {
		delete(all, key)
	}
	if len(all) == 0 {
		return nil
	}
	return all
}

func copyExtraFields(in map[string]any) map[string]any {
	out := make(map[string]any, len(in)+4)
	for key, value := range in {
		out[key] = value
	}
	return out
}

type CanvasPosition struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type ValidationResult struct {
	Valid  bool              `json:"valid"`
	Issues []ValidationIssue `json:"issues"`
}

type ValidationIssue struct {
	Code     string        `json:"code"`
	Message  string        `json:"message"`
	Severity IssueSeverity `json:"severity"`
	NodeID   string        `json:"node_id,omitempty"`
	EdgeID   string        `json:"edge_id,omitempty"`
}

type ExecutionTrace struct {
	NodeID         string         `json:"node_id"`
	NodeTitle      string         `json:"node_title"`
	NodeType       NodeType       `json:"node_type"`
	Status         TraceStatus    `json:"status"`
	Input          map[string]any `json:"input,omitempty"`
	Output         map[string]any `json:"output,omitempty"`
	Error          *ErrorResponse `json:"error,omitempty"`
	BranchSelected string         `json:"branch_selected,omitempty"`
	StartedAt      *time.Time     `json:"started_at,omitempty"`
	FinishedAt     *time.Time     `json:"finished_at,omitempty"`
}

type ErrorResponse struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type CreateWorkflowRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type SaveDraftRequest struct {
	Revision int            `json:"revision"`
	Schema   WorkflowSchema `json:"schema"`
}

type HealthResponse struct {
	Status string `json:"status"`
}
