import type { FlowDocumentJSON } from '../typings';

export interface WorkflowSummary {
  id: string;
  name: string;
  description?: string;
  status: 'draft' | 'archived' | 'disabled';
  updated_at: string;
}

export interface WorkflowDetail extends WorkflowSummary {
  workspace_id: string;
  draft: WorkflowDraft;
  created_at: string;
}

export interface WorkflowDraft {
  workflow_id: string;
  revision: number;
  schema: FlowDocumentJSON | Record<string, unknown>;
  validation?: {
    valid: boolean;
    issues: Array<Record<string, unknown>>;
  };
  updated_at: string;
}

export interface ErrorResponse {
  code: string;
  message: string;
  details?: Record<string, unknown>;
}
