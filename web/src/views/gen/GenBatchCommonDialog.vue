<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import { ElMessage } from 'element-plus';
import MglDialog from '@/components/MglDialog.vue';
import { batchPatchGenCommon } from '@/api/gen';

const LS_KEY_PACKAGE = 'tool-gen-batch-packageName';
const DEFAULT_PACKAGE = 'pub.mgl';
const DEFAULT_AUTHOR = 'bo i@mgl.ee';

const emit = defineEmits<{
  success: [];
}>();

const visible = ref(false);
const submitting = ref(false);
const tableIds = ref<Array<string | number>>([]);
const applyParentMenu = ref(false);

const form = reactive({
  packageName: DEFAULT_PACKAGE,
  functionAuthor: DEFAULT_AUTHOR,
  moduleName: '',
  parentMenuIdInput: ''
});

const dialogTitle = computed(() => `批量公共属性（${tableIds.value.length} 张表）`);

function resetForm() {
  form.packageName = DEFAULT_PACKAGE;
  form.functionAuthor = DEFAULT_AUTHOR;
  form.moduleName = '';
  form.parentMenuIdInput = '';
  applyParentMenu.value = false;
}

function initPackageName(selectedRows?: Array<{ packageName?: string }>) {
  const fromLs = localStorage.getItem(LS_KEY_PACKAGE)?.trim();
  const fromFirstRow = selectedRows?.[0]?.packageName?.trim();
  form.packageName = fromLs || fromFirstRow || DEFAULT_PACKAGE;
}

function initModuleName(selectedRows?: Array<{ moduleName?: string }>) {
  const fromFirst = selectedRows?.[0]?.moduleName?.trim();
  if (fromFirst) {
    form.moduleName = fromFirst;
  }
}

function initAuthor(selectedRows?: Array<{ functionAuthor?: string }>) {
  const fromFirst = selectedRows?.[0]?.functionAuthor?.trim();
  if (fromFirst) {
    form.functionAuthor = fromFirst;
  }
}

function openDialog(ids: Array<string | number>, selectedRows?: any[]) {
  if (!ids?.length) {
    return;
  }
  tableIds.value = [...ids];
  resetForm();
  initPackageName(selectedRows);
  initModuleName(selectedRows);
  initAuthor(selectedRows);
  visible.value = true;
}

function onClosed() {
  tableIds.value = [];
  resetForm();
}

async function submitBatch() {
  const hasText = form.packageName !== '' || form.functionAuthor !== '' || form.moduleName !== '';
  if (!hasText && !applyParentMenu.value) {
    ElMessage.warning('请至少填写或勾选一项要修改的内容');
    return;
  }
  if (applyParentMenu.value) {
    const manual = form.parentMenuIdInput?.trim() ?? '';
    if (manual !== '' && !/^\d+$/.test(manual)) {
      ElMessage.warning('上级菜单 ID 须为数字');
      return;
    }
  }

  const body: Record<string, unknown> = { tableIds: tableIds.value };
  if (form.packageName !== '') {
    body.packageName = form.packageName;
  }
  if (form.functionAuthor !== '') {
    body.functionAuthor = form.functionAuthor;
  }
  if (form.moduleName !== '') {
    body.moduleName = form.moduleName;
  }
  if (applyParentMenu.value) {
    body.syncParentMenu = true;
    const manual = form.parentMenuIdInput?.trim() ?? '';
    body.parentMenuId = manual !== '' ? manual : null;
  }

  submitting.value = true;
  try {
    await batchPatchGenCommon(body);
    if (form.packageName.trim() !== '') {
      localStorage.setItem(LS_KEY_PACKAGE, form.packageName.trim());
    }
    ElMessage.success('批量更新完成');
    visible.value = false;
    emit('success');
  } finally {
    submitting.value = false;
  }
}

defineExpose({ openDialog });
</script>

<template>
  <MglDialog
    v-model="visible"
    :title="dialogTitle"
    width="640px"
    top="12vh"
    class="gen-batch-common-dialog"
    :confirm-loading="submitting"
    @confirm="submitBatch"
    @closed="onClosed"
  >
    <p class="batch-tip">仅填写需要统一修改的项；清空输入框表示不修改该项。包路径会记住上次保存的值。</p>
    <el-form :model="form" label-width="120px">
      <el-form-item label="生成包路径">
        <el-input v-model="form.packageName" clearable placeholder="留空不修改" />
      </el-form-item>
      <el-form-item label="作者">
        <el-input v-model="form.functionAuthor" clearable placeholder="留空不修改" />
      </el-form-item>
      <el-form-item label="生成模块名">
        <el-input v-model="form.moduleName" clearable placeholder="留空不修改" />
      </el-form-item>
      <el-form-item label="上级菜单">
        <div class="parent-menu-block">
          <el-checkbox v-model="applyParentMenu">同步上级菜单（勾选后生效；可填菜单 ID，留空表示不设上级）</el-checkbox>
          <el-input
            v-if="applyParentMenu"
            v-model="form.parentMenuIdInput"
            clearable
            placeholder="直接输入菜单 id"
          />
        </div>
      </el-form-item>
    </el-form>
  </MglDialog>
</template>

<style scoped>
.batch-tip {
  margin: 0 0 16px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
  line-height: 1.5;
}

.parent-menu-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}
</style>
