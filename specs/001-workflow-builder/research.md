# Research: Workflow Builder

## Decision: Use FlowGram.AI as the Frontend Editor Toolkit

**Rationale**: FlowGram.AI is designed as a composable workflow development framework and toolkit. It provides the pieces needed for this feature's editor surface: free-layout canvas, node configuration forms, variable/data-flow support, and ready-made workflow materials. It is not a complete workflow platform, so the backend, persistence, validation policy, and execution semantics remain in this project.

**Alternatives considered**:

- Build a canvas from low-level drawing primitives: rejected because it would spend the first phase on editor infrastructure instead of running workflows.
- Copy Coze Studio frontend packages: rejected because the reference implementation is a large monorepo with many platform dependencies beyond this MVP.

## Decision: Use Gin for the Backend HTTP Surface

**Rationale**: The requester specified Go Gin. Gin is a good fit for a small JSON REST service with clear routes for workflow drafts, validation, publishing, runs, and history.

**Alternatives considered**:

- Standard `net/http` only: rejected because Gin reduces routing and request binding boilerplate for the initial API.
- Import Coze Studio backend workflow domain wholesale: rejected because it brings many dependencies and platform assumptions. The MVP should implement a small, compatible shape first.

## Decision: Defer Login and Role-Based Auth in This Phase

**Rationale**: The requester clarified that authentication should not be implemented first. The plan therefore uses a single local workspace and a fixed actor value, while keeping ownership and actor fields in the data model so authentication can be added later without contract churn.

**Alternatives considered**:

- Implement full login/RBAC now: rejected because it delays the core workflow path.
- Remove actor/workspace fields entirely: rejected because published versions and run history need stable metadata, and later auth should have a natural place to attach.

## Decision: Persist MVP Data in a Local JSON File Store

**Rationale**: The first milestone should run locally with minimal infrastructure. A file store is enough to save drafts, versions, and runs, and a store interface keeps future database migration straightforward.

**Alternatives considered**:

- In-memory store only: rejected because save/reopen and history would disappear on restart.
- SQLite or PostgreSQL immediately: rejected for the first slice because the user asked to prioritize running the workflow over platform setup.

## Decision: Implement a Server-Side DAG Executor

**Rationale**: The backend should be the source of truth for validation and execution. The first executor will support bounded directed acyclic workflows with start, end, transform, condition, and built-in action nodes. Each run records per-node trace details.

**Alternatives considered**:

- Execute workflows entirely in the browser: rejected because published runs and history need server-side consistency.
- Implement loops/subworkflows immediately: deferred because the first runnable path can prove authoring, validation, execution, and trace inspection without unbounded runtime complexity.

## Decision: Use OpenAPI as the Contract Artifact

**Rationale**: The project exposes HTTP endpoints to the frontend and future callers. OpenAPI makes the request/response shapes reviewable before implementation and gives contract tests a stable target.

**Alternatives considered**:

- Prose-only API documentation: rejected because it is harder to test and easier to drift.
- Generate contracts from implementation first: rejected because Spec Kit planning should define the contract before tasks.
