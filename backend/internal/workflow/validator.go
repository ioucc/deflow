package workflow

import "fmt"

type Validator struct{}

func (Validator) Validate(schema WorkflowSchema) ValidationResult {
	var issues []ValidationIssue
	nodeByID := map[string]WorkflowNode{}
	var starts []WorkflowNode
	var ends []WorkflowNode

	for _, node := range schema.Nodes {
		if node.ID == "" {
			issues = append(issues, issue("missing_node_id", "node id is required", "", ""))
			continue
		}
		if _, ok := nodeByID[node.ID]; ok {
			issues = append(issues, issue("duplicate_node", "duplicate node id "+node.ID, node.ID, ""))
		}
		nodeByID[node.ID] = node
		switch node.Type {
		case NodeTypeStart:
			starts = append(starts, node)
		case NodeTypeEnd:
			ends = append(ends, node)
		case NodeTypeTransform, NodeTypeCondition, NodeTypeAction:
		default:
			issues = append(issues, issue("unknown_node_type", "unknown node type", node.ID, ""))
		}
		issues = append(issues, validateNodeConfig(node)...)
	}

	if len(starts) != 1 {
		issues = append(issues, issue("invalid_start_count", "workflow must contain exactly one start node", "", ""))
	}
	if len(ends) == 0 {
		issues = append(issues, issue("missing_end", "workflow must contain at least one end node", "", ""))
	}

	outgoing := map[string][]WorkflowEdge{}
	incoming := map[string][]WorkflowEdge{}
	conditionLabels := map[string]map[string]bool{}
	for _, edge := range schema.Edges {
		source, sourceOK := nodeByID[edge.SourceNodeID]
		if !sourceOK {
			issues = append(issues, issue("invalid_edge_source", "edge source node does not exist", "", edge.ID))
		}
		if _, ok := nodeByID[edge.TargetNodeID]; !ok {
			issues = append(issues, issue("invalid_edge_target", "edge target node does not exist", "", edge.ID))
		}
		if edge.SourceNodeID == edge.TargetNodeID && edge.SourceNodeID != "" {
			issues = append(issues, issue("self_edge", "edge cannot target its own source node", edge.SourceNodeID, edge.ID))
		}
		key := edge.SourceNodeID + "|" + edge.SourcePort + "|" + edge.TargetNodeID + "|" + edge.TargetPort
		if edge.SourceNodeID != "" {
			outgoing[edge.SourceNodeID] = append(outgoing[edge.SourceNodeID], edge)
		}
		if edge.TargetNodeID != "" {
			incoming[edge.TargetNodeID] = append(incoming[edge.TargetNodeID], edge)
		}
		if sourceOK && source.Type == NodeTypeCondition {
			if edge.Label == "" {
				issues = append(issues, issue("missing_branch_label", "condition outgoing edge must have a branch label", source.ID, edge.ID))
			}
			if conditionLabels[source.ID] == nil {
				conditionLabels[source.ID] = map[string]bool{}
			}
			if conditionLabels[source.ID][edge.Label] {
				issues = append(issues, issue("duplicate_branch_label", "condition outgoing edge has duplicate branch label "+edge.Label, source.ID, edge.ID))
			}
			conditionLabels[source.ID][edge.Label] = true
		}
		if key != "|||" {
			seen := 0
			for _, other := range schema.Edges {
				otherKey := other.SourceNodeID + "|" + other.SourcePort + "|" + other.TargetNodeID + "|" + other.TargetPort
				if otherKey == key {
					seen++
				}
			}
			if seen > 1 {
				issues = append(issues, issue("duplicate_edge", "duplicate edge between same endpoints", "", edge.ID))
			}
		}
	}

	for _, node := range schema.Nodes {
		if node.Type == NodeTypeStart && len(incoming[node.ID]) > 0 {
			issues = append(issues, issue("start_has_incoming", "start node cannot have incoming edges", node.ID, ""))
		}
		if node.Type == NodeTypeEnd && len(outgoing[node.ID]) > 0 {
			issues = append(issues, issue("end_has_outgoing", "end node cannot have outgoing edges", node.ID, ""))
		}
		if node.Type != NodeTypeEnd && len(schema.Nodes) > 0 && len(outgoing[node.ID]) == 0 {
			issues = append(issues, issue("missing_terminal_path", "non-end node must connect to a terminal path", node.ID, ""))
		}
	}

	if len(starts) == 1 {
		reachable := map[string]bool{}
		var walk func(string)
		walk = func(id string) {
			if reachable[id] {
				return
			}
			reachable[id] = true
			for _, edge := range outgoing[id] {
				walk(edge.TargetNodeID)
			}
		}
		walk(starts[0].ID)
		for _, node := range schema.Nodes {
			if !reachable[node.ID] {
				issues = append(issues, issue("unreachable_node", "node is not reachable from start", node.ID, ""))
			}
		}
	}

	issues = append(issues, cycleIssues(schema, outgoing)...)

	return ValidationResult{Valid: len(issues) == 0, Issues: dedupeIssues(issues)}
}

func validateNodeConfig(node WorkflowNode) []ValidationIssue {
	cfg := node.Config
	if cfg == nil {
		cfg = map[string]any{}
	}
	switch node.Type {
	case NodeTypeTransform:
		if _, ok := cfg["assignments"].(map[string]any); !ok {
			if _, ok := cfg["assignments"].(map[string]interface{}); !ok {
				return []ValidationIssue{issue("missing_transform_assignments", "transform node requires assignments config", node.ID, "")}
			}
		}
	case NodeTypeCondition:
		if _, ok := cfg["field"].(string); !ok {
			if _, ok := cfg["expression"].(string); !ok {
				return []ValidationIssue{issue("missing_condition_expression", "condition node requires field or expression config", node.ID, "")}
			}
		}
	case NodeTypeAction:
		if action, ok := cfg["action"].(string); !ok || action == "" {
			return []ValidationIssue{issue("missing_action", "action node requires action config", node.ID, "")}
		}
	}
	return nil
}

func cycleIssues(schema WorkflowSchema, outgoing map[string][]WorkflowEdge) []ValidationIssue {
	visiting := map[string]bool{}
	visited := map[string]bool{}
	var issues []ValidationIssue
	var dfs func(string)
	dfs = func(id string) {
		if visiting[id] {
			issues = append(issues, issue("cycle_detected", fmt.Sprintf("cycle detected at node %s", id), id, ""))
			return
		}
		if visited[id] {
			return
		}
		visiting[id] = true
		for _, edge := range outgoing[id] {
			dfs(edge.TargetNodeID)
		}
		visiting[id] = false
		visited[id] = true
	}
	for _, node := range schema.Nodes {
		dfs(node.ID)
	}
	return issues
}

func issue(code, message, nodeID, edgeID string) ValidationIssue {
	return ValidationIssue{Code: code, Message: message, Severity: IssueSeverityError, NodeID: nodeID, EdgeID: edgeID}
}

func dedupeIssues(in []ValidationIssue) []ValidationIssue {
	seen := map[string]bool{}
	out := make([]ValidationIssue, 0, len(in))
	for _, item := range in {
		key := item.Code + "|" + item.NodeID + "|" + item.EdgeID
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, item)
	}
	return out
}
