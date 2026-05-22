import type { FlowDocumentJSON, FlowNodeJSON } from '../typings';
import { WorkflowNodeType } from '../nodes';
import { ensureLLMProxyFields } from './llm-proxy';

type BackendNode = {
  id?: string;
  type?: string;
  title?: string;
  position?: { x?: number; y?: number };
  config?: Record<string, unknown>;
  meta?: Record<string, unknown>;
  data?: Record<string, unknown>;
  blocks?: BackendNode[];
  edges?: BackendEdge[];
};

type BackendEdge = {
  id?: string;
  source_node_id?: string;
  target_node_id?: string;
  sourceNodeID?: string;
  targetNodeID?: string;
  label?: string;
};

type BackendSchema = {
  nodes?: BackendNode[];
  edges?: BackendEdge[];
  globalVariable?: FlowDocumentJSON['globalVariable'];
};

const FLOWGRAM_NODE_TYPES = new Set<string>(Object.values(WorkflowNodeType));

export function toFlowDocument(schema: Record<string, unknown> | FlowDocumentJSON): FlowDocumentJSON {
  const candidate = schema as BackendSchema;
  if (isFlowDocument(candidate)) {
    return ensureLLMProxyFields({
      nodes: (candidate.nodes ?? []) as FlowDocumentJSON['nodes'],
      edges: (candidate.edges ?? []) as FlowDocumentJSON['edges'],
      globalVariable: candidate.globalVariable,
    });
  }

  return ensureLLMProxyFields({
    nodes: (candidate.nodes ?? []).map(toFlowNode),
    edges: (candidate.edges ?? []).map(toFlowEdge),
    globalVariable: candidate.globalVariable,
  });
}

export function starterFlowDocument(): FlowDocumentJSON {
  return {
    nodes: [
      flowNode({
        id: 'start_0',
        type: WorkflowNodeType.Start,
        title: 'Start',
        x: 120,
        y: 160,
        data: {
          outputs: {
            type: 'object',
            properties: {
              message: { type: 'string', default: 'Hello DeFlow' },
              flag: { type: 'boolean', default: true },
            },
          },
        },
      }),
      flowNode({
        id: 'code_0',
        type: WorkflowNodeType.Code,
        title: 'Action',
        x: 560,
        y: 160,
        data: codeData('Action'),
      }),
      flowNode({
        id: 'end_0',
        type: WorkflowNodeType.End,
        title: 'End',
        x: 1000,
        y: 160,
        data: {
          inputsValues: {
            result: { type: 'ref', content: ['code_0', 'result'] },
          },
          inputs: {
            type: 'object',
            properties: {
              result: { type: 'string' },
            },
          },
        },
      }),
    ],
    edges: [
      { sourceNodeID: 'start_0', targetNodeID: 'code_0' },
      { sourceNodeID: 'code_0', targetNodeID: 'end_0' },
    ],
  };
}

function isFlowDocument(schema: BackendSchema): boolean {
  return (schema.nodes ?? []).some((node) => Boolean(node.meta || node.data || node.blocks));
}

function toFlowNode(node: BackendNode): FlowNodeJSON {
  const type = toFlowNodeType(node.type);
  const id = node.id || `${type}_${Date.now()}`;
  return flowNode({
    id,
    type,
    title: node.title || titleFor(type),
    x: node.position?.x ?? 120,
    y: node.position?.y ?? 160,
    data: dataForNode(type, node),
  });
}

function toFlowEdge(edge: BackendEdge): FlowDocumentJSON['edges'][number] {
  return {
    sourceNodeID: edge.sourceNodeID ?? edge.source_node_id ?? '',
    targetNodeID: edge.targetNodeID ?? edge.target_node_id ?? '',
  };
}

function toFlowNodeType(type?: string): WorkflowNodeType {
  if (type && FLOWGRAM_NODE_TYPES.has(type)) {
    return type as WorkflowNodeType;
  }
  if (type === 'action' || type === 'transform') {
    return WorkflowNodeType.Code;
  }
  return WorkflowNodeType.Code;
}

function dataForNode(type: WorkflowNodeType, node: BackendNode): FlowNodeJSON['data'] {
  if (node.data) {
    return node.data as FlowNodeJSON['data'];
  }
  if (type === WorkflowNodeType.Start) {
    const fields = Array.isArray(node.config?.fields) ? node.config.fields : ['message'];
    return {
      title: node.title || titleFor(type),
      outputs: {
        type: 'object',
        properties: Object.fromEntries(fields.map((field) => [String(field), { type: 'string' }])),
      },
    };
  }
  if (type === WorkflowNodeType.End) {
    return {
      title: node.title || titleFor(type),
      inputsValues: {
        result: { type: 'ref', content: ['code_0', 'result'] },
      },
      inputs: {
        type: 'object',
        properties: {
          result: { type: 'string' },
        },
      },
    };
  }
  if (type === WorkflowNodeType.Code) {
    return codeData(node.title || titleFor(type));
  }
  return { title: node.title || titleFor(type) };
}

function flowNode(params: {
  id: string;
  type: WorkflowNodeType;
  title: string;
  x: number;
  y: number;
  data?: Record<string, unknown>;
}): FlowNodeJSON {
  return {
    id: params.id,
    type: params.type,
    meta: {
      position: {
        x: params.x,
        y: params.y,
      },
    },
    data: {
      title: params.title,
      ...(params.data ?? {}),
    },
  };
}

function codeData(title: string): FlowNodeJSON['data'] {
  return {
    title,
    inputsValues: {
      input: { type: 'ref', content: ['start_0', 'message'] },
    },
    script: {
      language: 'javascript',
      content: 'async function main({ params }) {\n  return { result: params.input };\n}',
    },
    outputs: {
      type: 'object',
      properties: {
        result: { type: 'string' },
      },
    },
  };
}

function titleFor(type: WorkflowNodeType): string {
  return type
    .split('-')
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(' ');
}
