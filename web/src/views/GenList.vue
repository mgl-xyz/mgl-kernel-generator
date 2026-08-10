<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { delTable, getDataNames, listTable, synchDb } from '@/api/gen';
import { Delete, Download, EditPen, Plus, Refresh, Search, Setting, View } from '@element-plus/icons-vue';
import GenEditDialog from '@/views/gen/GenEditDialog.vue';
import GenImportDialog from '@/views/gen/GenImportDialog.vue';
import GenBatchCommonDialog from '@/views/gen/GenBatchCommonDialog.vue';
import GenBatchAiDialog from '@/views/gen/GenBatchAiDialog.vue';
import GenPreviewDialog from '@/views/gen/GenPreviewDialog.vue';
import GenGenerateDialog from '@/views/gen/GenGenerateDialog.vue';

const loading = ref(true);
const tableList = ref<any[]>([]);
const total = ref(0);
const ids = ref<string[]>([]);
const dataNameList = ref<string[]>([]);
const query = reactive({ pageNum: 1, pageSize: 50, tableName: '', tableComment: '', dataName: '' });

const genEditDialogRef = ref<InstanceType<typeof GenEditDialog>>();
const genImportDialogRef = ref<InstanceType<typeof GenImportDialog>>();
const genBatchDialogRef = ref<InstanceType<typeof GenBatchCommonDialog>>();
const genBatchAiDialogRef = ref<InstanceType<typeof GenBatchAiDialog>>();
const genPreviewDialogRef = ref<InstanceType<typeof GenPreviewDialog>>();
const genGenerateDialogRef = ref<InstanceType<typeof GenGenerateDialog>>();

const selectedRows = computed(() => {
  if (!ids.value.length) {
    return [];
  }
  const set = new Set(ids.value);
  return tableList.value.filter((r) => set.has(String(r.tableId)));
});

function rowIndex(index: number) {
  return (query.pageNum - 1) * query.pageSize + index + 1;
}

async function loadList() {
  loading.value = true;
  try {
    const res: any = await listTable(query);
    tableList.value = res.r_page.records;
    total.value = res.r_page.total;
  } finally {
    loading.value = false;
  }
}

async function loadDataNames() {
  const res: any = await getDataNames();
  dataNameList.value = res.r_rows || [];
}

function onSelect(rows: any[]) {
  ids.value = rows.map((r) => String(r.tableId));
}

function buildEditIdQueue(currentId: string | number) {
  if (!ids.value.length) {
    return [currentId];
  }
  const set = new Set(ids.value);
  return tableList.value.filter((r) => set.has(String(r.tableId))).map((r) => r.tableId);
}

function requireSelection(message = '请先勾选要操作的表'): any[] | null {
  if (!selectedRows.value.length) {
    ElMessage.warning(message);
    return null;
  }
  return selectedRows.value;
}

function handleEdit(row?: any) {
  const tableId = row?.tableId ?? ids.value[0];
  if (tableId == null || tableId === '') {
    ElMessage.warning('请选择要修改的表');
    return;
  }
  genEditDialogRef.value?.openDialog(row ?? tableId, buildEditIdQueue(tableId));
}

function openImport() {
  genImportDialogRef.value?.show(query.dataName);
}

function openBatchCommon() {
  const rows = requireSelection('请先勾选要批量修改的表');
  if (!rows) {
    return;
  }
  genBatchDialogRef.value?.openDialog(ids.value, rows);
}

function openBatchAi() {
  const rows = requireSelection('请先勾选要用 AI 批量修改的表');
  if (!rows) {
    return;
  }
  genBatchAiDialogRef.value?.openDialog(ids.value, rows);
}

function openGenerate(row?: any) {
  const rows = row ? [row] : requireSelection('请选择要生成的表');
  if (!rows?.length) {
    return;
  }
  genGenerateDialogRef.value?.openDialog(rows);
}

function handlePreview(row: any) {
  genPreviewDialogRef.value?.open(row.tableId);
}

async function handleDelete(row?: any) {
  if (!row) {
    const rows = requireSelection('请选择要删除的表');
    if (!rows) {
      return;
    }
  }
  const tid = row ? String(row.tableId) : ids.value.join(',');
  await ElMessageBox.confirm(`确认删除表 ${tid}？`);
  await delTable(tid);
  ElMessage.success('删除成功');
  loadList();
}

async function handleSync(row: any) {
  await ElMessageBox.confirm(`同步表 ${row.tableName}？`);
  await synchDb(row.tableId);
  ElMessage.success('同步成功');
}

function resetQuery() {
  query.tableName = '';
  query.tableComment = '';
  query.dataName = '';
  query.pageNum = 1;
  loadList();
}

onMounted(() => {
  loadList();
  loadDataNames();
});
</script>

<template>
  <div class="page-wrap">
    <el-card shadow="hover" class="search-card">
      <el-form :model="query" inline>
        <el-form-item label="数据源">
          <el-select v-model="query.dataName" clearable filterable placeholder="全部" style="width: 160px">
            <el-option v-for="n in dataNameList" :key="n" :label="n" :value="n" />
          </el-select>
        </el-form-item>
        <el-form-item label="表名称">
          <el-input v-model="query.tableName" clearable placeholder="请输入表名称" @keyup.enter="loadList" />
        </el-form-item>
        <el-form-item label="表描述">
          <el-input v-model="query.tableComment" clearable placeholder="请输入表描述" @keyup.enter="loadList" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :icon="Search" @click="loadList">搜索</el-button>
          <el-button :icon="Refresh" @click="resetQuery">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card shadow="hover" class="table-card">
      <template #header>
        <div class="card-toolbar">
          <el-button type="primary" plain :icon="Download" :disabled="!ids.length" @click="openGenerate()">生成</el-button>
          <el-button type="info" plain :icon="Plus" @click="openImport">导入</el-button>
          <el-button type="warning" plain :icon="Setting" :disabled="!ids.length" @click="openBatchCommon">公共属性</el-button>
          <el-button type="primary" plain :disabled="!ids.length" @click="openBatchAi">AI 批量修改</el-button>
          <el-button type="success" plain :icon="EditPen" :disabled="ids.length !== 1" @click="handleEdit()">修改</el-button>
          <el-button type="danger" plain :icon="Delete" :disabled="!ids.length" @click="handleDelete()">删除</el-button>
        </div>
      </template>

      <el-table
        v-loading="loading"
        element-loading-text="加载中..."
        :data="tableList"
        border
        stripe
        @selection-change="onSelect"
      >
        <el-table-column type="selection" width="48" align="center" />
        <el-table-column label="序号" width="56" align="center">
          <template #default="{ $index }">{{ rowIndex($index) }}</template>
        </el-table-column>
        <el-table-column prop="dataName" label="数据源" width="120" align="center" show-overflow-tooltip />
        <el-table-column prop="tableName" label="表名称" min-width="140" align="center" show-overflow-tooltip />
        <el-table-column prop="tableComment" label="表描述" min-width="120" align="center" show-overflow-tooltip />
        <el-table-column prop="className" label="实体" width="120" align="center" show-overflow-tooltip />
        <el-table-column label="操作" width="220" align="center" fixed="right">
          <template #default="{ row }">
            <el-tooltip content="预览" placement="top">
              <el-button link type="primary" :icon="View" @click="handlePreview(row)" />
            </el-tooltip>
            <el-tooltip content="编辑" placement="top">
              <el-button link type="primary" :icon="EditPen" @click="handleEdit(row)" />
            </el-tooltip>
            <el-tooltip content="同步" placement="top">
              <el-button link type="primary" :icon="Refresh" @click="handleSync(row)" />
            </el-tooltip>
            <el-tooltip content="生成" placement="top">
              <el-button link type="primary" :icon="Download" @click="openGenerate(row)" />
            </el-tooltip>
            <el-tooltip content="删除" placement="top">
              <el-button link type="danger" :icon="Delete" @click="handleDelete(row)" />
            </el-tooltip>
          </template>
        </el-table-column>
        <template #empty>
          <el-empty description="暂无数据，请先导入表结构" />
        </template>
      </el-table>

      <div v-show="total > 0" class="table-footer">
        <el-pagination
          v-model:current-page="query.pageNum"
          v-model:page-size="query.pageSize"
          layout="total, prev, pager, next,sizes"
          :total="total"
          background
          :page-sizes="[50, 100,200]"
          @change="loadList"
        />
      </div>
    </el-card>

    <GenEditDialog ref="genEditDialogRef" @success="loadList" />
    <GenImportDialog ref="genImportDialogRef" @success="loadList" />
    <GenBatchCommonDialog ref="genBatchDialogRef" @success="loadList" />
    <GenBatchAiDialog ref="genBatchAiDialogRef" @success="loadList" />
    <GenPreviewDialog ref="genPreviewDialogRef" />
    <GenGenerateDialog ref="genGenerateDialogRef" />
  </div>
</template>
