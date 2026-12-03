<script setup lang="ts">
import { computed, toRefs, watch } from 'vue'
import type { NodeProtocolsInput } from './node-protocol'
import Switch from './ui/Switch.vue'
import Field from './ui/Field.vue'
import Input from './ui/Input.vue'
import InputNumber from './ui/InputNumber.vue'
import Select from './ui/Select.vue'
import Tag from './ui/Tag.vue'
import Button from './ui/Button.vue'

const props = defineProps<{ form: NodeProtocolsInput; nodes: { id: number; name: string; ingress_enabled: boolean }[]; nodeID: number }>()
const { form: nodeForm, nodes, nodeID } = toRefs(props)
defineEmits<{ 'edit-transport': []; 'edit-security': [] }>()
const transportName = computed(() => ({ raw_tcp: 'raw(tcp)', h2: 'h2', h3: 'HTTP/3', raw_udp: 'raw(udp)' }[nodeForm.value.tunnel_transport] || nodeForm.value.tunnel_transport))
watch(() => nodeForm.value.tunnel_transport, transport => {
  if (transport === 'h3') { nodeForm.value.tunnel_security = 'tls'; nodeForm.value.tls.fingerprint = 'off' }
  if (transport === 'raw_udp') nodeForm.value.tls.fingerprint = 'off'
}, { immediate: true })
</script>
<template>
  <div>
    <div class="form-section-title">节点带宽</div>
    <div class="form-grid">
      <Field label="上行带宽"><InputNumber v-model="nodeForm.bandwidth_up_mbps" :min="0" :max="1000000" :precision="0" /><span class="muted" style="font-size: 13px">Mbps · 节点向外发送</span></Field>
      <Field label="下行带宽"><InputNumber v-model="nodeForm.bandwidth_down_mbps" :min="0" :max="1000000" :precision="0" /><span class="muted" style="font-size: 13px">Mbps · 节点接收</span></Field>
    </div>
    <div class="form-section-title">入口配置</div>
    <Field label="允许作为入口"><Switch v-model="nodeForm.ingress_enabled" /></Field>
    <template v-if="nodeForm.ingress_enabled">
      <Field label="入口 tcp Brutal"><Switch v-model="nodeForm.client_tcp_brutal_enabled" /></Field>
      <Field label="UDP 入站规则"><label class="check"><input type="checkbox" v-model="nodeForm.deny_udp_ingress_creation" />禁止用户在此节点创建 UDP 入站规则</label></Field>
      <Field label="允许用户选择直转"><Switch v-model="nodeForm.allow_direct" /></Field>
      <Field label="入口流量倍率">
        <div class="input-group">
          <Input v-model="nodeForm.ingress_multiplier" type="number" style="border-radius: var(--r-s) 0 0 var(--r-s)" />
          <span class="input-group__append">倍</span>
        </div>
      </Field>
      <slot name="ingress-actions" />
    </template>
    <div class="form-section-title">出口配置</div>
    <Field label="作为出口节点"><Switch v-model="nodeForm.tunnel_exit_enabled" /></Field>
    <template v-if="nodeForm.tunnel_exit_enabled">
      <Field label="出口流量倍率">
        <div class="input-group">
          <Input v-model="nodeForm.egress_multiplier" type="number" style="border-radius: var(--r-s) 0 0 var(--r-s)" />
          <span class="input-group__append">倍</span>
        </div>
      </Field>
      <div class="form-grid">
        <Field label="隧道对外地址"><Input v-model="nodeForm.tunnel_public_host" placeholder="入口节点可访问的域名或 IP" /></Field>
        <Field label="出口监听地址"><Input v-model="nodeForm.tunnel_listen_host" placeholder="0.0.0.0" /></Field>
        <Field label="出口监听端口"><InputNumber v-model="nodeForm.tunnel_listen_port" :min="0" :max="65535" /></Field>
        <Field label="公网隧道端口"><InputNumber v-model="nodeForm.tls.public_port" :min="0" :max="65535" /></Field>
      </div>
      <Field label="允许哪些入口使用此出口">
        <Select v-model="nodeForm.allowed_ingress_ids" multiple filterable :options="nodes.filter(n => n.id !== nodeID && n.ingress_enabled).map(n => ({ value: n.id, label: n.name }))" placeholder="选择入口节点" />
      </Field>
    </template>
    <Field label="传输协议">
      <div class="row">
        <Tag>{{ transportName }}</Tag>
        <Tag type="accent">{{ nodeForm.tunnel_security === 'tls' ? 'TLS' : nodeForm.tunnel_security === 'random' ? '全随机加密' : '不加密' }}</Tag>
        <Button variant="secondary" size="sm" @click="$emit('edit-transport')">编辑传输协议</Button>
        <Button variant="secondary" size="sm" @click="$emit('edit-security')">安全性设置</Button>
      </div>
    </Field>
  </div>
</template>
