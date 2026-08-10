<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { ElMessage } from 'element-plus';
import MglDialog from '@/components/MglDialog.vue';
import { generateCode, getExportOptions } from '@/api/gen';
import type { ExportPartOption, SqlDbTypeOption } from '@/api/gen';

const LS_BACKEND = 'tool-gen-backend-path';
const LS_FRONTEND = 'tool-gen-frontend-path';

const visible = ref(false);
const submitting = ref(false);
const loadingOptions = ref(false);
const selectedRows = ref<any[]>([]);

const partOptions = ref<ExportPartOption[]>([]);
const sqlDbOptions = ref<SqlDbTypeOption[]>([]);

const form = reactive({
  mode: 'zip' as 'zip' | 'path',
  backendPath: localStorage.getItem(LS_BACKEND) || '',
  frontendPath: localStorage.getItem(LS_FRONTEND) || '',
  conflictPolicy: 'overwrite' as 'overwrite' | 'ignore' | 'keep',
  exportParts: [] as string[],
  sqlDbs: [] as string[]
});

const tableIds = computed(() => selectedRows.value.map((r) => String(r.tableId)));

const dialogTitle = computed(() => `生成代码（${tableIds.value.length} 张表）`);

const exportAllChecked = computed({
  get() {
    return partOptions.value.length > 0 && form.exportParts.length === partOptions.value.length;
  },
  set(checked: boolean) {
    form.exportParts = checked ? partOptions.value.map((p) => p.value) : [];
  }
});

const exportIndeterminate = computed(() => {
  const n = form.exportParts.length;
  return n > 0 && n < partOptions.value.length;
});

const sqlChecked = computed(() => form.exportParts.includes('sql'));

const sqlAllChecked = computed({
  get() {
    return sqlDbOptions.value.length > 0 && form.sqlDbs.length === sqlDbOptions.value.length;
  },
  set(checked: boolean) {
    form.sqlDbs = checked ? sqlDbOptions.value.map((d) => d.value) : [];
  }
});

const sqlIndeterminate = computed(() => {
  const n = form.sqlDbs.length;
  return n > 0 && n < sqlDbOptions.value.length;
});

watch(
  () => form.exportParts.slice(),
  (parts) => {
    if (!parts.includes('sql') && form.sqlDbs.length) {
      form.sqlDbs = [];
    }
  }
);

async function loadExportOptions(tableId: string) {
  loadingOptions.value = true;
  try {
    const res: any = await getExportOptions(tableId);
    const d = res.r_data ?? res;
    partOptions.value = d.parts ?? [];
    sqlDbOptions.value = d.sqlDbTypes ?? [];
    form.exportParts = d.defaultParts?.length ? [...d.defaultParts] : partOptions.value.map((p) => p.value);
    form.sqlDbs = d.defaultSqlDb ? [d.defaultSqlDb] : ['mysql'];
  } finally {
    loadingOptions.value = false;
  }
}

function openDialog(rows: any[]) {
  if (!rows?.length) {
    ElMessage.warning('请选择要生成的表');
    return;
  }
  selectedRows.value = rows;
  form.mode = 'zip';
  form.backendPath = localStorage.getItem(LS_BACKEND) || '';
  form.frontendPath = localStorage.getItem(LS_FRONTEND) || '';
  form.conflictPolicy = 'overwrite';
  visible.value = true;
  void loadExportOptions(String(rows[0].tableId));
}

function persistPaths() {
  if (form.backendPath.trim()) {
    localStorage.setItem(LS_BACKEND, form.backendPath.trim());
  }
  if (form.frontendPath.trim()) {
    localStorage.setItem(LS_FRONTEND, form.frontendPath.trim());
  }
}

function downloadBlob(blob: Blob, filename: string) {
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = filename;
  a.click();
  URL.revokeObjectURL(a.href);
}

async function submit() {
  if (!tableIds.value.length) {
    ElMessage.warning('请选择要生成的表');
    return;
  }
  if (!form.exportParts.length) {
    ElMessage.warning('请至少选择一项导出内容');
    return;
  }
  if (sqlChecked.value && !form.sqlDbs.length) {
    ElMessage.warning('请至少选择一种 SQL 数据库类型');
    return;
  }
  if (form.mode === 'path') {
    const be = form.backendPath.trim();
    const fe = form.frontendPath.trim();
    if (!be && !fe) {
      ElMessage.warning('请至少填写后端或前端目标目录');
      return;
    }
    persistPaths();
  }
  submitting.value = true;
  try {
    const allSelected = form.exportParts.length === partOptions.value.length;
    const body = {
      tableIds: tableIds.value,
      mode: form.mode,
      backendPath: form.backendPath.trim(),
      frontendPath: form.frontendPath.trim(),
      conflictPolicy: form.conflictPolicy,
      exportParts: allSelected ? undefined : [...form.exportParts],
      sqlDbs: sqlChecked.value ? [...form.sqlDbs] : undefined
    };
    if (form.mode === 'zip') {
      const res = await generateCode(body);
      downloadBlob(new Blob([res.data]), 'mgl-kernel-generator.zip');
      ElMessage.success('已开始下载');
    } else {
      const res: any = await generateCode(body);
      const d = res.r_data ?? {};
      const skipped = d.skipped ? `，跳过 ${d.skipped} 个` : '';
      ElMessage.success(`已写入 ${d.written ?? 0} 个文件${skipped}`);
    }
    visible.value = false;
  } finally {
    submitting.value = false;
  }
}

function onClosed() {
  selectedRows.value = [];
  partOptions.value = [];
  sqlDbOptions.value = [];
  form.exportParts = [];
  form.sqlDbs = [];
}

defineExpose({ openDialog });
</script>

<template>
  <MglDialog
    v-model="visible"
    :title="dialogTitle"
    width="720px"
    top="10vh"
    class="gen-generate-dialog"
    :confirm-loading="submitting"
    @confirm="submit"
    @closed="onClosed"
  >
    <div v-loading="loadingOptions">
      <p class="gen-tip">勾选需要导出的代码部分；SQL 可多选数据库方言（默认同表数据源类型）。</p>
      <el-form label-width="108px">
        <el-form-item label="导出内容">
          <div class="export-parts">
            <el-checkbox
              v-model="exportAllChecked"
              :indeterminate="exportIndeterminate"
              class="export-all"
            >
              全部
            </el-checkbox>
            <el-checkbox-group v-model="form.exportParts" class="export-group">
              <el-checkbox
                v-for="p in partOptions"
                :key="p.value"
                :value="p.value"
                :label="p.value"
              >
                {{ p.label }}
              </el-checkbox>
            </el-checkbox-group>
          </div>
        </el-form-item>
        <el-form-item v-if="sqlChecked" label="SQL 类型">
          <div class="export-parts">
            <el-checkbox
              v-model="sqlAllChecked"
              :indeterminate="sqlIndeterminate"
              class="export-all"
            >
              全部
            </el-checkbox>
            <el-checkbox-group v-model="form.sqlDbs" class="export-group">
              <el-checkbox
                v-for="d in sqlDbOptions"
                :key="d.value"
                :value="d.value"
                :label="d.value"
              >
                {{ d.label }}
              </el-checkbox>
            </el-checkbox-group>
          </div>
        </el-form-item>
        <el-form-item label="生成方式">
          <el-radio-group v-model="form.mode">
            <el-radio value="zip">下载 Zip 压缩包</el-radio>
            <el-radio value="path">写入本地目录</el-radio>
          </el-radio-group>
          <p v-if="form.mode === 'zip'" class="path-hint mode-hint">
            Zip 内前端在 vue/ 目录（vue/api、vue/views）；后端在 main/java、main/resources。
          </p>
        </el-form-item>
        <el-form-item label="同名文件">
          <el-radio-group v-model="form.conflictPolicy">
            <el-radio value="overwrite">覆盖</el-radio>
            <el-radio value="ignore">忽略</el-radio>
            <el-radio value="keep">保留</el-radio>
          </el-radio-group>
        </el-form-item>
        <template v-if="form.mode === 'path'">
          <el-form-item label="后端目录">
            <el-input
              v-model="form.backendPath"
              clearable
              placeholder="如 /path/to/project/src/main/kotlin"
            />
          </el-form-item>
          <el-form-item label="前端目录">
            <el-input
              v-model="form.frontendPath"
              clearable
              placeholder="如 /path/to/admin-ui/src"
            />
          </el-form-item>
          <p class="path-hint">后端 Java/XML；前端直接在目录下生成 api/、views/（无 vue 前缀）。至少填一项。</p>
        </template>
      </el-form>
    </div>
  </MglDialog>
</template>

<style scoped>
.gen-tip {
  margin: 0 0 16px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
  line-height: 1.5;
}

.export-parts {
  width: 100%;
}

.export-all {
  display: block;
  margin-bottom: 6px;
}

.export-group {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 16px;
}

.path-hint {
  margin: -8px 0 12px 108px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.mode-hint {
  margin: 8px 0 0;
}
</style>
