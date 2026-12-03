<script setup lang="ts">
import ChevronLeft from 'reicon-vue/ChevronLeft'
import ChevronRight from 'reicon-vue/ChevronRight'

const props = defineProps<{
  total: number
  currentPage: number
  pageSize: number
  pageSizes?: number[]
  showSizes?: boolean
  layout?: string
}>()
const emit = defineEmits<{ 'update:currentPage': [v: number]; 'update:pageSize': [v: number] }>()
const pages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))
const window = computed(() => {
  const total = pages.value
  const cur = props.currentPage
  const start = Math.max(1, Math.min(cur - 2, total - 4))
  return Array.from({ length: Math.min(5, total - start + 1) }, (_, i) => start + i)
})
import { computed } from 'vue'
function go(p: number) { if (p >= 1 && p <= pages.value) emit('update:currentPage', p) }
</script>
<template>
  <div class="pager">
    <span class="pager-info">共 {{ total }} 条</span>
    <div class="pager-nav">
      <button class="pager-btn" :disabled="currentPage === 1" aria-label="上一页" @click="go(currentPage - 1)"><ChevronLeft /></button>
      <button v-for="p in window" :key="p" class="pager-btn" :class="{ 'is-active': p === currentPage }" @click="go(p)">{{ p }}</button>
      <button class="pager-btn" :disabled="currentPage === pages" aria-label="下一页" @click="go(currentPage + 1)"><ChevronRight /></button>
      <div v-if="showSizes" class="pager-sizes">
        <button v-for="s in (pageSizes || [20, 50, 100])" :key="s" :class="{ 'is-active': s === pageSize }" @click="emit('update:pageSize', s)">{{ s }} 条/页</button>
      </div>
    </div>
  </div>
</template>
