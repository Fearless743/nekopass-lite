<script setup lang="ts">
import type { NodeProtocolsInput } from './node-protocol'
import { computed, toRefs } from 'vue'
import Field from './ui/Field.vue'
import Input from './ui/Input.vue'
import InputNumber from './ui/InputNumber.vue'
import Select from './ui/Select.vue'
import Switch from './ui/Switch.vue'
import Collapse from './ui/Collapse.vue'

const props = defineProps<{ form: NodeProtocolsInput }>()
const { form: nodeForm } = toRefs(props)
const dnsJSON = defineModel<string>('dnsJSON', { required: true })
const paddingText = computed({ get: () => (nodeForm.value.tls.padding_scheme || []).join('\n'), set: (value: string) => { nodeForm.value.tls.padding_scheme = value ? value.split(/\r?\n/) : [] } })
const paddingPlaceholder = 'stop=8\n0=30-30\n1=100-400\n2=400-500,c,500-1000,c,500-1000,c,500-1000,c,500-1000\n3=9-9,500-1000\n4=500-1000\n5=500-1000\n6=500-1000\n7=500-1000'
</script>
<template>
  <div>
    <Field label="安全性">
      <Select v-model="nodeForm.tunnel_security" :disabled="nodeForm.tunnel_transport === 'h3'" :options="[
        { value: 'none', label: '不加密', disabled: nodeForm.tunnel_transport === 'h3' },
        { value: 'tls', label: 'TLS' },
        { value: 'random', label: '全随机加密', disabled: nodeForm.tunnel_transport === 'h3' },
      ]" />
    </Field>
    <template v-if="nodeForm.tunnel_security === 'random' && nodeForm.random">
      <div class="form-section-title">全随机加密设置</div>
      <div class="form-grid">
        <Field label="加密算法">
          <Select v-model="nodeForm.random.cipher" :options="[
            { value: 'chacha20-poly1305', label: 'ChaCha20-Poly1305' },
            { value: 'aes-256-gcm', label: 'AES-256-GCM' },
          ]" />
        </Field>
        <Field label="加密密钥"><Input v-model="nodeForm.random.key" type="password" show-password placeholder="留空自动生成" /></Field>
      </div>
    </template>
    <template v-if="nodeForm.tunnel_security === 'tls'">
      <div class="form-section-title">TLS 设置</div>
      <div class="form-grid">
        <Field v-if="nodeForm.tunnel_transport !== 'h3'" label="uTLS 指纹">
          <Select v-model="nodeForm.tls.fingerprint" :disabled="nodeForm.tunnel_transport === 'raw_udp'" :options="[
            { value: 'off', label: '关闭（标准 TLS）' },
            { value: 'chrome', label: 'Chrome（库内预设）' },
            { value: 'firefox', label: 'Firefox（库内预设）' },
          ]" />
        </Field>
        <Field label="连接 SNI（可选）"><Input v-model="nodeForm.tls.client_sni" placeholder="留空使用本出口的证书域名" /></Field>
      </div>
      <template v-if="nodeForm.tunnel_transport === 'raw_tcp'">
        <Field label="TLS Padding"><Switch v-model="nodeForm.tls.padding_enabled" /></Field>
        <Field v-if="nodeForm.tls.padding_enabled" label="Padding 策略（AnyTLS 格式）">
          <Input v-model="paddingText" type="textarea" :rows="9" :placeholder="paddingPlaceholder" class="mono" style="font-size: 13px" />
        </Field>
      </template>
      <template v-if="nodeForm.tunnel_transport === 'h3'">
        <Field label="HTTP/3 Padding"><Switch v-model="nodeForm.tls.quic_padding.enabled" /></Field>
        <div v-if="nodeForm.tls.quic_padding.enabled" class="form-grid">
          <Field label="单包最多填充（字节）"><InputNumber v-model="nodeForm.tls.quic_padding.max_padding" :min="1" :max="1400" :precision="0" /></Field>
          <Field label="突发填充预算（字节）"><InputNumber v-model="nodeForm.tls.quic_padding.burst_bytes" :min="nodeForm.tls.quic_padding.max_padding" :max="65536" :precision="0" /></Field>
          <Field label="预算补充速率（字节/秒）"><InputNumber v-model="nodeForm.tls.quic_padding.bytes_per_second" :min="1" :max="65536" :precision="0" /></Field>
        </div>
      </template>
      <div class="form-section-title">证书设置</div>
      <div class="form-grid">
        <Field label="证书域名 / SNI"><Input v-model="nodeForm.tls.server_name" placeholder="你拥有的域名" /></Field>
        <Field label="证书模式">
          <Select v-model="nodeForm.tls.certificate_mode" :options="[
            { value: 'self_signed', label: '自签名（自动生成并下发信任）' },
            { value: 'import', label: '手动导入证书' },
            { value: 'acme_dns', label: 'DNS 自动申请 / 续期' },
            { value: 'acme_http', label: 'HTTP 自动申请 / 续期' },
          ]" />
        </Field>
      </div>
      <template v-if="nodeForm.tls.certificate_mode === 'import'">
        <Field label="证书链 PEM"><Input v-model="nodeForm.tls.certificate" type="textarea" :rows="4" class="mono" style="font-size: 13px" /></Field>
        <Field label="匹配的私钥 PEM"><Input v-model="nodeForm.tls.private_key" type="textarea" :rows="4" class="mono" style="font-size: 13px" /></Field>
        <Field label="可选私有 CA"><Input v-model="nodeForm.tls.root_ca" type="textarea" :rows="3" class="mono" style="font-size: 13px" /></Field>
      </template>
      <template v-if="nodeForm.tls.certificate_mode.startsWith('acme_')">
        <div class="form-grid">
          <Field label="ACME 邮箱"><Input v-model="nodeForm.tls.acme_email" /></Field>
          <Field label="ACME Directory HTTPS 地址"><Input v-model="nodeForm.tls.acme_directory" /></Field>
          <Field v-if="nodeForm.tls.certificate_mode === 'acme_http'" label="节点 HTTP 验证监听端口"><InputNumber v-model="nodeForm.tls.http_challenge_port" :min="1" :max="65535" /></Field>
          <Field v-else label="DNS 服务商">
            <Select v-model="nodeForm.tls.dns_provider" :options="[
              { value: 'cloudflare', label: 'Cloudflare' },
              { value: 'alidns', label: '阿里 DNS' },
              { value: 'dnspod', label: 'DNSPod' },
            ]" />
          </Field>
        </div>
        <Field label="可选 ACME 私有根 CA"><Input v-model="nodeForm.tls.acme_root_ca" type="textarea" :rows="2" class="mono" style="font-size: 13px" /></Field>
        <Field label="可选签发根 CA"><Input v-model="nodeForm.tls.root_ca" type="textarea" :rows="2" class="mono" style="font-size: 13px" /></Field>
        <Field v-if="nodeForm.tls.certificate_mode === 'acme_dns'" label="DNS 凭据 JSON">
          <Input v-model="dnsJSON" type="textarea" :rows="4" class="mono" style="font-size: 13px" />
        </Field>
      </template>
    </template>
    <template v-if="nodeForm.tunnel_security !== 'random' && nodeForm.tunnel_transport !== 'raw_udp' && (nodeForm.tunnel_transport === 'h2' || nodeForm.tunnel_security === 'tls')">
      <div class="form-section-title">未认证访问 / Fallback</div>
      <Field label="Fallback 网站地址"><Input v-model="nodeForm.tls.fallback_url" placeholder="https://www.example.com（留空返回普通 404）" /></Field>
    </template>
  </div>
</template>
