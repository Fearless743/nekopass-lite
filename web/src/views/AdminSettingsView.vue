<script setup lang="ts">
import { copyText } from '../clipboard'
import { reactive, ref } from 'vue'
import { api } from '../api'
import { loadSite } from '../site'
import { Message } from '../ui/Message'
import { confirm } from '../ui/Confirm'
import PageShell from '../PageShell.vue'
import { usePage } from '../page'
import Button from '../ui/Button.vue'
import Dialog from '../ui/Dialog.vue'
import Field from '../ui/Field.vue'
import Input from '../ui/Input.vue'
import InputNumber from '../ui/InputNumber.vue'
import Select from '../ui/Select.vue'
import Tabs from '../ui/Tabs.vue'

type Settings = { site_name: string; panel_url: string; agent_host: string; agent_port: number; agent_transport: string; installer_url: string; release_base_url: string; agent_version: string; install_token_minutes: number; proxy_trusted_cidrs: string[]; target_deny_cidrs: string[] }
const form = reactive<Settings>({ site_name: 'Nekopass', panel_url: '', agent_host: '', agent_port: 9443, agent_transport: 'tls', installer_url: 'https://github.com/fearless743/nekopass-lite/releases/latest/download/install-agent.sh', release_base_url: 'https://github.com/fearless743/nekopass-lite/releases/download', agent_version: 'latest', install_token_minutes: 30, proxy_trusted_cidrs: [], target_deny_cidrs: [] })
const proxyTrustText = ref(''), targetDenyText = ref('')
const cidrs = (text: string) => text.split(/[,\s]+/).filter(Boolean)
const activeTab = ref('site')
const listener = ref<{ address: string; mode: string } | null>(null)
const hasKey = ref(false), customKey = ref(''), shownKey = ref(''), keyDialog = ref(false)
async function loadSettings() {
  const data = await api<{ settings: Settings; api_key_configured: boolean; agent_listener: { address: string; mode: string } | null }>('admin/settings')
  Object.assign(form, data.settings)
  proxyTrustText.value = (form.proxy_trusted_cidrs || []).join('\n')
  targetDenyText.value = (form.target_deny_cidrs || []).join('\n')
  hasKey.value = data.api_key_configured; listener.value = data.agent_listener
}
const { me, loading, error, busy, run } = usePage(async () => { await loadSettings() }, { admin: true })
function currentAddress() { form.panel_url = location.origin; form.agent_host = location.hostname.replace(/^\[|\]$/g, '') }
async function save() {
  await run(async () => {
    await api('admin/settings', 'PUT', { ...form, proxy_trusted_cidrs: cidrs(proxyTrustText.value), target_deny_cidrs: cidrs(targetDenyText.value) })
    await loadSettings(); await loadSite(); Message.success('系统设置已保存')
  })
}
async function key() {
  if (hasKey.value && !(await confirm('生成或设置新密钥会使旧管理 API 密钥失效。', '更新管理密钥', { confirmText: '更新' }))) return
  await run(async () => {
    const data = await api<{ key: string }>('admin/settings/api-key', 'POST', { key: customKey.value })
    shownKey.value = data.key; customKey.value = ''; hasKey.value = true; keyDialog.value = true
  })
}
async function revoke() {
  if (!(await confirm('撤销后，现有管理 API 密钥将不能调用后台接口。', '撤销管理密钥', { confirmText: '撤销', danger: true }))) return
  await run(async () => { await api('admin/settings/api-key', 'DELETE', {}); hasKey.value = false; Message.success('管理 API 密钥已撤销') })
}
async function copyKey() { try { await copyText(shownKey.value); Message.success('密钥已复制') } catch { Message.warning('复制失败，请手动选择复制') } }
</script>
<template>
  <PageShell :me="me" :loading="loading" :error="error" active="settings" admin>
    <section class="section">
      <div class="section-head">
        <strong>系统设置</strong>
        <Button variant="primary" :loading="busy" @click="save">保存设置</Button>
      </div>
      <Tabs v-model="activeTab" :items="[
        { name: 'site', label: '站点与连接' },
        { name: 'security', label: '安全与 API' },
        { name: 'installation', label: '节点安装' },
      ]" style="margin-bottom: 32px" />
      <div v-if="activeTab === 'site'" class="form">
        <div class="form-section-title">站点与连接地址</div>
        <Field label="站点名称"><Input v-model="form.site_name" :maxlength="64" /></Field>
        <Field label="面板对外地址">
          <Input v-model="form.panel_url" placeholder="https://panel.example.com" />
          <Button variant="ghost" size="sm" @click="currentAddress">填入当前面板地址</Button>
        </Field>
        <div class="form-grid">
          <Field label="Agent 主控域名 / IP"><Input v-model="form.agent_host" placeholder="panel.example.com" /></Field>
          <Field label="Agent 控制端口"><InputNumber v-model="form.agent_port" :min="1" :max="65535" /></Field>
        </div>
        <Field label="节点连接方式">
          <Select v-model="form.agent_transport" :options="[
            { value: 'tls', label: 'HTTPS（公共证书 / Nginx 代理）' },
            { value: 'plain', label: 'HTTP（明文 HTTP/2）' },
          ]" />
        </Field>
        <p v-if="listener" class="muted" style="margin: 0; font-size: 13px">当前控制监听：{{ listener.address }} · {{ listener.mode === 'tls' ? 'TLS' : listener.mode === 'proxy' ? 'Nginx TLS 代理后端' : 'HTTP' }}</p>
      </div>
      <div v-else-if="activeTab === 'security'" class="form">
        <div class="form-section-title">转发安全</div>
        <Field label="PROXY Protocol 信任来源"><Input v-model="proxyTrustText" type="textarea" :rows="4" placeholder="每行一个 CIDR，例如 192.0.2.10/32" /></Field>
        <Field label="禁止转发的目标 IP 网段"><Input v-model="targetDenyText" type="textarea" :rows="10" placeholder="每行一个 IPv4 / IPv6 CIDR" /></Field>
        <div class="form-section-title">管理 API 密钥</div>
        <p class="muted" style="margin: 0; font-size: 14px">{{ hasKey ? '已配置管理 API 密钥。原值不会再次显示。' : '尚未配置管理 API 密钥。' }}此密钥用于自动化管理接口，不是节点密钥，也不会包含在节点安装命令中。</p>
        <Field label="自定义密钥（留空自动生成）"><Input v-model="customKey" type="password" show-password autocomplete="new-password" placeholder="32–256 字符" /></Field>
        <div class="row">
          <Button :loading="busy" @click="key">{{ hasKey ? '更新管理 API 密钥' : '生成管理 API 密钥' }}</Button>
          <Button v-if="hasKey" variant="danger" :loading="busy" @click="revoke">撤销密钥</Button>
        </div>
      </div>
      <div v-else class="form">
        <div class="form-section-title">节点一键安装</div>
        <Field label="安装脚本地址"><Input v-model="form.installer_url" placeholder="https://github.com/fearless743/nekopass-lite/releases/latest/download/install-agent.sh" /></Field>
        <Field label="Agent 版本下载根地址"><Input v-model="form.release_base_url" placeholder="https://github.com/fearless743/nekopass-lite/releases/download" /></Field>
        <Field label="Agent 版本"><Input v-model="form.agent_version" placeholder="latest" /></Field>
      </div>
    </section>
    <Dialog v-model="keyDialog" title="保存管理 API 密钥" :width="600">
      <p style="margin: 0">只显示这一次，请保存到自己的密钥管理工具中。</p>
      <Input :model-value="shownKey" type="textarea" :rows="3" readonly class="mono" style="font-size: 13px; margin-top: 16px" />
      <template #footer>
        <Button variant="primary" @click="copyKey">复制密钥</Button>
      </template>
    </Dialog>
  </PageShell>
</template>
