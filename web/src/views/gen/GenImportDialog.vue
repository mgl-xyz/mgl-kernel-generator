<script setup lang="ts">
import { reactive, ref } from 'vue';
import { ElMessage } from 'element-plus';
import { Refresh, Search } from '@element-plus/icons-vue';
import MglDialog from '@/components/MglDialog.vue';
import { getDataNames, importTable, listDbTable } from '@/api/gen';

const emit = defineEmits<{
  success: [];
}>();

const visible = ref(false);
const dialogLoading = ref(false);
const listLoading = ref(false);
const total = ref(0);
const dataNameList = ref<string[]>([]);
const dbTableList = ref<any[]>([]);
const selectedTables = ref<string[]>([]);
const tableRef = ref();

const query = reactive({
  pageNum: 1,
  pageSize: 50,
  dataName: '',
  tableName: '',
  tableComment: ''
});

async function loadList() {
  if (!query.dataName) {
    return;
  }
  listLoading.value = true;
  try {
    const res: any = await listDbTable(query);
    dbTableList.value = res.r_page?.records || [];
    total.value = res.r_page?.total || 0;
  } finally {
    listLoading.value = false;
  }
}

async function show(dataName?: string) {
  visible.value = true;
  dialogLoading.value = true;
  selectedTables.value = [];
  query.pageNum = 1;
  query.tableName = '';
  query.tableComment = '';
  try {
    const res: any = await getDataNames();
    dataNameList.value = res.r_rows || [];
    query.dataName = dataName || dataNameList.value[0] || '';
    await loadList();
  } finally {
    dialogLoading.value = false;
  }
}

function handleQuery() {
  query.pageNum = 1;
  loadList();
}

function resetQuery() {
  query.tableName = '';
  query.tableComment = '';
  handleQuery();
}

function onDataNameChange() {
  query.pageNum = 1;
  loadList();
}

function clickRow(row: any) {
  tableRef.value?.toggleRowSelection(row);
}

function onSelect(rows: any[]) {
  selectedTables.value = rows.map((r) => r.tableName);
}

async function confirmImport() {
  if (!selectedTables.value.length) {
    ElMessage.warning('请选择要导入的表');
    return;
  }
  dialogLoading.value = true;
  try {
    await importTable({ tables: selectedTables.value.join(','), dataName: query.dataName });
    ElMessage.success('导入成功');
    visible.value = false;
    emit('success');
  } finally {
    dialogLoading.value = false;
  }
}

defineExpose({ show });
</script>

<template>
  <MglDialog
    v-model="visible"
    title="导入表"
    min-width="1024px"
    top="5vh"
    class="gen-import-dialog"
    :loading="dialogLoading"
  >
    <el-card shadow="never" class="import-search-card">
      <el-form :model="query" inline>
        <el-form-item label="数据源">
          <el-select
            v-model="query.dataName"
            filterable
            placeholder="请选择数据源"
            style="width: 180px"
            @change="onDataNameChange"
          >
            <el-option v-for="n in dataNameList" :key="n" :label="n" :value="n" />
          </el-select>
        </el-form-item>
        <el-form-item label="表名称">
          <el-input v-model="query.tableName" clearable placeholder="请输入表名称" @keyup.enter="handleQuery" />
        </el-form-item>
        <el-form-item label="表描述">
          <el-input v-model="query.tableComment" clearable placeholder="请输入表描述" @keyup.enter="handleQuery" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :icon="Search" @click="handleQuery">搜索</el-button>
          <el-button :icon="Refresh" @click="resetQuery">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-table
      ref="tableRef"
      v-loading="listLoading"
      :data="dbTableList"
      row-key="tableName"
      border
      stripe
      class="import-table"
      min-height="420"
      height="70vh"
      @row-click="clickRow"
      @selection-change="onSelect"
    >
      <el-table-column type="selection" width="48" align="center" />
      <el-table-column prop="tableName" label="表名称" min-width="160" show-overflow-tooltip />
      <el-table-column prop="tableComment" label="表描述" min-width="140" show-overflow-tooltip />
      <el-table-column prop="createTime" label="创建时间" width="168" show-overflow-tooltip />
      <el-table-column prop="updateTime" label="更新时间" width="168" show-overflow-tooltip />
      <template #empty>
        <el-empty description="暂无表，请切换数据源或调整搜索条件" />
      </template>
    </el-table>

    <div v-show="total > 0" class="import-pagination">
      <el-pagination
        v-model:current-page="query.pageNum"
        v-model:page-size="query.pageSize"
        layout="total, sizes, prev, pager, next"
        :page-sizes="[50, 100]"
        :total="total"
        background
        @change="loadList"
      />
    </div>

    <template #footer>
      <div class="import-footer">
        <span class="import-hint">已选 {{ selectedTables.length }} 张表</span>
        <div>
          <el-button @click="visible = false">取消</el-button>
          <el-button type="primary" :loading="dialogLoading" @click="confirmImport">确定导入</el-button>
        </div>
      </div>
    </template>
  </MglDialog>
</template>

<style scoped>
.import-search-card {
  margin-bottom: 12px;
  border: 1px solid var(--el-border-color-lighter);
}

.import-search-card :deep(.el-card__body) {
  padding: 12px 16px 4px;
}

.import-pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}

.import-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  gap: 12px;
}

.import-hint {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}
</style>
