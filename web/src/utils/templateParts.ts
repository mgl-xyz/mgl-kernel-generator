import type { TemplateFileRow } from '@/api/template';

export const SQL_DB_OPTIONS = [
  { label: 'MySQL', value: 'mysql' },
  { label: 'Oracle', value: 'oracle' },
  { label: 'PostgreSQL', value: 'postgres' },
  { label: 'SQL Server', value: 'sqlserver' }
];

/** 与后端 DefaultPartPath / SqlTemplateForDB 对齐 */
export function defaultTemplateFilePath(
  partKey: string,
  tplCategory: string = 'crud',
  sqlDbKind: string = 'mysql'
): string {
  switch (partKey) {
    case 'domain':
      return 'go/java/domain.java.tmpl';
    case 'vo':
      return 'go/java/vo.java.tmpl';
    case 'bo':
      return 'go/java/bo.java.tmpl';
    case 'mapper':
      return 'go/java/mapper.java.tmpl';
    case 'service':
      return 'go/java/service.java.tmpl';
    case 'serviceImpl':
      return 'go/java/serviceImpl.java.tmpl';
    case 'controller':
      return 'go/java/controller.java.tmpl';
    case 'mapperXml':
      return 'go/xml/mapper.xml.tmpl';
    case 'api':
      return 'go/ts/api.ts.tmpl';
    case 'types':
      return 'go/ts/types.ts.tmpl';
    case 'vue':
      return tplCategory === 'tree' ? 'go/vue/index-tree.vue.tmpl' : 'go/vue/index.vue.tmpl';
    case 'sql':
      switch (sqlDbKind) {
        case 'oracle':
          return 'go/sql/oracle/sql.tmpl';
        case 'postgres':
          return 'go/sql/postgres/sql.tmpl';
        case 'sqlserver':
          return 'go/sql/sqlserver/sql.tmpl';
        default:
          return 'go/sql/sql.tmpl';
      }
    default:
      return 'go/custom/template.tmpl';
  }
}

export function starterTemplateContent(partKey: string): string {
  const hint = '{{/* Go text/template · 可用 .ClassName .Columns .Table .PkColumn 等 */}}';
  switch (partKey) {
    case 'mapperXml':
      return `${hint}\n<?xml version="1.0" encoding="UTF-8"?>\n`;
    case 'vue':
      return `${hint}\n<template>\n  <div></div>\n</template>\n`;
    case 'api':
    case 'types':
      return `${hint}\n`;
    case 'sql':
      return `${hint}\n`;
    default:
      return `${hint}\n`;
  }
}

export type FileGroup = { key: string; label: string; files: TemplateFileRow[] };

export function groupTemplateFiles(files: TemplateFileRow[]): FileGroup[] {
  const buckets: Record<string, TemplateFileRow[]> = {
    java: [],
    xml: [],
    ts: [],
    vue: [],
    sql: [],
    other: []
  };
  for (const f of files) {
    const p = f.filePath || '';
    if (p.startsWith('go/java/')) buckets.java.push(f);
    else if (p.startsWith('go/xml/')) buckets.xml.push(f);
    else if (p.startsWith('go/ts/')) buckets.ts.push(f);
    else if (p.startsWith('go/vue/')) buckets.vue.push(f);
    else if (p.includes('/sql')) buckets.sql.push(f);
    else buckets.other.push(f);
  }
  const groups: FileGroup[] = [];
  if (buckets.java.length) groups.push({ key: 'java', label: 'Java 后端', files: buckets.java });
  if (buckets.xml.length) groups.push({ key: 'xml', label: 'Mapper XML', files: buckets.xml });
  if (buckets.ts.length) groups.push({ key: 'ts', label: 'TypeScript', files: buckets.ts });
  if (buckets.vue.length) groups.push({ key: 'vue', label: 'Vue 页面', files: buckets.vue });
  if (buckets.sql.length) groups.push({ key: 'sql', label: 'SQL 脚本', files: buckets.sql });
  if (buckets.other.length) groups.push({ key: 'other', label: '其他', files: buckets.other });
  return groups;
}

export function partKeyLabel(partKey: string | undefined, options: { value: string; label: string }[]) {
  if (!partKey) return '自定义';
  return options.find((o) => o.value === partKey)?.label || partKey;
}
