<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { ElMessage } from 'element-plus';
import { QuestionFilled } from '@element-plus/icons-vue';
import { aiColumnComments, getAiStatus, type AiStatus } from '@/api/ai';
import { getGenTable, getTemplateSetOptions, updateGenTable } from '@/api/gen';
import { RouterLink } from 'vue-router';

const props = defineProps<{
  tableId: string | number;
}>();

const emit = defineEmits<{
  success: [];
  loaded: [];
}>();

const activeTab = ref('config');
const loading = ref(false);
const aiLoading = ref(false);
const info = ref<any>({});
const columns = ref<any[]>([]);
const selectedColumns = ref<any[]>([]);
const aiStatus = ref<AiStatus | null>(null);

const aiStatusLoadError = ref('');
const templateSetOptions = ref<Array<{ id: string; name: string; isBuiltin?: boolean }>>([]);

const tableHeight = `${Math.max(280, Math.round(window.innerHeight * 0.42))}px`;

const aiReady = computed(() => !!aiStatus.value?.ready);
const aiUsageHint = computed(() => {
  if (aiStatusLoadError.value) {
    return `AI 状态加载失败`;
  }
  const st = aiStatus.value;
  if (!st) {
    return 'AI 状态未知';
  }
  if (!st.enabled) {
    return 'AI 未启用（config.yaml ai.enabled=true）';
  }
  const r = st.resolved;
  if (r?.modelName) {
    return `${st.implLabel || st.impl} · ${r.protocolLabel || r.protocol} · ${r.modelName}`;
  }
  if (!st.ready) {
    return `${st.implLabel || st.impl} · 请添加并启用模型（role=fast 或默认）`;
  }
  return `${st.implLabel || st.impl} · 请配置模型`;
});

async function loadAiStatus() {
  aiStatusLoadError.value = '';
  try {
    const res: any = await getAiStatus();
    aiStatus.value = res.r_data || null;
  } catch (e: any) {
    aiStatus.value = null;
    aiStatusLoadError.value = e?.r_data || e?.message || '请求失败';
  }
}

async function loadTemplateSetOptions() {
  try {
    const res: any = await getTemplateSetOptions();
    templateSetOptions.value = (res.r_rows || []).map((row: any) => ({
      id: row.id,
      name: row.name,
      isBuiltin: row.isBuiltin
    }));
  } catch {
    templateSetOptions.value = [];
  }
}

async function load() {
  if (props.tableId == null || props.tableId === '') {
    return;
  }
  loading.value = true;
  try {
    await loadAiStatus();
    await loadTemplateSetOptions();
    const res: any = await getGenTable(String(props.tableId));
    info.value = res.r_data.info || {};
    if (!info.value.templateEngine) {
      info.value.templateEngine = 'go';
    }
    if (!info.value.templateSetId) {
      info.value.templateSetId = templateSetOptions.value[0]?.id || '1';
    }
    columns.value = res.r_data.rows || [];
    selectedColumns.value = [];
  } catch (e: any) {
    ElMessage.error(e?.message || '加载失败');
  } finally {
    loading.value = false;
    emit('loaded');
  }
}

function onColumnSelection(rows: any[]) {
  selectedColumns.value = rows;
}

async function runAiColumnTask(mode: 'comment' | 'translate', targetLang: 'zh' | 'en' = 'zh') {
  if (aiStatusLoadError.value) {
    ElMessage.warning(`AI 状态加载失败：${aiStatusLoadError.value}`);
    return;
  }
  if (!aiStatus.value?.enabled) {
    ElMessage.warning('AI 未启用，请在 ~/.config/mgl-kernel-generator/config.yaml 设置 ai.enabled=true 并重启 mgl-gen');
    return;
  }
  if (!aiReady.value) {
    ElMessage.warning('请先在「AI 模型」页添加并启用模型（字段注释需 role=fast 或设为默认）');
    return;
  }
  if (selectedColumns.value.length === 0) {
    ElMessage.warning('请先勾选要处理的字段');
    return;
  }
  aiLoading.value = true;
  try {
    const res: any = await aiColumnComments({
      tableName: info.value.tableName || '',
      tableComment: info.value.tableComment || '',
      mode,
      targetLang,
      columns: selectedColumns.value.map((row) => ({
        columnId: String(row.columnId),
        columnName: row.columnName,
        columnType: row.columnType,
        columnComment: row.columnComment,
        javaField: row.javaField
      }))
    });
    const items: Array<{ columnId: string; columnComment: string }> = res.r_data?.items || [];
    const map = new Map(items.map((it) => [String(it.columnId), it.columnComment]));
    let applied = 0;
    for (const row of columns.value) {
      const cmt = map.get(String(row.columnId));
      if (cmt) {
        row.columnComment = cmt;
        applied++;
      }
    }
    ElMessage.success(`已更新 ${applied} 个字段（${res.r_data?.modelName || res.r_data?.modelId || 'AI'}）`);
  } catch (e: any) {
    ElMessage.error(e?.r_data || e?.message || 'AI 处理失败');
  } finally {
    aiLoading.value = false;
  }
}

async function submitForm(opts?: { silent?: boolean }) {
  const payload = {
    ...info.value,
    templateEngine: 'go',
    columns: columns.value,
    params: {
      treeCode: info.value.treeCode,
      treeName: info.value.treeName,
      treeParentCode: info.value.treeParentCode,
      parentMenuId: info.value.parentMenuId
    }
  };
  await updateGenTable(payload);
  if (!opts?.silent) {
    ElMessage.success('保存成功');
  }
  emit('success');
}

watch(
  () => props.tableId,
  () => load(),
  { immediate: true }
);

defineExpose({ submitForm });
</script>

<template>
  <div v-loading="loading" element-loading-text="加载中..." class="gen-edit-panel">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="生成配置" name="config">
        <el-form label-width="108px" class="basic-form">
          <el-row :gutter="16">
            <el-col :span="12">
              <el-form-item label="表名"><el-input v-model="info.tableName" /></el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="描述"><el-input v-model="info.tableComment" /></el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="实体类"><el-input v-model="info.className" /></el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="作者"><el-input v-model="info.functionAuthor" /></el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="生成类别">
                <el-select v-model="info.tplCategory" style="width: 100%">
                  <el-option label="CRUD" value="crud" />
                  <el-option label="树表" value="tree" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="模板套件">
                <el-select v-model="info.templateSetId" style="width: 100%" filterable>
                  <el-option
                    v-for="opt in templateSetOptions"
                    :key="opt.id"
                    :label="opt.isBuiltin ? `${opt.name}（内置）` : opt.name"
                    :value="opt.id"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="上级菜单ID"><el-input v-model="info.parentMenuId" /></el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item>
                <template #label>
                  <span class="label-with-tip">
                    包路径
                    <el-tooltip
                      content="Java 根包，如 pub.mgl；生成时拼接模块与业务首段（如 pub.mgl.v2.vehicle）"
                      placement="top"
                    >
                      <el-icon class="field-tip"><QuestionFilled /></el-icon>
                    </el-tooltip>
                  </span>
                </template>
                <el-input v-model="info.packageName" placeholder="如 pub.mgl.system" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item>
                <template #label>
                  <span class="label-with-tip">
                    模块名
                    <el-tooltip
                      content="子系统名，如 system；可与包路径最后一段一致。生成时若包路径未含模块名会自动拼接；不进 Java 类名"
                      placement="top"
                    >
                      <el-icon class="field-tip"><QuestionFilled /></el-icon>
                    </el-tooltip>
                  </span>
                </template>
                <el-input v-model="info.moduleName" placeholder="如 system" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item>
                <template #label>
                  <span class="label-with-tip">
                    业务名
                    <el-tooltip
                      content="功能英文名（小驼峰），如 vehicleCars；Java 包末段取首词 vehicle。REST 路径仍可为 vehicle/cars"
                      placement="top"
                    >
                      <el-icon class="field-tip"><QuestionFilled /></el-icon>
                    </el-tooltip>
                  </span>
                </template>
                <el-input v-model="info.businessName" placeholder="如 user" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="功能名"><el-input v-model="info.functionName" /></el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="生成方式">
                <el-radio-group v-model="info.genType">
                  <el-radio value="0">zip</el-radio>
                  <el-radio value="1">自定义路径</el-radio>
                </el-radio-group>
              </el-form-item>
            </el-col>
            <el-col v-if="info.genType === '1'" :span="24">
              <el-form-item label="路径"><el-input v-model="info.genPath" /></el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </el-tab-pane>
      <el-tab-pane label="字段信息" name="columnInfo">
        <div class="column-toolbar">
          <div class="ai-status">
            <el-tag :type="aiReady ? 'success' : aiStatus?.enabled ? 'warning' : 'info'" size="small">{{ aiUsageHint }}</el-tag>
            <RouterLink to="/ai" class="ai-link">模型设置</RouterLink>
            <el-popover v-if="aiStatus?.protocols?.length" placement="bottom-start" :width="360" trigger="hover">
              <template #reference>
                <el-link type="primary" :underline="false" class="backend-link">请求格式说明</el-link>
              </template>
              <div class="backend-list">
                <p class="section-title">实现方式（config.yaml ai.impl）</p>
                <p class="section-desc">{{ aiStatus.implLabel }}（{{ aiStatus.impl }}）</p>
                <p class="section-title">请求格式（每条模型 protocol）</p>
                <div v-for="b in aiStatus.protocols" :key="b.value" class="backend-item">
                  <div class="backend-head">
                    <strong>{{ b.label }}</strong>
                    <el-tag size="small" :type="b.available ? 'success' : 'warning'">
                      {{ b.available ? '可用' : '不可用' }}
                    </el-tag>
                  </div>
                  <p class="backend-desc">{{ b.description }}</p>
                </div>
              </div>
            </el-popover>
          </div>
          <div class="column-actions">
            <el-button
              size="small"
              type="primary"
              plain
              :loading="aiLoading"
              :disabled="!aiReady"
              @click="runAiColumnTask('comment')"
            >
              AI 生成注释
            </el-button>
            <el-button
              size="small"
              plain
              :loading="aiLoading"
              :disabled="!aiReady"
              @click="runAiColumnTask('translate', 'en')"
            >
              AI 译为英文
            </el-button>
            <el-button
              size="small"
              plain
              :loading="aiLoading"
              :disabled="!aiReady"
              @click="runAiColumnTask('translate', 'zh')"
            >
              AI 译为中文
            </el-button>
          </div>
        </div>
        <el-table
          :data="columns"
          border
          stripe
          :max-height="tableHeight"
          @selection-change="onColumnSelection"
        >
          <el-table-column type="selection" width="46" align="center" />
          <el-table-column type="index" label="序号" width="56" align="center" />
          <el-table-column prop="columnName" label="列名" width="130" show-overflow-tooltip />
          <el-table-column label="描述" min-width="120">
            <template #default="{ row }"><el-input v-model="row.columnComment" /></template>
          </el-table-column>
          <el-table-column prop="columnType" label="物理类型" width="120" show-overflow-tooltip />
          <el-table-column label="Java类型" width="110">
            <template #default="{ row }">
              <el-select v-model="row.javaType">
                <el-option v-for="t in ['Long','String','Integer','Double','BigDecimal','Date','Boolean']" :key="t" :label="t" :value="t" />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column label="Java属性" width="110">
            <template #default="{ row }"><el-input v-model="row.javaField" /></template>
          </el-table-column>
          <el-table-column label="插入" width="52" align="center">
            <template #default="{ row }"><el-checkbox v-model="row.isInsert" true-value="1" false-value="0" /></template>
          </el-table-column>
          <el-table-column label="编辑" width="52" align="center">
            <template #default="{ row }"><el-checkbox v-model="row.isEdit" true-value="1" false-value="0" /></template>
          </el-table-column>
          <el-table-column label="列表" width="52" align="center">
            <template #default="{ row }"><el-checkbox v-model="row.isList" true-value="1" false-value="0" /></template>
          </el-table-column>
          <el-table-column label="查询" width="52" align="center">
            <template #default="{ row }"><el-checkbox v-model="row.isQuery" true-value="1" false-value="0" /></template>
          </el-table-column>
          <el-table-column label="显示类型" width="120">
            <template #default="{ row }">
              <el-select v-model="row.htmlType">
                <el-option v-for="h in ['input','textarea','select','radio','checkbox','datetime','imageUpload','fileUpload','editor']" :key="h" :label="h" :value="h" />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column label="字典" width="110">
            <template #default="{ row }"><el-input v-model="row.dictType" /></template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<style scoped>
.gen-edit-panel {
  min-height: 200px;
}

.basic-form {
  padding-top: 4px;
}

.label-with-tip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.field-tip {
  font-size: 14px;
  color: var(--el-text-color-secondary);
  cursor: help;
}

.column-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-bottom: 10px;
}

.ai-status {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.ai-link {
  font-size: 13px;
  color: var(--el-color-primary);
  text-decoration: none;
}

.backend-link {
  font-size: 13px;
}

.section-title {
  margin: 8px 0 4px;
  font-size: 13px;
  font-weight: 600;
}

.section-desc {
  margin: 0 0 8px;
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.column-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.backend-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.backend-item {
  border-bottom: 1px solid var(--el-border-color-lighter);
  padding-bottom: 8px;
}

.backend-item:last-child {
  border-bottom: none;
  padding-bottom: 0;
}

.backend-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.backend-desc {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.backend-hint {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
</style>
