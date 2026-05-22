# Quickstart: Workflow Builder

This guide describes the expected local development flow after implementation.

## 1. Start the Backend

```sh
cd backend
go mod tidy
go run ./cmd/server
```

Expected backend address:

```text
http://localhost:8080
```

Health check:

```sh
curl -fsS http://localhost:8080/healthz
```

## 2. Start the Frontend

```sh
cd frontend
npm install
npm run dev
```

Expected frontend address:

```text
http://localhost:3000
```

The frontend talks to the backend at `http://localhost:8080` during local development.

## 3. Create and Save a Workflow

1. Open the frontend.
2. Create a new workflow named `Hello Workflow`.
3. Add a start node, transform/action node, condition node, and end node.
4. Save the draft.
5. Reopen the workflow and confirm layout and node config persisted.

## 4. Validate and Test Run

Use the UI validation button, or call the backend directly:

```sh
curl -fsS -X POST http://localhost:8080/api/workflows/{workflow_id}/validate
```

Run the draft:

```sh
curl -fsS -X POST http://localhost:8080/api/workflows/{workflow_id}/runs/test \
  -H 'Content-Type: application/json' \
  -d '{"input":{"message":"hello","flag":true}}'
```

Expected result:

- Run status is `succeeded` for a valid graph.
- Final output is returned.
- Trace includes every executed node.
- Skipped branch nodes are distinguishable when conditions route around them.

## 5. Publish and Run a Version

```sh
curl -fsS -X POST http://localhost:8080/api/workflows/{workflow_id}/publish \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1","changelog":"first runnable workflow"}'
```

Run the published version:

```sh
curl -fsS -X POST http://localhost:8080/api/workflows/{workflow_id}/runs \
  -H 'Content-Type: application/json' \
  -d '{"version_id":"{version_id}","input":{"message":"hello","flag":true}}'
```

Inspect history:

```sh
curl -fsS http://localhost:8080/api/workflows/{workflow_id}/runs
curl -fsS http://localhost:8080/api/runs/{run_id}
```

## 6. MVP Scope Notes

- Login and authentication are intentionally absent in this phase.
- All requests are treated as actor `local-user` in workspace `local`.
- External tool and AI integrations are not required to prove the workflow loop.
- The acceptance target is a saved workflow that can validate, run, publish, and expose trace/history locally.

## 7. Error Codes

- `bad_request`: The JSON body is malformed or required request fields are missing.
- `invalid_request`: The request is syntactically valid but violates a field rule, such as a missing workflow name.
- `revision_conflict`: The draft was saved with an older revision than the current stored draft. Reload the workflow and retry.
- `not_found`: The workflow, version, or run does not exist or has been archived.
- `execution_failed`: A workflow node failed during execution. Inspect the run trace to find the failing node.
- `node_failed`: A specific node failed and its trace contains the node-level error message.
- Validation failures return HTTP 422 with `valid: false` and an `issues` array instead of an error code.
