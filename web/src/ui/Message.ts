import { createApp, h, defineComponent } from 'vue'
import type { Component } from 'vue'

type ToastType = 'success' | 'error' | 'warning' | 'info'
const ICONS: Record<ToastType, Component> = {
  success: (await import('reicon-vue/Check')).default,
  error: (await import('reicon-vue/X')).default,
  warning: (await import('reicon-vue/Help')).default,
  info: (await import('reicon-vue/Help')).default,
}

const ToastEl = defineComponent({
  name: 'ToastEl',
  props: { type: String as () => ToastType, text: String },
  emits: ['close'],
  setup(p, { emit }) {
    return () => h('div', { class: ['toast', `toast--${p.type}`], onClick: () => emit('close') }, [
      h(ICONS[p.type]),
      h('span', p.text),
    ])
  },
})

let host: HTMLDivElement | null = null
function ensureHost() {
  if (host) return
  host = document.createElement('div')
  host.className = 'toast-host'
  document.body.appendChild(host)
}
let timer: ReturnType<typeof setTimeout> | undefined
function toast(text: string, type: ToastType = 'info', ms = 3000) {
  ensureHost()
  const app = createApp(ToastEl, { type, text })
  const el = document.createElement('div')
  host!.appendChild(el)
  app.mount(el)
  timer = setTimeout(() => { app.unmount(); el.remove(); if (!host?.children.length) { host?.remove(); host = null } }, ms)
}
export const Message = {
  success: (t: string) => toast(t, 'success'),
  error: (t: string) => toast(t, 'error', 4000),
  warning: (t: string) => toast(t, 'warning'),
  info: (t: string) => toast(t, 'info'),
}
