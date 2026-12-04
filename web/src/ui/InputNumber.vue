<script setup lang="ts">
const props = withDefaults(defineProps<{
  modelValue: number | null | undefined
  min?: number
  max?: number
  precision?: number
  placeholder?: string
  disabled?: boolean
  error?: boolean
}>(), { min: -Infinity, max: Infinity, precision: 0, placeholder: '', error: false })
const emit = defineEmits<{ 'update:modelValue': [value: number | null] }>()
function clamp(v: number) {
  if (Number.isNaN(v)) return null
  const p = Math.pow(10, props.precision)
  const r = Math.round(v * p) / p
  return Math.min(props.max, Math.max(props.min, r))
}
function onInput(e: Event) {
  const raw = (e.target as HTMLInputElement).value
  if (raw === '') { emit('update:modelValue', null); return }
  emit('update:modelValue', clamp(Number(raw)))
}
</script>
<template>
  <div class="field">
    <label v-if="$slots.label"><slot name="label" /></label>
    <input
      class="input"
      :class="{ 'is-error': error, 'is-disabled': disabled }"
      type="number"
      inputmode="numeric"
      :value="modelValue ?? ''"
      :placeholder="placeholder"
      :min="min"
      :max="max"
      :disabled="disabled"
      :aria-invalid="error || undefined"
      @input="onInput"
    />
  </div>
</template>
