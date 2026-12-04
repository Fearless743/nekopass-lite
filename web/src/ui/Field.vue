<script setup lang="ts">
defineProps<{ label?: string; error?: string }>()
</script>
<template>
  <div class="field">
    <label v-if="label">{{ label }}</label>
    <slot />
    <p v-if="error" class="field-error" role="alert">{{ error }}</p>
  </div>
</template>
