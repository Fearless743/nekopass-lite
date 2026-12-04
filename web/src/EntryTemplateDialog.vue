<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import Icon from './Icon.vue'
import EgressSelect from './EgressSelect.vue'
import { egressChoices, egressValue, splitEgress } from './egress-options'
import type { EntryTemplate, RuleEgressGroup, RuleNode } from './api'
import { Message } from './ui/Message'
import { confirm } from './ui/Confirm'
import Dialog from './ui/Dialog.vue'
import Button from './ui/Button.vue'
import Field from './ui/Field.vue'
import Input from './ui/Input.vue'
import Select from './ui/Select.vue'
import Table from './ui/Table.vue'

type Row = { node_id: number; egress: string }
type Draft = { id: number; name: string; rows: Row[] }

const props = defineProps<{
  modelValue: boolean
  request: <T>(path: string, method?: string, body?: unknown) => Promise<T>
  nodes: RuleNode[]
  groups: RuleEgressGroup[]
}>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean]; refresh: [] }>()

const templates = ref<EntryTemplate[]>([])
const busy = ref(false)
const draft = ref<Draft | null>(null)
const ingressNodes = computed(() => props.nodes.filter(n => n.ingress_enabled))
const nodeName = (id: number) => props.nodes.find(n => n.id === id)?.name || `#${id}`

function exitName(nodeID: number, groupID: number) {
  if (groupID) return props.groups.find(g => g.id === groupID)?.name || `#${groupID} 节点组`
  return nodeID ? nodeName(nodeID) : '直转'
}
function summary(t: EntryTemplate) {
  return t.entries.map(e => `${nodeName(e.node_id)} → ${exitName(e.egress_node_id, e.egress_group_id)}`).join('；')
}
function rowChoices(row: Row) { return egressChoices(props.nodes, props.groups, row.node_id, 'tcp') }
function selectIngress(row: Row, id: number) { row.node_id = id; row.egress = rowChoices(row)[0]?.value || 'node:0' }
function addRow() { draft.value?.rows.push({ node_id: 0, egress: 'node:0' }) }
function removeRow(i: number) { if (draft.value && draft.value.rows.length > 1) draft.value.rows.splice(i, 1) }

async function load() {
  busy.value = true
  try { templates.value = await props.request<EntryTemplate[]>('rule-entry-templates') || [] } catch (e) { Message.error((e as Error).message) } finally { busy.value = false }
}
watch(() => props.modelValue, open => { if (open) { draft.value = null; void load() } })

function create() { draft.value = { id: 0, name: '', rows: [{ node_id: 0, egress: 'node:0' }] } }
function edit(t: EntryTemplate) { draft.value = { id: t.id, name: t.name, rows: t.entries.map(e => ({ node_id: e.node_id, egress: egressValue(e.egress_node_id, e.egress_group_id) })) } }
function close() { emit('update:modelValue', false) }
function cancel() { draft.value = null }
async function save() {
  const d = draft.value
  if (!d) return
  const name = d.name.trim()
  if (!name) { Message.warning('请输入模板名称'); return }
  const rows = d.rows.filter(r => r.node_id)
  if (!rows.length) { Message.warning('请至少选择一个入口节点'); return }
  if (new Set(rows.map(r => r.node_id)).size !== rows.length) { Message.warning('入口节点不能重复'); return }
  const entries = rows.map(r => ({ node_id: r.node_id, ...splitEgress(r.egress) }))
  busy.value = true
  try {
    await props.request(d.id ? `rule-entry-templates/${d.id}` : 'rule-entry-templates', d.id ? 'PUT' : 'POST', { name, entries })
    draft.value = null; await load(); emit('refresh'); Message.success('模板已保存')
  } catch (e) { Message.error((e as Error).message) } finally { busy.value = false }
}
async function remove(t: EntryTemplate) {
  if (!(await confirm(`删除模板「${t.name}」？`, '删除模板', { confirmText: '删除', danger: true }))) return
  busy.value = true
  try { await props.request(`rule-entry-templates/${t.id}`, 'DELETE', {}); await load(); emit('refresh'); Message.success('模板已删除') } catch (e) { Message.error((e as Error).message) } finally { busy.value = false }
}
</script>
<template>
  <Dialog :model-value="modelValue" title="管理入口模板" :width="620" @update:model-value="emit('update:modelValue', $event)" @closed="draft = null">
    <template v-if="!draft">
      <p class="muted" style="margin: 0">入口模板保存一组「入口节点 + 出口」组合，可在添加或编辑规则时一键应用。模板仅填充入口与出口，不影响端口、目标等其他设置。</p>
      <Table :data="templates" :columns="[
        { prop: 'name', label: '名称', minWidth: 120 },
        { prop: 'summary', label: '入口 / 出口', minWidth: 300 },
      ]" style="margin-top: 24px" empty-text="还没有入口模板，点击下方按钮新建。">
        <template #cell-name="{ row }"><span>{{ row.name }}</span></template>
        <template #cell-summary="{ row }"><span style="white-space: pre-wrap; overflow-wrap: anywhere; font-size: 13px">{{ summary(row) }}</span></template>
        <template #cell-actions="{ row }">
          <div class="cell-actions">
            <button class="icon-btn" title="编辑" aria-label="编辑" :disabled="busy" @click="edit(row)"><Icon name="edit" /></button>
            <button class="icon-btn" title="删除" aria-label="删除" :disabled="busy" @click="remove(row)"><Icon name="delete" /></button>
          </div>
        </template>
      </Table>
    </template>
    <template v-else>
      <div class="form">
        <Field label="模板名称"><Input v-model="draft.name" :maxlength="64" placeholder="给这组入口 / 出口起个名字" /></Field>
        <Field label="入口与出口（最多 16 行，共用同一监听端口）">
          <div class="entry-rows">
            <div v-for="(row, i) in draft.rows" :key="i" class="entry-row">
              <Select :model-value="row.node_id || 0" :options="ingressNodes.map(n => ({ value: n.id, label: n.name }))" @update:model-value="selectIngress(row, $event as number)" placeholder="请选择入口节点" style="flex: 1">
                <template #option="{ option }"><span>{{ option.label }}</span></template>
              </Select>
              <EgressSelect :model-value="row.egress" @update:model-value="row.egress = $event" :options="rowChoices(row)" :disabled="!row.node_id" />
              <Button v-if="draft.rows.length > 1" variant="link" size="sm" @click="removeRow(i)">移除</Button>
            </div>
            <Button v-if="draft.rows.length < 16" variant="secondary" size="sm" @click="addRow"><Icon name="add" />添加入口</Button>
          </div>
        </Field>
      </div>
    </template>
    <template #footer>
      <template v-if="!draft">
        <Button variant="secondary" @click="close">关闭</Button>
        <Button variant="primary" :disabled="busy" @click="create"><Icon name="add" />新建模板</Button>
      </template>
      <template v-else>
        <Button variant="secondary" :disabled="busy" @click="cancel">返回列表</Button>
        <Button variant="primary" :loading="busy" @click="save">保存模板</Button>
      </template>
    </template>
  </Dialog>
</template>
<style scoped>
.entry-rows { display: flex; flex-direction: column; gap: 12px; }
.entry-row { display: flex; gap: 12px; align-items: center; }
.entry-row .select { flex: 1; min-width: 140px; }
@media (max-width: 860px) { .entry-row { flex-wrap: wrap; } }
</style>
