/**
 * Copyright (c) 2025 Bytedance Ltd. and/or its affiliates
 * SPDX-License-Identifier: MIT
 */

import { useCallback, useEffect, useMemo, useState } from 'react';

import { Button } from '@douyinfe/semi-ui';
import { IconArrowLeft } from '@douyinfe/semi-icons';
import { DockedPanelLayer } from '@flowgram.ai/panel-manager-plugin';
import { EditorRenderer, FreeLayoutEditorProvider } from '@flowgram.ai/free-layout-editor';

import '@flowgram.ai/free-layout-editor/index.css';
import './styles/index.css';
import { nodeRegistries } from './nodes';
import { useEditorProps } from './hooks';
import type { FlowDocumentJSON } from './typings';
import type { WorkflowDetail } from './api/types';
import { getWorkflow, saveDraft } from './api/workflows';
import { starterFlowDocument, toFlowDocument } from './deflow/schema-adapter';
import { WorkflowContext } from './deflow/workflow-context';

interface EditorProps {
  workflowId: string;
  onBack: () => void;
}

export const Editor = ({ workflowId, onBack }: EditorProps) => {
  const [current, setCurrent] = useState<WorkflowDetail>();
  const [revision, setRevision] = useState(0);
  const [document, setDocument] = useState<FlowDocumentJSON>(() => starterFlowDocument());
  const [editorKey, setEditorKey] = useState('starter');
  const [message, setMessage] = useState('Loading');
  const [saving, setSaving] = useState(false);
  const editorProps = useEditorProps(document, nodeRegistries);

  useEffect(() => {
    void (async () => {
      try {
        setMessage('Loading');
        const detail = await getWorkflow(workflowId);
        setCurrent(detail);
        setRevision(detail.draft.revision);
        setDocument(toFlowDocument(detail.draft.schema));
        setEditorKey(`${detail.id}:${Date.now()}`);
        setMessage(`Opened ${detail.name}`);
      } catch (error) {
        setCurrent(undefined);
        setDocument(starterFlowDocument());
        setEditorKey(`${workflowId}:error:${Date.now()}`);
        setMessage(error instanceof Error ? error.message : 'Failed to load workflow');
      }
    })();
  }, [workflowId]);

  const save = useCallback(
    async (schema: Record<string, unknown>) => {
      if (!current) {
        setMessage('Open a workflow before saving');
        return;
      }
      setSaving(true);
      try {
        const draft = await saveDraft(current.id, revision, schema);
        setRevision(draft.revision);
        setCurrent((previous) => (previous ? { ...previous, draft, updated_at: draft.updated_at } : previous));
        setMessage('Saved');
      } catch (error) {
        setMessage(error instanceof Error ? error.message : 'Save failed');
      } finally {
        setSaving(false);
      }
    },
    [current, revision]
  );

  const workflowContextValue = useMemo(
    () => ({
      current,
      saving,
      onSave: save,
    }),
    [current, save, saving]
  );

  return (
    <WorkflowContext.Provider value={workflowContextValue}>
      <div className="deflow-app">
        <section className="deflow-workspace">
          <header className="deflow-header">
            <div className="deflow-header-title">
              <Button
                theme="borderless"
                icon={<IconArrowLeft />}
                aria-label="Back to workflows"
                title="Back"
                onClick={onBack}
              />
              <strong>{current?.name ?? 'DeFlow'}</strong>
            </div>
            <span>{message}</span>
          </header>
          <div className="doc-free-feature-overview deflow-editor-host">
            <FreeLayoutEditorProvider key={editorKey} {...editorProps}>
              <div className="demo-container">
                <DockedPanelLayer>
                  <EditorRenderer className="demo-editor" />
                </DockedPanelLayer>
              </div>
            </FreeLayoutEditorProvider>
          </div>
        </section>
      </div>
    </WorkflowContext.Provider>
  );
};
