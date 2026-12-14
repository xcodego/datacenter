<template>
  <div class="login-page">
    <div class="login-card">
      <h2>{{ appTitle }}</h2>
      <el-form :model="form" @submit.prevent="submit">
        <el-form-item>
          <el-input v-model="form.username" placeholder="用户名" prefix-icon="User" />
        </el-form-item>
        <el-form-item>
          <el-input v-model="form.password" type="password" placeholder="密码" prefix-icon="Lock" show-password />
        </el-form-item>
        <el-form-item>
          <el-input v-model="form.totp_code" placeholder="谷歌验证码" prefix-icon="Key" />
        </el-form-item>
        <el-button type="primary" style="width:100%" :loading="loading" native-type="submit">登录</el-button>
      </el-form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ws } from '@/ws'
import { getAppTitle } from '@/utils/appTitle'

const appTitle = getAppTitle()

const router = useRouter()
const loading = ref(false)
const SAVED_LOGIN_KEY = 'dc_saved_login'

function loadSavedLogin(): { username: string; password: string } {
  try {
    const raw = localStorage.getItem(SAVED_LOGIN_KEY)
    if (!raw) return { username: '', password: '' }
    const parsed = JSON.parse(raw)
    return {
      username: typeof parsed?.username === 'string' ? parsed.username : '',
      password: typeof parsed?.password === 'string' ? parsed.password : '',
    }
  } catch {
    return { username: '', password: '' }
  }
}

const saved = loadSavedLogin()
const form = reactive({
  username: saved.username,
  password: saved.password,
  totp_code: '',
})

async function submit() {
  loading.value = true
  try {
    const data = await ws.request('login', {
      payload: {
        username: form.username,
        password: form.password,
        totp_code: form.totp_code || undefined,
      },
    })
    try {
      localStorage.setItem(
        SAVED_LOGIN_KEY,
        JSON.stringify({ username: form.username, password: form.password }),
      )
    } catch {
      // ignore storage quota errors
    }
    ws.setAuth({
      token: data.token,
      username: data.username,
      role: data.role,
      totp_enabled: !!data.totp_enabled,
    })
    router.push('/dashboard')
  } catch (e: any) {
    const msg = e?.message === 'totp_required' ? '该账号已启用谷歌验证码，请填写动态码' : (e?.message || '登录失败')
    ElMessage.error(msg)
  } finally {
    loading.value = false
  }
}
</script>
