<script setup lang="ts">
import { reactive, ref } from 'vue'
import { api, type AdminDashboard } from '../api'
import PageShell from '../PageShell.vue'
import { usePage } from '../page'
import { Message } from '../ui/Message'
import Icon from '../Icon.vue'
import NodeConnectionFields from '../NodeConnectionFields.vue'
import NodeProtocolsDialog from '../NodeProtocolsDialog.vue'
import NodeSecurityDialog from '../NodeSecurityDialog.vue'
import { nodeTLSConfig, protocolDefaults, applyNodeTransport, applyNodeSecurity, type NodeProtocolsInput, type NodeSecurityInput, type NodeTransportInput } from '../node-protocol'
import Button from '../ui/Button.vue'

type Choice = { id: number; name: string; ingress_enabled: boolean }
type Details = { node_id: number; node_name: string; config: NodeProtocolsInput; ingress_nodes: Choice[] }
const editID = Number(location.pathname.match(/^\/admin\/nodes\/([1-9]\d*)\/protocols$/)?.[1] || 0)
const details = ref<Details | null>(null), nodes = ref<Choice[]>([]), busy = ref(false), protocolDialog = ref(false), securityDialog = ref(false)
const nodeForm = reactive(protocolDefaults())
async function load() {
  if (!editID) throw new Error('节点地址无效')
  details.value = await api<Details>(`admin/nodes/${editID}/protocols`)
  Object.assign(nodeForm, details.value.config)
  nodeForm.tls = nodeTLSConfig(details.value.config.tls)
  nodeForm.allowed_ingress_ids = [...details.value.config.allowed_ingress_ids]
  nodes.value = details.value.ingress_nodes
}
const { me, loading, error } = usePage(load, { admin: true })
async function save() {
  busy.value = true
  try {
    const data = await api<{ retained_ingress_ids?: number[] }>(`admin/nodes/${editID}/protocols`, 'PUT', nodeForm)
    await load()
    const retained = data.retained_ingress_ids || []
    if (retained.length) {
      const names = retained.map(id => details.value?.ingress_nodes.find(n => n.id === id)?.name || `#${id}`).join('、')
      Message.warning(`配置已保存；入口 ${names} 仍被现有规则使用，关联已保留。如需移除，请先迁移这些规则。`)
    } else Message.success('入口、出口与传输协议配置已保存并下发')
  } catch (e) { Message.error((e as Error).message) } finally { busy.value = false }
}
function protocolsSaved(config: NodeTransportInput) { applyNodeTransport(nodeForm, config) }
function securitySaved(config: NodeSecurityInput) { applyNodeSecurity(nodeForm, config) }
</script>
<template>
  <PageShell :me="me" :loading="loading" :error="error" active="nodes" admin>
    <div class="row" style="margin-bottom: 24px">
      <a class="back-link" href="/admin/nodes"><Icon name="switch" />返回节点管理</a>
    </div>
    <section class="section">
      <div class="section-head">
        <strong>节点连接配置</strong>
        <Button variant="primary" :loading="busy" @click="save">保存并下发</Button>
      </div>
      <NodeConnectionFields :form="nodeForm" :nodes="nodes" :node-id="editID" @edit-transport="protocolDialog = true" @edit-security="securityDialog = true" />
    </section>
    <NodeSecurityDialog v-model="securityDialog" :initial="nodeForm" @saved="securitySaved" />
    <NodeProtocolsDialog v-model="protocolDialog" :initial="nodeForm" @saved="protocolsSaved" />
  </PageShell>
</template>
