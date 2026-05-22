import type { ErrorResponse, WorkflowDetail, WorkflowDraft, WorkflowSummary } from './types';
import type { FlowDocumentJSON } from '../typings';

const API_BASE =
  (globalThis as typeof globalThis & { __DEFLOW_API_BASE__?: string }).__DEFLOW_API_BASE__ ??
  '';

export class ApiError extends Error {
  status: number;
  body?: ErrorResponse;

  constructor(status: number, message: string, body?: ErrorResponse) {
    super(message);
    this.status = status;
    this.body = body;
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init.headers ?? {}),
    },
  });
  const text = await response.text();
  const body = text ? JSON.parse(text) : undefined;
  if (!response.ok) {
    throw new ApiError(response.status, body?.message ?? response.statusText, body);
  }
  return body as T;
}

export function listWorkflows(): Promise<{ items: WorkflowSummary[] }> {
  return request('/api/workflows');
}

export function createWorkflow(name: string): Promise<WorkflowDetail> {
  return request('/api/workflows', {
    method: 'POST',
    body: JSON.stringify({ name }),
  });
}

export function getWorkflow(id: string): Promise<WorkflowDetail> {
  return request(`/api/workflows/${id}`);
}

export function deleteWorkflow(id: string): Promise<void> {
  return request(`/api/workflows/${id}`, {
    method: 'DELETE',
  });
}

export function saveDraft(
  workflowId: string,
  revision: number,
  schema: FlowDocumentJSON | Record<string, unknown>
): Promise<WorkflowDraft> {
  return request(`/api/workflows/${workflowId}/draft`, {
    method: 'PUT',
    body: JSON.stringify({ revision, schema }),
  });
}
