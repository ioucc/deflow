import { createWorkflowPath, parseAppRoute } from './app-routing';
import { deleteWorkflow } from './api/workflows';

const homeRoute = parseAppRoute('/');
if (homeRoute.name !== 'home') {
  throw new Error('Root path should render the workflow homepage');
}

const workflowRoute = parseAppRoute('/workflows/wf_123');
if (workflowRoute.name !== 'workflow' || workflowRoute.workflowId !== 'wf_123') {
  throw new Error('Workflow paths should expose the workflow id');
}

if (createWorkflowPath('wf_123') !== '/workflows/wf_123') {
  throw new Error('Workflow paths should be generated consistently');
}

void deleteWorkflow;
