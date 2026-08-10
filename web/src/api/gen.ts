import http from './http';

export const listTable = (params: Record<string, unknown>) =>
  http.get('/tool/gen/list', { params });

export const listDbTable = (params: Record<string, unknown>) =>
  http.get('/tool/gen/db/list', { params });

export const getGenTable = (tableId: string | number) =>
  http.get(`/tool/gen/${tableId}`);

export const updateGenTable = (data: unknown) =>
  http.put('/tool/gen', data);

export const importTable = (params: { tables: string; dataName: string }) =>
  http.post('/tool/gen/importTable', null, { params });

export const previewTable = (tableId: string | number) =>
  http.get(`/tool/gen/preview/${tableId}`);

export const delTable = (tableId: string | number | Array<string | number>) =>
  http.delete(`/tool/gen/${tableId}`);

export const genCode = (tableId: string | number) =>
  http.get(`/tool/gen/genCode/${tableId}`);

export const synchDb = (tableId: string | number) =>
  http.get(`/tool/gen/synchDb/${tableId}`);

export const getDataNames = () => http.get('/tool/gen/getDataNames');

export const getTemplateEngines = () => http.get('/tool/gen/templateEngines');

export const getTemplateSetOptions = () => http.get('/tool/gen/templateSets/options');

export const batchPatchGenCommon = (data: unknown) =>
  http.put('/tool/gen/batchCommon', data);

export type FileConflictPolicy = 'overwrite' | 'ignore' | 'keep';

export type ExportPartOption = { value: string; label: string };
export type SqlDbTypeOption = { value: string; label: string };

export type ExportOptionsResponse = {
  parts: ExportPartOption[];
  sqlDbTypes: SqlDbTypeOption[];
  defaultSqlDb: string;
  defaultParts: string[];
};

export const getExportOptions = (tableId: string | number) =>
  http.get('/tool/gen/exportOptions', { params: { tableId } });

export type GenerateCodeBody = {
  tableIds: Array<string | number>;
  mode: 'zip' | 'path';
  backendPath?: string;
  frontendPath?: string;
  /** 目标已存在：overwrite 覆盖 | ignore 忽略跳过 | keep 保留已有 */
  conflictPolicy?: FileConflictPolicy;
  /** 导出项；省略或空数组表示全部 */
  exportParts?: string[];
  /** SQL 脚本数据库类型；勾选 sql 时生效，默认同表数据源 */
  sqlDbs?: string[];
};

export const generateCode = (data: GenerateCodeBody) =>
  http.post('/tool/gen/generate', data, {
    responseType: data.mode === 'zip' ? 'blob' : 'json'
  });
