<script setup lang="ts">
withDefaults(defineProps<{ type?: 'error' | 'warning' | 'info'; title: string; closable?: boolean }>(), { type: 'error', closable: false })
const emit = defineEmits<{ close: [] }>()
</script>
<template>
  <div class="alert" :class="`alert--${type}`" role="alert">
    <strong>{{ title }}</strong>
    <button v-if="closable" type="button" aria-label="关闭" @click="emit('close')">
      <svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M8 8l8 8m0-8l-8 8" /></svg>
    </button>
  </div>
</template>
<style scoped>
.alert { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 12px 16px; border-radius: var(--r-s); font-size: 14px; }
.alert--error { background: rgba(196, 43, 28, 0.08); color: var(--danger); }
:root.dark .alert--error { background: rgba(255, 69, 58, 0.12); }
.alert--warning { background: rgba(138, 97, 0, 0.08); color: #8a6100; }
:root.dark .alert--warning { background: rgba(185, 138, 0, 0.12); color: #e5ad00; }
.alert--info { background: var(--accent-soft); color: var(--accent); }
.alert button { width: 28px; height: 28px; border-radius: 6px; display: inline-flex; align-items: center; justify-content: center; }
.alert button:hover { background: rgba(0, 0, 0, 0.06); }
.alert .ui-icon { width: 16px; height: 16px; }
</style>
