<script setup lang="ts">
withDefaults(defineProps<{ rows?: number; height?: number }>(), { rows: 4, height: 16 })
</script>
<template>
  <div style="display: flex; flex-direction: column; gap: 12px">
    <div v-for="i in rows" :key="i" class="skeleton" :style="{ height: `${height}px`, width: i === rows ? '60%' : '100%' }" />
  </div>
</template>
