<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import Icon from './Icon.vue'
import EgressSelect from './EgressSelect.vue'
import { egressChoices, egressValue, splitEgress } from './egress-options'
import type { RuleEgressGroup } from './api'
import type { Rule, RuleNode, RuleBatchPatch } from './api'
import { Message } from './ui/Message'
import { confirm } from './ui/Confirm'
import Dialog from './ui/Dialog.vue'
import Button from './ui/Button.vue'
import Field from './ui/Field.vue'
import Input from './ui/Input.vue'
import Select from './ui/Select.vue'
import Collapse from './ui/Collapse.vue'

type EntryRow = { node_id: number; egress: string }
const props = defineProps<{ modelValue: boolean; rules: Rule[]; nodes: RuleNode[]; egressGroups?: RuleEgressGroup[]; busy: boolean; limitsLabel: string }>()
const emit = defineEmits<{
  'update:modelValue': [value: boolean]
  save: [value: { ids: number[]; patch: RuleBatchPatch }]
  toggle: [value: { ids: number[]; enabled: boolean }]
}>()
const form = reactive<RuleBatchPatch>({})
const advanced = ref<string[]>([])
const entryRows = ref<EntryRow[]>([])
const prefillable = ref(true)
let initialEntries = ''
let initialIngress = ''
function clearField(key: keyof RuleBatchPatch) { delete form[key] }
function entriesOf(r: Rule) { return r.entries?.length ? r.entries.map(e => ({ node_id: e.node_id, egress_node_id: e.egress_node_id || 0, egress_group_id: e.egress_group_id || 0 })) : [{ node_id: r.node_id, egress_node_id: r.egress_node_id || 0, egress_group_id: r.egress_group_id || 0 }] }
const ruleNodeIDs = (r: Rule) => entriesOf(r).map(e => e.node_id)
function rowKey(rows: EntryRow[]) { return JSON.stringify(rows.filter(r => r.node_id).map(r => ({ node_id: r.node_id, ...splitEgress(r.egress) })).sort((a, b) => a.node_id - b.node_id || a.egress_group_id - b.egress_group_id || a.egress_node_id - b.egress_node_id)) }
// Only ingress nodes decide whether ports are reallocated, so prefill when the
// ingress set matches even if the exits differ. Otherwise rules that only need
// an exit change are shown an empty row, and re-entering the entries collapses
// multi-entry rules and reallocates their listen port.
function ingressKey(rows: EntryRow[]) { return JSON.stringify([...new Set(rows.filter(r => r.node_id).map(r => r.node_id))].sort((a, b) => a - b)) }
function resetEntries() {
  const sets = props.rules.map(r => ingressKey(entriesOf(r).map(e => ({ node_id: e.node_id, egress: egressValue(e.egress_node_id, e.egress_group_id) }))))
  prefillable.value = !!sets.length && sets.every(v => v === sets[0])
  entryRows.value = prefillable.value
    ? entriesOf(props.rules[0]).map(e => ({ node_id: e.node_id, egress: egressValue(e.egress_node_id, e.egress_group_id) }))
    : [{ node_id: 0, egress: 'node:0' }]
  initialEntries = rowKey(entryRows.value)
  initialIngress = prefillable.value ? sets[0] : ''
}
watch(() => props.modelValue, open => { if (open) { for (const key of Object.keys(form) as (keyof RuleBatchPatch)[]) delete form[key]; advanced.value = []; resetEntries() } })
const hasSharedTLS = computed(() => props.rules.some(r => !!r.tls_inbound_id))
const hasUDP = computed(() => props.rules.some(r => r.protocol === 'udp'))
const ingressNodes = computed(() => props.nodes.filter(n => n.ingress_enabled))
function udpIngressAllowed(node: RuleNode) { return !node.deny_udp_ingress_creation || props.rules.every(r => r.protocol !== 'udp' || ruleNodeIDs(r).includes(node.id)) }
function rowIngressAllowed(id: number) { const node = ingressNodes.value.find(n => n.id === id); return !node || udpIngressAllowed(node) }
const ingressIDs = computed(() => [...new Set(props.rules.flatMap(r => ruleNodeIDs(r)))])
const exitChoices = computed(() => {
  if (!props.rules.length) return []
  const choices = egressChoices(props.nodes, props.egressGroups || [], ingressIDs.value[0] || 0, hasUDP.value ? 'udp' : 'tcp')
  return choices.filter(o => props.rules.every(r => ruleNodeIDs(r).every(nid => egressChoices(props.nodes, props.egressGroups || [], nid, r.protocol || 'tcp').some(v => v.value === o.value))))
})
const selectedEgress = computed({ get: () => form.egress_node_id == null && form.egress_group_id == null ? undefined : egressValue(form.egress_node_id, form.egress_group_id), set: (v: string | undefined) => { delete form.egress_node_id; delete form.egress_group_id; if (v) { const x = splitEgress(v); if (x.egress_group_id) form.egress_group_id = x.egress_group_id; else form.egress_node_id = x.egress_node_id } } })
watch(exitChoices, () => { if (selectedEgress.value && !exitChoices.value.some(o => o.value === selectedEgress.value)) selectedEgress.value = undefined })
function rowExitChoices(i: number) { const row = entryRows.value[i]; if (!row?.node_id) return []; return egressChoices(props.nodes, props.egressGroups || [], row.node_id, hasUDP.value ? 'udp' : 'tcp').filter(o => props.rules.every(r => egressChoices(props.nodes, props.egressGroups || [], row.node_id, r.protocol || 'tcp').some(v => v.value === o.value))) }
function rowEgress(i: number) { return entryRows.value[i]?.egress || 'node:0' }
function setRowEgress(i: number, v: string) { if (v) entryRows.value[i].egress = v }
function selectRowIngress(i: number, id: number | undefined) { const row = entryRows.value[i]; row.node_id = id || 0; if (!row.node_id) { row.egress = 'node:0'; return } if (!rowExitChoices(i).some(o => o.value === row.egress)) row.egress = rowExitChoices(i)[0]?.value || 'node:0' }
function addEntry() { if (entryRows.value.length < 16) entryRows.value.push({ node_id: 0, egress: 'node:0' }) }
function removeEntry(i: number) { entryRows.value.splice(i, 1); if (!entryRows.value.length) entryRows.value.push({ node_id: 0, egress: 'node:0' }) }
async function submit() {
  if (props.busy) return
  const patch: RuleBatchPatch = {}
  if (!hasSharedTLS.value) {
    const rows = entryRows.value.filter(r => r.node_id)
    if (new Set(rows.map(r => r.node_id)).size !== rows.length) { Message.warning('入口节点不能重复'); return }
    if (rows.some(r => !rowIngressAllowed(r.node_id))) { Message.warning('所选入口禁止创建新的 UDP 入站规则'); return }
    if (rows.length && rowKey(rows) !== initialEntries) {
      // Changing the ingress set reallocates the listen port on every selected rule.
      if (!prefillable.value || ingressKey(rows) !== initialIngress) {
        const ok = await confirm('入口节点集合已变化，保存后会重新分配监听端口。仅修改出口时请保持入口不变。是否继续？', '确认修改入口', { confirmText: '继续' })
        if (!ok) return
      }
      patch.entries = rows.map(r => ({ node_id: r.node_id, ...splitEgress(r.egress) }))
    }
  } else if (selectedEgress.value) { const x = splitEgress(selectedEgress.value); patch.egress_node_id = x.egress_node_id; patch.egress_group_id = x.egress_group_id }
  for (const key of ['listen_port', 'balance', 'proxy_accept_enabled', 'proxy_send_enabled'] as const) {
    const value = form[key]
    if (value !== undefined && value !== null && value !== '') Object.assign(patch, { [key]: value })
  }
  if (!Object.keys(patch).length) { Message.warning('请选择至少一个需要更新的字段'); return }
  emit('save', { ids: props.rules.map(r => r.id), patch })
}
</script>
<template>
  <Dialog :model-value="modelValue" :title="`批量编辑 ${rules.length} 条规则`" :width="480" @update:model-value="emit('update:modelValue', $event)">
    <p class="muted" style="margin: 0">留空保持原值。保存后由节点同步生效，受影响的现有连接可能断开。</p>
    <form @submit.prevent="submit" style="margin-top: 16px">
      <div class="form">
        <Field v-if="!hasSharedTLS" label="入口与出口（可多入口，不改则保持原值）">
          <div class="entry-rows">
            <div v-for="(row, i) in entryRows" :key="i" class="entry-row">
              <Select :model-value="row.node_id || undefined" :options="ingressNodes.map(n => ({ value: n.id, label: n.name }))" @update:model-value="selectRowIngress(i, $event as number)" placeholder="请选择入口节点" style="flex: 1">
                <template #option="{ option }">
                  <span>{{ option.label }}</span>
                  <small v-if="!rowIngressAllowed(option.value as number)">（禁止新增 UDP 入站）</small>
                </template>
              </Select>
              <EgressSelect :model-value="rowEgress(i)" @update:model-value="setRowEgress(i, $event)" :options="rowExitChoices(i)" :disabled="!row.node_id" />
              <Button v-if="entryRows.length > 1" variant="link" size="sm" @click="removeEntry(i)">移除</Button>
            </div>
            <Button v-if="entryRows.length < 16" variant="secondary" size="sm" @click="addEntry"><Icon name="add" />添加入口</Button>
          </div>
          <span v-if="!prefillable" class="field-error">所选规则的入口节点不一致：入口留空保持原入口；一旦填写入口，所有选中规则都会改为这组入口并重新分配监听端口。</span>
        </Field>
        <Field v-else label="出口（留空不更新）">
          <EgressSelect v-model="selectedEgress" :options="exitChoices" :clearable="true" placeholder="保持原出口" />
        </Field>
        <Field label="监听端口（留空不更新，0 为随机分配）">
          <Input :model-value="form.listen_port ?? ''" @update:model-value="form.listen_port = $event === '' ? undefined : Number($event) || 0" :placeholder="'保持原端口'" type="number" :min="0" :max="65535" clearable @clear="clearField('listen_port')" />
          <span class="muted" style="font-size: 13px">多入口规则共用同一监听端口，须落在所有入口的端口范围交集中。</span>
        </Field>
        <Collapse title="高级选项（留空不更新）">
          <Field label="负载均衡策略">
            <Select v-model="form.balance" :clearable="true" :options="[
              { value: 'random', label: '随机' },
              { value: 'round_robin', label: '轮询' },
              { value: 'least_connections', label: '最少连接' },
            ]" @clear="clearField('balance')" placeholder="保持原策略" />
          </Field>
          <Field label="接受 Proxy Protocol">
            <Select v-model="form.proxy_accept_enabled" :clearable="true" :disabled="hasSharedTLS" :options="[
              { value: false, label: '关闭' },
              { value: true, label: '开启', disabled: hasUDP },
            ]" placeholder="保持原设置" @clear="clearField('proxy_accept_enabled')" />
          </Field>
          <Field label="发送 Proxy Protocol">
            <Select v-model="form.proxy_send_enabled" :clearable="true" :options="[
              { value: false, label: '关闭' },
              { value: true, label: '开启', disabled: hasUDP },
            ]" placeholder="保持原设置" @clear="clearField('proxy_send_enabled')" />
          </Field>
        </Collapse>
      </div>
      <div class="row" style="gap: 12px; margin-top: 24px">
        <Button variant="secondary" :disabled="busy" @click="emit('toggle', { ids: rules.map(r => r.id), enabled: false })"><Icon name="pause" />暂停选中规则</Button>
        <Button variant="secondary" :disabled="busy" @click="emit('toggle', { ids: rules.map(r => r.id), enabled: true })"><Icon name="play" />恢复选中规则</Button>
      </div>
    </form>
    <template #footer>
      <Button :disabled="busy" @click="emit('update:modelValue', false)">取消</Button>
      <Button type="submit" variant="primary" :loading="busy">确定</Button>
    </template>
  </Dialog>
</template>
<style scoped>
.entry-rows { display: flex; flex-direction: column; gap: 12px; }
.entry-row { display: flex; gap: 12px; align-items: center; }
.entry-row .select { flex: 1; min-width: 140px; }
@media (max-width: 860px) { .entry-row { flex-wrap: wrap; } }
</style>
