<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { api, type SharedTLSConfig } from './api'
import { Message } from './ui/Message'
import { confirm } from './ui/Confirm'
import Icon from './Icon.vue'
import Dialog from './ui/Dialog.vue'
import Button from './ui/Button.vue'
import Field from './ui/Field.vue'
import Input from './ui/Input.vue'
import Select from './ui/Select.vue'
import Switch from './ui/Switch.vue'
import Checkbox from './ui/Checkbox.vue'
import Collapse from './ui/Collapse.vue'
import Table from './ui/Table.vue'

const props = defineProps<{ modelValue: boolean; nodeID: number }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean]; saved: [] }>()
type Entry = { id: number; config: SharedTLSConfig; rule_count: number }
type Details = { tls_only: boolean; inbounds: Entry[]; default_rules: { id: number; name: string; tls_inbound_id: number }[] }
const entries = ref<Entry[]>([]), defaults = ref<Details['default_rules']>([]), tlsOnly = ref(false), editing = ref(false), id = ref(0), busy = ref(false), loading = ref(false), error = ref('')
const blank = (): SharedTLSConfig & { allowed_sniText: string } => ({ name: '', port: 443, enabled: true, proxy_accept: 'off', allowed_sni: [] as string[], allowed_sniText: '', reject_empty_sni: true, unknown_sni_action: 'reject', default_rule_id: 0, max_handshakes: 128, handshake_timeout_seconds: 5 })
const form = reactive(blank())
let generation = 0
async function load() {
  const current = ++generation
  loading.value = true; error.value = ''
  try {
    const data = await api<Details>(`admin/nodes/${props.nodeID}/tls-inbounds`)
    if (current !== generation) return
    entries.value = data.inbounds || []; defaults.value = data.default_rules || []; tlsOnly.value = data.tls_only
  } catch (e) { if (current === generation) error.value = (e as Error).message } finally { if (current === generation) loading.value = false }
}
watch(() => props.modelValue, open => { editing.value = false; if (open && props.nodeID) void load(); else generation++ })
function editEntry(entry?: Entry) {
  id.value = entry?.id || 0
  const cfg = entry?.config || blank()
  Object.assign(form, JSON.parse(JSON.stringify(cfg)))
  form.allowed_sniText = (entry?.config?.allowed_sni || []).join('\n')
  editing.value = true
}
async function save() {
  busy.value = true
  try {
    form.allowed_sni = form.allowed_sniText.split(/\r?\n/).map(v => v.trim()).filter(Boolean)
    const { allowed_sniText, ...payload } = form as any
    await api(`admin/nodes/${props.nodeID}/tls-inbounds`, 'PUT', { id: id.value, config: payload })
    editing.value = false; await load(); emit('saved'); Message.success('TLS 入站已保存并下发')
  } catch (e) { Message.error((e as Error).message) } finally { busy.value = false }
}
async function policy(value: boolean) {
  busy.value = true
  try { await api(`admin/nodes/${props.nodeID}/tls-policy`, 'PUT', { tls_only: value }); tlsOnly.value = value; emit('saved') } catch (e) { Message.error((e as Error).message) } finally { busy.value = false }
}
async function remove(entry: Entry) {
  if (!(await confirm(`删除共享入口「${entry.config.name}」？`, '删除 TLS 入站', { confirmText: '删除', danger: true }))) return
  busy.value = true
  try { await api(`admin/nodes/${props.nodeID}/tls-inbounds`, 'DELETE', { id: entry.id }); await load(); emit('saved') } catch (e) { if (e instanceof Error) Message.error(e.message) } finally { busy.value = false }
}
</script>
<template>
  <Dialog :model-value="modelValue" title="TLS 入站" :width="780" @update:model-value="emit('update:modelValue', $event)">
    <div v-if="loading" class="page-content-loading"><div class="skeleton" style="height: 24px" /><div class="skeleton" style="height: 24px; width: 80%" /><div class="skeleton" style="height: 24px; width: 60%" /></div>
    <div v-else-if="error" class="alert alert--error">{{ error }}</div>
    <template v-else>
      <template v-if="!editing">
        <div class="row" style="margin-bottom: 24px">
          <Checkbox :model-value="tlsOnly" :disabled="busy" @update:model-value="policy(($event) as boolean)">此节点的 TCP 规则仅允许 TLS 入站</Checkbox>
          <div class="spacer" />
          <Button variant="primary" size="sm" :disabled="busy" @click="editEntry()">新增共享入口</Button>
          <Button variant="secondary" size="sm" :disabled="busy" @click="load">刷新</Button>
        </div>
        <Table :data="entries" :columns="[
          { label: '名称', minWidth: 160 },
          { label: '端口', width: 80 },
          { label: '状态', width: 80 },
          { prop: 'rule_count', label: '规则', width: 65 },
        ]" empty-text="暂无共享 TLS 入口">
          <template #cell-名称="{ row }"><span>{{ row.config.name }}</span></template>
          <template #cell-端口="{ row }"><span class="mono">{{ row.config.port }}</span></template>
          <template #cell-状态="{ row }"><span :class="row.config.enabled ? 'success-text' : 'muted'">{{ row.config.enabled ? '启用' : '停用' }}</span></template>
          <template #cell-规则="{ row }"><span class="mono">{{ row.rule_count }}</span></template>
          <template #cell-actions="{ row }">
            <div class="cell-actions">
              <button class="icon-btn" title="编辑" aria-label="编辑" :disabled="busy" @click="editEntry(row)"><Icon name="edit" /></button>
              <button class="icon-btn" title="删除" aria-label="删除" :disabled="busy || row.rule_count > 0" @click="remove(row)"><Icon name="delete" /></button>
            </div>
          </template>
        </Table>
      </template>
      <form v-else @submit.prevent="save">
        <div class="form-grid">
          <Field label="名称"><Input v-model="form.name" :maxlength="64" /></Field>
          <Field label="共享监听端口"><Input v-model.number="form.port" type="number" min="1" max="65535" /></Field>
          <Field label="启用"><Switch v-model="form.enabled" /></Field>
        </div>
        <Field label="允许的 SNI 范围"><Input v-model="form.allowed_sniText" type="textarea" :rows="2" placeholder="一行一个域名，留空允许所有域名" /></Field>
        <Collapse title="高级设置">
          <div class="form-grid">
            <Field label="接受 Proxy Protocol">
              <Select v-model="form.proxy_accept" :options="[
                { value: 'off', label: '关闭' },
                { value: 'auto', label: '开启' },
              ]" />
            </Field>
            <Field label="ClientHello 并发读取上限"><Input v-model.number="form.max_handshakes" type="number" /></Field>
            <Field label="ClientHello 读取超时（秒）"><Input v-model.number="form.handshake_timeout_seconds" type="number" /></Field>
          </div>
          <Checkbox v-model="form.reject_empty_sni">拒绝没有 SNI 的连接</Checkbox>
          <Field label="未知 SNI">
            <Select v-model="form.unknown_sni_action" :options="[
              { value: 'reject', label: '拒绝连接' },
              { value: 'default_rule', label: '转发至管理员默认规则' },
            ]" />
          </Field>
          <Field v-if="form.unknown_sni_action === 'default_rule'" label="默认规则">
            <Select v-model="form.default_rule_id" :options="defaults.filter(r => r.tls_inbound_id === id).map(r => ({ value: r.id, label: r.name }))" />
          </Field>
        </Collapse>
      </form>
    </template>
    <template #footer>
      <template v-if="editing">
        <Button variant="secondary" :disabled="busy" @click="editing = false">返回列表</Button>
        <Button variant="primary" :loading="busy" @click="save">保存并下发</Button>
      </template>
      <Button v-else variant="secondary" :disabled="busy" @click="emit('update:modelValue', false)">关闭</Button>
    </template>
  </Dialog>
</template>
