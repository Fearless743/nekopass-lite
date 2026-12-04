<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import PageShell from '../PageShell.vue'
import Icon from '../Icon.vue'
import LimitInput from '../LimitInput.vue'
import { resourcesOf, resourceChanges, type ResourceForm } from '../user-resource-form'
import { usePage, consumeCreateIntent } from '../page'
import { api, bytes, quotaText, limitText, type User, type NodeGroup } from '../api'
import { Message } from '../ui/Message'
import { confirm } from '../ui/Confirm'
import Button from '../ui/Button.vue'
import Dialog from '../ui/Dialog.vue'
import Field from '../ui/Field.vue'
import Input from '../ui/Input.vue'
import Select from '../ui/Select.vue'
import Switch from '../ui/Switch.vue'
import Table from '../ui/Table.vue'
import Pagination from '../ui/Pagination.vue'

const users = ref<User[]>([]), userPage = ref(1), search = ref(''), dialog = ref(false), editID = ref(0)
const resource = reactive(resourcesOf()), originalResource = ref<ResourceForm>(), originalUser = ref<User>(), nodeGroups = ref<NodeGroup[]>([])
const form = reactive({ username: '', password: '', enabled: true })
const filtered = computed(() => users.value.filter(u => u.username.toLowerCase().includes(search.value.toLowerCase())))
const paged = computed(() => filtered.value.slice((userPage.value - 1) * 25, userPage.value * 25))
const { me, loading, error, busy, run, refresh } = usePage(async () => {
  const [u, g] = await Promise.all([api<User[]>('admin/users'), api<NodeGroup[]>('admin/node-groups')])
  users.value = u; nodeGroups.value = g
  if (consumeCreateIntent()) edit()
}, { admin: true, interval: 5000 })
async function logoutUser(u: User) {
  if (!(await confirm(`退出 ${u.username} 的所有登录设备？用户之后仍可重新登录。`, '强制退出登录', { confirmText: '确定退出' }))) return
  await run(async () => {
    await api(`admin/users/${u.id}/logout`, 'POST', {})
    if (u.id === me.value?.id) { location.assign('/login'); return }
    Message.success('该用户的所有登录会话已撤销')
  })
}
function edit(u?: User) {
  editID.value = u?.id || 0; originalUser.value = u; originalResource.value = u ? resourcesOf(u) : undefined
  Object.assign(resource, resourcesOf(u))
  Object.assign(form, { username: u?.username || '', password: '', enabled: u?.enabled ?? true })
  dialog.value = true
}
async function save() {
  await run(async () => {
    const changes = resourceChanges(resource, originalUser.value ? originalResource.value : undefined)
    if (resource.traffic_gib === originalResource.value?.traffic_gib) delete changes.traffic_bytes
    if (changes.expires_at && changes.expires_at !== '') {
      const t = new Date(changes.expires_at as string).getTime()
      if (Number.isNaN(t)) delete changes.expires_at
      else changes.expires_at = new Date(t).toISOString()
    }
    await api(`admin/users${editID.value ? '/' + editID.value : ''}`, editID.value ? 'PUT' : 'POST', { ...form, ...changes, ...(editID.value ? { expected_resources_revision: originalUser.value?.resources_revision } : {}) })
    dialog.value = false; await refresh(); Message.success('用户已保存')
  })
}
</script>
<template>
  <PageShell :me="me" :loading="loading" :error="error" active="users" admin>
    <section class="section">
      <div class="section-head">
        <strong>用户管理</strong>
        <Button variant="primary" @click="edit()"><Icon name="add" />创建用户</Button>
      </div>
      <div class="field" style="max-width: 320px; margin-bottom: 24px">
        <Input v-model="search" placeholder="搜索用户名" clearable @input="userPage = 1" />
      </div>
      <Table :data="paged" :columns="[
        { prop: 'username', label: '用户', minWidth: 150 },
        { prop: 'status', label: '状态', width: 90 },
        { prop: 'speed', label: '每节点限速', width: 140 },
        { prop: 'quota', label: '消耗额度 / 总额度', minWidth: 200 },
        { prop: 'maxRules', label: '规则上限', width: 100 },
      ]" empty-text="暂无用户">
        <template #cell-username="{ row }">
          <span>{{ row.username }}</span>
        </template>
        <template #cell-status="{ row }">
          <span :class="!row.enabled ? 'muted' : row.expires_at && new Date(row.expires_at).getTime() <= Date.now() ? 'danger-text' : 'success-text'">
            {{ !row.enabled ? '已禁用' : row.expires_at && new Date(row.expires_at).getTime() <= Date.now() ? '已到期' : '已启用' }}
          </span>
        </template>
        <template #cell-speed="{ row }">
          <span>{{ limitText(row.speed_mbps, 'Mbps') }}</span>
        </template>
        <template #cell-quota="{ row }">
          <span>{{ bytes(row.traffic_bytes) }} / {{ quotaText(row.quota_bytes) }}</span>
          <div class="muted" style="font-size: 13px">实际传输 {{ bytes(row.actual_traffic_bytes ?? row.traffic_bytes) }}</div>
        </template>
        <template #cell-maxRules="{ row }">
          <span>{{ limitText(row.max_rules) }}</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="cell-actions">
            <button class="icon-btn" title="编辑" aria-label="编辑" @click="edit(row)"><Icon name="edit" /></button>
            <button class="icon-btn" title="强制退出" aria-label="强制退出" :disabled="busy" @click="logoutUser(row)"><Icon name="switch" /></button>
            <a class="text-link" style="font-size: 13px" :href="`/admin/users/${row.id}/forward_rules`">管理规则 ({{ row.rule_count }})</a>
          </div>
        </template>
      </Table>
      <Pagination v-model:current-page="userPage" :page-size="25" :total="filtered.length" />
    </section>
    <Dialog v-model="dialog" :title="editID ? '编辑用户' : '创建用户'" :width="680">
      <div class="form">
        <Field label="用户名"><Input v-model="form.username" /></Field>
        <Field label="密码"><Input v-model="form.password" type="password" show-password :placeholder="editID ? '留空不修改' : '至少 12 字节'" /></Field>
        <div class="form-section-title">个人资源设置</div>
        <div class="form-grid">
          <Field label="总流量额度"><LimitInput v-model="resource.quota_gib" unit="GiB" :sentinel="-1" :min="0" :max="1073741824" :precision="6" /></Field>
          <Field label="已用流量"><Input v-model="resource.traffic_gib" inputmode="decimal" /><span class="muted" style="font-size: 13px">GiB</span></Field>
          <Field label="每节点用户限速"><LimitInput v-model="resource.speed_mbps" unit="Mbps" :max="100000" /></Field>
          <Field label="规则数量上限"><LimitInput v-model="resource.max_rules" unit="条" :max="10000" /></Field>
          <Field label="每节点连接数上限"><LimitInput v-model="resource.max_connections" unit="条" :max="1000000" /></Field>
          <Field label="每节点活跃 IP 上限"><LimitInput v-model="resource.ip_limit" unit="个" :max="1000000" /></Field>
        </div>
        <div class="form-section-title">每条规则的限制</div>
        <div class="form-grid">
          <Field label="规则合计限速"><LimitInput v-model="resource.rule_speed_mbps" unit="Mbps" :max="100000" /></Field>
          <Field label="规则活跃 IP 上限"><LimitInput v-model="resource.rule_ip_limit" unit="个" :max="1000000" /></Field>
          <Field label="规则连接数上限"><LimitInput v-model="resource.rule_connection_limit" unit="条" :max="1000000" /></Field>
        </div>
        <Field label="允许使用的节点组">
          <Select v-model="resource.node_group_ids" multiple filterable :options="nodeGroups.map(g => ({ value: g.id, label: g.name + (g.enabled ? '' : '（停用）') }))" placeholder="未选择时无节点权限" />
        </Field>
        <Field label="到期时间">
          <Input v-model="resource.expires_at" type="datetime-local" placeholder="留空则永不到期" />
        </Field>
        <Field label="启用账号"><Switch v-model="form.enabled" /></Field>
      </div>
      <template #footer>
        <Button variant="secondary" @click="dialog = false">取消</Button>
        <Button variant="primary" :loading="busy" @click="save">保存用户</Button>
      </template>
    </Dialog>
  </PageShell>
</template>
