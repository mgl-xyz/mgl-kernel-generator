import { createRouter, createWebHistory } from 'vue-router';
import GenList from '@/views/GenList.vue';
import DataSource from '@/views/DataSource.vue';
import AiModels from '@/views/AiModels.vue';
import Templates from '@/views/Templates.vue';

export default createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/gen' },
    { path: '/gen', component: GenList },
    { path: '/datasource', component: DataSource },
    { path: '/templates', component: Templates },
    { path: '/ai', component: AiModels }
  ]
});
