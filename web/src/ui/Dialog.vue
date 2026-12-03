<script setup lang="ts">
import { computed, watch } from 'vue'
import X from 'reicon-vue/X'

const props = withDefaults(defineProps<{
  modelValue: boolean
  title?: string
  width?: number
  wide?: boolean
  loading?: boolean
  closeOnOverlay?: boolean
}>(), { width: 560, closeOnOverlay: true })
const emit = defineEmits<{ 'update:modelValue': [v: boolean] }>()
const widthStyle = computed(() => ({ width: `min(${props.width}px, 100%)` }))
function close() { if (!props.loading) emit('update:modelValue', false) }
function onOverlay() { if (props.closeOnOverlay && !props.loading) emit('update:modelValue', false) }
function onKey(e: KeyboardEvent) { if (e.key === 'Escape' && !props.loading) emit('update:modelValue', false) }
watch(() => props.modelValue, v => { if (v) window.addEventListener('keydown', onKey); else window.removeEventListener('keydown', onKey) })
</script>
<template>
  <Teleport to="body">
    <div v-if="modelValue" class="dialog-overlay" @mousedown="onOverlay">
      <div class="dialog" :class="{ 'dialog--wide': wide }" :style="widthStyle" @mousedown.stop>
        <button class="dialog__close" type="button" aria-label="关闭" @click="close"><X /></button>
        <h3 v-if="title" class="dialog__title">{{ title }}</h3>
        <div class="dialog__body"><slot /></div>
        <div v-if="$slots.footer" class="dialog__footer"><slot name="footer" /></div>
      </div>
    </div>
  </Teleport>
</template>
