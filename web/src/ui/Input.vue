<script setup lang="ts">
import { ref } from 'vue'
import { Eye, EyeOff } from 'reicon-vue'

const props = withDefaults(defineProps<{
  modelValue: string | number | undefined | null
  type?: string
  placeholder?: string
  rows?: number
  clearable?: boolean
  showPassword?: boolean
  disabled?: boolean
  error?: boolean
  maxlength?: number
  unit?: string
  append?: string
  autocomplete?: string
}>(), { type: 'text', rows: 4, clearable: false, showPassword: false, disabled: false, error: false })

const emit = defineEmits<{ 'update:modelValue': [value: string]; clear: [] }>()
const shown = ref(props.type !== 'password')
function onInput(e: Event) { emit('update:modelValue', (e.target as HTMLInputElement).value) }
function togglePassword() { shown.value = !shown.value }
function onClear() { emit('update:modelValue', ''); emit('clear') }
</script>
<template>
  <div class="field">
    <label v-if="$slots.label"><slot name="label" /></label>
    <div class="input-wrap" :class="{ 'input-wrap--unit': unit }">
      <div class="input-group" :class="{ 'has-eye': showPassword }">
        <textarea
          v-if="type === 'textarea'"
          class="input"
          :class="{ tall: rows >= 8, 'is-error': error, 'is-disabled': disabled }"
          :value="modelValue"
          :rows="rows"
          :placeholder="placeholder"
          :maxlength="maxlength"
          :disabled="disabled"
          :aria-invalid="error || undefined"
          @input="onInput"
        />
        <input
          v-else
          class="input"
          :class="{ 'is-error': error, 'is-disabled': disabled }"
          :type="showPassword && shown ? 'text' : type"
          :value="modelValue"
          :placeholder="placeholder"
          :maxlength="maxlength"
          :disabled="disabled"
          :aria-invalid="error || undefined"
          :autocomplete="autocomplete || 'off'"
          @input="onInput"
        />
        <span v-if="append" class="input-group__append">{{ append }}</span>
      </div>
      <span v-if="unit" class="unit">{{ unit }}</span>
      <button v-if="showPassword" class="eye" type="button" :aria-label="shown ? '隐藏密码' : '显示密码'" @click="togglePassword">
        <component :is="shown ? EyeOff : Eye" />
      </button>
      <button v-if="clearable && modelValue" class="eye" type="button" aria-label="清空" @click="onClear">
        <svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M8 8l8 8m0-8l-8 8" /></svg>
      </button>
    </div>
  </div>
</template>
