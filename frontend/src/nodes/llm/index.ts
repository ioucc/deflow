/**
 * Copyright (c) 2025 Bytedance Ltd. and/or its affiliates
 * SPDX-License-Identifier: MIT
 */

import { nanoid } from 'nanoid';

import { WorkflowNodeType } from '../constants';
import { FlowNodeRegistry } from '../../typings';
import iconLLM from '../../assets/icon-llm.jpg';

let index = 0;
export const LLMNodeRegistry: FlowNodeRegistry = {
  type: WorkflowNodeType.LLM,
  info: {
    icon: iconLLM,
    description:
      'Call the large language model and use variables and prompt words to generate responses.',
  },
  meta: {
    size: {
      width: 360,
      height: 390,
    },
  },
  onAdd() {
    return {
      id: `llm_${nanoid(5)}`,
      type: 'llm',
      data: {
        title: `LLM_${++index}`,
        inputsValues: {
          modelName: {
            type: 'constant',
            content: 'gpt-3.5-turbo',
          },
          apiKey: {
            type: 'constant',
            content: 'sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx',
          },
          useProxy: {
            type: 'constant',
            content: true,
          },
          apiHost: {
            type: 'constant',
            content: 'https://api.openai.com/v1',
          },
          temperature: {
            type: 'constant',
            content: 0.5,
          },
          systemPrompt: {
            type: 'template',
            content: '# Role\nYou are an AI assistant.\n\n# Context\n{{start_0.query}}',
          },
          prompt: {
            type: 'template',
            content: '{{start_0.query}}',
          },
        },
        inputs: {
          type: 'object',
          required: ['modelName', 'apiKey', 'useProxy', 'apiHost', 'temperature', 'prompt'],
          properties: {
            modelName: {
              type: 'string',
            },
            apiKey: {
              type: 'string',
            },
            useProxy: {
              type: 'boolean',
              title: 'Use proxy',
              description: 'Route runtime LLM calls through the DeFlow backend proxy.',
              extra: {
                formComponent: 'proxy-toggle',
              },
            },
            apiHost: {
              type: 'string',
              title: 'LLM endpoint',
              description:
                'The direct upstream endpoint. It is used when proxy is disabled; when proxy is enabled, runtime calls use the DeFlow backend proxy.',
            },
            temperature: {
              type: 'number',
            },
            systemPrompt: {
              type: 'string',
              extra: {
                formComponent: 'prompt-editor',
              },
            },
            prompt: {
              type: 'string',
              extra: {
                formComponent: 'prompt-editor',
              },
            },
          },
        },
        outputs: {
          type: 'object',
          properties: {
            result: { type: 'string' },
          },
        },
      },
    };
  },
};
