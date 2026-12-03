<script setup lang="ts">
import { ref } from 'vue'
import PageShell from '../PageShell.vue'
import { usePage } from '../page'
import { api, bytes, quotaText, limitText, type User } from '../api'

const profile = ref<User | null>(null)
const { me, loading, error } = usePage(async () => { profile.value = (await api<User[]>('profile'))[0] || null }, { interval: 5000 })
</script>
<template>
  <PageShell :me="me" :loading="loading" :error="error" active="profile">
    <section v-if="me" class="section">
      <div class="section-head"><strong>个人中心</strong></div>
      <dl class="desc">
        <div class="desc-row"><dt>用户名</dt><dd>{{ me.username }}</dd></div>
        <div class="desc-row"><dt>角色</dt><dd>{{ me.is_admin ? '管理员' : '用户' }}</dd></div>
        <div class="desc-row"><dt>到期时间</dt><dd>{{ profile?.expires_at ? new Date(profile.expires_at).toLocaleString() : '永不到期' }}</dd></div>
        <div class="desc-row"><dt>每节点双向限速</dt><dd>{{ limitText(profile?.speed_mbps ?? 0, 'Mbps') }}</dd></div>
        <div class="desc-row"><dt>已消耗额度 / 总额度</dt><dd>{{ bytes(profile?.traffic_bytes || 0) }} / {{ quotaText(profile?.quota_bytes ?? 0) }}</dd></div>
        <div class="desc-row"><dt>规则上限</dt><dd>{{ limitText(profile?.max_rules ?? 0) }}</dd></div>
        <div class="desc-row"><dt>实际传输流量</dt><dd>{{ bytes(profile?.actual_traffic_bytes ?? profile?.traffic_bytes ?? 0) }}</dd></div>
      </dl>
    </section>
  </PageShell>
</template>
