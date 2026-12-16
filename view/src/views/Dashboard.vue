<template>
  <div class="page-card">
    <div class="section-head">
      <h3 class="section-title">用户信息</h3>
    </div>
    <el-card shadow="hover" class="user-card">
      <div class="user-card-inner">
        <div class="user-avatar">
          <el-icon :size="22"><Avatar /></el-icon>
        </div>
        <div class="user-meta">
          <div class="user-name">{{ auth?.username || '—' }}</div>
          <div class="user-sub">
            <el-tag size="small" :type="auth?.role === 'admin' ? 'danger' : 'info'" effect="plain">
              {{ auth?.role || 'unknown' }}
            </el-tag>
            <span class="user-totp">TOTP {{ auth?.totp_enabled ? '已绑定' : '未绑定' }}</span>
          </div>
        </div>
        <el-button class="user-logout" type="danger" plain @click="logout">退出登录</el-button>
      </div>
    </el-card>

    <div class="section-head" style="margin-top:24px">
      <h3 class="section-title">引擎概览</h3>
      <el-button type="primary" :loading="loading" @click="load">刷新健康状态</el-button>
    </div>
    <el-row :gutter="16">
      <el-col v-for="e in engines.state.list" :key="e.name" :xs="24" :sm="12" :md="8" :lg="6" style="margin-bottom:16px">
        <el-card shadow="hover" style="cursor:pointer" @click="openEngine(e)">
          <div>
            <div style="display:flex;align-items:center;justify-content:space-between;gap:8px">
              <div :style="{ fontSize: '16px', fontWeight: 600, color: healthColor(e.health) }">
                {{ e.name }} ({{ e.type }})
              </div>
              <el-tag size="small" :type="healthTagType(e.health)" effect="plain">
                {{ healthLabel(e.health) }}
              </el-tag>
            </div>
            <el-tooltip :disabled="infoAddrs(e).length <= 1" placement="top">
              <template #content>
                <div v-for="a in infoAddrs(e)" :key="a">{{ a }}</div>
              </template>
              <div style="color:#909399;margin-top:4px;font-size:12px">{{ infoShort(e) }}</div>
            </el-tooltip>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ws, type AuthState } from '@/ws'
import { useEngines, type EngineItem } from '@/stores/engines'

const router = useRouter()
const engines = useEngines()
const loading = ref(false)
const auth = ref<AuthState | null>(ws.getAuth())
const stopAuth = ws.onAuthChange(() => {
  auth.value = ws.getAuth()
})

function openEngine(e: EngineItem) {
  router.push(`/engine/${e.name}`)
}

async function load() {
  loading.value = true
  try {
    await engines.refresh()
  } finally {
    loading.value = false
  }
}

async function logout() {
  try {
    await ws.request('logout')
  } catch {
    /* ignore */
  }
  ws.setAuth(null)
  router.push('/login')
}

function infoAddrs(e: EngineItem): string[] {
  const info = e.info || {}
  const host = String(info.host || '')
  const port = info.port != null && info.port !== '' ? Number(info.port) : 0
  return host
    .split(',')
    .map((p) => p.trim())
    .filter(Boolean)
    .map((p) => (port > 0 && !p.includes(':') ? `${p}:${port}` : p))
}

function infoShort(e: EngineItem) {
  const addrs = infoAddrs(e)
  if (addrs.length === 0) return ''
  if (addrs.length === 1) return addrs[0]
  return `${addrs[0]} ...`
}

function healthColor(h?: string) {
  if (h === 'ok') return '#67c23a'
  if (h === 'bad') return '#f56c6c'
  if (h === 'checking') return '#409eff'
  return '#909399'
}

function healthLabel(h?: string) {
  if (h === 'ok') return '健康'
  if (h === 'bad') return '异常'
  if (h === 'checking') return '检查中'
  return '未知'
}

function healthTagType(h?: string): 'success' | 'danger' | 'warning' | 'info' {
  if (h === 'ok') return 'success'
  if (h === 'bad') return 'danger'
  if (h === 'checking') return 'warning'
  return 'info'
}

onMounted(load)
onUnmounted(stopAuth)
</script>

<style scoped>
.section-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}

.section-title {
  margin: 0;
}

.user-card {
  width: 100%;
  margin-bottom: 0;
}

.user-card-inner {
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-logout {
  margin-left: auto;
}

.user-avatar {
  width: 44px;
  height: 44px;
  border-radius: 50%;
  background: #ecf5ff;
  color: #409eff;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.user-meta {
  min-width: 0;
}

.user-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  line-height: 1.3;
}

.user-sub {
  margin-top: 6px;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.user-totp {
  color: #909399;
  font-size: 12px;
}
</style>
