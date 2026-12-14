<template>
  <div class="page-card">
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
      <h3 style="margin:0">引擎概览</h3>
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
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useEngines, type EngineItem } from '@/stores/engines'

const router = useRouter()
const engines = useEngines()
const loading = ref(false)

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
</script>
