import { useCallback, useEffect, useState } from 'react';

import { Button, Modal } from '@douyinfe/semi-ui';
import {
  IconActivity,
  IconCalendarClock,
  IconChevronRight,
  IconDeleteStroked,
  IconFolderOpenStroked,
  IconPlus,
} from '@douyinfe/semi-icons';

import type { WorkflowSummary } from './api/types';
import { createWorkflow, deleteWorkflow, listWorkflows } from './api/workflows';

interface HomePageProps {
  onOpen: (workflowId: string) => void;
}

function formatUpdatedAt(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }

  return date.toLocaleString();
}

function formatRelativeUpdatedAt(value?: string): string {
  if (!value) {
    return '-';
  }

  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return value;
  }

  const diffMs = Date.now() - date.getTime();
  const minute = 60 * 1000;
  const hour = 60 * minute;
  const day = 24 * hour;

  if (diffMs < minute) {
    return 'Just now';
  }
  if (diffMs < hour) {
    return `${Math.floor(diffMs / minute)}m ago`;
  }
  if (diffMs < day) {
    return `${Math.floor(diffMs / hour)}h ago`;
  }
  if (diffMs < day * 7) {
    return `${Math.floor(diffMs / day)}d ago`;
  }

  return date.toLocaleDateString();
}

function getLatestUpdatedAt(workflows: WorkflowSummary[]): string | undefined {
  return workflows
    .map((workflow) => workflow.updated_at)
    .filter(Boolean)
    .sort((left, right) => new Date(right).getTime() - new Date(left).getTime())[0];
}

export const HomePage = ({ onOpen }: HomePageProps) => {
  const [workflows, setWorkflows] = useState<WorkflowSummary[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState('Ready');
  const draftCount = workflows.filter((workflow) => workflow.status === 'draft').length;
  const latestUpdatedAt = getLatestUpdatedAt(workflows);

  const refresh = useCallback(async () => {
    setLoading(true);
    try {
      const next = await listWorkflows();
      setWorkflows(next.items);
      setMessage(next.items.length > 0 ? `${next.items.length} workflows` : 'No workflows');
      return next.items;
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Failed to load workflows');
      return [];
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const create = async () => {
    try {
      const detail = await createWorkflow(`Workflow ${workflows.length + 1}`);
      onOpen(detail.id);
    } catch (error) {
      setMessage(error instanceof Error ? error.message : 'Create failed');
    }
  };

  const confirmDelete = (workflow: WorkflowSummary) => {
    Modal.confirm({
      title: 'Delete workflow',
      content: `Delete "${workflow.name}"?`,
      okText: 'Delete',
      okType: 'danger',
      cancelText: 'Cancel',
      onOk: async () => {
        try {
          await deleteWorkflow(workflow.id);
          await refresh();
        } catch (error) {
          setMessage(error instanceof Error ? error.message : 'Delete failed');
        }
      },
    });
  };

  return (
    <main className="deflow-home">
      <header className="deflow-home-header">
        <div className="deflow-home-title">
          <span className="deflow-home-kicker">Workspace</span>
          <h1>DeFlow</h1>
          <span className="deflow-home-message">{message}</span>
        </div>
        <Button theme="solid" type="primary" icon={<IconPlus />} onClick={create}>
          New workflow
        </Button>
      </header>

      <section className="deflow-home-body">
        <div className="deflow-home-summary">
          <div className="deflow-stat">
            <span className="deflow-stat-icon">
              <IconFolderOpenStroked />
            </span>
            <div>
              <strong>{workflows.length}</strong>
              <span>Total workflows</span>
            </div>
          </div>
          <div className="deflow-stat">
            <span className="deflow-stat-icon">
              <IconActivity />
            </span>
            <div>
              <strong>{draftCount}</strong>
              <span>Drafts</span>
            </div>
          </div>
          <div className="deflow-stat">
            <span className="deflow-stat-icon">
              <IconCalendarClock />
            </span>
            <div>
              <strong>{formatRelativeUpdatedAt(latestUpdatedAt)}</strong>
              <span>Latest update</span>
            </div>
          </div>
        </div>

        <div className="deflow-workflow-panel">
          <div className="deflow-workflow-panel-header">
            <div>
              <h2>Workflows</h2>
              <span>Draft workspace</span>
            </div>
          </div>
          {loading ? (
            <div className="deflow-empty-row">Loading workflows</div>
          ) : workflows.length === 0 ? (
            <div className="deflow-empty-state">
              <span className="deflow-empty-icon">
                <IconFolderOpenStroked />
              </span>
              <strong>No workflows yet</strong>
              <Button theme="solid" type="primary" icon={<IconPlus />} onClick={create}>
                New workflow
              </Button>
            </div>
          ) : (
            workflows.map((workflow) => (
              <div
                key={workflow.id}
                role="button"
                tabIndex={0}
                className="deflow-workflow-row"
                onClick={() => onOpen(workflow.id)}
                onKeyDown={(event) => {
                  if (event.key === 'Enter' || event.key === ' ') {
                    event.preventDefault();
                    onOpen(workflow.id);
                  }
                }}
              >
                <span className="deflow-workflow-mark" />
                <span className="deflow-workflow-main">
                  <strong>{workflow.name}</strong>
                  <small>{workflow.description || workflow.id}</small>
                </span>
                <span className={`deflow-status-badge ${workflow.status}`}>{workflow.status}</span>
                <span className="deflow-workflow-time">{formatUpdatedAt(workflow.updated_at)}</span>
                <span className="deflow-row-actions">
                  <Button
                    theme="borderless"
                    type="danger"
                    icon={<IconDeleteStroked />}
                    aria-label={`Delete ${workflow.name}`}
                    title="Delete"
                    onClick={(event) => {
                      event.stopPropagation();
                      confirmDelete(workflow);
                    }}
                  />
                  <IconChevronRight className="deflow-open-indicator" />
                </span>
              </div>
            ))
          )}
        </div>
      </section>
    </main>
  );
};
