<script setup lang="ts">
import { computed, ref } from 'vue'
import PageShell from '../PageShell.vue'
import Icon from '../Icon.vue'
import DashboardSpark from '../DashboardSpark.vue'
import DashboardTraffic from '../DashboardTraffic.vue'
import { api, bytes, type AdminDashboard } from '../api'
import { usePage } from '../page'
import type { DashboardPeriod } from '../dashboard-chart'
import Button from '../ui/Button.vue'

const data = ref<AdminDashboard | null>(null), period = ref<DashboardPeriod>('24h'), fetching = ref(false)
const samples = ref<{ at: number; users: number; online: number; connections: number }[]>([])
const { me, loading, error, refresh } = usePage(async () => {
  fetching.value = true
  try {
    const requested = period.value, result = await api<AdminDashboard>(`admin/dashboard?range=${requested}`)
    if (requested !== period.value) return
    data.value = result
    const at = Date.parse(result.generated_at), s = result.stats
    samples.value = [...samples.value.filter(p => p.at !== at && p.at <= at), { at, users: s.users, online: s.online_nodes, connections: s.connections }].filter(p => p.at >= at - 300000).slice(-60)
  } finally { fetching.value = false }
}, { admin: true, interval: 10000 })
const stats = computed(() => data.value?.stats)
const date = computed(() => new Intl.DateTimeFormat('zh-CN', { timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date(data.value?.generated_at || Date.now())))
const time = computed(() => new Intl.DateTimeFormat('zh-CN', { timeZone: 'Asia/Shanghai', hour: '2-digit', minute: '2-digit', second: '2-digit' }).format(new Date(data.value?.generated_at || Date.now())))
const trafficPoints = computed(() => data.value?.traffic.map(p => ({ at: p.at, rx: p.bytes, tx: null })) || [])
function format(value: number) { return value.toLocaleString('zh-CN') }
function changePeriod(value: DashboardPeriod) { if (period.value === value) return; period.value = value; void refresh() }
</script>
<template>
  <PageShell :me="me" :loading="loading" :error="error" active="admin" admin>
    <div v-if="data && stats" class="admin-overview">
      <div class="dashboard-heading">
        <h1>后台概览</h1>
        <div class="row">
          <time class="muted" style="font-size: 14px; font-variant-numeric: tabular-nums">{{ date }}</time>
          <Button variant="secondary" size="sm" :loading="fetching" @click="refresh"><Icon name="refresh" />刷新</Button>
        </div>
      </div>
      <div class="dashboard-stats">
        <a class="dashboard-stat" href="/admin/users">
          <div class="dashboard-stat-label"><Icon name="user" />用户总数</div>
          <strong class="mono">{{ format(stats.users) }}</strong>
          <div class="dashboard-stat-detail"><span>今日新增 {{ format(stats.new_users) }}</span><DashboardSpark :values="samples.map(s => s.users)" label="最近五分钟用户数量" /></div>
        </a>
        <a class="dashboard-stat" href="/admin/nodes">
          <div class="dashboard-stat-label"><Icon name="node" />在线节点</div>
          <strong class="mono">{{ format(stats.online_nodes) }} <small>/ {{ format(stats.enabled_nodes) }}</small></strong>
          <div class="dashboard-stat-detail">
            <span :class="{ 'danger-text': stats.offline_nodes }">
              <i class="dot" :class="stats.offline_nodes ? 'warn' : 'ok'" />{{ stats.offline_nodes ? `${stats.offline_nodes} 个节点离线` : stats.enabled_nodes ? '已启用节点全部在线' : '暂无启用节点' }}
            </span>
            <DashboardSpark :values="samples.map(s => s.online)" label="最近五分钟在线节点数量" />
          </div>
        </a>
        <a class="dashboard-stat" href="/admin/nodes">
          <div class="dashboard-stat-label"><Icon name="switch" />转发规则</div>
          <strong class="mono">{{ format(stats.rules) }}</strong>
          <div class="dashboard-stat-detail"><span>当前连接 {{ format(stats.connections) }}</span><DashboardSpark :values="samples.map(s => s.connections)" label="最近五分钟节点活动连接合计" /></div>
        </a>
        <div class="dashboard-stat">
          <div class="dashboard-stat-label"><Icon name="wallet" />今日流量</div>
          <strong class="mono">{{ bytes(stats.today_traffic) }}</strong>
        </div>
      </div>
      <section class="surface-card">
        <div class="dashboard-card-heading">
          <h2>全网流量</h2>
          <div class="dashboard-period" role="group" aria-label="流量时间范围">
            <button v-for="item in ([['24h', '24 小时'], ['7d', '7 天'], ['30d', '30 天']] as const)" :key="item[0]" :class="{ active: period === item[0] }" :aria-pressed="period === item[0]" @click="changePeriod(item[0])">{{ item[1] }}</button>
          </div>
        </div>
        <DashboardTraffic :points="data.range === period ? trafficPoints : []" :period="period" unit="bytes" :total="stats.today_traffic" :at="Date.parse(data.generated_at) / 1000" />
      </section>
      <section class="surface-card">
        <div class="dashboard-card-heading">
          <h2>节点概况</h2>
          <a class="text-link" href="/admin/nodes">查看全部</a>
        </div>
        <div class="tbl-scroll">
          <table class="tbl">
            <thead><tr><th>节点</th><th>状态</th></tr></thead>
            <tbody>
              <tr v-for="n in data.nodes" :key="n.id">
                <td><a href="/admin/nodes" :title="n.name" style="max-width: 240px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; display: block">{{ n.name }}</a></td>
                <td>
                  <span class="row" style="gap: 8px">
                    <i class="dot" :class="!n.enabled ? 'off' : n.online ? 'ok' : 'bad'" />{{ !n.enabled ? '停用' : n.online ? '在线' : '离线' }}
                  </span>
                </td>
              </tr>
              <tr v-if="!data.nodes.length"><td colspan="2" class="tbl-empty">暂无节点，<a class="text-link" href="/admin/nodes?create=1">添加第一个节点</a></td></tr>
            </tbody>
          </table>
        </div>
      </section>
      <footer class="dashboard-host">
        <span class="row" style="gap: 8px"><Icon name="node" />面板主机</span>
        <small class="muted">更新于 {{ time }} · UTC+8</small>
      </footer>
    </div>
    <section v-else class="surface-card" style="padding: 48px; text-align: center">
      <h2 style="font-size: 18px; font-weight: 700; margin: 0 0 8px">后台概览暂不可用</h2>
      <p class="muted" style="margin: 0 0 24px">请稍后重试</p>
      <Button variant="secondary" :loading="fetching" @click="refresh">重新加载</Button>
    </section>
  </PageShell>
</template>
<style scoped>
.admin-overview { display: grid; gap: 32px; min-width: 0; }
.dashboard-heading { display: flex; align-items: center; justify-content: space-between; gap: 16px; }
.dashboard-heading h1 { font-size: 24px; font-weight: 700; margin: 0; letter-spacing: -0.3px; }
.dashboard-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; }
.dashboard-stat { display: block; padding: 24px; border-radius: var(--r-m); background: var(--surface); transition: background 0.15s; }
.dashboard-stat:hover { background: var(--hover); }
.dashboard-stat-label { display: flex; align-items: center; gap: 10px; font-size: 14px; font-weight: 500; color: var(--text-2); margin-bottom: 12px; }
.dashboard-stat-label .ui-icon { width: 20px; height: 20px; }
.dashboard-stat-label .ui-icon svg { width: 16px; height: 16px; }
.dashboard-stat > strong { display: block; font-size: 32px; line-height: 1.2; font-weight: 700; font-variant-numeric: tabular-nums; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.dashboard-stat > strong small { font-size: 20px; font-weight: 500; color: var(--text-2); }
.dashboard-stat-detail { display: flex; align-items: center; justify-content: space-between; gap: 8px; color: var(--text-2); font-size: 13px; margin-top: 12px; min-height: 28px; }
.dashboard-stat-detail > span { display: inline-flex; align-items: center; gap: 8px; min-width: 0; }
.dot.ok { background: var(--success); }
.dot.warn { background: #c88721; }
.dot.bad { background: var(--danger); }
.dot.off { background: var(--text-2); opacity: 0.5; }
.surface-card { padding: 32px; border-radius: var(--r-m); background: var(--surface); }
.dashboard-card-heading { display: flex; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 24px; }
.dashboard-card-heading h2 { font-size: 18px; font-weight: 700; margin: 0; letter-spacing: -0.2px; }
.dashboard-period { display: flex; border: 1px solid var(--line); border-radius: var(--r-s); overflow: hidden; flex-shrink: 0; }
.dashboard-period button { border: 0; background: transparent; color: var(--text-2); padding: 8px 16px; font-size: 14px; }
.dashboard-period button + button { border-left: 1px solid var(--line); }
.dashboard-period button.active { background: var(--accent); color: var(--accent-contrast); font-weight: 500; }
.dashboard-host { display: flex; align-items: center; gap: 16px; padding: 16px 24px; border-radius: var(--r-m); background: var(--surface); font-size: 13px; flex-wrap: wrap; font-variant-numeric: tabular-nums; }
.dashboard-host .ui-icon { width: 18px; height: 18px; }
.dashboard-host .ui-icon svg { width: 15px; height: 15px; }
.dashboard-host small { margin-left: auto; font-size: 12px; }
@media (max-width: 1100px) { .dashboard-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 600px) {
  .dashboard-stats { grid-template-columns: 1fr; }
  .dashboard-heading h1 { font-size: 20px; }
  .surface-card { padding: 24px 16px; }
  .dashboard-host small { margin-left: 0; width: 100%; }
}
</style>
