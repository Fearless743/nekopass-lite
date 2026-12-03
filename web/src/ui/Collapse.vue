<script setup lang="ts">
import { ref } from 'vue'
import ChevronRight from 'reicon-vue/ChevronRight'
const props = defineProps<{ title: string; name?: string }>()
const model = defineModel<string[]>({ default: [] })
const open = ref(false)
function toggle() {
  open.value = !open.value
  if (open.value && props.name && !model.value.includes(props.name)) model.value = [...model.value, props.name]
  if (!open.value && props.name) model.value = model.value.filter(n => n !== props.name)
}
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
