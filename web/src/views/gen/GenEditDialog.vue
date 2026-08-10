<script setup lang="ts">
import { computed, ref } from 'vue';
import { ElMessage } from 'element-plus';
import MglDialog from '@/components/MglDialog.vue';
import GenEditPanel from './GenEditPanel.vue';

const emit = defineEmits<{
  success: [];
}>();

const visible = ref(false);
const tableId = ref<string | number | undefined>();
const idQueue = ref<Array<string | number>>([]);
const queueIndex = ref(0);
const dialogLoading = ref(false);
const saveLoading = ref(false);
const editRef = ref<InstanceType<typeof GenEditPanel>>();

const title = computed(() => {
  const len = idQueue.value.length;
  const idx = queueIndex.value + 1;
  return len > 1 ? `修改生成配置（${idx}/${len}）` : '修改生成配置';
});

const bodyLoading = computed(() => dialogLoading.value || saveLoading.value);

function resolveTableId(payload?: { tableId?: string | number } | string | number) {
  if (payload == null || payload === '') {
    return undefined;
  }
  if (typeof payload === 'object' && 'tableId' in payload) {
    return payload.tableId;
  }
  return payload as string | number;
}

function normalizeQueue(currentId: string | number, queue: Array<string | number>) {
  const uniq = queue.filter((x, i, a) => a.findIndex((y) => String(y) === String(x)) === i);
  const pos = uniq.findIndex((x) => String(x) === String(currentId));
  if (pos >= 0) {
    return [...uniq.slice(pos), ...uniq.slice(0, pos)];
  }
  return [currentId, ...uniq];
}

function openDialog(payload?: { tableId?: string | number } | string | number, queue?: Array<string | number>) {
  const id = resolveTableId(payload);
  if (id == null || id === '') {
    ElMessage.warning('请选择要修改的表');
    return;
  }
  const raw = queue?.length ? normalizeQueue(id, queue) : [id];
  idQueue.value = raw;
  queueIndex.value = 0;
  tableId.value = raw[0];
  visible.value = true;
  dialogLoading.value = true;
}

async function switchTable(nextIndex: number) {
  if (nextIndex < 0 || nextIndex >= idQueue.value.length || saveLoading.value) {
    return;
  }
  saveLoading.value = true;
  try {
    await editRef.value?.submitForm({ silent: true });
    queueIndex.value = nextIndex;
    tableId.value = idQueue.value[nextIndex];
    dialogLoading.value = true;
  } catch (e: any) {
    ElMessage.error(e?.r_data || e?.message || '保存失败，未切换表');
  } finally {
    saveLoading.value = false;
  }
}

function onDialogClosed() {
  tableId.value = undefined;
  idQueue.value = [];
  queueIndex.value = 0;
  dialogLoading.value = false;
  saveLoading.value = false;
}

function onLoaded() {
  dialogLoading.value = false;
}

function onEditSuccess() {
  emit('success');
}

async function onSubmitClick() {
  saveLoading.value = true;
  try {
    await editRef.value?.submitForm();
  } finally {
    saveLoading.value = false;
  }
}

defineExpose({ openDialog });
</script>

<template>
  <MglDialog
    v-model="visible"
    :title="title"
    min-width="1024"
    top="3vh"
    class="gen-edit-dialog"
    :loading="bodyLoading"
    @closed="onDialogClosed"
  >
    <GenEditPanel
      v-if="tableId != null && tableId !== ''"
      ref="editRef"
      :key="String(tableId)"
      :table-id="tableId"
      @loaded="onLoaded"
      @success="onEditSuccess"
    />
    <template #footer>
      <div class="dialog-footer-bar">
        <div v-if="idQueue.length > 1" class="queue-nav">
          <el-button size="small" :disabled="queueIndex <= 0 || saveLoading" @click="switchTable(queueIndex - 1)">
            上一个表
          </el-button>
          <span class="queue-text">{{ queueIndex + 1 }} / {{ idQueue.length }}</span>
          <el-button
            size="small"
            :disabled="queueIndex >= idQueue.length - 1 || saveLoading"
            @click="switchTable(queueIndex + 1)"
          >
            下一个表
          </el-button>
        </div>
        <div v-else class="flex-spacer" />
        <div class="footer-actions">
          <el-button @click="visible = false">返回</el-button>
          <el-button type="primary" :loading="bodyLoading" @click="onSubmitClick">提交</el-button>
        </div>
      </div>
    </template>
  </MglDialog>
</template>

<style scoped>
.dialog-footer-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
}

.queue-nav {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.queue-text {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.flex-spacer {
  flex: 1;
  min-width: 0;
}

.footer-actions {
  display: flex;
  gap: 8px;
}
</style>
