import { createContext, useContext } from 'react';
import type { WorkflowSummary } from '../api/types';

export interface WorkflowContextValue {
  current?: WorkflowSummary;
  saving: boolean;
  onSave: (schema: Record<string, unknown>) => Promise<void>;
}

export const WorkflowContext = createContext<WorkflowContextValue>({
  saving: false,
  onSave: async () => undefined,
});

export function useWorkflowContext() {
  return useContext(WorkflowContext);
}
