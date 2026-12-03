<script setup lang="ts">
defineProps<{ label?: string }>()
</script>
<template>
  <div class="field">
    <label v-if="label">{{ label }}</label>
    <slot />
  </div>
</template>
