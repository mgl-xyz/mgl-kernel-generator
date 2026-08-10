<script setup lang="ts">
import { ref, watch } from 'vue';

const props = withDefaults(
  defineProps<{
    modelValue: boolean;
    loading?: boolean;
    confirmLoading?: boolean;
    showFooter?: boolean;
    skeletonRows?: number;
  }>(),
  {
    loading: false,
    confirmLoading: false,
    showFooter: true,
    skeletonRows: 4
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  confirm: [];
  closed: [];
}>();

const internalLoading = ref(props.loading);
const hasContentBeenShown = ref(false);

watch(
  () => props.loading,
  (v) => {
    internalLoading.value = v;
    if (!v) {
      hasContentBeenShown.value = true;
    }
  },
  { immediate: true }
);

watch(
  () => props.modelValue,
  (visible) => {
    if (visible) {
      hasContentBeenShown.value = true;
    } else {
      hasContentBeenShown.value = false;
      emit('closed');
    }
  }
);

function onClose() {
  emit('update:modelValue', false);
}
</script>

<template>
  <el-dialog
    v-bind="$attrs"
    :model-value="modelValue"
    append-to-body
    destroy-on-close
    :lock-scroll="true"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div
      v-loading="internalLoading"
      element-loading-text="加载中..."
      class="mgl-dialog-body"
    >
      <template v-if="!internalLoading || hasContentBeenShown">
        <slot />
      </template>
      <el-skeleton v-else :rows="skeletonRows" animated />
    </div>
    <template v-if="showFooter" #footer>
      <slot name="footer">
        <el-button @click="onClose">取消</el-button>
        <el-button type="primary" :loading="confirmLoading || loading" @click="emit('confirm')">确定</el-button>
      </slot>
    </template>
  </el-dialog>
</template>

<style scoped>
.mgl-dialog-body {
  position: relative;
  min-height: 120px;
}
</style>
