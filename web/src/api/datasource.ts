import http from './http';

export const listDataSource = (params: Record<string, unknown>) =>
  http.get('/generator/dataSourceConfigurations/list', { params });

export const getDataSource = (id: string | number) =>
  http.get(`/generator/dataSourceConfigurations/${id}`);

export const addDataSource = (data: unknown) =>
  http.post('/generator/dataSourceConfigurations', data);

export const updateDataSource = (data: unknown) =>
  http.put('/generator/dataSourceConfigurations', data);

export const delDataSource = (ids: string) =>
  http.delete(`/generator/dataSourceConfigurations/${ids}`);

export const testDataSource = (data: unknown) =>
  http.post('/generator/dataSourceConfigurations/testConnection', data);
