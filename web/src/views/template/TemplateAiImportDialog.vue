<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import { ElMessage } from 'element-plus';
import { Cpu } from '@element-plus/icons-vue';
import MglDialog from '@/components/MglDialog.vue';
import {
  aiImportTemplate,
  aiImportTemplatePlan,
  aiImportTemplateStep,
  type ExportPartOption
} from '@/api/template';
import { getAiStatus, type AiStatus } from '@/api/ai';

const emit = defineEmits<{
  imported: [payload: { filePath: string; content: string }];
}>();

type ConvertMode = 'auto' | 'single' | 'staged';

const visible = ref(false);
const loading = ref(false);
const aiStatus = ref<AiStatus | null>(null);
const partOptions = ref<ExportPartOption[]>([]);
const setId = ref('');

const form = reactive({
  partKey: '',
  tplCategory: 'crud',
  sqlDbKind: 'mysql',
  sourceCode: '',
  hint: '',
  mode: 'auto' as ConvertMode
});

const result = reactive({
  content: '',
  explanation: '',
  filePath: ''
});

const progress = reactive({
  active: false,
  percent: 0,
  label: '',
  steps: [] as Array<{ title: string; status: 'wait' | 'process' | 'success' | 'error' }>
});

const sourceStats = computed(() => {
  const n = form.sourceCode.length;
  if (n === 0) return '';
  if (n < 4500) return `约 ${n} 字符 · 适合一次性转换`;
  return `约 ${n} 字符 · 建议分步自动转换`;
});

async function loadAiStatus() {
  try {
    const res: any = await getAiStatus();
    aiStatus.value = res.r_data || null;
  } catch {
    aiStatus.value = null;
  }
}

function open(opts: { setId: string; partOptions: ExportPartOption[]; defaultPartKey?: string }) {
  setId.value = opts.setId;
  partOptions.value = opts.partOptions;
  form.partKey = opts.defaultPartKey || opts.partOptions[0]?.value || 'domain';
  form.tplCategory = 'crud';
  form.sqlDbKind = 'mysql';
  form.sourceCode = '';
  form.hint = '';
  form.mode = 'auto';
  result.content = '';
  result.explanation = '';
  result.filePath = '';
  progress.active = false;
  progress.percent = 0;
  progress.label = '';
  progress.steps = [];
  visible.value = true;
  loadAiStatus();
}

function checkAiReady() {
  if (!aiStatus.value?.enabled) {
    ElMessage.warning('AI 未启用，请在 config.yaml 设置 ai.enabled=true');
    return false;
  }
  if (!aiStatus.value?.ready) {
    ElMessage.warning('请先在「AI 模型」页配置可用模型');
    return false;
  }
  if (!form.sourceCode.trim()) {
    ElMessage.warning('请粘贴待转换的源码');
    return false;
  }
  return true;
}

async function convertSingle() {
  const res: any = await aiImportTemplate({
    partKey: form.partKey,
    tplCategory: form.tplCategory,
    sqlDbKind: form.sqlDbKind,
    sourceCode: form.sourceCode,
    hint: form.hint
  });
  const data = res.r_data || {};
  result.content = data.content || '';
  result.explanation = data.explanation || '';
  result.filePath = data.filePath || '';
  ElMessage.success(`转换完成（${data.modelName || 'AI'}）`);
}

async function convertStaged(plan: {
  mode: string;
  partKey: string;
  filePath: string;
  tplCategory: string;
  sqlDbKind: string;
  chunks: Array<{ index: number; title: string; source: string }>;
}) {
  let accumulated = '';
  const chunks = plan.chunks || [];
  progress.steps = chunks.map((c) => ({ title: c.title, status: 'wait' as const }));
  progress.active = true;

  for (let i = 0; i < chunks.length; i++) {
    const chunk = chunks[i];
    progress.steps[i].status = 'process';
    progress.label = `步骤 ${i + 1}/${chunks.length}：${chunk.title}`;
    progress.percent = Math.round((i / chunks.length) * 100);

    const res: any = await aiImportTemplateStep({
      partKey: plan.partKey,
      tplCategory: plan.tplCategory,
      sqlDbKind: plan.sqlDbKind,
      hint: form.hint,
      chunkIndex: i,
      chunkTitle: chunk.title,
      chunkSource: chunk.source,
      totalChunks: chunks.length,
      accumulatedContent: accumulated
    });
    const data = res.r_data || {};
    accumulated = data.accumulatedContent || accumulated;
    if (data.explanation) {
      result.explanation = data.explanation;
    }
    progress.steps[i].status = 'success';
    progress.percent = Math.round(((i + 1) / chunks.length) * 100);
    result.content = accumulated;
    result.filePath = data.filePath || plan.filePath;
  }

  progress.label = '分步转换完成';
  progress.percent = 100;
  ElMessage.success(`分步转换完成（${chunks.length} 步）`);
}

async function convert() {
  if (!checkAiReady()) return;
  loading.value = true;
  try {
    const planRes: any = await aiImportTemplatePlan({
      partKey: form.partKey,
      tplCategory: form.tplCategory,
      sqlDbKind: form.sqlDbKind,
      sourceCode: form.sourceCode
    });
    const plan = planRes.r_data || {};
    const useStaged =
      form.mode === 'staged' || (form.mode === 'auto' && plan.mode === 'staged');

    if (useStaged && plan.chunks?.length > 1) {
      await convertStaged(plan);
    } else {
      progress.active = false;
      await convertSingle();
    }
  } catch (e: any) {
    const idx = progress.steps.findIndex((s) => s.status === 'process');
    if (idx >= 0) progress.steps[idx].status = 'error';
    ElMessage.error(e?.r_data || e?.message || 'AI 转换失败');
  } finally {
    loading.value = false;
  }
}

function applyResult() {
  if (!result.content || !result.filePath) {
    ElMessage.warning('请先完成 AI 转换');
    return;
  }
  emit('imported', { filePath: result.filePath, content: result.content });
  visible.value = false;
}

defineExpose({ open });
</script>

<template>
  <MglDialog
    v-model="visible"
    title="AI 导入模板"
    width="88%"
    top="4vh"
    class="ai-import-dialog"
    :loading="loading"
    @confirm="applyResult"
  >
    <el-alert
      type="info"
      :closable="false"
      show-icon
      class="tip"
      title="大文件将自动拆成多步转换（按类头、方法、Vue 块等），每步单独调用 AI 后拼接，避免超时。"
    />
    <el-row :gutter="16">
      <el-col :span="12">
        <el-form label-width="100px" class="form-block">
          <el-form-item label="转换方式">
            <el-radio-group v-model="form.mode">
              <el-radio value="auto">自动（推荐）</el-radio>
              <el-radio value="staged">强制分步</el-radio>
              <el-radio value="single">一次性</el-radio>
            </el-radio-group>
          </el-form-item>
          <el-form-item label="模板类型">
            <el-select v-model="form.partKey" style="width: 100%">
              <el-option v-for="p in partOptions" :key="p.value" :label="p.label" :value="p.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="页面类别">
            <el-select v-model="form.tplCategory" style="width: 100%">
              <el-option label="CRUD" value="crud" />
              <el-option label="树表" value="tree" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="form.partKey === 'sql'" label="SQL 库类型">
            <el-select v-model="form.sqlDbKind" style="width: 100%">
              <el-option label="MySQL" value="mysql" />
              <el-option label="Oracle" value="oracle" />
              <el-option label="PostgreSQL" value="postgres" />
              <el-option label="SQL Server" value="sqlserver" />
            </el-select>
          </el-form-item>
          <el-form-item label="补充说明">
            <el-input v-model="form.hint" type="textarea" :rows="2" placeholder="可选：框架约定、需保留的注解等" />
          </el-form-item>
        </el-form>
        <div class="source-label">
          粘贴源码
          <span v-if="sourceStats" class="source-stats">{{ sourceStats }}</span>
        </div>
        <el-input v-model="form.sourceCode" type="textarea" class="source-editor" placeholder="粘贴 Java / Vue / TS / SQL 生成结果..." />
        <el-button type="primary" :icon="Cpu" :loading="loading" class="convert-btn" @click="convert">
          {{ form.mode === 'single' ? 'AI 一次性转换' : 'AI 分步转换' }}
        </el-button>
      </el-col>
      <el-col :span="12">
        <div v-if="progress.active || progress.steps.length" class="progress-block">
          <el-progress :percentage="progress.percent" :status="loading ? undefined : 'success'" />
          <div v-if="progress.label" class="progress-label">{{ progress.label }}</div>
          <el-steps v-if="progress.steps.length" :active="progress.steps.filter((s) => s.status === 'success').length" simple class="step-line">
            <el-step v-for="(s, i) in progress.steps" :key="i" :title="s.title" :status="s.status" />
          </el-steps>
        </div>
        <div class="result-head">
          <span>转换结果</span>
          <span v-if="result.filePath" class="path">{{ result.filePath }}</span>
        </div>
        <el-input v-model="result.content" type="textarea" class="result-editor" placeholder="转换后的 .tmpl 内容（分步时会逐步追加）" />
        <div v-if="result.explanation" class="explanation">{{ result.explanation }}</div>
      </el-col>
    </el-row>
  </MglDialog>
</template>

<style scoped>
.tip {
  margin-bottom: 12px;
}

.form-block {
  margin-bottom: 8px;
}

.source-label,
.result-head {
  font-size: 13px;
  color: #606266;
  margin-bottom: 6px;
}

.source-stats {
  margin-left: 8px;
  font-size: 12px;
  color: #909399;
}

.result-head .path {
  color: #909399;
  margin-left: 8px;
  font-size: 12px;
}

.source-editor :deep(textarea),
.result-editor :deep(textarea) {
  height: 320px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
}

.convert-btn {
  margin-top: 8px;
}

.progress-block {
  margin-bottom: 12px;
  padding: 10px 12px;
  background: #f5f7fa;
  border-radius: 6px;
}

.progress-label {
  margin-top: 6px;
  font-size: 12px;
  color: #606266;
}

.step-line {
  margin-top: 8px;
}

.explanation {
  margin-top: 8px;
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
}
</style>
