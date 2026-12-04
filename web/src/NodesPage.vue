<script setup lang="ts">
import { ref, reactive, watch, computed, onMounted } from 'vue'
import { consumeCreateIntent } from './page'
import { api, APIError, type Node, type NodeInput, type NodeGroup, type NodeGroupMember } from './api'
import { Message } from './ui/Message'
import { confirm } from './ui/Confirm'
import Icon from './Icon.vue'
import LimitInput from './LimitInput.vue'
import Dialog from './ui/Dialog.vue'
import Field from './ui/Field.vue'
import Input from './ui/Input.vue'
import InputNumber from './ui/InputNumber.vue'
import Select from './ui/Select.vue'
import Switch from './ui/Switch.vue'
import Table from './ui/Table.vue'
import Button from './ui/Button.vue'
import NodeConnectionFields from './NodeConnectionFields.vue'
import NodeProtocolsDialog from './NodeProtocolsDialog.vue'
import NodeSecurityDialog from './NodeSecurityDialog.vue'
import TLSInboundsDialog from './TLSInboundsDialog.vue'
import type { NodeTransportInput, NodeSecurityInput } from './node-protocol'
import { nodeTLSDefaults as tlsDefaults, nodeTLSConfig as tlsConfig, applyNodeTransport, applyNodeSecurity } from './node-protocol'
import { copyText } from './clipboard'

const props = withDefaults(defineProps<{ nodes: Node[]; groups: NodeGroup[]; view?: 'nodes' | 'groups' }>(), { view: 'nodes' })
const nodeScope = ref(new URLSearchParams(location.search).get('status') === 'offline' ? 'offline' : '')
const visibleNodes = computed(() => nodeScope.value === 'offline' ? props.nodes.filter(n => n.enabled && !n.online) : props.nodes)
function clearNodeScope() { nodeScope.value = ''; const url = new URL(location.href); url.searchParams.delete('status'); history.replaceState(null, '', url.pathname + url.search) }
onMounted(() => { if (props.view === 'nodes' && consumeCreateIntent()) editNode() })
const emit = defineEmits<{ refresh: [] }>()
const nodeDialog = ref(false), groupDialog = ref(false), editID = ref(0), groupID = ref(0), busy = ref(false)
const installDialog = ref(false), installCommand = ref(''), installExisting = ref(false)
async function installation(id: number) {
  await act(async () => {
    const data = await api<{ command: string; existing_node: boolean }>(`admin/nodes/${id}/install-command`, 'POST', {})
    installCommand.value = data.command; installExisting.value = data.existing_node; installDialog.value = true
  })
}
async function copyInstall() { try { await copyText(installCommand.value); Message.success('安装命令已复制') } catch { Message.warning('复制失败，请手动选择复制') } }
async function copyToken(value: string) { try { await copyText(value); Message.success('节点密钥已复制') } catch { Message.warning('复制失败，请手动选择复制') } }
const protocolDialog = ref(false), securityDialog = ref(false), tlsInboundDialog = ref(false)
watch(nodeDialog, open => { if (!open) { protocolDialog.value = false; securityDialog.value = false; tlsInboundDialog.value = false } })
function protocolsSaved(config: NodeTransportInput) { applyNodeTransport(nodeForm, config) }
function securitySaved(config: NodeSecurityInput) { applyNodeSecurity(nodeForm, config) }
const defaults = (): NodeInput => ({ mux: { enabled: false, max_connections: 0, max_streams: 128, idle_timeout_seconds: 60 }, bandwidth_up_mbps: 0, bandwidth_down_mbps: 0, brutal_enabled: false, client_tcp_brutal_enabled: false, ingress_multiplier: '1', egress_multiplier: '0', random: { cipher: 'chacha20-poly1305', key: '' }, tls: tlsDefaults(), token: '', ingress_enabled: true, deny_udp_ingress_creation: false, allow_direct: true, tunnel_exit_enabled: false, tunnel_protocol: 'plain_tcp', tunnel_transport: 'raw_tcp', tunnel_security: 'none', tunnel_listen_host: '0.0.0.0', tunnel_listen_port: 0, tunnel_public_host: '', allowed_ingress_ids: [], name: '', public_address: '', notes: '', enabled: true, group_ids: [], listen_host: '0.0.0.0', port_min: 1024, port_max: 65535, max_connections: 10000, dial_timeout_seconds: 8, idle_timeout_seconds: 300, udp_idle_timeout_seconds: 60 })
const nodeForm = reactive(defaults()), groupForm = reactive({ name: '', description: '', enabled: true, sort_order: 0, node_ids: [] as number[], members: [] as NodeGroupMember[], strategy: 'least_connections', health_interval_seconds: 5, health_failures: 3, health_successes: 2 })
function editNode(n?: Node) {
  editID.value = n?.id || 0
  for (const k of Object.keys(defaults()) as (keyof NodeInput)[]) (nodeForm as any)[k] = n ? JSON.parse(JSON.stringify(n[k] ?? defaults()[k])) : defaults()[k]
  nodeForm.tls = tlsConfig(nodeForm.tls); nodeForm.group_ids = [...nodeForm.group_ids]; nodeForm.allowed_ingress_ids = [...(nodeForm.allowed_ingress_ids || [])]
  nodeDialog.value = true
}
function editGroup(g?: NodeGroup) {
  groupID.value = g?.id || 0
  Object.assign(groupForm, { name: g?.name || '', description: g?.description || '', enabled: g?.enabled ?? true, sort_order: g?.sort_order || 0, node_ids: [...(g?.node_ids || [])], members: JSON.parse(JSON.stringify(g?.members || [])), strategy: g?.strategy === 'manual' ? 'least_connections' : g?.strategy || 'least_connections', health_interval_seconds: g?.health_interval_seconds || 5, health_failures: g?.health_failures || 3, health_successes: g?.health_successes || 2 })
  syncGroupMembers(); groupDialog.value = true
}
function syncGroupMembers() { groupForm.members = groupForm.node_ids.map(node_id => groupForm.members.find(m => m.node_id === node_id) || { node_id, role: 'active', weight: 1 }) }
watch(() => [...groupForm.node_ids], syncGroupMembers)
async function act(f: () => Promise<void>) { busy.value = true; try { await f(); emit('refresh') } catch (e) { Message.error((e as Error).message) } finally { busy.value = false } }
async function saveNode() {
  await act(async () => {
    const creating = !editID.value
    const data = await api<{ id: number; token: string; random?: { cipher: string; key: string }; retained_ingress_ids?: number[] }>(creating ? 'admin/nodes' : `admin/nodes/${editID.value}`, creating ? 'POST' : 'PUT', nodeForm)
    editID.value = data.id; nodeForm.token = data.token
    if (data.random) nodeForm.random = { ...data.random }
    const retained = data.retained_ingress_ids || []
    if (retained.length) {
      nodeForm.allowed_ingress_ids = [...new Set([...nodeForm.allowed_ingress_ids, ...retained])]
      const names = retained.map(id => props.nodes.find(n => n.id === id)?.name || `#${id}`).join('、')
      Message.warning(`节点配置已保存；入口 ${names} 仍被现有规则使用，关联已保留。如需移除，请先迁移这些规则。`)
    } else Message.success(creating ? '节点已创建，密钥已填入下方' : '节点配置已保存，密钥可在下方复制')
  })
}
async function saveGroup() {
  await act(async () => { await api(`admin/node-groups${groupID.value ? '/' + groupID.value : ''}`, groupID.value ? 'PUT' : 'POST', groupForm); groupDialog.value = false; Message.success('节点组已保存') })
}
async function remove(kind: 'nodes' | 'node-groups', id: number) {
  try {
    if (!(await confirm(kind === 'nodes' ? '删除节点？请先停用节点，并迁移或删除仍使用它的转发规则。' : '删除节点组？正在被套餐使用的组无法删除。', '确认删除', { confirmText: '删除', danger: true }))) return
    busy.value = true
    try { await api(`admin/${kind}/${id}`, 'DELETE', {}) }
    catch (e) {
      if (kind !== 'nodes' || !(e instanceof APIError) || e.code !== 'node_delete_confirmation_required') throw e
      busy.value = false
      if (!(await confirm('此节点有历史用量或额度授权。强制删除后，节点及密钥将被移除，历史账本仍保留；已下发但未归还的额度不会因删除返还。是否继续？', '强制删除节点', { confirmText: '确认强制删除', danger: true }))) return
      busy.value = true
      await api(`admin/nodes/${id}?force=true`, 'DELETE', {})
    }
    emit('refresh'); Message.success(kind === 'nodes' ? '节点已删除' : '节点组已删除')
  } catch (e) { if (e instanceof Error) Message.error(e.message) } finally { busy.value = false }
}
</script>
<template>
  <section class="section">
    <div class="section-head">
      <strong>{{ view === 'groups' ? '节点组管理' : '节点管理' }}</strong>
      <div class="row">
        <Button variant="secondary" @click="editGroup()"><Icon name="folder" />创建节点组</Button>
        <Button variant="primary" @click="editNode()"><Icon name="add" />添加节点</Button>
      </div>
    </div>
    <div class="row" style="gap: 24px; margin-bottom: 24px">
      <a class="text-link" :href="view === 'nodes' ? '/admin/node_groups' : '/admin/nodes'" style="font-size: 16px">{{ view === 'nodes' ? '节点组' : '节点列表' }}</a>
      <a class="text-link" :class="{ 'accent-text': view === 'nodes' }" href="/admin/nodes" style="font-size: 16px">节点列表</a>
      <a class="text-link" :class="{ 'accent-text': view === 'groups' }" href="/admin/node_groups" style="font-size: 16px">节点组</a>
    </div>
    <div v-if="view === 'nodes'">
      <p v-if="nodeScope" class="row" style="gap: 12px; margin-bottom: 16px">
        <span class="muted">仅显示已启用的离线节点</span>
        <button class="btn btn--link" @click="clearNodeScope">显示全部节点</button>
      </p>
      <Table :data="visibleNodes" :columns="[
        { prop: 'name', label: '名称', minWidth: 150 },
        { prop: 'public_address', label: '公网地址', minWidth: 170 },
        { prop: 'groups', label: '节点组', minWidth: 200 },
        { prop: 'usage', label: '用途', width: 130 },
        { prop: 'status', label: '状态', width: 100 },
        { prop: 'sync', label: '配置同步', minWidth: 180 },
        { prop: 'tls', label: 'TLS 证书', minWidth: 170 },
        { prop: 'active_connections', label: '转发连接', width: 100 },
      ]" empty-text="暂无节点">
        <template #cell-name="{ row }"><span>{{ row.name }}</span></template>
        <template #cell-public_address="{ row }"><span :class="row.public_address ? '' : 'muted'">{{ row.public_address || '未配置' }}</span></template>
        <template #cell-groups="{ row }">
          <span v-if="!row.group_ids.length" class="muted">未分组</span>
          <span v-for="id in row.group_ids" :key="id" class="tag" style="margin-right: 4px">{{ groups.find(g => g.id === id)?.name || id }}</span>
        </template>
        <template #cell-usage="{ row }">
          <span v-if="row.ingress_enabled" class="tag tag--accent" style="margin-right: 4px">入口</span>
          <span v-if="row.tunnel_exit_enabled" class="tag" style="background: rgba(30, 142, 62, 0.1); color: var(--success); margin-right: 4px">出口</span>
          <span v-if="!row.ingress_enabled && !row.tunnel_exit_enabled" class="muted">未启用</span>
        </template>
        <template #cell-status="{ row }"><span :class="!row.enabled ? 'muted' : row.online ? 'success-text' : 'danger-text'">{{ !row.enabled ? '已停用' : row.online ? '在线' : '离线' }}</span></template>
        <template #cell-sync="{ row }"><span :class="{ 'danger-text': row.sync_error }">{{ row.sync_error || (row.applied_revision >= row.config_revision && row.applied_revision ? '已同步' : '等待同步') }}</span></template>
        <template #cell-tls="{ row }">
          <span v-if="row.tunnel_security === 'tls'">{{ row.tls_error || row.tls_status }}<small v-if="row.tls_not_after" class="muted"> · {{ new Date(row.tls_not_after).toLocaleDateString() }}</small></span>
          <span v-else class="muted">—</span>
        </template>
        <template #cell-active_connections="{ row }"><span class="mono">{{ row.active_connections }}</span></template>
        <template #cell-actions="{ row }">
          <div class="cell-actions">
            <button class="icon-btn" title="安装命令" aria-label="安装命令" @click="installation(row.id)"><Icon name="download" /></button>
            <button class="icon-btn" title="编辑" aria-label="编辑" @click="editNode(row)"><Icon name="edit" /></button>
            <button class="icon-btn" title="删除" aria-label="删除" @click="remove('nodes', row.id)"><Icon name="delete" /></button>
          </div>
        </template>
      </Table>
    </div>
    <div v-else>
      <Table :data="groups" :columns="[
        { prop: 'name', label: '名称', minWidth: 170 },
        { prop: 'description', label: '说明', minWidth: 200 },
        { prop: 'count', label: '节点数', width: 100 },
        { prop: 'strategy', label: '负载策略', minWidth: 150 },
        { prop: 'sort_order', label: '显示顺序', width: 100 },
        { prop: 'status', label: '状态', width: 100 },
      ]" empty-text="暂无节点组">
        <template #cell-name="{ row }"><span>{{ row.name }}</span></template>
        <template #cell-description="{ row }"><span :class="row.description ? '' : 'muted'">{{ row.description || '—' }}</span></template>
        <template #cell-节点数="{ row }"><span class="mono">{{ row.node_ids.length }}</span></template>
        <template #cell-strategy="{ row }"><span>{{ ({ least_connections: '加权最少连接', round_robin: '加权轮询', random: '加权随机' } as Record<string, string>)[row.strategy] || '加权最少连接' }}</span></template>
        <template #cell-sort_order="{ row }"><span class="muted">{{ row.sort_order }}</span></template>
        <template #cell-status="{ row }"><span :class="row.enabled ? 'success-text' : 'muted'">{{ row.enabled ? '启用' : '停用' }}</span></template>
        <template #cell-actions="{ row }">
          <div class="cell-actions">
            <button class="icon-btn" title="编辑" aria-label="编辑" @click="editGroup(row)"><Icon name="edit" /></button>
            <button class="icon-btn" title="删除" aria-label="删除" @click="remove('node-groups', row.id)"><Icon name="delete" /></button>
          </div>
        </template>
      </Table>
    </div>
  </section>

  <Dialog v-model="nodeDialog" :title="editID ? '编辑节点' : '添加节点'" :width="720">
    <div class="form">
      <div class="form-grid">
        <Field label="节点名称"><Input v-model="nodeForm.name" :maxlength="80" /></Field>
        <Field label="公网 IP / 域名"><Input v-model="nodeForm.public_address" placeholder="用于转发入口地址" /></Field>
      </div>
      <Field label="节点密钥">
        <div class="input-group">
          <Input v-model="nodeForm.token" placeholder="留空保存后自动生成" style="border-radius: var(--r-s) 0 0 var(--r-s)" />
          <button class="input-group__append" style="cursor: pointer" :disabled="!nodeForm.token" @click="copyToken(nodeForm.token)"><Icon name="copy" /></button>
        </div>
      </Field>
      <Field label="备注（仅管理员可见）"><Input v-model="nodeForm.notes" type="textarea" :rows="2" /></Field>
      <Field label="所属节点组">
        <Select v-model="nodeForm.group_ids" multiple filterable :options="groups.map(g => ({ value: g.id, label: g.name }))" />
      </Field>
      <div class="form-section-title">转发设置</div>
      <div class="form-grid">
        <Field label="监听地址"><Input v-model="nodeForm.listen_host" placeholder="0.0.0.0 或 ::" /></Field>
        <Field label="节点总连接数上限"><LimitInput v-model="nodeForm.max_connections" unit="条" :max="1000000" /></Field>
        <Field label="可分配端口起始"><InputNumber v-model="nodeForm.port_min" :min="1024" :max="65535" /></Field>
        <Field label="可分配端口结束"><InputNumber v-model="nodeForm.port_max" :min="nodeForm.port_min" :max="65535" /></Field>
        <Field label="目标建连超时 / 秒"><InputNumber v-model="nodeForm.dial_timeout_seconds" :min="1" :max="120" /></Field>
        <Field label="UDP 会话空闲超时 / 秒"><InputNumber v-model="nodeForm.udp_idle_timeout_seconds" :min="10" :max="3600" /></Field>
        <Field label="空闲连接超时 / 秒"><InputNumber v-model="nodeForm.idle_timeout_seconds" :min="10" :max="86400" /></Field>
      </div>
      <NodeConnectionFields :form="nodeForm" :nodes="nodes" :nodeID="editID" @edit-transport="protocolDialog = true" @edit-security="securityDialog = true">
        <template #ingress-actions>
          <div class="field">
            <label>TLS 入站</label>
            <Button variant="secondary" :disabled="!editID" @click="tlsInboundDialog = true">编辑 TLS 入站</Button>
          </div>
        </template>
      </NodeConnectionFields>
      <Field label="启用节点"><Switch v-model="nodeForm.enabled" /></Field>
    </div>
    <template #footer>
      <Button variant="secondary" @click="nodeDialog = false">关闭</Button>
      <Button variant="primary" :loading="busy" @click="saveNode">保存并下发</Button>
    </template>
  </Dialog>

  <NodeSecurityDialog v-model="securityDialog" :initial="nodeForm" @saved="securitySaved" />
  <TLSInboundsDialog v-model="tlsInboundDialog" :nodeID="editID" @saved="emit('refresh')" />
  <NodeProtocolsDialog v-model="protocolDialog" :initial="nodeForm" @saved="protocolsSaved" />

  <Dialog v-model="groupDialog" :title="groupID ? '编辑节点组' : '创建节点组'" :width="720">
    <div class="form">
      <Field label="节点组名称"><Input v-model="groupForm.name" /></Field>
      <Field label="说明"><Input v-model="groupForm.description" type="textarea" :rows="2" /></Field>
      <Field label="组内节点">
        <Select v-model="groupForm.node_ids" multiple filterable :options="nodes.map(n => ({ value: n.id, label: n.name }))" />
      </Field>
      <Field label="出口负载策略">
        <Select v-model="groupForm.strategy" :options="[
          { value: 'least_connections', label: '加权最少连接' },
          { value: 'round_robin', label: '加权轮询' },
          { value: 'random', label: '加权随机' },
        ]" />
      </Field>
      <Table v-if="groupForm.members.length" :data="groupForm.members" :columns="[
        { label: '节点', minWidth: 150 },
        { label: '出口职责', width: 170 },
        { label: '权重', width: 160 },
      ]">
        <template #cell-节点="{ row }">
          <span>{{ nodes.find(n => n.id === row.node_id)?.name }}<small v-if="!nodes.find(n => n.id === row.node_id)?.tunnel_exit_enabled" class="muted"> · 未启用出口</small></span>
        </template>
        <template #cell-role="{ row }">
          <Select v-model="row.role" :options="[
            { value: 'active', label: '正常出口' },
            { value: 'standby', label: '容灾备用' },
            { value: 'disabled', label: '不参与出口转发' },
          ]" />
        </template>
        <template #cell-weight="{ row }">
          <InputNumber v-model="row.weight" :min="1" :max="1000" :disabled="row.role === 'disabled'" />
        </template>
      </Table>
      <div class="form-grid">
        <Field label="探测间隔（秒）"><InputNumber v-model="groupForm.health_interval_seconds" :min="2" :max="60" /></Field>
        <Field label="连续失败次数"><InputNumber v-model="groupForm.health_failures" :min="1" :max="20" /></Field>
        <Field label="连续恢复次数"><InputNumber v-model="groupForm.health_successes" :min="1" :max="20" /></Field>
      </div>
      <Field label="显示顺序"><InputNumber v-model="groupForm.sort_order" /></Field>
      <Field label="启用节点组"><Switch v-model="groupForm.enabled" /></Field>
    </div>
    <template #footer>
      <Button variant="secondary" @click="groupDialog = false">取消</Button>
      <Button variant="primary" :loading="busy" @click="saveGroup">保存节点组</Button>
    </template>
  </Dialog>

  <Dialog v-model="installDialog" title="节点一键安装命令" :width="780">
    <p style="margin: 0">在节点服务器上以 root 运行。命令已包含面板地址、主控端口、此节点密钥和连接方式。</p>
    <p v-if="installExisting" class="muted" style="margin: 12px 0 0">重复执行会覆盖程序和连接配置，连接信息不变时保留原状态。服务器完全重建后，可使用原密钥恢复此节点；旧服务器应已离线，主控与节点均需支持状态恢复。无法确认用量的旧流量授权会按已消耗处理。</p>
    <p v-else class="muted" style="margin: 12px 0 0">wget 下载脚本后由 bash 执行；命令可重复使用，更换节点密钥后重新复制。</p>
    <Input :model-value="installCommand" type="textarea" :rows="6" readonly class="mono" style="font-size: 13px; margin-top: 16px" />
    <div class="row" style="margin-top: 16px">
      <span class="muted" style="font-size: 13px">下载源、版本、主控地址和连接方式来自</span>
      <a class="text-link" href="/admin/settings">系统设置</a>
      <span class="muted" style="font-size: 13px">。管理 API 密钥不会下发到节点。</span>
    </div>
    <template #footer>
      <Button variant="secondary" @click="installDialog = false">关闭</Button>
      <Button variant="primary" @click="copyInstall">复制安装命令</Button>
    </template>
  </Dialog>
</template>
