<script setup lang="ts">
import { reactive, ref } from 'vue'
import PageShell from '../PageShell.vue'
import Icon from '../Icon.vue'
import { usePage, consumeCreateIntent } from '../page'
import { api } from '../api'
import { Message } from '../ui/Message'
import { confirm } from '../ui/Confirm'
import Button from '../ui/Button.vue'
import Dialog from '../ui/Dialog.vue'
import Field from '../ui/Field.vue'
import Input from '../ui/Input.vue'
import InputNumber from '../ui/InputNumber.vue'
import Switch from '../ui/Switch.vue'
import Table from '../ui/Table.vue'
import Pagination from '../ui/Pagination.vue'

type Notice = { id: number; title: string; content: string; published: boolean; sort_order: number }
const notices = ref<Notice[]>([]), page = ref(1), total = ref(0), dialog = ref(false), id = ref(0), form = reactive({ title: '', content: '', published: true, sort_order: 0 })
const { me, loading, error, busy, run, refresh } = usePage(async () => {
  const data = await api<{ items: Notice[]; total: number }>('admin/announcements?page=' + page.value)
  notices.value = data.items; total.value = data.total
  if (consumeCreateIntent()) edit()
}, { admin: true })
function edit(n?: Notice) {
  id.value = n?.id || 0
  Object.assign(form, n ? { title: n.title, content: n.content, published: n.published, sort_order: n.sort_order } : { title: '', content: '', published: true, sort_order: 0 })
  dialog.value = true
}
async function save() {
  await run(async () => { await api('admin/announcements' + (id.value ? '/' + id.value : ''), id.value ? 'PUT' : 'POST', form); dialog.value = false; await refresh(); Message.success('公告已保存') })
}
async function remove(n: Notice) {
  if (!(await confirm(`删除公告“${n.title}”？`, '删除公告', { confirmText: '删除', danger: true }))) return
  await run(async () => { await api('admin/announcements/' + n.id, 'DELETE', {}); await refresh() })
}
</script>
<template>
  <PageShell :me="me" :loading="loading" :error="error" active="announcements" admin>
    <section class="section">
      <div class="section-head">
        <strong>公告管理</strong>
        <div class="row">
          <Button variant="primary" @click="edit()"><Icon name="add" />添加公告</Button>
          <a class="text-link" href="/" target="_blank" rel="noopener">查看主页</a>
        </div>
      </div>
      <Table :data="notices" :columns="[
        { prop: 'title', label: '标题', minWidth: 220 },
        { prop: 'published', label: '状态', width: 100 },
        { prop: 'sort_order', label: '排序', width: 90 },
      ]" empty-text="暂无公告">
        <template #cell-title="{ row }">
          <span>{{ row.title }}</span>
        </template>
        <template #cell-published="{ row }">
          <span :class="row.published ? 'success-text' : 'muted'">{{ row.published ? '已发布' : '草稿' }}</span>
        </template>
        <template #cell-sort_order="{ row }">
          <span class="muted">{{ row.sort_order }}</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="cell-actions">
            <button class="icon-btn" title="编辑" aria-label="编辑" @click="edit(row)"><Icon name="edit" /></button>
            <button class="icon-btn" title="删除" aria-label="删除" @click="remove(row)"><Icon name="delete" /></button>
          </div>
        </template>
      </Table>
      <Pagination v-model:current-page="page" :page-size="20" :total="total" @current-change="refresh" />
    </section>
    <Dialog v-model="dialog" :title="id ? '编辑公告' : '添加公告'" :width="700">
      <div class="form">
        <Field label="标题"><Input v-model="form.title" :maxlength="128" /></Field>
        <Field label="正文"><Input v-model="form.content" type="textarea" :rows="12" placeholder="纯文本，支持换行" /></Field>
        <div class="form-grid">
          <Field label="排序"><InputNumber v-model="form.sort_order" :min="-1000000" :max="1000000" /></Field>
          <Field label="发布公告"><Switch v-model="form.published" /></Field>
        </div>
      </div>
      <template #footer>
        <Button variant="secondary" @click="dialog = false">取消</Button>
        <Button variant="primary" :loading="busy" @click="save">保存公告</Button>
      </template>
    </Dialog>
  </PageShell>
</template>
