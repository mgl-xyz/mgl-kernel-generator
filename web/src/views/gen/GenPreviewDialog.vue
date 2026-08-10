<script setup lang="ts">
import { ref } from 'vue';
import MglDialog from '@/components/MglDialog.vue';
import { previewTable } from '@/api/gen';

const visible = ref(false);
const loading = ref(false);
const previewData = ref<Record<string, string>>({});
const previewTab = ref('');

function previewTabLabel(key: string) {
  const name = String(key).split('/').pop() || key;
  return name.replace(/\.(vm|tmpl)$/, '');
}

async function open(tableId: string | number) {
  visible.value = true;
  loading.value = true;
  previewData.value = {};
  previewTab.value = '';
  try {
    const res: any = await previewTable(tableId);
    previewData.value = res.r_data || {};
    const keys = Object.keys(previewData.value);
    previewTab.value = keys.length ? keys[0] : '';
  } finally {
    loading.value = false;
  }
}

function onClosed() {
  previewData.value = {};
  previewTab.value = '';
}

defineExpose({ open });
</script>

<template>
  <MglDialog
    v-model="visible"
    title="代码预览"
    width="80%"
    top="5vh"
    class="preview-dialog"
    :loading="loading"
    :show-footer="false"
    @closed="onClosed"
  >
    <div v-if="previewTab" class="preview-root">
    <el-tabs v-model="previewTab" class="preview-tabs">
      <el-tab-pane
        v-for="(code, key) in previewData"
        :key="key"
        :label="previewTabLabel(String(key))"
        :name="String(key)"
      >
        <pre class="code-block">{{ code }}</pre>
      </el-tab-pane>
    </el-tabs>
    </div>
    <el-empty v-else description="无预览内容" />
  </MglDialog>
</template>

<style scoped>
.preview-root {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  height: 100%;
}

.preview-tabs {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 0;
  height: 100%;
}

.preview-tabs :deep(.el-tabs__content) {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.preview-tabs :deep(.el-tab-pane) {
  height: 100%;
  overflow: hidden;
}

.code-block {
  height: 100%;
  overflow: auto;
}
</style>
