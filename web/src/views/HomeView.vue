<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import PageShell from '../PageShell.vue'
import { usePage } from '../page'
import { api } from '../api'
import Button from '../ui/Button.vue'
import Dialog from '../ui/Dialog.vue'

type Notice = { id: number; title: string; content: string; truncated: boolean }
const items = ref<Notice[]>([]), page = ref(1), total = ref(0), index = ref(0), switching = ref(false), detail = ref<Notice | null>(null), dialog = ref(false), reading = ref(false)
const current = computed(() => items.value[index.value])
const preview = computed(() => { const n = current.value; return n ? n.content.slice(0, 180) + (n.truncated || n.content.length > 180 ? ' .....' : '') : '' })
const { me, loading, error, refresh } = usePage(async () => {
  const selected = current.value?.id
  let data = await api<{ items: Notice[]; total: number }>('announcements?page=' + page.value)
  if (page.value > 1 && (page.value - 1) * 20 >= data.total) { page.value = 1; data = await api('announcements?page=1') }
  items.value = data.items; total.value = data.total
  const found = items.value.findIndex(n => n.id === selected)
  index.value = found >= 0 ? found : Math.min(index.value, Math.max(0, items.value.length - 1))
}, { interval: 30000 })
let timer: ReturnType<typeof setInterval> | undefined
onMounted(() => { timer = setInterval(() => { if (!document.hidden && !dialog.value) void move(1) }, 8000) })
onUnmounted(() => { if (timer) clearInterval(timer) })
async function move(direction: number) {
  if (switching.value || total.value < 2) return
  const next = index.value + direction
  if (next >= 0 && next < items.value.length) { index.value = next; return }
  switching.value = true
  try {
    const pages = Math.max(1, Math.ceil(total.value / 20))
    page.value = (page.value - 1 + direction + pages) % pages + 1
    await refresh(); index.value = direction > 0 ? 0 : Math.max(0, items.value.length - 1)
  } finally { switching.value = false }
}
async function read() {
  if (!current.value || reading.value) return
  reading.value = true
  try { detail.value = await api<Notice>('announcements/' + current.value.id); dialog.value = true } finally { reading.value = false }
}
</script>
<template>
  <PageShell :me="me" :loading="loading" :error="error" active="home">
    <section class="section">
      <div class="section-head">
        <strong>站点公告</strong>
        <div v-if="total > 1" class="row">
          <Button size="sm" variant="secondary" :disabled="switching" @click="move(-1)">←</Button>
          <span class="muted" style="font-size: 14px; font-variant-numeric: tabular-nums">{{ (page - 1) * 20 + index + 1 }} / {{ total }}</span>
          <Button size="sm" variant="secondary" :disabled="switching" @click="move(1)">→</Button>
        </div>
      </div>
      <div v-if="current" class="notice-preview">
        <Transition name="notice" mode="out-in">
          <div :key="current.id">
            <h2 style="font-size: 18px; font-weight: 700; margin: 0 0 16px; letter-spacing: -0.2px">{{ current.title }}</h2>
            <p style="white-space: pre-line; line-height: 1.9; overflow-wrap: anywhere; margin: 0 0 24px; max-height: 140px; overflow: hidden; color: var(--text)">{{ preview }}</p>
            <Button variant="link" :loading="reading" @click="read">查看全文</Button>
          </div>
        </Transition>
      </div>
    </section>
    <Dialog v-model="dialog" :title="detail?.title || '站点公告'" :width="760">
      <p style="white-space: pre-wrap; overflow-wrap: anywhere; line-height: 1.9; margin: 0; max-height: 65vh; overflow: auto">{{ detail?.content }}</p>
    </Dialog>
  </PageShell>
</template>
<style scoped>
.notice-preview { padding: 32px; border-radius: var(--r-m); background: var(--surface); }
.notice-enter-active, .notice-leave-active { transition: opacity 0.18s; }
.notice-enter-from, .notice-leave-to { opacity: 0; }
@media (max-width: 860px) { .notice-preview { padding: 24px 16px; } }
</style>
