<script setup lang="ts">
import { toRefs, watch, computed } from 'vue'
import type { NodeProtocolsInput } from './node-protocol'
import Field from './ui/Field.vue'
import Input from './ui/Input.vue'
import InputNumber from './ui/InputNumber.vue'
import Select from './ui/Select.vue'
import Switch from './ui/Switch.vue'
import Button from './ui/Button.vue'

const props = defineProps<{ form: NodeProtocolsInput }>()
const { form: nodeForm } = toRefs(props)
const muxConnections = computed({ get: () => nodeForm.value.mux.max_connections || '', set: (v: string | number) => { nodeForm.value.mux.max_connections = v === '' ? 0 : Number(v) } })
defineEmits<{ submit: [] }>()
watch(() => nodeForm.value.tunnel_transport, value => { if (value === 'h3') nodeForm.value.tunnel_security = 'tls' })
</script>
<template>
  <form @submit.prevent="$emit('submit')">
    <div class="form">
      <Field label="传输协议">
        <Select v-model="nodeForm.tunnel_transport" :options="[
          { value: 'raw_tcp', label: 'raw(tcp)' },
          { value: 'h2', label: 'h2' },
          { value: 'h3', label: 'HTTP/3' },
          { value: 'raw_udp', label: 'raw(udp)' },
        ]" />
      </Field>
      <Field v-if="['h3', 'raw_udp'].includes(nodeForm.tunnel_transport)" label="拥塞控制">
        <Select v-model="nodeForm.brutal_enabled" :options="[
          { value: false, label: '默认' },
          { value: true, label: 'Brutal' },
        ]" />
      </Field>
      <template v-if="['raw_tcp', 'raw_udp'].includes(nodeForm.tunnel_transport)">
        <div class="form-section-title">多路复用 Mux</div>
        <Field label="启用 Mux"><Switch v-model="nodeForm.mux.enabled" /></Field>
        <div v-if="nodeForm.mux.enabled" class="form-grid">
          <Field label="每连接最大子会话数"><InputNumber v-model="nodeForm.mux.max_streams" :min="1" :max="4096" /></Field>
          <Field label="底层连接数量上限"><Input v-model="muxConnections" type="number" placeholder="留空则不限制" /></Field>
          <Field label="空闲回收时间"><InputNumber v-model="nodeForm.mux.idle_timeout_seconds" :min="10" :max="3600" /></Field>
        </div>
      </template>
      <template v-if="['h2', 'h3'].includes(nodeForm.tunnel_transport)">
        <div class="form-section-title">{{ nodeForm.tunnel_transport === 'h3' ? 'HTTP/3 参数' : 'HTTP/2 参数' }}</div>
        <div class="form-grid">
          <Field :label="nodeForm.tunnel_transport === 'h3' ? 'UDP 路径前缀' : 'HTTP Path'"><Input v-model="nodeForm.tls.path" /></Field>
          <Field :label="nodeForm.tunnel_transport === 'h3' ? 'UDP HTTP Host' : 'HTTP Host'"><Input v-model="nodeForm.tls.host" placeholder="留空使用出口域名或地址" /></Field>
          <Field label="连接池上限"><InputNumber v-model="nodeForm.tls.pool_size" :min="1" :max="8" /></Field>
          <Field label="每流接收窗口 / MiB"><InputNumber v-model="nodeForm.tls.stream_window_mib" :min="1" :max="64" /></Field>
          <Field label="每连接接收窗口 / MiB"><InputNumber v-model="nodeForm.tls.connection_window_mib" :min="nodeForm.tls.stream_window_mib" :max="256" /></Field>
          <Field label="每连接并发流"><InputNumber v-model="nodeForm.tls.max_streams" :min="1" :max="1024" /></Field>
        </div>
      </template>
      <div class="row" style="justify-content: flex-end; margin-top: 8px">
        <Button type="submit" variant="primary">确定</Button>
      </div>
    </div>
  </form>
</template>
