<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDown, ChevronUp } from 'reicon-vue'
import Icon from '../Icon.vue'

export type TableColumn = {
  prop?: string
  label?: string
  width?: number | string
  minWidth?: number | string
  sortable?: boolean
  type?: 'selection'
  action?: boolean
  filters?: { text: string; value: string }[]
  filterMethod?: (row: any, filterValue: string) => boolean
}

const props = withDefaults(defineProps<{
  data: any[]
  columns: TableColumn[]
  emptyText?: string
  rowKey?: string
}>(), { emptyText: '暂无数据', rowKey: 'id' })

const emit = defineEmits<{
  'selection-change': [rows: any[]]
  'sort-change': [payload: { prop: string; order: 'ascending' | 'descending' | null }]
  'filter-change': [payload: Record<string, string[]>]
}>()

const checked = ref<any[]>([])
const sortState = ref<{ prop: string; order: 'ascending' | 'descending' | null }>({ prop: '', order: null })
const activeFilters = ref<Record<string, string[]>>({})

const allColumns = computed(() => props.columns.some(c => c.type === 'selection')
  ? props.columns
  : [...props.columns, { label: '操作', width: 120, action: true } as TableColumn])

function toggleAll(e: Event) {
  const on = (e.target as HTMLInputElement).checked
  checked.value = on ? props.data.filter(r => isRowVisible(r)) : []
  emit('selection-change', checked.value)
}
function toggleRow(r: any, e: Event) {
  const on = (e.target as HTMLInputElement).checked
  const i = checked.value.indexOf(r)
  if (on && i < 0) checked.value.push(r)
  if (!on && i >= 0) checked.value.splice(i, 1)
  emit('selection-change', checked.value)
}
function isRowVisible(r: any) {
  for (const [k, vals] of Object.entries(activeFilters.value)) {
    if (!vals.length) continue
    const col = props.columns.find(c => c.prop === k)
    if (col?.filterMethod && !col.filterMethod(r, vals[0])) return false
  }
  return true
}
const visibleData = computed(() => props.data.filter(isRowVisible))
function sortBy(col: TableColumn) {
  if (!col.sortable) return
  const next = sortState.value.prop === col.prop && sortState.value.order === 'ascending' ? 'descending' : sortState.value.prop === col.prop ? null : 'ascending'
  sortState.value = { prop: col.prop || '', order: next }
  emit('sort-change', { prop: col.prop || '', order: next })
}
function toggleFilter(col: TableColumn, value: string, e: Event) {
  const on = (e.target as HTMLInputElement).checked
  const arr = [...(activeFilters.value[col.prop!] || [])]
  if (on) arr.push(value); else { const i = arr.indexOf(value); if (i >= 0) arr.splice(i, 1) }
  activeFilters.value = { ...activeFilters.value, [col.prop!]: arr }
  emit('filter-change', { ...activeFilters.value })
}
</script>
<template>
  <div class="tbl-scroll">
    <table class="tbl">
      <thead>
        <tr>
          <th v-if="allColumns.some(c => c.type === 'selection')" style="width: 40px">
            <input type="checkbox" :checked="checked.length === visibleData.length && visibleData.length > 0" @change="toggleAll" />
          </th>
          <th
            v-for="col in allColumns"
            :key="col.label + (col.prop || '')"
            :style="{ width: col.width ? `${col.width}px` : undefined, minWidth: col.minWidth ? `${col.minWidth}px` : undefined }"
            :class="{ sortable: col.sortable, 'col-sticky': col.action }"
            @click="sortBy(col)"
          >
            <span>{{ col.label }}</span>
            <span v-if="col.sortable" class="sort-arrows">
              <ChevronUp class="ui-icon" :style="{ opacity: sortState.prop === col.prop && sortState.order === 'ascending' ? 1 : 0.3 }" />
              <ChevronDown class="ui-icon" :style="{ opacity: sortState.prop === col.prop && sortState.order === 'descending' ? 1 : 0.3 }" />
            </span>
            <span v-if="col.filters?.length" class="filter-ui">
              <details>
                <summary :class="{ filtered: (activeFilters[col.prop!] || []).length }"><span class="dot" /></summary>
                <div class="filter-menu">
                  <label v-for="f in col.filters" :key="f.value" class="filter-item">
                    <input type="checkbox" :checked="(activeFilters[col.prop!] || []).includes(f.value)" @change="toggleFilter(col, f.value, $event)" />
                    {{ f.text }}
                  </label>
                </div>
              </details>
            </span>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in visibleData" :key="row[rowKey]">
          <td v-if="allColumns.some(c => c.type === 'selection')">
            <input type="checkbox" :checked="checked.includes(row)" @change="toggleRow(row, $event)" />
          </td>
          <td v-for="col in allColumns" :key="col.label + (col.prop || '')" :class="{ 'col-sticky': col.action }">
            <slot v-if="col.type !== 'selection' && $slots[`cell-${col.prop}`]" :name="`cell-${col.prop}`" :row="row" :column="col" />
            <span v-else-if="col.type !== 'selection' && col.label === '操作'">
              <slot name="cell-actions" :row="row" />
            </span>
            <template v-else-if="col.type !== 'selection'">{{ col.prop ? row[col.prop] : '' }}</template>
          </td>
        </tr>
        <tr v-if="!visibleData.length">
          <td :colspan="allColumns.length + (allColumns.some(c => c.type === 'selection') ? 1 : 0)" class="tbl-empty">
            <div class="empty-icon"><Icon name="list" /></div>
            <p class="empty-text">{{ emptyText }}</p>
            <div v-if="$slots['empty-action']" class="empty-action"><slot name="empty-action" /></div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
<style scoped>
.filter-ui { display: inline-flex; margin-left: 6px; vertical-align: middle; }
.filter-ui details > summary { list-style: none; display: inline-flex; cursor: pointer; padding: 2px; }
.filter-ui details > summary::-webkit-details-marker { display: none; }
.filter-ui .dot { width: 8px; height: 8px; border-radius: 50%; border: 2px solid var(--text-2); display: inline-block; }
.filter-ui details.filtered summary .dot, .filter-ui details[open] summary .dot { background: var(--accent); border-color: var(--accent); }
.filter-menu { position: absolute; margin-top: 4px; padding: 8px; border-radius: var(--r-s); background: var(--surface); box-shadow: var(--shadow); display: flex; flex-direction: column; gap: 8px; z-index: 30; }
.filter-item { display: inline-flex; align-items: center; gap: 8px; font-size: 14px; white-space: nowrap; }
th { position: relative; }
.tbl-empty { padding: 64px 16px; }
.empty-icon { width: 48px; height: 48px; margin: 0 auto 16px; border-radius: 50%; background: var(--hover); display: grid; place-items: center; color: var(--text-2); }
.empty-icon .ui-icon { width: 24px; height: 24px; }
.empty-text { margin: 0; font-size: 15px; line-height: 1.5; color: var(--text-2); }
.empty-action { margin-top: 20px; display: flex; justify-content: center; gap: 12px; }
</style>
