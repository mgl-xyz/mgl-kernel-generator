<template>
  <el-container class="layout">
    <el-aside width="210px" class="aside">
      <div class="brand">mgl-gen</div>
      <el-menu
        class="nav-menu"
        :default-active="route.path"
        router
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409eff"
      >
        <el-menu-item index="/gen">
          <el-icon><Document /></el-icon>
          <span>代码生成</span>
        </el-menu-item>
        <el-menu-item index="/datasource">
          <el-icon><Coin /></el-icon>
          <span>数据源</span>
        </el-menu-item>
        <el-menu-item index="/templates">
          <el-icon><Files /></el-icon>
          <span>模板管理</span>
        </el-menu-item>
        <el-menu-item index="/ai">
          <el-icon><Cpu /></el-icon>
          <span>AI 模型</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    <el-container class="main-wrap">
      <el-header class="header" height="50px">
        <span class="header-title">{{ pageTitle }}</span>
      </el-header>
      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import { Coin, Cpu, Document, Files } from '@element-plus/icons-vue';

const route = useRoute();

const pageTitle = computed(() => {
  if (route.path.startsWith('/datasource')) return '数据源管理';
  if (route.path.startsWith('/templates')) return '模板管理';
  if (route.path.startsWith('/ai')) return 'AI 模型';
  return '代码生成';
});
</script>

<style scoped>
.layout {
  height: 100%;
  min-width: 1024px;
  overflow: hidden;
}

.aside {
  background: #304156;
  overflow: hidden;
}

.brand {
  height: 50px;
  line-height: 50px;
  padding: 0 20px;
  color: #fff;
  font-size: 16px;
  font-weight: 600;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}

.nav-menu {
  border-right: none;
}

.main-wrap {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.header {
  display: flex;
  align-items: center;
  padding: 0 16px;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
}

.header-title {
  font-size: 15px;
  font-weight: 500;
  color: #303133;
}

.main {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 10px;
  --el-main-padding: 0;
  background: #f0f2f5;
}
</style>
