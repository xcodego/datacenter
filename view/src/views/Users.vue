<template>
  <div class="page-card">
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
      <h3 style="margin:0">用户管理</h3>
      <el-button type="primary" @click="dialog = true">创建用户</el-button>
    </div>

    <el-table :data="users" border stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="username" label="用户名" />
      <el-table-column prop="role" label="角色" width="100" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="row.enabled ? 'success' : 'info'">{{ row.enabled ? '启用' : '禁用' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="TOTP" width="100">
        <template #default="{ row }">
          {{ row.totp_enabled ? '已绑定' : '未绑定' }}
        </template>
      </el-table-column>
      <el-table-column label="操作" min-width="420">
        <template #default="{ row }">
          <el-button link type="primary" @click="resetPassword(row)">重置密码</el-button>
          <el-button link @click="toggleEnabled(row)">{{ row.enabled ? '禁用' : '启用' }}</el-button>
          <el-button link @click="toggleRole(row)">改角色</el-button>
          <el-button link type="warning" @click="openTotp(row)">设置谷歌验证码</el-button>
          <el-button link @click="clearTotpRow(row)">清空谷歌验证码</el-button>
          <el-button link type="danger" @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="dialog" title="创建用户" width="420px">
      <el-form label-width="80px">
        <el-form-item label="用户名">
          <el-input v-model="form.username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="form.role" style="width:100%">
            <el-option label="user" value="user" />
            <el-option label="admin" value="admin" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog = false">取消</el-button>
        <el-button type="primary" @click="createUser">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="totpDialog" :title="`谷歌验证码 · ${totpUser?.username || ''}`" width="460px" @closed="resetTotpForm">
      <!-- 本人未绑定：打开即出二维码 -->
      <template v-if="isSelf && totpUser && !totpUser.totp_enabled">
        <div v-if="setupLoading" style="color:#909399">正在生成二维码…</div>
        <div v-else-if="setup" style="display:grid;gap:12px;justify-items:start">
          <qrcode-vue :value="setup.url" :size="180" />
          <el-text type="info">{{ setup.secret }}</el-text>
          <el-input v-model="totpCode" placeholder="输入动态码确认" style="max-width:240px" />
          <el-button type="success" @click="enableTotp">确认启用</el-button>
        </div>
      </template>

      <!-- 本人已绑定：关闭 -->
      <template v-else-if="isSelf && totpUser?.totp_enabled">
        <el-form label-width="100px">
          <el-form-item label="当前密码">
            <el-input v-model="totpPassword" type="password" show-password />
          </el-form-item>
          <el-form-item label="动态码">
            <el-input v-model="totpCode" />
          </el-form-item>
          <el-form-item>
            <el-button type="danger" @click="disableTotp">关闭谷歌验证码</el-button>
          </el-form-item>
        </el-form>
      </template>

      <!-- 他人：管理员强制清除 -->
      <template v-else>
        <p style="color:#606266;margin-top:0">
          无法代为绑定他人验证器。可强制清除该用户已绑定的谷歌验证码，便于其重新登录后自行设置。
        </p>
        <el-button type="danger" :disabled="!totpUser?.totp_enabled" @click="clearTotp">
          强制清除谷歌验证码
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import QrcodeVue from 'qrcode.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ws } from '@/ws'

type User = {
  id: number
  username: string
  role: string
  enabled: boolean
  totp_enabled: boolean
}

const users = ref<User[]>([])
const dialog = ref(false)
const form = reactive({ username: '', password: '', role: 'user' })

const totpDialog = ref(false)
const totpUser = ref<User | null>(null)
const setup = ref<{ secret: string; url: string } | null>(null)
const setupLoading = ref(false)
const totpCode = ref('')
const totpPassword = ref('')

const me = computed(() => ws.getAuth())
const isSelf = computed(() => !!totpUser.value && totpUser.value.username === me.value?.username)

async function refresh() {
  users.value = (await ws.request('user_list')) || []
}

async function openTotp(u: User) {
  totpUser.value = u
  totpDialog.value = true
  const self = u.username === me.value?.username
  if (self && !u.totp_enabled) {
    setupLoading.value = true
    try {
      setup.value = await ws.request('totp_setup')
    } catch (e: any) {
      ElMessage.error(e.message)
      totpDialog.value = false
    } finally {
      setupLoading.value = false
    }
  }
}

function resetTotpForm() {
  setup.value = null
  setupLoading.value = false
  totpCode.value = ''
  totpPassword.value = ''
  totpUser.value = null
}

async function enableTotp() {
  try {
    await ws.request('totp_enable', { payload: { code: totpCode.value } })
    const auth = ws.getAuth()
    if (auth) ws.setAuth({ ...auth, totp_enabled: true })
    ElMessage.success('谷歌验证码已启用')
    totpDialog.value = false
    await refresh()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function disableTotp() {
  try {
    await ws.request('totp_disable', {
      payload: { password: totpPassword.value, code: totpCode.value },
    })
    const auth = ws.getAuth()
    if (auth) ws.setAuth({ ...auth, totp_enabled: false })
    ElMessage.success('谷歌验证码已关闭')
    totpDialog.value = false
    await refresh()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function clearTotp() {
  if (!totpUser.value) return
  await clearTotpRow(totpUser.value)
  totpDialog.value = false
}

async function clearTotpRow(u: User) {
  try {
    await ElMessageBox.confirm(`清空 ${u.username} 的谷歌验证码？`)
    await ws.request('user_clear_totp', { payload: { id: u.id } })
    if (u.username === me.value?.username) {
      const auth = ws.getAuth()
      if (auth) ws.setAuth({ ...auth, totp_enabled: false })
    }
    ElMessage.success('已清空')
    await refresh()
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.message || String(e))
  }
}

async function createUser() {
  try {
    await ws.request('user_create', { payload: { ...form } })
    dialog.value = false
    form.username = ''
    form.password = ''
    form.role = 'user'
    await refresh()
    ElMessage.success('已创建')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function resetPassword(u: User) {
  const { value } = await ElMessageBox.prompt(`重置 ${u.username} 的密码`, '重置密码', {
    inputType: 'password',
  })
  try {
    await ws.request('user_reset_password', { payload: { id: u.id, password: value } })
    ElMessage.success('已重置')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function toggleEnabled(u: User) {
  try {
    await ws.request('user_update', { payload: { id: u.id, enabled: !u.enabled } })
    await refresh()
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

async function toggleRole(u: User) {
  const next = u.role === 'admin' ? 'user' : 'admin'
  try {
    await ElMessageBox.confirm(`将 ${u.username} 角色改为 ${next}？`)
    await ws.request('user_update', { payload: { id: u.id, role: next } })
    await refresh()
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.message || String(e))
  }
}

async function remove(u: User) {
  try {
    await ElMessageBox.confirm(`删除用户 ${u.username}？`, '警告', { type: 'warning' })
    await ws.request('user_delete', { payload: { id: u.id } })
    await refresh()
  } catch (e: any) {
    if (e !== 'cancel') ElMessage.error(e.message || String(e))
  }
}

onMounted(refresh)
</script>
