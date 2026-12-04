<script setup lang="ts">
import { reactive, ref } from 'vue'
import { api, type Me } from '../api'
import { safeReturnPath } from '../page'
import { site } from '../site'
import BrandLogo from '../BrandLogo.vue'
import Button from '../ui/Button.vue'
import Input from '../ui/Input.vue'

const form = reactive({ username: new URLSearchParams(location.search).get('email') || '', password: '' })
const busy = ref(false), error = ref('')
function setUser(v: string) { form.username = v; if (error.value) error.value = '' }
function setPass(v: string) { form.password = v; if (error.value) error.value = '' }
async function login() {
  if (busy.value) return
  error.value = ''
  busy.value = true
  try {
    await api<Me>('login', 'POST', form)
    form.password = ''
    let me: Me
    try { me = await api<Me>('me') } catch { throw new Error('登录状态未能保存，请确认浏览器允许本站 Cookie 后重试。') }
    location.assign(safeReturnPath(new URLSearchParams(location.search).get('next'), me.is_admin))
  } catch (e) { error.value = (e as Error).message; form.password = '' } finally { busy.value = false }
}
</script>
<template>
  <main class="login-page">
    <section class="login-card">
      <BrandLogo class="brand-logo brand-logo--large" />
      <h1 style="font-size: 18px; font-weight: 700; margin: 0; text-align: center">{{ site.name }}</h1>
      <form @submit.prevent="login">
        <p v-if="error" class="form-error" role="alert">{{ error }}</p>
        <div class="field">
          <label>用户名</label>
          <Input :model-value="form.username" :error="!!error" placeholder="用户名" autocomplete="username" @update:model-value="setUser" />
        </div>
        <div class="field">
          <label>密码</label>
          <Input :model-value="form.password" :error="!!error" type="password" show-password placeholder="密码" autocomplete="current-password" @update:model-value="setPass" />
        </div>
        <Button type="submit" variant="primary" :loading="busy" style="width: 100%; margin-top: 8px">登录</Button>
      </form>
    </section>
  </main>
</template>
