<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Delete, EditPen, Plus, Setting } from '@element-plus/icons-vue';
import {
  addAiModel,
  deleteAiModels,
  getAiStatus,
  listAiModels,
  getAiPreference,
  saveAiPreference,
  testAiModelConnection,
  updateAiModel,
  type AiModelRow,
  type AiStatus
} from '@/api/ai';

const loading = ref(true);
const status = ref<AiStatus | null>(null);
const models = ref<AiModelRow[]>([]);
const visible = ref(false);
const prefVisible = ref(false);
const prefSaving = ref(false);
const testLoading = ref(false);

const preference = reactive<{ selectionMode: 'auto' | 'fixed'; fixedModelId: string }>({
  selectionMode: 'auto',
  fixedModelId: ''
});

const prefDraft = reactive<{ selectionMode: 'auto' | 'fixed'; fixedModelId: string }>({
  selectionMode: 'auto',
  fixedModelId: ''
});

const form = reactive({
  id: '',
  name: '',
  modelId: '',
  protocol: 'openai' as 'openai' | 'anthropic',
  baseUrl: '',
  apiKey: '',
  role: 'general',
  enabled: true,
  isDefault: false,
  sortOrder: 0,
  remark: ''
});

const roleOptions = [
  { label: '通用 general', value: 'general' },
  { label: '快速 fast（字段注释等）', value: 'fast' },
  { label: '推理 reasoning', value: 'reasoning' }
];

const implHint = computed(() => {
  const st = status.value;
  if (!st?.enabled) return '请在 config.yaml 启用 ai.enabled 并设置 ai.impl';
  return `实现方式：${st.implLabel || st.impl}（config.yaml ai.impl，非本页配置）`;
});

const resolvedHint = computed(() => {
  const r = status.value?.resolved;
  if (!r) return '';
  return `字段注释等：${r.modelName} · ${r.protocolLabel} · [${r.selection}]`;
});

const strategySummary = computed(() => {
  if (preference.selectionMode === 'fixed') {
    const m = models.value.find((x) => x.id === preference.fixedModelId);
    return m ? `指定模型：${m.name}` : '指定模型（未选择）';
  }
  return 'Auto 自动选择';
});

function openPreference() {
  prefDraft.selectionMode = preference.selectionMode;
  prefDraft.fixedModelId = preference.fixedModelId;
  prefVisible.value = true;
}

async function savePreference() {
  if (prefDraft.selectionMode === 'fixed' && !prefDraft.fixedModelId) {
    ElMessage.warning('指定模型模式下请选择模型');
    return;
  }
  prefSaving.value = true;
  try {
    await saveAiPreference({
      selectionMode: prefDraft.selectionMode,
      ...(prefDraft.selectionMode === 'fixed' && prefDraft.fixedModelId
        ? { fixedModelId: prefDraft.fixedModelId }
        : {})
    });
    preference.selectionMode = prefDraft.selectionMode;
    preference.fixedModelId = prefDraft.fixedModelId;
    ElMessage.success('全局策略已保存');
    prefVisible.value = false;
    await load();
  } finally {
    prefSaving.value = false;
  }
}

async function load() {
  loading.value = true;
  try {
    const [stRes, listRes, prefRes]: any[] = await Promise.all([getAiStatus(), listAiModels(), getAiPreference()]);
    status.value = stRes.r_data || null;
    models.value = listRes.r_rows || [];
    const pref = prefRes.r_data || {};
    preference.selectionMode = pref.selectionMode === 'fixed' ? 'fixed' : 'auto';
    preference.fixedModelId = pref.fixedModelId || '';
  } finally {
    loading.value = false;
  }
}

function openAdd() {
  Object.assign(form, {
    id: '', name: '', modelId: '', protocol: 'openai', baseUrl: '', apiKey: '', role: 'general',
    enabled: true, isDefault: false, sortOrder: models.value.length, remark: ''
  });
  visible.value = true;
}

function openEdit(row: AiModelRow) {
  Object.assign(form, row);
  visible.value = true;
}

async function saveModel() {
  if (!form.name.trim() || !form.modelId.trim()) {
    ElMessage.warning('请填写名称与 modelId');
    return;
  }
  const payload: Record<string, unknown> = { ...form };
  if (!form.id) {
    delete payload.id;
  }
  if (form.id) {
    await updateAiModel(payload);
  } else {
    await addAiModel(payload);
  }
  ElMessage.success('保存成功');
  visible.value = false;
  await load();
}

async function testConnection() {
  if (!form.modelId.trim()) {
    ElMessage.warning('请填写 modelId');
    return;
  }
  testLoading.value = true;
  try {
    const payload: Record<string, unknown> = { ...form };
    if (!form.id) {
      delete payload.id;
    }
    await testAiModelConnection(payload);
    ElMessage.success('连通性测试成功');
  } catch (e: any) {
    ElMessage.error(e?.r_data || e?.message || '连通性测试失败');
  } finally {
    testLoading.value = false;
  }
}

async function testRow(row: AiModelRow) {
  testLoading.value = true;
  try {
    await testAiModelConnection({ id: row.id, modelId: row.modelId, protocol: row.protocol, baseUrl: row.baseUrl, role: row.role });
    ElMessage.success(`「${row.name}」连通正常`);
  } catch (e: any) {
    ElMessage.error(e?.r_data || e?.message || '连通性测试失败');
  } finally {
    testLoading.value = false;
  }
}

async function remove(row: AiModelRow) {
  await ElMessageBox.confirm(`删除模型「${row.name}」？`, '提示', { type: 'warning' });
  await deleteAiModels(row.id);
  ElMessage.success('已删除');
  await load();
}

onMounted(load);
</script>

<template>
  <el-card v-loading="loading" shadow="never">
    <template #header>
      <div class="card-head">
        <span>AI 模型</span>
        <el-text type="info" size="small">{{ implHint }}</el-text>
      </div>
    </template>

    <el-alert v-if="resolvedHint" :title="resolvedHint" type="success" show-icon :closable="false" class="mb-12" />

    <div class="toolbar">
      <el-button type="primary" :icon="Plus" @click="openAdd">新增模型</el-button>
      <el-button :icon="Setting" @click="openPreference">全局策略</el-button>
      <el-tag type="info" size="small">{{ strategySummary }}</el-tag>
    </div>

    <el-table :data="models" border stripe>
      <el-table-column prop="name" label="名称" min-width="120" />
      <el-table-column prop="modelId" label="modelId" min-width="140" show-overflow-tooltip />
      <el-table-column prop="protocol" label="请求格式" width="110" />
      <el-table-column prop="baseUrl" label="baseUrl" min-width="160" show-overflow-tooltip />
      <el-table-column prop="role" label="role" width="100" />
      <el-table-column label="默认" width="70" align="center">
        <template #default="{ row }"><el-tag v-if="row.isDefault" size="small">默认</el-tag></template>
      </el-table-column>
      <el-table-column label="启用" width="70" align="center">
        <template #default="{ row }"><el-tag :type="row.enabled ? 'success' : 'info'" size="small">{{ row.enabled ? '是' : '否' }}</el-tag></template>
      </el-table-column>
      <el-table-column label="操作" width="180" fixed="right">
        <template #default="{ row }">
          <el-button link type="success" :loading="testLoading" @click="testRow(row)">测试</el-button>
          <el-button link type="primary" :icon="EditPen" @click="openEdit(row)" />
          <el-button link type="danger" :icon="Delete" @click="remove(row)" />
        </template>
      </el-table-column>
    </el-table>

    <el-collapse class="client-collapse">
      <el-collapse-item title="实现方式（config.yaml ai.impl）" name="impl">
        <div v-for="c in status?.implementations || []" :key="c.value" class="client-item">
          <strong>{{ c.label }}</strong>
          <el-tag size="small" :type="c.available ? 'success' : 'warning'" class="ml-8">{{ c.available ? '可用' : '不可用' }}</el-tag>
          <p>{{ c.description }}</p>
          <p v-if="c.hint" class="hint">{{ c.hint }}</p>
        </div>
      </el-collapse-item>
      <el-collapse-item title="请求格式（每条模型 protocol）" name="protocol">
        <div v-for="c in status?.protocols || []" :key="c.value" class="client-item">
          <strong>{{ c.label }}</strong>
          <el-tag size="small" :type="c.available ? 'success' : 'warning'" class="ml-8">{{ c.available ? '可用' : '不可用' }}</el-tag>
          <p>{{ c.description }}</p>
        </div>
      </el-collapse-item>
    </el-collapse>
  </el-card>

  <el-dialog v-model="prefVisible" title="全局策略" width="480px" destroy-on-close>
    <el-form label-width="96px">
      <el-form-item label="选择方式">
        <el-radio-group v-model="prefDraft.selectionMode">
          <el-radio value="auto">Auto（按 role 与默认模型）</el-radio>
          <el-radio value="fixed">指定模型</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item v-if="prefDraft.selectionMode === 'fixed'" label="选用模型">
        <el-select v-model="prefDraft.fixedModelId" placeholder="选择模型" style="width: 100%">
          <el-option
            v-for="m in models.filter((x) => x.enabled)"
            :key="m.id"
            :label="`${m.name} (${m.modelId})`"
            :value="m.id"
          />
        </el-select>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="prefVisible = false">取消</el-button>
      <el-button type="primary" :loading="prefSaving" @click="savePreference">保存</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="visible" :title="form.id ? '编辑模型' : '新增模型'" width="520px" destroy-on-close>
    <el-form label-width="96px">
      <el-form-item label="名称" required><el-input v-model="form.name" /></el-form-item>
      <el-form-item label="modelId" required><el-input v-model="form.modelId" placeholder="如 gpt-4o-mini、claude-3-5-sonnet-latest" /></el-form-item>
      <el-form-item label="请求格式" required>
        <el-select v-model="form.protocol" style="width: 100%">
          <el-option
            v-for="p in status?.protocols || []"
            :key="p.value"
            :label="p.label"
            :value="p.value"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="baseUrl"><el-input v-model="form.baseUrl" placeholder="OpenAI 兼容留空或填 Ollama 地址；Anthropic 留空用官方" /></el-form-item>
      <el-form-item label="apiKey"><el-input v-model="form.apiKey" type="password" show-password placeholder="可留空，回退环境变量" /></el-form-item>
      <el-form-item label="role">
        <el-select v-model="form.role" style="width: 100%">
          <el-option v-for="o in roleOptions" :key="o.value" :label="o.label" :value="o.value" />
        </el-select>
      </el-form-item>
      <el-form-item label="排序"><el-input-number v-model="form.sortOrder" :min="0" /></el-form-item>
      <el-form-item label="默认模型"><el-switch v-model="form.isDefault" /></el-form-item>
      <el-form-item label="启用"><el-switch v-model="form.enabled" /></el-form-item>
      <el-form-item label="备注"><el-input v-model="form.remark" type="textarea" :rows="2" /></el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="visible = false">取消</el-button>
      <el-button :loading="testLoading" @click="testConnection">连通性测试</el-button>
      <el-button type="primary" @click="saveModel">保存</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.card-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.mb-12 {
  margin-bottom: 12px;
}
.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
}
.client-collapse {
  margin-top: 16px;
}
.client-item {
  margin-bottom: 12px;
}
.client-item p {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--el-text-color-regular);
}
.hint {
  color: var(--el-text-color-secondary);
  font-size: 12px;
}
.ml-8 {
  margin-left: 8px;
}
</style>
