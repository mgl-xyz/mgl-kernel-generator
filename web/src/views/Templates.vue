<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import {
  Cpu,
  Delete,
  DocumentCopy,
  EditPen,
  FolderOpened,
  Plus,
  Refresh,
  Search,
  Star,
  StarFilled
} from '@element-plus/icons-vue';
import {
  addTemplateSet,
  cloneBuiltinToSet,
  deleteTemplateFiles,
  deleteTemplateSets,
  getTemplateFile,
  listTemplateFiles,
  listTemplateParts,
  listTemplateSets,
  saveTemplateFile,
  setDefaultTemplateSet,
  updateTemplateSet,
  type ExportPartOption,
  type TemplateFileRow,
  type TemplateSetRow
} from '@/api/template';
import {
  groupTemplateFiles,
  partKeyLabel,
  type FileGroup
} from '@/utils/templateParts';
import TemplateAiImportDialog from '@/views/template/TemplateAiImportDialog.vue';
import TemplateFileDialog from '@/views/template/TemplateFileDialog.vue';

const loadingSets = ref(true);
const loadingFiles = ref(false);
const savingFile = ref(false);
const sets = ref<TemplateSetRow[]>([]);
const query = reactive({ pageNum: 1, pageSize: 50, name: '' });
const fileFilter = ref('');
const selectedSetId = ref('');
const files = ref<TemplateFileRow[]>([]);
const selectedFilePath = ref('');
const fileContent = ref('');
const partOptions = ref<ExportPartOption[]>([]);
const expandedGroups = ref<string[]>(['java', 'xml', 'ts', 'vue', 'sql']);

const setVisible = ref(false);
const aiImportRef = ref<InstanceType<typeof TemplateAiImportDialog>>();
const fileDialogRef = ref<InstanceType<typeof TemplateFileDialog>>();

const isBuiltinSet = computed(() => {
  const set = sets.value.find((s) => s.id === selectedSetId.value);
  return !!set?.isBuiltin;
});

const selectedSet = computed(() => sets.value.find((s) => s.id === selectedSetId.value));

const selectedFileMeta = computed(() =>
  files.value.find((f) => f.filePath === selectedFilePath.value)
);

const filteredFiles = computed(() => {
  const q = fileFilter.value.trim().toLowerCase();
  if (!q) return files.value;
  return files.value.filter(
    (f) =>
      f.filePath.toLowerCase().includes(q) ||
      (f.partKey || '').toLowerCase().includes(q)
  );
});

const fileGroups = computed<FileGroup[]>(() => groupTemplateFiles(filteredFiles.value));

const setForm = reactive({
  id: '',
  code: '',
  name: '',
  description: '',
  enabled: true,
  sortOrder: 0,
  cloneFromBuiltin: true
});

async function loadSets() {
  loadingSets.value = true;
  try {
    const res: any = await listTemplateSets(query);
    sets.value = res.r_page?.records || [];
    if (!selectedSetId.value && sets.value.length) {
      selectedSetId.value = sets.value[0].id;
      await loadFiles();
    }
  } finally {
    loadingSets.value = false;
  }
}

async function loadFiles() {
  if (!selectedSetId.value) {
    files.value = [];
    selectedFilePath.value = '';
    fileContent.value = '';
    return;
  }
  loadingFiles.value = true;
  try {
    const res: any = await listTemplateFiles(selectedSetId.value);
    files.value = res.r_rows || [];
    if (selectedFilePath.value) {
      const still = files.value.some((f) => f.filePath === selectedFilePath.value);
      if (!still) {
        selectedFilePath.value = '';
        fileContent.value = '';
      } else {
        await loadFileContent(selectedFilePath.value);
      }
    }
  } finally {
    loadingFiles.value = false;
  }
}

async function loadFileContent(filePath: string) {
  if (!selectedSetId.value || !filePath) return;
  loadingFiles.value = true;
  try {
    const res: any = await getTemplateFile(selectedSetId.value, { filePath });
    fileContent.value = res.r_data?.content || '';
    selectedFilePath.value = filePath;
  } finally {
    loadingFiles.value = false;
  }
}

function selectSet(row: TemplateSetRow) {
  selectedSetId.value = row.id;
  selectedFilePath.value = '';
  fileContent.value = '';
  fileFilter.value = '';
  loadFiles();
}

function openAddSet() {
  Object.assign(setForm, {
    id: '',
    code: '',
    name: '',
    description: '',
    enabled: true,
    sortOrder: 0,
    cloneFromBuiltin: true
  });
  setVisible.value = true;
}

function openEditSet(row: TemplateSetRow) {
  Object.assign(setForm, {
    id: row.id,
    code: row.code,
    name: row.name,
    description: row.description || '',
    enabled: row.enabled ?? true,
    sortOrder: row.sortOrder ?? 0,
    cloneFromBuiltin: false
  });
  setVisible.value = true;
}

async function submitSet() {
  if (!setForm.code.trim() || !setForm.name.trim()) {
    ElMessage.warning('请填写编码与名称');
    return;
  }
  if (setForm.id) {
    await updateTemplateSet({
      id: setForm.id,
      code: setForm.code.trim(),
      name: setForm.name.trim(),
      description: setForm.description,
      enabled: setForm.enabled,
      sortOrder: setForm.sortOrder
    });
    ElMessage.success('已更新');
  } else {
    const res: any = await addTemplateSet({
      code: setForm.code.trim(),
      name: setForm.name.trim(),
      description: setForm.description,
      enabled: setForm.enabled,
      sortOrder: setForm.sortOrder,
      cloneFromBuiltin: setForm.cloneFromBuiltin
    });
    const newId = res.r_data?.id;
    if (newId) selectedSetId.value = newId;
    ElMessage.success('已创建');
  }
  setVisible.value = false;
  await loadSets();
  if (selectedSetId.value) await loadFiles();
}

async function removeSet(row: TemplateSetRow) {
  if (row.isBuiltin) {
    ElMessage.warning('内置套件不可删除');
    return;
  }
  await ElMessageBox.confirm(`删除套件「${row.name}」？`, '确认', { type: 'warning' });
  await deleteTemplateSets(row.id);
  if (selectedSetId.value === row.id) {
    selectedSetId.value = '';
    files.value = [];
    fileContent.value = '';
  }
  ElMessage.success('已删除');
  await loadSets();
}

async function makeDefault(row: TemplateSetRow) {
  await setDefaultTemplateSet(row.id);
  ElMessage.success('已设为默认');
  await loadSets();
}

async function cloneBuiltin(row: TemplateSetRow) {
  await ElMessageBox.confirm('将用内置模板覆盖本套件全部文件，是否继续？', '从内置克隆', { type: 'warning' });
  await cloneBuiltinToSet(row.id);
  ElMessage.success('克隆完成');
  if (selectedSetId.value === row.id) await loadFiles();
  await loadSets();
}

async function persistFile(filePath: string, content: string, silent?: boolean) {
  const meta = files.value.find((f) => f.filePath === filePath);
  await saveTemplateFile({
    setId: selectedSetId.value,
    filePath,
    partKey: meta?.partKey,
    tplCategory: meta?.tplCategory || 'all',
    sqlDbKind: meta?.sqlDbKind,
    content
  });
  if (!silent) ElMessage.success('模板已保存');
  await loadFiles();
}

async function saveFile() {
  if (!selectedSetId.value || !selectedFilePath.value) return;
  if (isBuiltinSet.value) {
    ElMessage.warning('内置套件只读，请新建自定义套件');
    return;
  }
  savingFile.value = true;
  try {
    await persistFile(selectedFilePath.value, fileContent.value);
  } finally {
    savingFile.value = false;
  }
}

function requireCustomSet(action: string) {
  if (!selectedSetId.value) {
    ElMessage.warning('请先选择模板套件');
    return false;
  }
  if (isBuiltinSet.value) {
    ElMessage.warning(`内置套件只读，请新建自定义套件后再${action}`);
    return false;
  }
  return true;
}

function openAddFile() {
  if (!requireCustomSet('新建')) return;
  fileDialogRef.value?.open({
    partOptions: partOptions.value,
    existing: files.value.map((f) => f.filePath),
    defaultPartKey: selectedFileMeta.value?.partKey
  });
}

async function onManualFileSaved(payload: {
  filePath: string;
  content: string;
  partKey: string;
  tplCategory: string;
  sqlDbKind: string;
}) {
  savingFile.value = true;
  try {
    await saveTemplateFile({
      setId: selectedSetId.value,
      filePath: payload.filePath,
      partKey: payload.partKey,
      tplCategory: payload.tplCategory,
      sqlDbKind: payload.sqlDbKind,
      content: payload.content
    });
    selectedFilePath.value = payload.filePath;
    fileContent.value = payload.content;
    ElMessage.success('模板已创建');
    await loadFiles();
  } finally {
    savingFile.value = false;
  }
}

function openAiImport() {
  if (!requireCustomSet('使用 AI 导入')) return;
  aiImportRef.value?.open({
    setId: selectedSetId.value,
    partOptions: partOptions.value,
    defaultPartKey: selectedFileMeta.value?.partKey
  });
}

async function onAiImported(payload: { filePath: string; content: string }) {
  selectedFilePath.value = payload.filePath;
  fileContent.value = payload.content;
  await nextTick();
  savingFile.value = true;
  try {
    await persistFile(payload.filePath, payload.content, true);
    ElMessage.success('AI 模板已保存');
  } finally {
    savingFile.value = false;
  }
}

async function removeCurrentFile() {
  if (!requireCustomSet('删除')) return;
  const meta = selectedFileMeta.value;
  if (!meta?.id) {
    ElMessage.warning('内置或虚拟条目不可删除');
    return;
  }
  await ElMessageBox.confirm(`删除模板「${meta.filePath}」？`, '确认', { type: 'warning' });
  await deleteTemplateFiles(meta.id);
  selectedFilePath.value = '';
  fileContent.value = '';
  ElMessage.success('已删除');
  await loadFiles();
}

onMounted(async () => {
  const partsRes: any = await listTemplateParts();
  partOptions.value = partsRes.r_rows || [];
  await loadSets();
});
</script>

<template>
  <div class="templates-page">
    <el-row :gutter="16" class="layout-row">
      <!-- 套件侧栏 -->
      <el-col :span="6" class="side-col">
        <el-card shadow="never" class="panel-card">
          <template #header>
            <div class="card-header">
              <span class="card-title"><el-icon><FolderOpened /></el-icon> 模板套件</span>
              <el-button type="primary" :icon="Plus" size="small" @click="openAddSet">新增</el-button>
            </div>
          </template>
          <el-input
            v-model="query.name"
            placeholder="搜索名称 / 编码"
            clearable
            :prefix-icon="Search"
            @clear="loadSets"
            @keyup.enter="loadSets"
          />
          <div v-loading="loadingSets" class="set-scroll">
            <div
              v-for="row in sets"
              :key="row.id"
              class="set-card"
              :class="{ active: row.id === selectedSetId }"
              @click="selectSet(row)"
            >
              <div class="set-card-top">
                <span class="set-card-name">{{ row.name }}</span>
                <div class="set-badges">
                  <el-tag v-if="row.isBuiltin" size="small" type="info">内置</el-tag>
                  <el-tag v-if="row.isDefault" size="small" type="warning">默认</el-tag>
                </div>
              </div>
              <div class="set-card-code">{{ row.code }}</div>
              <div class="set-card-meta">{{ row.fileCount ?? 0 }} 个模板文件</div>
              <div class="set-card-actions">
                <el-button v-if="!row.isDefault" link type="primary" size="small" :icon="Star" @click.stop="makeDefault(row)">
                  设为默认
                </el-button>
                <el-button v-if="!row.isBuiltin" link type="primary" size="small" :icon="EditPen" @click.stop="openEditSet(row)">
                  编辑
                </el-button>
                <el-button v-if="!row.isBuiltin" link type="primary" size="small" :icon="DocumentCopy" @click.stop="cloneBuiltin(row)">
                  克隆内置
                </el-button>
                <el-button v-if="!row.isBuiltin" link type="danger" size="small" :icon="Delete" @click.stop="removeSet(row)">
                  删除
                </el-button>
              </div>
            </div>
            <el-empty v-if="!loadingSets && !sets.length" description="暂无套件" :image-size="64" />
          </div>
        </el-card>
      </el-col>

      <!-- 主工作区 -->
      <el-col :span="18" class="main-col">
        <el-card shadow="never" class="panel-card workspace-card">
          <template #header>
            <div class="workspace-header">
              <div>
                <div class="workspace-title">{{ selectedSet?.name || '请选择套件' }}</div>
                <div v-if="selectedSet" class="workspace-sub">
                  <span>{{ selectedSet.code }}</span>
                  <el-divider direction="vertical" />
                  <span>{{ files.length }} 个文件</span>
                  <el-divider v-if="selectedSet.description" direction="vertical" />
                  <span v-if="selectedSet.description">{{ selectedSet.description }}</span>
                </div>
              </div>
              <el-button-group>
                <el-button :icon="Refresh" @click="loadFiles">刷新</el-button>
                <el-button :icon="Plus" :disabled="isBuiltinSet" @click="openAddFile">新建模板</el-button>
                <el-button type="warning" :icon="Cpu" :disabled="isBuiltinSet" @click="openAiImport">AI 导入</el-button>
                <el-button
                  type="primary"
                  :loading="savingFile"
                  :disabled="!selectedFilePath || isBuiltinSet"
                  @click="saveFile"
                >
                  保存
                </el-button>
                <el-button
                  type="danger"
                  :icon="Delete"
                  :disabled="!selectedFileMeta?.id || isBuiltinSet"
                  @click="removeCurrentFile"
                >
                  删除
                </el-button>
              </el-button-group>
            </div>
          </template>

          <el-alert
            v-if="isBuiltinSet"
            type="info"
            :closable="false"
            show-icon
            class="readonly-alert"
            title="内置套件仅供查看与参考。修改请新建套件，或克隆内置后再编辑。"
          />

          <div class="workspace-body" v-loading="loadingFiles">
            <div class="file-sidebar">
              <el-input v-model="fileFilter" placeholder="筛选文件..." clearable size="small" class="file-filter" />
              <el-scrollbar class="file-scroll">
                <el-collapse v-model="expandedGroups">
                  <el-collapse-item v-for="g in fileGroups" :key="g.key" :name="g.key" :title="`${g.label} (${g.files.length})`">
                    <div
                      v-for="f in g.files"
                      :key="f.filePath"
                      class="file-row"
                      :class="{ active: f.filePath === selectedFilePath }"
                      @click="loadFileContent(f.filePath)"
                    >
                      <div class="file-row-name">{{ f.filePath.split('/').pop() }}</div>
                      <div class="file-row-meta">{{ partKeyLabel(f.partKey, partOptions) }}</div>
                    </div>
                  </el-collapse-item>
                </el-collapse>
                <el-empty v-if="!fileGroups.length" description="无匹配文件" :image-size="56" />
              </el-scrollbar>
            </div>

            <div class="editor-panel">
              <template v-if="selectedFilePath">
                <div class="editor-toolbar">
                  <el-tag size="small" type="primary">{{ partKeyLabel(selectedFileMeta?.partKey, partOptions) }}</el-tag>
                  <span class="editor-path">{{ selectedFilePath }}</span>
                  <el-tag v-if="isBuiltinSet" size="small" type="info">只读</el-tag>
                </div>
                <el-input
                  v-model="fileContent"
                  type="textarea"
                  class="code-editor"
                  :readonly="isBuiltinSet"
                  placeholder="在此编辑 Go text/template 内容…"
                />
              </template>
              <div v-else class="editor-empty">
                <el-empty description="从左侧选择模板，或新建 / AI 导入">
                  <el-button type="primary" :disabled="isBuiltinSet" @click="openAddFile">新建模板</el-button>
                  <el-button type="warning" :disabled="isBuiltinSet" @click="openAiImport">AI 导入</el-button>
                </el-empty>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="setVisible" :title="setForm.id ? '编辑套件' : '新增套件'" width="520px" destroy-on-close>
      <el-form label-width="96px">
        <el-form-item label="编码" required>
          <el-input v-model="setForm.code" :disabled="!!setForm.id" placeholder="如 my-pack" />
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="setForm.name" />
        </el-form-item>
        <el-form-item label="说明">
          <el-input v-model="setForm.description" type="textarea" :rows="2" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="setForm.sortOrder" :min="0" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="setForm.enabled" />
        </el-form-item>
        <el-form-item v-if="!setForm.id" label="克隆内置">
          <el-switch v-model="setForm.cloneFromBuiltin" />
          <div class="form-tip">开启后自动复制全部内置模板，便于在此基础上修改</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="setVisible = false">取消</el-button>
        <el-button type="primary" @click="submitSet">确定</el-button>
      </template>
    </el-dialog>

    <TemplateFileDialog ref="fileDialogRef" @saved="onManualFileSaved" />
    <TemplateAiImportDialog ref="aiImportRef" @imported="onAiImported" />
  </div>
</template>

<style scoped>
.templates-page {
  min-height: calc(100vh - 70px);
}

.layout-row {
  min-height: calc(100vh - 70px);
}

.side-col,
.main-col {
  height: 100%;
}

.panel-card {
  border: 1px solid #ebeef5;
}

.panel-card :deep(.el-card__header) {
  padding: 12px 16px;
  border-bottom: 1px solid #ebeef5;
}

.panel-card :deep(.el-card__body) {
  padding: 12px 16px;
}

.workspace-card :deep(.el-card__body) {
  padding: 0;
  display: flex;
  flex-direction: column;
  min-height: calc(100vh - 130px);
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
  color: #303133;
}

.set-scroll {
  margin-top: 12px;
  max-height: calc(100vh - 200px);
  overflow: auto;
}

.set-card {
  padding: 12px;
  margin-bottom: 10px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  cursor: pointer;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.set-card:hover {
  border-color: #c6e2ff;
}

.set-card.active {
  border-color: #409eff;
  background: linear-gradient(135deg, #f0f7ff 0%, #ecf5ff 100%);
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.12);
}

.set-card-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.set-card-name {
  font-weight: 600;
  color: #303133;
  line-height: 1.4;
}

.set-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.set-card-code {
  margin-top: 4px;
  font-size: 12px;
  color: #909399;
  font-family: ui-monospace, monospace;
}

.set-card-meta {
  margin-top: 4px;
  font-size: 12px;
  color: #a8abb2;
}

.set-card-actions {
  margin-top: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 2px;
}

.workspace-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.workspace-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.workspace-sub {
  margin-top: 4px;
  font-size: 13px;
  color: #909399;
}

.readonly-alert {
  margin: 12px 16px 0;
}

.workspace-body {
  display: flex;
  flex: 1;
  min-height: 0;
  border-top: 1px solid #ebeef5;
}

.file-sidebar {
  width: 260px;
  flex-shrink: 0;
  border-right: 1px solid #ebeef5;
  padding: 12px;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.file-filter {
  margin-bottom: 8px;
}

.file-scroll {
  flex: 1;
  min-height: 0;
}

.file-scroll :deep(.el-collapse-item__header) {
  font-size: 13px;
  font-weight: 500;
  height: 36px;
}

.file-row {
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
  margin-bottom: 2px;
}

.file-row:hover {
  background: #f5f7fa;
}

.file-row.active {
  background: #ecf5ff;
}

.file-row-name {
  font-size: 13px;
  color: #303133;
  word-break: break-all;
}

.file-row-meta {
  font-size: 11px;
  color: #909399;
  margin-top: 2px;
}

.editor-panel {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  padding: 12px 16px;
  min-height: 0;
}

.editor-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
  flex-wrap: wrap;
}

.editor-path {
  font-size: 12px;
  color: #606266;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.code-editor {
  flex: 1;
  min-height: 0;
}

.code-editor :deep(textarea) {
  height: calc(100vh - 280px);
  min-height: 320px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  line-height: 1.55;
  background: #fafafa;
}

.editor-empty {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  line-height: 1.4;
  margin-top: 4px;
}
</style>
