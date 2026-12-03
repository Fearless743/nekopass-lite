<script setup lang="ts">
defineProps<{ modelValue: boolean | undefined; disabled?: boolean; label?: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean] }>()
</script>
<template>
  <label class="check">
    <input type="checkbox" :checked="modelValue" :disabled="disabled" @change="emit('update:modelValue', ($event.target as HTMLInputElement).checked)" />
    <slot>{{ label }}</slot>
  </label>
</template>
