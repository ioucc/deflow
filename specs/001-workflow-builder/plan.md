# Implementation Plan: Workflow Builder

**Branch**: `001-workflow-builder` | **Date**: 2026-05-22 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/001-workflow-builder/spec.md`

## Summary

Build a runnable workflow MVP with a visual editor, a Go HTTP backend, draft persistence, validation, synchronous execution, publish/version flow, and execution history. The requester clarified that login/authentication is out of scope for this phase; the MVP will run in a single-user local workspace with a fixed actor and no auth middleware so the main workflow loop can be exercised end to end.

The frontend will use FlowGram.AI as the workflow canvas/editor toolkit. The backend will expose JSON REST contracts with Gin, persist data in a local JSON file store for the first runnable slice, validate workflow graphs, execute a constrained DAG runtime, and return per-node traces for debugging.

## Technical Context

**Language/Version**: Go 1.24.6 for backend; TypeScript with Node.js 22.17.0 and npm 11.8.0 for frontend

**Primary Dependencies**: Backend: Gin, Go standard library JSON/file APIs, testify for tests. Frontend: React, Vite, FlowGram.AI workflow editor packages, Vitest, Playwright or browser-level smoke tests where practical.

**Storage**: Local JSON file store under `data/deflow.store.json` for workflows, versions, and runs. Use repository interfaces so a database-backed store can replace it later without changing HTTP contracts.

**Testing**: Backend `go test ./...` with unit tests for validation/execution and contract-level HTTP tests. Frontend `npm test` for transforms/components and a smoke path for create-save-run if Playwright is introduced.

**Target Platform**: Local development web application: browser frontend plus Linux backend server.

**Project Type**: Web application with separate frontend and backend projects.

**Performance Goals**: Validate workflows with up to 100 nodes and 150 edges in under 2 seconds; return completed synchronous MVP runs within 5 seconds for simple built-in nodes; keep canvas editing usable for 100-node workflows.

**Constraints**: No login/authentication in this phase; single default workspace and actor. MVP runtime must be deterministic, bounded, and server-side. No external AI/tool marketplace integration required to run the initial workflow path. Published versions are immutable snapshots.

**Scale/Scope**: First runnable slice supports visual draft editing, graph validation, built-in node execution, publish/version metadata, run history, and trace inspection. Deferred: real identity, RBAC enforcement, external tool credentials, scheduled runs, marketplace/templates, collaborative editing, and cross-workspace sharing.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

The current constitution file still contains placeholder principles and does not define enforceable gates. Planning proceeds with the following explicit project gates:

- Keep the first implementation runnable before adding platform breadth.
- Preserve a clean frontend/backend contract.
- Add tests around graph validation, execution order, branch selection, version immutability, and HTTP contracts.
- Document any deferred specification requirements.

Gate status: PASS. The only intentional scope reduction is authentication/RBAC, requested for this phase so the workflow path can run first.

## Project Structure

### Documentation (this feature)

```text
specs/001-workflow-builder/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── openapi.yaml
└── tasks.md
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── handlers.go
│   │   ├── middleware.go
│   │   └── router.go
│   ├── store/
│   │   ├── file_store.go
│   │   └── store.go
│   └── workflow/
│       ├── executor.go
│       ├── model.go
│       ├── service.go
│       └── validator.go
├── tests/
│   ├── contract/
│   └── integration/
├── go.mod
└── go.sum

frontend/
├── src/
│   ├── api/
│   ├── app/
│   ├── workflow/
│   │   ├── canvas/
│   │   ├── nodes/
│   │   ├── panels/
│   │   └── transforms/
│   └── main.tsx
├── tests/
├── package.json
├── tsconfig.json
└── vite.config.ts

data/
└── deflow.store.json
```

**Structure Decision**: Use separate `backend/` and `frontend/` roots because this feature has a browser editor and an HTTP workflow service with different build/test toolchains. Keep the backend domain split into API, store, and workflow runtime packages so the first file store can be swapped later.

## Phase 0: Research Summary

Research decisions are captured in [research.md](./research.md). All technical unknowns are resolved for planning.

## Phase 1: Design Summary

Data entities and state transitions are captured in [data-model.md](./data-model.md). HTTP contracts are captured in [contracts/openapi.yaml](./contracts/openapi.yaml). Developer run guidance is captured in [quickstart.md](./quickstart.md).

## Post-Design Constitution Check

Gate status: PASS.

- Runnable-first: PASS. Quickstart centers on create, save, validate, run, publish, and inspect history.
- Contract clarity: PASS. REST endpoints and schemas are defined in OpenAPI.
- Testability: PASS. Data model and contracts identify validation, execution, branch, trace, and version behaviors to test.
- Deferred requirements documented: PASS. Login/authentication and RBAC are explicitly deferred for this phase and represented as a fixed local actor in contracts.

## Complexity Tracking

No constitution violations require additional complexity tracking.
