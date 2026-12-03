<script setup lang="ts">
const props = defineProps<{ modelValue: string | number; options: { label: string; value: string | number }[]; disabled?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [v: string | number] }>()
</script>
<template>
  <div class="radio-group">
    <label v-for="o in options" :key="String(o.value)" class="radio-row">
      <input type="radio" :checked="modelValue === o.value" :disabled="disabled" @change="emit('update:modelValue', o.value)" />
      <span>{{ o.label }}</span>
    </label>
  </div>
</template>
