<script setup lang="ts">
import { computed, nextTick, ref } from 'vue';
import { ElMessage } from 'element-plus';
import { Promotion } from '@element-plus/icons-vue';
import MglDialog from '@/components/MglDialog.vue';
import { aiBatchChat, getAiStatus, type AiStatus } from '@/api/ai';

type ChatMessage = {
  role: 'user' | 'assistant';
  content: string;
  meta?: string;
  system?: boolean;
};

const emit = defineEmits<{
  success: [];
}>();

const visible = ref(false);
const sending = ref(false);
const input = ref('');
const messages = ref<ChatMessage[]>([]);
const tableIds = ref<string[]>([]);
const tableSummaries = ref<Array<{ tableId: string; tableName: string; tableComment?: string }>>([]);
const aiStatus = ref<AiStatus | null>(null);
const chatBodyRef = ref<HTMLElement>();

const dialogTitle = computed(() => `AI 批量修改（${tableIds.value.length} 张表）`);
const aiReady = computed(() => !!aiStatus.value?.ready);
const aiHint = computed(() => {
  const st = aiStatus.value;
  if (!st?.enabled) return 'AI 未启用';
  if (!st.ready) return '请配置 AI 模型（role=reasoning 或默认）';
  return st.resolved?.modelName ? `模型：${st.resolved.modelName}` : 'AI 就绪';
});

const quickPrompts = [
  '把所有选中表的 moduleName 统一为 system',
  '为所有字段生成简短中文 columnComment',
  '把所有表描述翻译为英文',
  '统一 functionAuthor 为 bo i@mgl.ee'
];

async function loadAiStatus() {
  try {
    const res: any = await getAiStatus();
    aiStatus.value = res.r_data || null;
  } catch {
    aiStatus.value = null;
  }
}

function openDialog(ids: string[], rows?: any[]) {
  if (!ids.length) {
    return;
  }
  tableIds.value = [...ids];
  tableSummaries.value = (rows || []).map((r) => ({
    tableId: String(r.tableId),
    tableName: r.tableName,
    tableComment: r.tableComment
  }));
  messages.value = [
    {
      role: 'assistant',
      system: true,
      content:
        '请描述要对选中表做的批量修改，例如统一包路径、模块名、作者，或批量生成/翻译字段注释。支持多轮对话继续补充要求。'
    }
  ];
  input.value = '';
  visible.value = true;
  loadAiStatus();
}

function onClosed() {
  tableIds.value = [];
  tableSummaries.value = [];
  messages.value = [];
  input.value = '';
  sending.value = false;
}

function useQuickPrompt(text: string) {
  input.value = text;
}

async function scrollToBottom() {
  await nextTick();
  const el = chatBodyRef.value;
  if (el) {
    el.scrollTop = el.scrollHeight;
  }
}

async function sendMessage() {
  const text = input.value.trim();
  if (!text) {
    ElMessage.warning('请输入修改说明');
    return;
  }
  if (!aiReady.value) {
    ElMessage.warning('AI 未就绪，请先在「AI 模型」页配置并启用模型');
    return;
  }

  messages.value.push({ role: 'user', content: text });
  input.value = '';
  await scrollToBottom();

  sending.value = true;
  try {
    const payload = {
      tableIds: tableIds.value,
      messages: messages.value
        .filter((m) => !m.system)
        .map((m) => ({
          role: m.role,
          content: m.content
        }))
    };
    const res: any = await aiBatchChat(payload);
    const data = res.r_data || {};
    const meta =
      data.tablesPatched || data.columnsPatched
        ? `已更新 ${data.tablesPatched ?? 0} 张表、${data.columnsPatched ?? 0} 个字段`
        : undefined;
    messages.value.push({
      role: 'assistant',
      content: data.reply || '已完成',
      meta
    });
    if (data.tablesPatched || data.columnsPatched) {
      emit('success');
    }
    await scrollToBottom();
  } catch (e: any) {
    messages.value.push({
      role: 'assistant',
      content: e?.r_data || e?.message || '请求失败'
    });
    await scrollToBottom();
  } finally {
    sending.value = false;
  }
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault();
    if (!sending.value) {
      sendMessage();
    }
  }
}

defineExpose({ openDialog });
</script>

<template>
  <MglDialog
    v-model="visible"
    :title="dialogTitle"
    width="720px"
    top="8vh"
    class="gen-batch-ai-dialog"
    :show-footer="false"
    @closed="onClosed"
  >
    <div class="batch-ai-wrap">
      <div class="table-tags">
        <el-tag v-for="t in tableSummaries" :key="t.tableId" size="small" type="info">
          {{ t.tableName }}
        </el-tag>
        <el-tag size="small" :type="aiReady ? 'success' : 'warning'">{{ aiHint }}</el-tag>
      </div>

      <div ref="chatBodyRef" class="chat-body">
        <div v-for="(msg, idx) in messages" :key="idx" class="chat-row" :class="msg.role">
          <div class="bubble">
            <p class="bubble-text">{{ msg.content }}</p>
            <p v-if="msg.meta" class="bubble-meta">{{ msg.meta }}</p>
          </div>
        </div>
        <div v-if="sending" class="chat-row assistant">
          <div class="bubble loading-bubble">处理中…</div>
        </div>
      </div>

      <div v-if="messages.length <= 1" class="quick-prompts">
        <span class="quick-label">示例：</span>
        <el-button
          v-for="p in quickPrompts"
          :key="p"
          size="small"
          text
          type="primary"
          @click="useQuickPrompt(p)"
        >
          {{ p }}
        </el-button>
      </div>

      <div class="chat-input">
        <el-input
          v-model="input"
          type="textarea"
          :rows="3"
          resize="none"
          placeholder="描述批量修改需求，Enter 发送，Shift+Enter 换行"
          :disabled="sending || !aiReady"
          @keydown="onKeydown"
        />
        <el-button type="primary" :icon="Promotion" :loading="sending" :disabled="!aiReady" @click="sendMessage">
          发送
        </el-button>
      </div>
    </div>
  </MglDialog>
</template>

<style scoped>
.batch-ai-wrap {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 420px;
}

.table-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.chat-body {
  flex: 1;
  min-height: 280px;
  max-height: 48vh;
  overflow-y: auto;
  padding: 8px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-fill-color-blank);
}

.chat-row {
  display: flex;
  margin-bottom: 10px;
}

.chat-row.user {
  justify-content: flex-end;
}

.chat-row.assistant {
  justify-content: flex-start;
}

.bubble {
  max-width: 88%;
  padding: 10px 12px;
  border-radius: 10px;
  font-size: 14px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-word;
}

.chat-row.user .bubble {
  background: var(--el-color-primary-light-9);
  color: var(--el-text-color-primary);
}

.chat-row.assistant .bubble {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-primary);
}

.bubble-text {
  margin: 0;
}

.bubble-meta {
  margin: 8px 0 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.loading-bubble {
  color: var(--el-text-color-secondary);
}

.quick-prompts {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}

.quick-label {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.chat-input {
  display: flex;
  gap: 8px;
  align-items: flex-end;
}

.chat-input :deep(.el-textarea) {
  flex: 1;
}
</style>
