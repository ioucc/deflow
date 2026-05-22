# Tasks: Workflow Builder

**Input**: Design documents from `/specs/001-workflow-builder/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/openapi.yaml, quickstart.md

**Tests**: Included because the implementation plan requires tests for graph validation, execution order, branch selection, version immutability, and HTTP contracts.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1, US2, US3, US4)
- Include exact file paths in descriptions

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Create the backend/frontend skeleton and shared developer configuration.

- [X] T001 Create backend directory structure in backend/cmd/server, backend/internal/api, backend/internal/store, backend/internal/workflow, backend/tests/contract, and backend/tests/integration
- [X] T002 Initialize backend Go module with Gin and testify dependencies in backend/go.mod
- [X] T003 Create backend server entrypoint with configurable HTTP_ADDR and data path in backend/cmd/server/main.go
- [X] T004 Create frontend directory structure in frontend/src/api, frontend/src/app, frontend/src/workflow/canvas, frontend/src/workflow/nodes, frontend/src/workflow/panels, frontend/src/workflow/transforms, and frontend/tests
- [X] T005 Initialize frontend React/Vite/TypeScript project with FlowGram.AI dependencies in frontend/package.json, frontend/tsconfig.json, and frontend/vite.config.ts
- [X] T006 Create shared ignore patterns for Go, Node, local data, logs, and environment files in .gitignore
- [X] T007 Copy OpenAPI contract reference into backend/tests/contract/openapi.yaml from specs/001-workflow-builder/contracts/openapi.yaml

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core domain types, storage, routing, and test helpers that all user stories depend on.

**CRITICAL**: No user story work can begin until this phase is complete.

- [X] T008 Define workflow domain models for Workflow, WorkflowDraft, WorkflowSchema, Node, Edge, WorkflowVersion, ExecutionRun, ExecutionTrace, ValidationResult, and ErrorResponse in backend/internal/workflow/model.go
- [X] T009 Define store interfaces for workflows, drafts, versions, and runs in backend/internal/store/store.go
- [X] T010 Implement local JSON file store with optimistic revision checks in backend/internal/store/file_store.go
- [X] T011 [P] Add store unit tests for create, save, reload, revision conflict, version persistence, and run persistence in backend/internal/store/file_store_test.go
- [X] T012 Create workflow service shell with fixed local actor/workspace constants and service constructor in backend/internal/workflow/service.go
- [X] T013 Create Gin router, health endpoint, JSON error response helper, and no-auth local actor middleware in backend/internal/api/router.go, backend/internal/api/handlers.go, and backend/internal/api/middleware.go
- [X] T014 [P] Add backend test helpers for temporary stores, sample schemas, and HTTP router setup in backend/internal/workflow/testhelpers_test.go and backend/tests/integration/testhelpers_test.go
- [X] T015 [P] Add frontend API client foundation for JSON requests and error handling in frontend/src/api/client.ts
- [X] T016 [P] Add frontend workflow API type definitions matching contracts/openapi.yaml in frontend/src/api/types.ts

**Checkpoint**: Backend and frontend skeletons compile, local store can persist and reload data, and all stories have shared models/routes available.

---

## Phase 3: User Story 1 - Design a Workflow Visually (Priority: P1) MVP

**Goal**: Users can create a workflow, edit a visual draft, save it, reopen it, and see validation issues for invalid graphs.

**Independent Test**: Create a workflow with start, transform/action, condition, and end nodes; save the draft; reload it; confirm layout, nodes, edges, and configuration persist; validate invalid drafts and see node-specific issues.

### Tests for User Story 1

- [X] T017 [P] [US1] Add validator unit tests for missing start/end, invalid edges, unreachable nodes, cycles, duplicate condition branches, and missing required config in backend/internal/workflow/validator_test.go
- [X] T018 [P] [US1] Add HTTP contract tests for POST /api/workflows, GET /api/workflows, GET /api/workflows/{workflow_id}, PUT /api/workflows/{workflow_id}/draft, POST /api/workflows/{workflow_id}/validate, and DELETE /api/workflows/{workflow_id} in backend/tests/contract/workflow_draft_contract_test.go
- [X] T019 [P] [US1] Add frontend transform tests for FlowGram canvas data to WorkflowSchema and back in frontend/tests/workflow-schema-transform.test.ts

### Implementation for User Story 1

- [X] T020 [US1] Implement graph validator for start/end requirements, edge existence, reachability, acyclic DAG checks, branch labels, and required node config in backend/internal/workflow/validator.go
- [X] T021 [US1] Implement workflow create, list, get, archive, save draft, and validate service methods in backend/internal/workflow/service.go
- [X] T022 [US1] Implement workflow draft HTTP handlers and route bindings in backend/internal/api/handlers.go and backend/internal/api/router.go
- [X] T023 [US1] Implement sample node catalog with start, end, transform, condition, and action metadata in frontend/src/workflow/nodes/catalog.ts
- [X] T024 [US1] Implement WorkflowSchema <-> FlowGram document transform helpers in frontend/src/workflow/transforms/schema.ts
- [X] T025 [US1] Implement workflow API methods for list, create, get, save draft, validate, and archive in frontend/src/api/workflows.ts
- [X] T026 [US1] Implement main workflow editor shell with list/create/open/save/validate flows in frontend/src/app/App.tsx and frontend/src/main.tsx
- [X] T027 [US1] Implement FlowGram canvas integration with node palette, draggable nodes, connections, and persisted positions in frontend/src/workflow/canvas/WorkflowCanvas.tsx
- [X] T028 [US1] Implement node configuration panel and validation issue display in frontend/src/workflow/panels/NodeConfigPanel.tsx and frontend/src/workflow/panels/ValidationPanel.tsx
- [X] T029 [US1] Add US1 integration test for create-save-reopen-validate workflow in backend/tests/integration/workflow_draft_integration_test.go

**Checkpoint**: User Story 1 is independently usable as the MVP authoring loop.

---

## Phase 4: User Story 2 - Test and Debug a Workflow (Priority: P2)

**Goal**: Designers can run a valid draft with sample input and inspect output, selected branches, skipped branches, node statuses, and errors.

**Independent Test**: Run a saved draft with sample input and confirm the response includes final output plus per-node trace details; run a failing draft path and confirm the failing node and error are visible.

### Tests for User Story 2

- [X] T030 [P] [US2] Add executor unit tests for topological execution, input references, transform output, action output, condition true/false branch selection, skipped traces, and node failures in backend/internal/workflow/executor_test.go
- [X] T031 [P] [US2] Add HTTP contract test for POST /api/workflows/{workflow_id}/runs/test and GET /api/runs/{run_id} in backend/tests/contract/workflow_test_run_contract_test.go

### Implementation for User Story 2

- [X] T032 [US2] Implement deterministic DAG executor for start, transform, condition, action, and end nodes with trace collection in backend/internal/workflow/executor.go
- [X] T033 [US2] Implement draft test run service method with validation, run persistence, final output, skipped traces, and failure capture in backend/internal/workflow/service.go
- [X] T034 [US2] Implement draft test run and run detail HTTP handlers/routes in backend/internal/api/handlers.go and backend/internal/api/router.go
- [X] T035 [US2] Implement frontend run API methods for draft test runs and run detail lookup in frontend/src/api/runs.ts
- [X] T036 [US2] Implement run input panel, run button, output panel, and trace inspector in frontend/src/workflow/panels/RunPanel.tsx and frontend/src/workflow/panels/TracePanel.tsx
- [X] T037 [US2] Add US2 integration test for draft test run success, selected condition branch, skipped branch traces, and failing node trace in backend/tests/integration/workflow_test_run_integration_test.go

**Checkpoint**: User Story 2 can be validated independently on top of a saved workflow draft.

---

## Phase 5: User Story 3 - Publish and Version Workflows (Priority: P3)

**Goal**: Owners can publish immutable workflow versions, keep editing drafts separately, list version history, and restore a version into a draft.

**Independent Test**: Publish a draft, edit the draft, confirm the published version schema is unchanged, list versions, and restore the version as a new draft revision.

### Tests for User Story 3

- [X] T038 [P] [US3] Add service tests for publish validation, immutable version snapshots, draft edits after publish, version listing, and restore-as-draft in backend/internal/workflow/versioning_test.go
- [X] T039 [P] [US3] Add HTTP contract tests for POST /api/workflows/{workflow_id}/publish, GET /api/workflows/{workflow_id}/versions, and POST /api/workflows/{workflow_id}/versions/{version_id}/restore in backend/tests/contract/workflow_version_contract_test.go

### Implementation for User Story 3

- [X] T040 [US3] Implement publish, list versions, and restore version service methods in backend/internal/workflow/service.go
- [X] T041 [US3] Implement publish, list versions, and restore HTTP handlers/routes in backend/internal/api/handlers.go and backend/internal/api/router.go
- [X] T042 [US3] Implement frontend version API methods in frontend/src/api/versions.ts
- [X] T043 [US3] Implement publish dialog, version history panel, and restore action in frontend/src/workflow/panels/PublishPanel.tsx and frontend/src/workflow/panels/VersionHistoryPanel.tsx
- [X] T044 [US3] Add US3 integration test for publish, edit draft, verify immutable version, and restore in backend/tests/integration/workflow_version_integration_test.go

**Checkpoint**: Published versions are stable snapshots and draft edits no longer affect published behavior.

---

## Phase 6: User Story 4 - Run and Monitor Published Workflows (Priority: P4)

**Goal**: Consumers/operators can run a published version and inspect workflow execution history with version, input, output, status, and failure details.

**Independent Test**: Start a published workflow run with input, list run history, open the run detail, and identify output or the failing node/error reason.

### Tests for User Story 4

- [X] T045 [P] [US4] Add HTTP contract tests for POST /api/workflows/{workflow_id}/runs, GET /api/workflows/{workflow_id}/runs, and GET /api/runs/{run_id} in backend/tests/contract/published_run_contract_test.go
- [X] T046 [P] [US4] Add service tests for published version run selection, run history ordering, version immutability during run, and failed run history in backend/internal/workflow/published_runs_test.go

### Implementation for User Story 4

- [X] T047 [US4] Implement published workflow run and run history service methods in backend/internal/workflow/service.go
- [X] T048 [US4] Implement published run, list runs, and run detail HTTP handlers/routes in backend/internal/api/handlers.go and backend/internal/api/router.go
- [X] T049 [US4] Implement frontend published run and history API methods in frontend/src/api/runs.ts
- [X] T050 [US4] Implement run history panel and published run controls in frontend/src/workflow/panels/RunHistoryPanel.tsx and frontend/src/workflow/panels/RunPanel.tsx
- [X] T051 [US4] Add US4 integration test for published run success, failed run diagnostics, and history lookup in backend/tests/integration/published_run_integration_test.go

**Checkpoint**: Published workflows can be run and monitored independently of the draft editor.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Validate the complete local workflow loop and tighten documentation, errors, and maintainability.

- [X] T052 [P] Add user-facing backend error code documentation and examples in specs/001-workflow-builder/quickstart.md
- [X] T053 [P] Add frontend empty, loading, error, and conflict states in frontend/src/app/App.tsx and frontend/src/workflow/panels/ValidationPanel.tsx
- [X] T054 Add optimistic concurrency conflict UI for draft save failures in frontend/src/api/workflows.ts and frontend/src/app/App.tsx
- [X] T055 Add structured request logging and panic recovery middleware in backend/internal/api/middleware.go
- [X] T056 Add local sample workflow fixture for quickstart validation in backend/tests/fixtures/hello_workflow.json
- [X] T057 Run backend validation with go test ./... from backend/ and fix any failures in backend/
- [X] T058 Run frontend validation with npm test and npm run build from frontend/ and fix any failures in frontend/
- [X] T059 Run quickstart smoke path against local backend/frontend and document any deviations in specs/001-workflow-builder/quickstart.md

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies; start immediately.
- **Foundational (Phase 2)**: Depends on Setup completion; blocks all user stories.
- **User Story 1 (Phase 3)**: Depends on Foundational completion; MVP scope.
- **User Story 2 (Phase 4)**: Depends on US1 because it requires saved drafts and validation.
- **User Story 3 (Phase 5)**: Depends on US1 because it publishes validated drafts.
- **User Story 4 (Phase 6)**: Depends on US2 and US3 because it runs published versions and reuses execution history.
- **Polish (Phase 7)**: Depends on completed target stories.

### User Story Dependencies

- **US1 Design a Workflow Visually**: Independent MVP after foundation.
- **US2 Test and Debug a Workflow**: Requires US1 draft save/validate endpoints.
- **US3 Publish and Version Workflows**: Requires US1 draft save/validate endpoints.
- **US4 Run and Monitor Published Workflows**: Requires US2 executor/history and US3 published versions.

### Within Each User Story

- Tests first, and they should fail before implementation.
- Backend domain/service before HTTP handlers.
- HTTP handlers before frontend API integration.
- Frontend API integration before UI panels.
- Integration tests after the vertical slice is implemented.

### Parallel Opportunities

- T011, T014, T015, and T016 can run in parallel once T008-T010 establish model/store direction.
- US1 tests T017, T018, and T019 can run in parallel.
- US2 tests T030 and T031 can run in parallel.
- US3 tests T038 and T039 can run in parallel.
- US4 tests T045 and T046 can run in parallel.
- Polish tasks T052 and T053 can run in parallel after story work is complete.

---

## Parallel Example: User Story 1

```bash
Task: "T017 [P] [US1] Add validator unit tests in backend/internal/workflow/validator_test.go"
Task: "T018 [P] [US1] Add HTTP contract tests in backend/tests/contract/workflow_draft_contract_test.go"
Task: "T019 [P] [US1] Add frontend transform tests in frontend/tests/workflow-schema-transform.test.ts"
```

---

## Parallel Example: User Story 2

```bash
Task: "T030 [P] [US2] Add executor unit tests in backend/internal/workflow/executor_test.go"
Task: "T031 [P] [US2] Add HTTP contract test in backend/tests/contract/workflow_test_run_contract_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. Stop and validate create, save, reopen, and validate draft workflows.

### Runnable Workflow Slice

1. Complete US1 for visual authoring and draft persistence.
2. Complete US2 for draft execution and trace inspection.
3. Validate the quickstart path through draft test runs before adding publishing.

### Full Local Workflow Loop

1. Complete US3 for immutable versions.
2. Complete US4 for published runs and history.
3. Run backend tests, frontend tests/build, and quickstart smoke validation.

## Notes

- Authentication and login are intentionally out of scope for this implementation pass.
- Use fixed actor `local-user` and workspace `local` until a future authentication feature is planned.
- Keep backend execution deterministic and bounded; do not add loops, schedules, external tool credentials, or AI provider integrations in this task set.
- Mark each task as `[X]` in this file as soon as it is completed during `/speckit-implement`.
