# FlowGram Frontend Integration Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Connect the replaced FlowGram frontend to the existing Go workflow backend for the first useful create/open/save loop.

**Architecture:** Keep the FlowGram editor as the source of truth for canvas JSON in the browser. Make the backend preserve unknown schema fields so FlowGram-native `nodes`, `edges`, `meta`, `data`, `blocks`, and `globalVariable` survive save and reopen while the existing simplified workflow runtime remains available for older schemas.

**Tech Stack:** Go/Gin backend, local JSON store, React 18, Rsbuild, FlowGram free-layout editor, Semi UI.

---

### Task 1: Preserve FlowGram Schema JSON

**Files:**
- Modify: `backend/internal/workflow/model.go`
- Test: `backend/internal/workflow/schema_json_test.go`

**Steps:**
1. Add a failing Go test that unmarshals a FlowGram-like schema with `meta`, `data`, `blocks`, camel-case edge endpoints, and `globalVariable`, then marshals it back and asserts those fields remain.
2. Implement custom JSON preservation on workflow schema/node/edge models using extension maps for unknown keys.
3. Run `GOCACHE=/tmp/go-build go test ./internal/workflow -run TestWorkflowSchemaPreservesFlowGramJSON -count=1`.

### Task 2: Add Frontend API and Schema Adapter

**Files:**
- Create: `frontend/src/api/workflows.ts`
- Create: `frontend/src/api/types.ts`
- Create: `frontend/src/deflow/schema-adapter.ts`
- Test: type-check with `npm run ts-check`

**Steps:**
1. Define backend response/request types for list/create/get/save.
2. Convert backend starter schemas into FlowGram document JSON.
3. Keep FlowGram-native schemas unchanged.

### Task 3: Wire Editor Shell

**Files:**
- Modify: `frontend/src/editor.tsx`
- Modify: `frontend/src/services/custom-service.ts`
- Modify: `frontend/src/components/tools/index.tsx`
- Modify: `frontend/src/components/tools/save.tsx`
- Modify: `frontend/src/hooks/use-editor-props.tsx`

**Steps:**
1. Add a compact app shell with workflow list, create/open, current title, save status, and FlowGram editor area.
2. Load selected workflow into `FreeLayoutEditorProvider` through a changing React key.
3. Make Save validate forms, call backend `PUT /api/workflows/:id/draft`, and update revision.

### Task 4: Update Local Commands

**Files:**
- Modify: `Makefile`

**Steps:**
1. Replace Vite dev command with `npm run dev -- --host 0.0.0.0 --port "$(FRONTEND_PORT)"`.
2. Keep strict process checks so stale port occupants do not count as healthy.
3. Verify with `make restart`, `make status`, and HTTP health checks.

### Task 5: Verification

**Commands:**
- `GOCACHE=/tmp/go-build go test ./...` in `backend/`
- `npm run ts-check` in `frontend/`
- `npm run build:prod` in `frontend/`
- `make restart`
- Create a workflow through API/UI and confirm schema contains visible nodes.
