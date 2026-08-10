import http from './http';

export type AiOption = {
  value: string;
  label: string;
  description: string;
  available: boolean;
  hint?: string;
  buildTag?: string;
};

export type AiModelRow = {
  id: string;
  name: string;
  modelId: string;
  protocol: 'openai' | 'anthropic';
  baseUrl?: string;
  apiKey?: string;
  role: string;
  enabled: boolean;
  isDefault: boolean;
  sortOrder: number;
  remark?: string;
};

export type AiPreference = {
  selectionMode: 'auto' | 'fixed';
  fixedModelId?: string;
};

export type AiStatus = {
  enabled: boolean;
  ready: boolean;
  impl: string;
  implLabel: string;
  implementations: AiOption[];
  protocols: AiOption[];
  preference?: AiPreference;
  models: AiModelRow[];
  resolved?: {
    modelId: string;
    modelName: string;
    protocol: string;
    protocolLabel: string;
    selection: string;
  };
};

export const getAiStatus = () => http.get('/tool/gen/ai/status');

export const listAiModels = () => http.get('/tool/gen/ai/models');

export const getAiPreference = () => http.get('/tool/gen/ai/preference');

export const saveAiPreference = (data: AiPreference) => http.put('/tool/gen/ai/preference', data);

export const addAiModel = (data: Partial<AiModelRow>) => http.post('/tool/gen/ai/models', data);

export const updateAiModel = (data: Partial<AiModelRow>) => http.put('/tool/gen/ai/models', data);

export const deleteAiModels = (ids: string) => http.delete(`/tool/gen/ai/models/${ids}`);

export const testAiModelConnection = (data: Partial<AiModelRow>) =>
  http.post('/tool/gen/ai/models/testConnection', data, { timeout: 120000 });

export type AiColumnCommentBody = {
  tableName: string;
  tableComment?: string;
  mode: 'comment' | 'translate';
  targetLang?: 'zh' | 'en';
  columns: Array<{
    columnId: string;
    columnName: string;
    columnType?: string;
    columnComment?: string;
    javaField?: string;
  }>;
};

export const aiColumnComments = (data: AiColumnCommentBody) =>
  http.post('/tool/gen/ai/columnComments', data, { timeout: 120000 });

export type AiBatchChatMessage = {
  role: 'user' | 'assistant';
  content: string;
};

export type AiBatchChatBody = {
  tableIds: string[];
  messages: AiBatchChatMessage[];
};

export const aiBatchChat = (data: AiBatchChatBody) =>
  http.post('/tool/gen/ai/batchChat', data, { timeout: 180000 });
