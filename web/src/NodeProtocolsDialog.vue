<script setup lang="ts">
import { reactive, watch } from 'vue'
import NodeProtocolsForm from './NodeProtocolsForm.vue'
import { nodeTLSConfig, nodeTransportInput, protocolDefaults, type NodeProtocolsInput, type NodeTransportInput } from './node-protocol'
import Dialog from './ui/Dialog.vue'
import Button from './ui/Button.vue'

const props = defineProps<{ modelValue: boolean; initial: NodeProtocolsInput }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean]; saved: [config: NodeTransportInput] }>()
const form = reactive(protocolDefaults())
watch(() => props.modelValue, open => {
  if (!open) return
  const copy = JSON.parse(JSON.stringify(props.initial))
  Object.assign(form, copy)
  form.tls = nodeTLSConfig(copy.tls)
})
function save() { emit('saved', nodeTransportInput(form)); emit('update:modelValue', false) }
</script>
<template>
  <Dialog :model-value="modelValue" :title="'编辑传输协议'" :width="680" @update:model-value="emit('update:modelValue', $event)">
    <NodeProtocolsForm :form="form" @submit="save" />
    <template #footer>
      <Button variant="secondary" @click="emit('update:modelValue', false)">取消</Button>
      <Button variant="primary" @click="save">确定</Button>
    </template>
  </Dialog>
</template>
