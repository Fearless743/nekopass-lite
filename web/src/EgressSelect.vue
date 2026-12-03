<script setup lang="ts">
import Icon from './Icon.vue'
import type { EgressOption } from './egress-options'
import Select from './ui/Select.vue'

const props = defineProps<{ modelValue?: string; options: EgressOption[]; disabled?: boolean; clearable?: boolean; placeholder?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string]; clear: [] }>()
</script>
<template>
  <Select
    :model-value="modelValue || ''"
    :options="options.map(o => ({ value: o.value, label: o.name, hint: o.kind === 'direct' ? undefined : o.kind === 'group' ? '节点组' : undefined, kind: o.kind }))"
    :disabled="disabled"
    :clearable="clearable"
    :placeholder="placeholder || '请选择出口节点或节点组'"
    @update:model-value="emit('update:modelValue', $event as string)"
    @clear="emit('clear')"
  >
    <template #trigger="{ label, selected }">
      <span class="sel-row">
        <Icon :name="selected?.[0]?.kind === 'group' ? 'folder' : 'node'" />
        <span>{{ label }}</span>
      </span>
    </template>
    <template #option="{ option }">
      <Icon :name="option.kind === 'group' ? 'folder' : option.kind === 'node' ? 'node' : 'switch'" />
      <span>{{ option.label }}</span>
      <small>{{ option.kind === 'group' ? '节点组' : option.kind === 'node' ? '单个节点' : '直转' }}</small>
    </template>
  </Select>
</template>
<style scoped>
.sel-row { display: inline-flex; align-items: center; gap: 8px; flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
:deep(.select-option) { gap: 8px; }
:deep(.select-option span) { flex: 1; }
</style>
