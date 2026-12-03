<script setup lang="ts">
const props = defineProps<{ modelValue: string; items: { name: string; label: string }[] }>()
const emit = defineEmits<{ 'update:modelValue': [v: string] }>()
</script>
<template>
  <div class="tabs">
    <button v-for="i in items" :key="i.name" class="tab" :class="{ 'is-active': modelValue === i.name }" @click="emit('update:modelValue', i.name)">
      {{ i.label }}
    </button>
  </div>
</template>
