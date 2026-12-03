<script setup lang="ts">
import { computed } from 'vue'
import {
  Shop2, Wallet2, Bill2, Settings2, Home2, User2, TransferH, Nodes,
  Search2, Refresh2, Chart2, AddCircle, Upload2, Download2, Folder2,
  Trash2, Pause3, Play3, Copy3, Edit2, HelpCircle, Moon3, Sun2,
  Check3, Menu2, CloseCircle,
} from 'reicon-vue'

const props = defineProps<{ name: string }>()

const map: Record<string, any> = {
  shop: Shop2, wallet: Wallet2, orders: Bill2, settings: Settings2,
  home: Home2, user: User2, rules: TransferH, node: Nodes,
  search: Search2, refresh: Refresh2, stats: Chart2, add: AddCircle,
  upload: Upload2, download: Download2, folder: Folder2,
  switch: TransferH, clear: Trash2, delete: Trash2,
  pause: Pause3, play: Play3, copy: Copy3, edit: Edit2, rename: Edit2,
  help: HelpCircle, moon: Moon3, sun: Sun2, check: Check3,
  menu: Menu2, close: CloseCircle,
}

const current = computed(() => map[props.name] || TransferH)
</script>

<template>
  <component :is="current" :size="24" :stroke-width="1.5" color="currentColor" />
</template>
