package workflow

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Executor struct{}

func (Executor) Execute(schema WorkflowSchema, input map[string]any, started time.Time) (map[string]any, []ExecutionTrace, error) {
	nodes := map[string]WorkflowNode{}
	outgoing := map[string][]WorkflowEdge{}
	var startID string
	for _, node := range schema.Nodes {
		nodes[node.ID] = node
		if node.Type == NodeTypeStart {
			startID = node.ID
		}
	}
	for _, edge := range schema.Edges {
		outgoing[edge.SourceNodeID] = append(outgoing[edge.SourceNodeID], edge)
	}
	if startID == "" {
		return nil, nil, errors.New("missing start node")
	}

	outputs := map[string]map[string]any{}
	executed := map[string]bool{}
	traces := []ExecutionTrace{}
	queue := []string{startID}
	finalOutput := map[string]any{}

	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if executed[id] {
			continue
		}
		node := nodes[id]
		now := started
		trace := ExecutionTrace{
			NodeID:    node.ID,
			NodeTitle: node.Title,
			NodeType:  node.Type,
			Status:    TraceStatusRunning,
			StartedAt: &now,
		}
		resolvedInput := resolveInputs(node, input, outputs)
		trace.Input = resolvedInput
		output, branch, err := executeNode(node, input, resolvedInput, outputs)
		done := time.Now()
		trace.FinishedAt = &done
		if branch != "" {
			trace.BranchSelected = branch
		}
		if err != nil {
			trace.Status = TraceStatusFailed
			trace.Error = &ErrorResponse{Code: "node_failed", Message: err.Error()}
			traces = append(traces, trace)
			return nil, appendSkippedTraces(traces, schema.Nodes, executed), err
		}
		trace.Status = TraceStatusSucceeded
		trace.Output = output
		traces = append(traces, trace)
		executed[id] = true
		outputs[id] = output
		if node.Type == NodeTypeEnd {
			finalOutput = output
			continue
		}
		for _, edge := range outgoing[id] {
			if node.Type == NodeTypeCondition && edge.Label != branch {
				continue
			}
			target := edge.TargetNodeID
			if target == "" {
				continue
			}
			queue = append(queue, target)
		}
	}

	traces = appendSkippedTraces(traces, schema.Nodes, executed)
	return finalOutput, traces, nil
}

func executeNode(node WorkflowNode, workflowInput, resolvedInput map[string]any, outputs map[string]map[string]any) (map[string]any, string, error) {
	switch node.Type {
	case NodeTypeStart:
		return safeMap(workflowInput), "", nil
	case NodeTypeTransform:
		assignments, _ := node.Config["assignments"].(map[string]any)
		out := map[string]any{}
		for key, value := range assignments {
			out[key] = resolveValue(value, workflowInput, outputs)
		}
		return out, "", nil
	case NodeTypeAction:
		action, _ := node.Config["action"].(string)
		switch action {
		case "echo":
			if v, ok := node.Config["output"]; ok {
				return map[string]any{"result": resolveValue(v, workflowInput, outputs)}, "", nil
			}
			return map[string]any{"result": resolvedInput}, "", nil
		case "fail":
			msg, _ := node.Config["message"].(string)
			if msg == "" {
				msg = "action failed"
			}
			return nil, "", errors.New(msg)
		default:
			return nil, "", fmt.Errorf("unsupported action %q", action)
		}
	case NodeTypeCondition:
		selected := evaluateCondition(node, workflowInput, outputs)
		branch := "false"
		if selected {
			branch = "true"
		}
		return map[string]any{"result": selected, "_branch": branch}, branch, nil
	case NodeTypeEnd:
		outputCfg, _ := node.Config["outputs"].(map[string]any)
		if len(outputCfg) == 0 {
			return resolvedInput, "", nil
		}
		out := map[string]any{}
		for key, value := range outputCfg {
			out[key] = resolveValue(value, workflowInput, outputs)
		}
		return out, "", nil
	default:
		return nil, "", fmt.Errorf("unsupported node type %q", node.Type)
	}
}

func resolveInputs(node WorkflowNode, workflowInput map[string]any, outputs map[string]map[string]any) map[string]any {
	out := map[string]any{}
	for key, value := range node.Inputs {
		out[key] = resolveValue(value, workflowInput, outputs)
	}
	return out
}

func resolveValue(value any, workflowInput map[string]any, outputs map[string]map[string]any) any {
	s, ok := value.(string)
	if !ok || !strings.HasPrefix(s, "$") {
		return value
	}
	parts := strings.Split(strings.TrimPrefix(s, "$"), ".")
	if len(parts) < 2 {
		return value
	}
	if parts[0] == "input" || parts[0] == "start" {
		return nested(workflowInput, parts[1:])
	}
	if nodeOut, ok := outputs[parts[0]]; ok {
		return nested(nodeOut, parts[1:])
	}
	return nil
}

func nested(root map[string]any, path []string) any {
	var cur any = root
	for _, part := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}

func evaluateCondition(node WorkflowNode, workflowInput map[string]any, outputs map[string]map[string]any) bool {
	if expr, ok := node.Config["expression"].(string); ok && expr != "" {
		return evalExpression(expr, workflowInput, outputs)
	}
	field, _ := node.Config["field"].(string)
	left := resolveValue("$input."+field, workflowInput, outputs)
	if field == "" {
		left = resolveValue(node.Config["left"], workflowInput, outputs)
	}
	operator, _ := node.Config["operator"].(string)
	if operator == "" {
		operator = "truthy"
	}
	right := resolveValue(node.Config["value"], workflowInput, outputs)
	switch operator {
	case "equals", "==":
		return fmt.Sprint(left) == fmt.Sprint(right)
	case "not_equals", "!=":
		return fmt.Sprint(left) != fmt.Sprint(right)
	default:
		return truthy(left)
	}
}

func evalExpression(expr string, workflowInput map[string]any, outputs map[string]map[string]any) bool {
	expr = strings.TrimSpace(expr)
	for _, op := range []string{"==", "!="} {
		if strings.Contains(expr, op) {
			parts := strings.SplitN(expr, op, 2)
			left := resolveExpressionSide(parts[0], workflowInput, outputs)
			right := strings.Trim(strings.TrimSpace(parts[1]), "\"'")
			if op == "==" {
				return fmt.Sprint(left) == right
			}
			return fmt.Sprint(left) != right
		}
	}
	return truthy(resolveExpressionSide(expr, workflowInput, outputs))
}

func resolveExpressionSide(side string, workflowInput map[string]any, outputs map[string]map[string]any) any {
	side = strings.TrimSpace(side)
	if strings.HasPrefix(side, "$") {
		return resolveValue(side, workflowInput, outputs)
	}
	if v, ok := workflowInput[side]; ok {
		return v
	}
	if b, err := strconv.ParseBool(side); err == nil {
		return b
	}
	return strings.Trim(side, "\"'")
}

func truthy(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t != "" && t != "false"
	case float64:
		return t != 0
	case int:
		return t != 0
	default:
		return v != nil
	}
}

func appendSkippedTraces(traces []ExecutionTrace, nodes []WorkflowNode, executed map[string]bool) []ExecutionTrace {
	for _, node := range nodes {
		if executed[node.ID] {
			continue
		}
		traces = append(traces, ExecutionTrace{NodeID: node.ID, NodeTitle: node.Title, NodeType: node.Type, Status: TraceStatusSkipped})
	}
	return traces
}
