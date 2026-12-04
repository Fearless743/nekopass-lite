import { createApp, h, defineComponent, ref } from 'vue'
import Dialog from './Dialog.vue'
import Button from './Button.vue'
import Input from './Input.vue'

export function confirm(message: string, title = '确认操作', opts: { confirmText?: string; cancelText?: string; danger?: boolean } = {}) {
  return new Promise<boolean>(resolve => {
    const app = createApp(defineComponent({
      setup() {
        const close = (v: boolean) => { resolve(v); app.unmount(); el.remove() }
        return () => h(Dialog, { title, modelValue: true, width: 400 }, {
          default: () => h('p', { style: 'margin:0;font-size:16px;line-height:1.7' }, message),
          footer: () => h('div', { style: 'display:flex;justify-content:flex-end;gap:12px' }, [
            h(Button, { variant: 'secondary', onClick: () => close(false) }, () => opts.cancelText || '取消'),
            h(Button, { variant: opts.danger ? 'danger' : 'primary', onClick: () => close(true) }, () => opts.confirmText || '确定'),
          ]),
        })
      },
    }))
    const el = document.createElement('div')
    document.body.appendChild(el)
    app.mount(el)
  })
}

export function prompt(message: string, title = '输入', opts: { defaultValue?: string; confirmText?: string; cancelText?: string; placeholder?: string } = {}) {
  return new Promise<{ value: string } | null>(resolve => {
    const app = createApp(defineComponent({
      setup() {
        const value = ref(opts.defaultValue || '')
        const close = (v: { value: string } | null) => { resolve(v); app.unmount(); el.remove() }
        return () => h(Dialog, { title, modelValue: true, width: 440 }, {
          default: () => h('div', { style: 'display:flex;flex-direction:column;gap:16px' }, [
            h('p', { style: 'margin:0;font-size:16px;line-height:1.7' }, message),
            h(Input, {
              modelValue: value.value,
              'onUpdate:modelValue': (v: string) => { value.value = v },
              placeholder: opts.placeholder || '',
              onKeydown: (e: KeyboardEvent) => { if (e.key === 'Enter') close({ value: value.value.trim() || '' }) },
            }),
          ]),
          footer: () => h('div', { style: 'display:flex;justify-content:flex-end;gap:12px' }, [
            h(Button, { variant: 'secondary', onClick: () => close(null) }, () => opts.cancelText || '取消'),
            h(Button, { variant: 'primary', onClick: () => close({ value: value.value.trim() }) }, () => opts.confirmText || '确定'),
          ]),
        })
      },
    }))
    const el = document.createElement('div')
    document.body.appendChild(el)
    app.mount(el)
  })
}
