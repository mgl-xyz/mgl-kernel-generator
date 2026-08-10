<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue';
import { ElMessage, ElMessageBox } from 'element-plus';
import { CopyDocument, Delete, EditPen, Plus, Search } from '@element-plus/icons-vue';
import { addDataSource, delDataSource, getDataSource, listDataSource, testDataSource, updateDataSource } from '@/api/datasource';
import {
  applyDbTypeDefaults,
  createEmptyForm,
  SUPPORTED_DB_TYPE_OPTIONS,
  getDbTypePreset,
  type DataSourceForm,
} from '@/utils/dbDefaults';

const loading = ref(true);
const list = ref<any[]>([]);
const total = ref(0);
const query = reactive({ pageNum: 1, pageSize: 20, name: '' });
const visible = ref(false);
const isCopyMode = ref(false);
const skipTypeWatch = ref(false);

const form = reactive<DataSourceForm>(createEmptyForm('MYSQL'));

const preset = computed(() => getDbTypePreset(form.dbType));
const dialogTitle = computed(() => {
  if (form.id) {
    return '编辑数据源';
  }
  if (isCopyMode.value) {
    return '复制数据源';
  }
  return '新增数据源';
});

watch(
  () => form.dbType,
  (type, prev) => {
    if (skipTypeWatch.value || !visible.value || type === prev) return;
    applyDbTypeDefaults(form, type);
  }
);

async function load() {
  loading.value = true;
  try {
    const res: any = await listDataSource(query);
    list.value = res.r_page.records;
    total.value = res.r_page.total;
  } finally {
    loading.value = false;
  }
}

async function openAdd() {
  skipTypeWatch.value = true;
  isCopyMode.value = false;
  Object.assign(form, createEmptyForm('MYSQL'));
  visible.value = true;
  await nextTick();
  skipTypeWatch.value = false;
}

function fillFormFromRow(row: any, opts?: { asCopy?: boolean }) {
  const baseName = String(row.name ?? '').trim() || 'datasource';
  Object.assign(form, {
    id: opts?.asCopy ? undefined : row.id,
    name: opts?.asCopy ? suggestCopyName(baseName) : baseName,
    dbType: row.dbType ?? 'MYSQL',
    host: row.host ?? '',
    port: row.port ?? 3306,
    databaseName: row.databaseName ?? '',
    username: row.username ?? '',
    password: row.password ?? '',
    schemaName: row.schemaName ?? '',
    jdbcUrl: row.jdbcUrl ?? '',
    enabled: row.enabled ?? true
  });
}

function suggestCopyName(base: string) {
  const names = new Set(list.value.map((r) => r.name));
  let candidate = `${base}_copy`;
  let n = 2;
  while (names.has(candidate)) {
    candidate = `${base}_copy${n++}`;
  }
  return candidate;
}

async function openEdit(row: any) {
  skipTypeWatch.value = true;
  isCopyMode.value = false;
  const res: any = await getDataSource(row.id);
  fillFormFromRow(res.r_data ?? row);
  visible.value = true;
  await nextTick();
  skipTypeWatch.value = false;
}

async function copyDataSource(row: any) {
  skipTypeWatch.value = true;
  isCopyMode.value = true;
  try {
    const res: any = await getDataSource(row.id);
    fillFormFromRow(res.r_data ?? row, { asCopy: true });
    visible.value = true;
    ElMessage.info('已载入副本，请确认名称后保存');
  } finally {
    await nextTick();
    skipTypeWatch.value = false;
  }
}

function onDialogClosed() {
  isCopyMode.value = false;
}

async function save() {
  if (!form.name.trim()) {
    ElMessage.warning('请输入数据源名称');
    return;
  }
  if (form.id) await updateDataSource(form);
  else await addDataSource(form);
  ElMessage.success(isCopyMode.value ? '复制成功' : '保存成功');
  visible.value = false;
  isCopyMode.value = false;
  load();
}

async function testConn() {
  await testDataSource(form);
  ElMessage.success('连接成功');
}

async function remove(row: any) {
  await ElMessageBox.confirm(`确认删除数据源「${row.name}」？`, '提示', { type: 'warning' });
  await delDataSource(String(row.id));
  ElMessage.success('已删除');
  load();
}

function dbTypeTagType(dbType: string) {
  switch (dbType) {
    case 'POSTGRESQL':
      return 'primary';
    case 'MYSQL':
      return 'success';
    default:
      return 'info';
  }
}

function formatCell(val: unknown) {
  return val === null || val === undefined || val === '' ? '—' : String(val);
}

onMounted(load);
</script>

<template>
  <div class="page-wrap">
    <el-card shadow="hover" class="search-card">
      <el-form :model="query" inline>
        <el-form-item label="名称">
          <el-input v-model="query.name" clearable placeholder="输入数据源名称" @keyup.enter="load" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :icon="Search" @click="load">搜索</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card shadow="hover" class="table-card">
      <template #header>
        <div class="card-toolbar">
          <el-button type="primary" plain :icon="Plus" @click="openAdd">新增</el-button>
        </div>
      </template>

      <el-table
        v-loading="loading"
        element-loading-text="加载中..."
        :data="list"
        class="data-table"
        border
        stripe
      >
        <el-table-column prop="name" label="名称" min-width="120" show-overflow-tooltip />
        <el-table-column prop="dbType" label="类型" width="140">
          <template #default="{ row }">
            <el-tag :type="dbTypeTagType(row.dbType)" effect="light" round>{{ row.dbType }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="host" label="主机" min-width="140" show-overflow-tooltip />
        <el-table-column prop="port" label="端口" width="88" align="center" />
        <el-table-column prop="databaseName" label="库名" min-width="120">
          <template #default="{ row }">{{ formatCell(row.databaseName) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right" align="center">
          <template #default="{ row }">
            <el-button link type="primary" :icon="EditPen" @click="openEdit(row)">编辑</el-button>
            <el-button link type="primary" :icon="CopyDocument" @click="copyDataSource(row)">复制</el-button>
            <el-button link type="danger" :icon="Delete" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div v-show="total > 0" class="table-footer">
        <el-pagination
          v-model:current-page="query.pageNum"
          v-model:page-size="query.pageSize"
          layout="total, prev, pager, next"
          :total="total"
          background
          @change="load"
        />
      </div>
    </el-card>

    <el-dialog
      v-model="visible"
      :title="dialogTitle"
      width="560px"
      class="ds-dialog"
      destroy-on-close
      align-center
      @closed="onDialogClosed"
    >
      <el-form label-width="88px" class="ds-form" @submit.prevent>
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="请输入数据源显示名称" maxlength="64" show-word-limit />
        </el-form-item>
        <el-form-item label="类型" required>
          <el-select v-model="form.dbType" style="width: 100%">
            <el-option v-for="opt in SUPPORTED_DB_TYPE_OPTIONS" :key="opt.value" :label="opt.label" :value="opt.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="主机" required>
          <el-input v-model="form.host" placeholder="127.0.0.1" />
        </el-form-item>
        <el-form-item label="端口" required>
          <el-input-number v-model="form.port" :min="1" :max="65535" controls-position="right" style="width: 100%" />
        </el-form-item>
        <el-form-item label="库名">
          <el-input v-model="form.databaseName" :placeholder="preset.databasePlaceholder" />
        </el-form-item>
        <el-form-item label="用户" required>
          <el-input v-model="form.username" :placeholder="preset.username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" type="password" show-password placeholder="连接密码" />
        </el-form-item>
        <el-form-item v-if="preset.showSchema" label="Schema">
          <el-input v-model="form.schemaName" :placeholder="preset.schemaName || 'public'" />
        </el-form-item>
        <el-form-item label="JDBC URL">
          <el-input
            v-model="form.jdbcUrl"
            type="textarea"
            :rows="2"
            :placeholder="preset.jdbcPlaceholder + '（可选，覆盖上面连接信息）'"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="testConn">测试连接</el-button>
          <el-button @click="visible = false">取消</el-button>
          <el-button type="primary" @click="save">保存</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.data-table {
  width: 100%;
}

.ds-form :deep(.el-form-item) {
  margin-bottom: 18px;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
