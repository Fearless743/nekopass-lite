<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import NodeSecurityFields from './NodeSecurityFields.vue'
import { nodeTLSConfig, nodeDNSCredentials, nodeSecurityInput, protocolDefaults, type NodeProtocolsInput, type NodeSecurityInput } from './node-protocol'
import { Message } from './ui/Message'
import Dialog from './ui/Dialog.vue'
import Button from './ui/Button.vue'

const props = defineProps<{ modelValue: boolean; initial: NodeProtocolsInput }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean]; saved: [config: NodeSecurityInput] }>()
const form = reactive(protocolDefaults()), dnsJSON = ref('{}')
watch(() => props.modelValue, open => {
  if (!open) return
  const copy = JSON.parse(JSON.stringify(props.initial))
  Object.assign(form, copy)
  form.tls = nodeTLSConfig(copy.tls)
  form.random = { cipher: 'chacha20-poly1305', key: '', ...copy.random }
  dnsJSON.value = JSON.stringify(form.tls.dns_credentials || {}, null, 2)
})
function save() {
  try { form.tls.dns_credentials = nodeDNSCredentials(form, dnsJSON.value) } catch { Message.error('DNS 凭据须为 JSON 对象'); return }
  emit('saved', nodeSecurityInput(form)); emit('update:modelValue', false)
}
</script>
<template>
  <Dialog :model-value="modelValue" title="安全性设置" :width="760" @update:model-value="emit('update:modelValue', $event)">
    <NodeSecurityFields :form="form" v-model:dnsJSON="dnsJSON" />
    <template #footer>
      <Button variant="secondary" @click="emit('update:modelValue', false)">取消</Button>
      <Button variant="primary" @click="save">确定</Button>
    </template>
  </Dialog>
</template>
