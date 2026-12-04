<script setup lang="ts">
import { ref } from 'vue'
import { ChevronRight } from 'reicon-vue'

const props = defineProps<{ title: string; name?: string }>()
const open = ref(false)
function toggle() { open.value = !open.value }
</script>
<template>
  <div class="collapse" :class="{ open }">
    <button class="collapse-head" type="button" @click="toggle">
      <span>{{ title }}</span>
      <ChevronRight class="chev ui-icon" />
    </button>
    <div v-if="open" class="collapse-body"><slot /></div>
  </div>
</template>
