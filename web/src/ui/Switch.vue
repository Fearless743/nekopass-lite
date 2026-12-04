<script setup lang="ts">
defineProps<{ modelValue: boolean | undefined; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean] }>()
</script>
<template>
  <label class="switch">
    <input type="checkbox" :checked="modelValue" :disabled="disabled" @change="emit('update:modelValue', ($event.target as HTMLInputElement).checked)" />
    <span class="switch-track" />
  </label>
</template>
