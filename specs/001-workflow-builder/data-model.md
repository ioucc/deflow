# Data Model: Workflow Builder

## Workflow

Represents a workflow container and its lifecycle metadata.

**Fields**:

- `id`: Stable workflow identifier.
- `workspace_id`: Fixed to `local` in the no-auth MVP.
- `name`: Human-readable workflow name, required, 1-120 characters.
- `description`: Optional description, up to 1,000 characters.
- `status`: `draft`, `published`, `archived`, or `disabled`.
- `latest_version_id`: Current published version when available.
- `created_by`, `updated_by`: Fixed local actor in the no-auth MVP.
- `created_at`, `updated_at`: Timestamps.

**Relationships**:

- Has one active Workflow Draft.
- Has zero or more Workflow Versions.
- Has zero or more Execution Runs.

## Workflow Draft

Editable workflow definition used by the visual editor and test runs.

**Fields**:

- `workflow_id`: Parent workflow.
- `revision`: Monotonic integer used for optimistic concurrency.
- `schema`: Workflow graph payload.
- `validation`: Latest validation result.
- `updated_by`, `updated_at`: Last edit metadata.

**Validation Rules**:

- Must contain exactly one start node and at least one end node to run.
- Every required node configuration field must be present.
- All connections must reference existing nodes and compatible ports.
- Required nodes must be reachable from the start node.
- Every path that can execute must have a terminal path.
- Cycles are rejected in the MVP.

## Workflow Schema

Serializable graph definition shared between frontend and backend.

**Fields**:

- `nodes`: Ordered list of node definitions.
- `edges`: Directed connections between node ports.
- `viewport`: Optional editor viewport state.
- `variables`: Optional workflow-level input/output declarations.

## Node

Represents a workflow step.

**Fields**:

- `id`: Stable node identifier within the workflow.
- `type`: `start`, `end`, `transform`, `condition`, or `action`.
- `title`: Display label.
- `position`: Canvas x/y position.
- `config`: Type-specific settings.
- `inputs`: Named input bindings.
- `outputs`: Named output declarations.

**Validation Rules**:

- `start` nodes define workflow input fields and have no incoming edges.
- `end` nodes define final output mappings and have no outgoing edges.
- `transform` nodes define output fields using literal values or references to prior outputs.
- `condition` nodes define a boolean expression and branch labels.
- `action` nodes use an allowed built-in action in the MVP.

## Edge

Represents a directed control/data path between two nodes.

**Fields**:

- `id`: Stable edge identifier.
- `source_node_id`, `source_port`: Source endpoint.
- `target_node_id`, `target_port`: Target endpoint.
- `label`: Optional branch label, such as `true`, `false`, or custom path.

**Validation Rules**:

- Source and target nodes must exist.
- A condition node's outgoing edges must use distinct branch labels.
- Duplicate edges between the same source port and target port are rejected.

## Workflow Version

Immutable published snapshot.

**Fields**:

- `id`: Stable version identifier.
- `workflow_id`: Parent workflow.
- `version`: Human-readable version label.
- `schema`: Frozen workflow schema.
- `changelog`: Required publication note.
- `published_by`, `published_at`: Publication metadata.
- `status`: `active` or `disabled`.

**State Transitions**:

- Draft `validated` -> Version `active` when published.
- Version `active` -> Version `disabled` when disabled.
- Version `active` -> Draft copy when restored.

## Execution Run

Represents one test or published workflow execution.

**Fields**:

- `id`: Stable run identifier.
- `workflow_id`: Workflow executed.
- `version_id`: Published version used, absent for draft test runs.
- `mode`: `draft_test` or `published`.
- `status`: `queued`, `running`, `succeeded`, `failed`, or `cancelled`.
- `input`: Run input payload.
- `output`: Final output payload when successful.
- `error`: Failure summary when failed.
- `started_by`: Fixed local actor in the no-auth MVP.
- `started_at`, `finished_at`: Timestamps.

**State Transitions**:

- `queued` -> `running`
- `running` -> `succeeded`
- `running` -> `failed`
- `running` -> `cancelled`

## Execution Trace

Per-node execution details for debugging and history.

**Fields**:

- `run_id`: Parent run.
- `node_id`, `node_title`, `node_type`: Node identity at execution time.
- `status`: `running`, `succeeded`, `failed`, or `skipped`.
- `input`: Resolved node input.
- `output`: Node output.
- `error`: Node-level failure details.
- `started_at`, `finished_at`: Timestamps.
- `branch_selected`: Branch chosen by a condition node, when relevant.

## Workflow Permission

Deferred entity for future authenticated operation.

**MVP Behavior**:

- No login or permission checks are enforced.
- Every request runs as `local-user` in workspace `local`.
- Models keep actor/workspace fields to support future authentication without reshaping persisted data.
