import http from './http';

export type TemplateSetRow = {
  id: string;
  code: string;
  name: string;
  description?: string;
  isBuiltin?: boolean;
  isDefault?: boolean;
  enabled?: boolean;
  sortOrder?: number;
  fileCount?: number;
};

export type TemplateFileRow = {
  id?: string;
  setId: string;
  partKey?: string;
  filePath: string;
  tplCategory?: string;
  sqlDbKind?: string;
  content?: string;
};

export type ExportPartOption = { value: string; label: string };

export const listTemplateParts = () => http.get('/tool/gen/templates/parts');

export const listTemplateSets = (params: Record<string, unknown>) =>
  http.get('/tool/gen/templates/sets/list', { params });

export const listTemplateSetOptions = () => http.get('/tool/gen/templateSets/options');

export const getTemplateSet = (id: string) => http.get(`/tool/gen/templates/sets/${id}`);

export const addTemplateSet = (data: {
  code: string;
  name: string;
  description?: string;
  enabled?: boolean;
  sortOrder?: number;
  cloneFromBuiltin?: boolean;
}) => http.post('/tool/gen/templates/sets', data);

export const updateTemplateSet = (data: Partial<TemplateSetRow>) =>
  http.put('/tool/gen/templates/sets', data);

export const deleteTemplateSets = (ids: string) =>
  http.delete(`/tool/gen/templates/sets/${ids}`);

export const setDefaultTemplateSet = (id: string) =>
  http.put(`/tool/gen/templates/sets/${id}/default`);

export const cloneBuiltinToSet = (id: string) =>
  http.post(`/tool/gen/templates/sets/${id}/cloneFromBuiltin`);

export const listTemplateFiles = (setId: string) =>
  http.get(`/tool/gen/templates/sets/${setId}/files`);

export const getTemplateFile = (setId: string, params: { fileId?: string; filePath?: string }) =>
  http.get(`/tool/gen/templates/sets/${setId}/file`, { params });

export const saveTemplateFile = (data: TemplateFileRow) =>
  http.put('/tool/gen/templates/files', data);

export const deleteTemplateFiles = (ids: string) =>
  http.delete(`/tool/gen/templates/files/${ids}`);

export type TemplateAiImportBody = {
  partKey?: string;
  tplCategory?: string;
  sqlDbKind?: string;
  sourceCode: string;
  hint?: string;
};

export const aiImportTemplate = (data: TemplateAiImportBody) =>
  http.post('/tool/gen/templates/ai/import', data, { timeout: 300000 });

export type TemplateImportPlan = {
  mode: 'single' | 'staged';
  partKey: string;
  filePath: string;
  tplCategory: string;
  sqlDbKind: string;
  totalChars: number;
  chunks: Array<{ index: number; title: string; source: string }>;
};

export const aiImportTemplatePlan = (data: Omit<TemplateAiImportBody, 'hint'>) =>
  http.post('/tool/gen/templates/ai/import/plan', data, { timeout: 60000 });

export type TemplateImportStepBody = {
  partKey: string;
  tplCategory: string;
  sqlDbKind: string;
  hint?: string;
  chunkIndex: number;
  chunkTitle: string;
  chunkSource: string;
  totalChunks: number;
  accumulatedContent?: string;
};

export const aiImportTemplateStep = (data: TemplateImportStepBody) =>
  http.post('/tool/gen/templates/ai/import/step', data, { timeout: 180000 });
