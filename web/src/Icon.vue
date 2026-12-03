<script setup lang="ts">
import { computed } from 'vue'
import { Home, User, List, Server, Search, Refresh, ChartBar, Plus, Upload, Download, Folder, Shuffle, Eraser, Trash, Pause, Play, Copy, Pen, Help, Moon, Sun, Check, Menu, X, Settings, ShoppingBag, Wallet, Document } from 'reicon-vue'

const map: Record<string, any> = {
  home: Home, user: User, rules: List, node: Server, search: Search, refresh: Refresh,
  stats: ChartBar, add: Plus, upload: Upload, download: Download, folder: Folder,
  switch: Shuffle, clear: Eraser, delete: Trash, pause: Pause, play: Play,
  copy: Copy, edit: Pen, help: Help, moon: Moon, sun: Sun, check: Check,
  menu: Menu, close: X, settings: Settings, shop: ShoppingBag, wallet: Wallet, orders: Document, rename: Pen,
}
const props = defineProps<{ name: string }>()
const comp = computed(() => map[props.name] || List)
</script>
<template><component :is="comp" :size="24" :stroke-width="1.5" color="currentColor" /></template>
