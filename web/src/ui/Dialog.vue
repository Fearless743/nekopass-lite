<script setup lang="ts">
import { computed, watch } from 'vue'
import { X } from 'reicon-vue'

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
    <Transition name="dialog">
      <div v-if="modelValue" class="dialog-overlay" @mousedown="onOverlay">
        <div class="dialog" :class="{ 'dialog--wide': wide }" :style="widthStyle" @mousedown.stop>
          <button class="dialog__close" type="button" aria-label="关闭" @click="close"><X /></button>
          <h3 v-if="title" class="dialog__title">{{ title }}</h3>
          <div class="dialog__body"><slot /></div>
          <div v-if="$slots.footer" class="dialog__footer"><slot name="footer" /></div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
<style scoped>
.dialog-enter-active, .dialog-leave-active { transition: opacity .16s ease; }
.dialog-enter-from, .dialog-leave-to { opacity: 0; }
.dialog-enter-active .dialog, .dialog-leave-active .dialog { transition: transform .16s ease, opacity .16s ease; }
.dialog-enter-from .dialog, .dialog-leave-to .dialog { transform: translateY(8px) scale(.98); opacity: 0; }
@media (prefers-reduced-motion: reduce) {
  .dialog-enter-active, .dialog-leave-active, .dialog-enter-active .dialog, .dialog-leave-active .dialog { transition: none; }
}
</style>
