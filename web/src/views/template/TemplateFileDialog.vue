<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { ElMessage } from 'element-plus';
import MglDialog from '@/components/MglDialog.vue';
import type { ExportPartOption } from '@/api/template';
import {
  defaultTemplateFilePath,
  SQL_DB_OPTIONS,
  starterTemplateContent
} from '@/utils/templateParts';

const emit = defineEmits<{
  saved: [payload: {
    filePath: string;
    content: string;
    partKey: string;
    tplCategory: string;
    sqlDbKind: string;
  }];
}>();

const visible = ref(false);
const saving = ref(false);
const partOptions = ref<ExportPartOption[]>([]);
const existingPaths = ref<Set<string>>(new Set());

const form = reactive({
  partKey: 'domain',
  tplCategory: 'crud',
  sqlDbKind: 'mysql',
  filePath: '',
  content: ''
});

const isSqlPart = computed(() => form.partKey === 'sql');
const dialogTitle = computed(() => '新建模板文件');

watch(
  () => [form.partKey, form.tplCategory, form.sqlDbKind] as const,
  () => {
    if (!visible.value) return;
    form.filePath = defaultTemplateFilePath(form.partKey, form.tplCategory, form.sqlDbKind);
    if (!form.content.trim()) {
      form.content = starterTemplateContent(form.partKey);
    }
  }
);

function open(opts: { partOptions: ExportPartOption[]; existing: string[]; defaultPartKey?: string }) {
  partOptions.value = opts.partOptions;
  existingPaths.value = new Set(opts.existing);
  const partKey = opts.defaultPartKey || opts.partOptions[0]?.value || 'domain';
  Object.assign(form, {
    partKey,
    tplCategory: 'crud',
    sqlDbKind: 'mysql',
    filePath: defaultTemplateFilePath(partKey, 'crud', 'mysql'),
    content: starterTemplateContent(partKey)
  });
  visible.value = true;
}

async function submit() {
  const path = form.filePath.trim();
  if (!path) {
    ElMessage.warning('请填写模板路径');
    return;
  }
  if (!path.endsWith('.tmpl')) {
    ElMessage.warning('路径应以 .tmpl 结尾');
    return;
  }
  if (existingPaths.value.has(path)) {
    ElMessage.warning('该路径已存在，请修改路径或编辑已有文件');
    return;
  }
  saving.value = true;
  try {
    emit('saved', {
      filePath: path,
      content: form.content,
      partKey: form.partKey,
      tplCategory: form.tplCategory,
      sqlDbKind: form.sqlDbKind
    });
    visible.value = false;
  } finally {
    saving.value = false;
  }
}

defineExpose({ open });
</script>

<template>
  <MglDialog
    v-model="visible"
    :title="dialogTitle"
    width="720px"
    top="8vh"
    :confirm-loading="saving"
    @confirm="submit"
  >
    <el-form label-width="108px">
      <el-form-item label="模板类型" required>
        <el-select v-model="form.partKey" style="width: 100%">
          <el-option v-for="p in partOptions" :key="p.value" :label="p.label" :value="p.value" />
        </el-select>
      </el-form-item>
      <el-form-item label="页面类别">
        <el-radio-group v-model="form.tplCategory">
          <el-radio value="crud">CRUD</el-radio>
          <el-radio value="tree">树表</el-radio>
          <el-radio value="all">通用</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item v-if="isSqlPart" label="SQL 库类型">
        <el-select v-model="form.sqlDbKind" style="width: 100%">
          <el-option v-for="db in SQL_DB_OPTIONS" :key="db.value" :label="db.label" :value="db.value" />
        </el-select>
      </el-form-item>
      <el-form-item label="文件路径" required>
        <el-input v-model="form.filePath" placeholder="如 go/java/controller.java.tmpl" />
      </el-form-item>
      <el-form-item label="初始内容">
        <el-input
          v-model="form.content"
          type="textarea"
          :rows="14"
          class="code-input"
          placeholder="Go text/template 内容"
        />
      </el-form-item>
    </el-form>
  </MglDialog>
</template>

<style scoped>
.code-input :deep(textarea) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  line-height: 1.5;
}
</style>
