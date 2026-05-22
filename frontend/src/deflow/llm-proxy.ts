import type { IFlowValue } from '@flowgram.ai/form-materials';

import { WorkflowNodeType } from '../nodes/constants';
import type { FlowDocumentJSON, FlowNodeJSON } from '../typings';

const LLM_PROXY_PATH = '/api/llm';
const DEFAULT_LLM_API_HOST = 'https://api.openai.com/v1';
const USE_PROXY_FIELD = {
  type: 'boolean',
  title: 'Use proxy',
  description: 'Route runtime LLM calls through the DeFlow backend proxy.',
  extra: {
    formComponent: 'proxy-toggle',
  },
};
const API_HOST_FIELD = {
  type: 'string',
  title: 'LLM endpoint',
  description:
    'The direct upstream endpoint. It is used when proxy is disabled; when proxy is enabled, runtime calls use the DeFlow backend proxy.',
};

export function getLLMProxyApiHost(): string {
  const origin = globalThis.location?.origin;
  return origin ? new URL(LLM_PROXY_PATH, origin).toString() : LLM_PROXY_PATH;
}

export function applyLLMProxySettings(schema: FlowDocumentJSON): FlowDocumentJSON {
  return {
    ...schema,
    nodes: schema.nodes.map((node) => mapNodeTree(node, applyNodeProxySettings)),
  };
}

export function ensureLLMProxyFields(schema: FlowDocumentJSON): FlowDocumentJSON {
  return {
    ...schema,
    nodes: schema.nodes.map((node) => mapNodeTree(node, ensureNodeProxyFields)),
  };
}

function mapNodeTree(
  node: FlowNodeJSON,
  mapper: (node: FlowNodeJSON) => FlowNodeJSON
): FlowNodeJSON {
  const mappedNode = mapper(node);
  const blocks = mappedNode.blocks as FlowNodeJSON[] | undefined;
  if (!blocks?.length) {
    return mappedNode;
  }
  return {
    ...mappedNode,
    blocks: blocks.map((block) => mapNodeTree(block, mapper)),
  };
}

function applyNodeProxySettings(node: FlowNodeJSON): FlowNodeJSON {
  if (node.type !== WorkflowNodeType.LLM || !isProxyEnabled(node.data.inputsValues?.useProxy)) {
    return node;
  }

  return {
    ...node,
    data: {
      ...node.data,
      inputsValues: {
        ...node.data.inputsValues,
        apiHost: {
          ...(node.data.inputsValues?.apiHost ?? { type: 'constant' }),
          type: 'constant',
          content: getLLMProxyApiHost(),
        },
      },
    },
  };
}

function ensureNodeProxyFields(node: FlowNodeJSON): FlowNodeJSON {
  if (node.type !== WorkflowNodeType.LLM) {
    return node;
  }

  const inputs = node.data.inputs ?? { type: 'object' };
  const required = Array.from(new Set([...(inputs.required ?? []), 'useProxy']));
  const properties = {
    ...(inputs.properties ?? {}),
    useProxy: {
      ...USE_PROXY_FIELD,
      ...(inputs.properties?.useProxy ?? {}),
      extra: {
        ...USE_PROXY_FIELD.extra,
        ...(inputs.properties?.useProxy?.extra ?? {}),
      },
    },
    apiHost: {
      ...API_HOST_FIELD,
      ...(inputs.properties?.apiHost ?? {}),
    },
  };
  const inputsValues = node.data.inputsValues ?? {};

  return {
    ...node,
    data: {
      ...node.data,
      inputs: {
        ...inputs,
        required,
        properties,
      },
      inputsValues: {
        ...inputsValues,
        useProxy: inputsValues.useProxy ?? {
          type: 'constant',
          content: true,
        },
        apiHost: normalizeApiHostValue(inputsValues.apiHost),
      },
    },
  };
}

function normalizeApiHostValue(value?: IFlowValue): IFlowValue {
  if (!value) {
    return {
      type: 'constant',
      content: DEFAULT_LLM_API_HOST,
    };
  }
  if (value.type === 'constant' && typeof value.content === 'string' && isProxyApiHost(value.content)) {
    return {
      ...value,
      content: DEFAULT_LLM_API_HOST,
    };
  }
  return value;
}

function isProxyApiHost(value: string): boolean {
  if (value === LLM_PROXY_PATH) {
    return true;
  }
  try {
    return new URL(value).pathname === LLM_PROXY_PATH;
  } catch {
    return false;
  }
}

function isProxyEnabled(value?: IFlowValue): boolean {
  return value?.type === 'constant' && value.content === true;
}
