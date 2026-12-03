<script setup lang="ts">
import { computed, ref } from 'vue'
import Icon from './Icon.vue'
import BrandLogo from './BrandLogo.vue'
import { api, type Me } from './api'
import { applyTheme } from './mount'
import { site } from './site'

const props = defineProps<{ me: Me | null; loading: boolean; error: string; active: string; admin?: boolean }>()
const menuOpen = ref(false)
const dark = ref(localStorage.getItem('nekopass-theme-v3') !== 'light')
const userLinks = [
  { path: '/', label: '主页', icon: 'home', key: 'home' },
  { path: '/profile', label: '个人中心', icon: 'user', key: 'profile' },
  { path: '/forward_rules', label: '转发规则', icon: 'rules', key: 'rules' },
]
const adminLinks = [
  { path: '/admin', label: '后台概览', icon: 'home', key: 'admin' },
  { path: '/admin/announcements', label: '公告管理', icon: 'orders', key: 'announcements' },
  { path: '/admin/users', label: '用户管理', icon: 'user', key: 'users' },
  { path: '/admin/nodes', label: '节点管理', icon: 'node', key: 'nodes' },
  { path: '/admin/settings', label: '系统设置', icon: 'settings', key: 'settings' },
]
const allowed = computed(() => !!props.me && (!props.admin || props.me.is_admin))
const links = computed(() => props.admin ? (allowed.value ? adminLinks : []) : userLinks)
async async function logout() { try { await api('logout', 'POST', {}); location.assign('/login') } catch (e) { console.error(e) } }
function retry() { location.reload() }
</script>
<template>
  <main v-if="!loading && !allowed" class="page-load-error">
    <h2>暂时无法加载页面</h2>
    <p>{{ error || (me ? '当前账号无法访问此页面' : '请登录后重试') }}</p>
    <div class="row" style="justify-content:center">
      <a class="btn btn--secondary" href="/login">返回登录页</a>
      <button class="btn btn--secondary" @click="retry">重试</button>
    </div>
  </main>
  <div v-else class="app-shell">
    <header class="topbar">
      <div class="topbar-brand">
        <button class="icon-button mobile-menu" aria-label="打开菜单" @click="menuOpen = !menuOpen"><Icon name="menu" /></button>
        <a :href="admin && allowed ? '/admin' : '/'"><BrandLogo class="brand-logo brand-logo--small" /><span>{{ site.name }}</span></a>
      </div>
      <div class="topbar-actions">
        <a v-if="admin && allowed" class="text-link" href="/">返回用户端</a>
        <a v-else-if="!admin && me?.is_admin" class="text-link" href="/admin">管理后台</a>
        <details class="account-menu">
          <summary class="icon-button" aria-label="账户">{{ me?.username }}<Icon name="user" /></summary>
          <div class="account-dropdown">
            <a href="/profile">个人中心</a>
            <button @click="logout">退出登录</button>
          </div>
        </details>
        <button class="icon-button" :aria-label="dark ? '切换浅色模式' : '切换深色模式'" @click="dark = !dark; applyTheme(dark)">
          <Icon :name="dark ? 'sun' : 'moon'" />
        </button>
      </div>
    </header>
    <button v-if="menuOpen" class="menu-backdrop" aria-label="关闭菜单" @click="menuOpen = false"></button>
    <aside class="sidebar" :class="{ open: menuOpen }">
      <nav style="display:flex;flex-direction:column;gap:4px;width:100%">
        <a v-for="item in links" :key="item.path" :href="item.path" :class="{ active: active === item.key }" :aria-current="active === item.key ? 'page' : undefined">
          <Icon :name="item.icon" />{{ item.label }}
        </a>
      </nav>
    </aside>
    <main class="workspace">
      <div v-if="loading || !allowed" class="page-content-loading">
        <div class="skeleton" style="height: 24px; width: 40%" />
        <div class="skeleton" style="height: 24px; width: 100%" />
        <div class="skeleton" style="height: 24px; width: 92%" />
        <div class="skeleton" style="height: 24px; width: 76%" />
        <div class="skeleton" style="height: 24px; width: 55%" />
      </div>
      <slot v-else />
    </main>
  </div>
</template>
<style scoped>
.account-menu summary { list-style: none; display: inline-flex; align-items: center; gap: 8px; max-width: 200px; overflow: hidden; }
.account-menu summary::-webkit-details-marker { display: none; }
.account-menu summary .ui-icon { width: 18px; height: 18px; }
.account-menu summary .ui-icon svg { width: 15px; height: 15px; }
.account-menu summary { font-size: 14px; font-weight: 500; color: var(--text); }
.account-dropdown {
  position: absolute; top: calc(100% + 8px); right: 0; z-index: 45;
  min-width: 160px; padding: 8px; border-radius: var(--r-m);
  background: var(--surface); box-shadow: var(--shadow);
  display: flex; flex-direction: column; gap: 4px;
}
.account-dropdown a, .account-dropdown button {
  display: flex; align-items: center; padding: 10px 12px; border-radius: var(--r-s);
  font-size: 14px; font-weight: 500; color: var(--text); text-align: left;
}
.account-dropdown a:hover, .account-dropdown button:hover { background: var(--hover); }
.account-menu { position: relative; }
@media (max-width: 860px) {
  .account-menu summary { max-width: 96px; }
}
</style>
