<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { Teleport } from 'vue'
import { ChevronDown, Check } from 'reicon-vue'

export type SelectOption = { value: string | number | boolean; label: string; disabled?: boolean; hint?: string; kind?: string }

const props = withDefaults(defineProps<{
  modelValue: string | number | string[] | number[] | boolean | null | undefined
  options: SelectOption[]
  multiple?: boolean
  filterable?: boolean
  clearable?: boolean
  disabled?: boolean
  placeholder?: string
  column?: boolean
  error?: boolean
}>(), { multiple: false, filterable: false, clearable: false, disabled: false, placeholder: '', column: false, error: false })

const emit = defineEmits<{ 'update:modelValue': [value: any]; clear: [] }>()

const open = ref(false)
const query = ref('')
const anchor = ref<HTMLElement | null>(null)
const panelStyle = ref<Record<string, string>>({})

const selected = computed(() => {
  if (props.multiple) return props.options.filter(o => (props.modelValue as any[]).includes(o.value))
  const hit = props.options.find(o => o.value === props.modelValue)
  return hit ? [hit] : []
})
const labelText = computed(() => selected.value.map(o => o.label).join('，') || '')
const multiVal = computed(() => (props.modelValue as any[]) || [])
const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return props.options
  return props.options.filter(o => o.label.toLowerCase().includes(q) || (o.hint || '').toLowerCase().includes(q))
})

async function toggle() {
  if (props.disabled) return
  open.value = !open.value
  if (open.value && props.column && anchor.value) {
    await nextTick()
    const r = anchor.value.getBoundingClientRect()
    const w = Math.max(r.width, 160)
    panelStyle.value = {
      top: `${Math.min(r.bottom + 8, Math.max(64, window.innerHeight - 320))}px`,
      left: `${Math.max(8, Math.min(r.left, window.innerWidth - w - 16))}px`,
      width: `${w}px`,
    }
  }
}
function pick(o: SelectOption) {
  if (o.disabled) return
  if (props.multiple) {
    const arr = [...((props.modelValue as any[]) || [])]
    const i = arr.indexOf(o.value)
    if (i >= 0) arr.splice(i, 1); else arr.push(o.value)
    emit('update:modelValue', arr)
  } else {
    emit('update:modelValue', o.value)
    open.value = false
  }
}
function removeValue(v: string | number, e: MouseEvent) { e.stopPropagation(); if (props.multiple) { const arr = ((props.modelValue as any[]) || []).filter(x => x !== v); emit('update:modelValue', arr) } }
function clearAll(e: MouseEvent) { e.stopPropagation(); emit('update:modelValue', props.multiple ? [] : ''); emit('clear'); open.value = false }
function onKey(e: KeyboardEvent) { if (e.key === 'Escape' && open.value) open.value = false }
function onDoc(e: MouseEvent) {
  if (!open.value) return
  const t = e.target as HTMLElement | null
  if (t?.closest?.('.select-panel') || t?.closest?.('.select-trigger')) return
  open.value = false
}
onMounted(() => { document.addEventListener('mousedown', onDoc, true); window.addEventListener('resize', () => { if (open.value) open.value = false }) })
onBeforeUnmount(() => document.removeEventListener('mousedown', onDoc, true))
</script>
<template>
  <div class="select" :class="{ open }" ref="anchor" @keydown="onKey">
    <button
      class="select-trigger"
      :class="{ placeholder: !labelText, 'is-error': error }"
      :disabled="disabled"
      :aria-expanded="open"
      :aria-invalid="error || undefined"
      type="button"
      @click="toggle"
    >
      <slot name="trigger" :label="labelText" :selected="selected" :options="options">
        <span v-if="multiple && selected.length" class="multi-count">{{ selected.length }} 项已选</span>
        <span v-else class="sel-label">{{ labelText || placeholder }}</span>
      </slot>
      <button v-if="clearable && labelText && !disabled" class="clear-x" type="button" aria-label="清空" @click="clearAll">
        <svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M8 8l8 8m0-8l-8 8" /></svg>
      </button>
      <ChevronDown class="select-chevron" />
    </button>
    <Teleport to="body" :disabled="!column">
      <div v-if="open" class="select-panel" :class="{ 'select-panel--column': column }" :style="column ? panelStyle : undefined">
        <input
          v-if="filterable"
          class="input"
          v-model="query"
          placeholder="搜索…"
          style="margin-bottom: 8px"
          @click.stop
        />
        <div v-if="!filtered.length" class="select-empty">无匹配项</div>
        <div
          v-for="o in filtered"
          :key="String(o.value)"
          class="select-option"
          :class="{ 'is-selected': multiple ? multiVal.includes(o.value) : modelValue === o.value, 'is-disabled': o.disabled }"
          @click="pick(o)"
        >
          <slot name="option" :option="o" :selected="multiple ? multiVal.includes(o.value) : modelValue === o.value">
            <Check v-if="!multiple && modelValue === o.value" />
            <span>{{ o.label }}</span>
            <small v-if="o.hint">{{ o.hint }}</small>
          </slot>
          <button v-if="multiple && multiVal.includes(o.value)" class="rm" type="button" aria-label="移除" @click="removeValue(o.value as string | number, $event)">
            <svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"><path d="M8 8l8 8m0-8l-8 8" /></svg>
          </button>
        </div>
      </div>
    </Teleport>
  </div>
</template>
<style scoped>
.sel-label { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; text-align: left; }
.multi-count { color: var(--text-2); font-size: 14px; }
.clear-x { position: absolute; right: 36px; top: 50%; transform: translateY(-50%); width: 28px; height: 28px; border-radius: 6px; display: inline-flex; align-items: center; justify-content: center; color: var(--text-2); }
.clear-x:hover { background: var(--hover); color: var(--text); }
.clear-x .ui-icon { width: 16px; height: 16px; }
.rm { width: 24px; height: 24px; border-radius: 6px; display: inline-flex; align-items: center; justify-content: center; color: var(--text-2); margin-left: 4px; }
.rm:hover { background: var(--hover); color: var(--text); }
.rm .ui-icon { width: 14px; height: 14px; }
:deep(.select-panel) { position: absolute; top: calc(100% + 8px); left: 0; z-index: 40; min-width: 100%; max-width: 320px; max-height: 288px; overflow-y: auto; padding: 8px; border-radius: var(--r-m); background: var(--surface); box-shadow: var(--shadow); }
:deep(.select-panel--column) { position: fixed; z-index: 60; }
</style>
