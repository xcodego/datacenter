<template>
  <div class="page-card">
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
      <h3 style="margin:0">引擎概览</h3>
      <el-button type="primary" :loading="loading" @click="load">刷新健康状态</el-button>
    </div>
    <el-row :gutter="16">
      <el-col v-for="e in engines.state.list" :key="e.name" :xs="24" :sm="12" :md="8" :lg="6" style="margin-bottom:16px">
        <el-card shadow="hover" style="cursor:pointer" @click="openEngine(e)">
          <div style="display:flex;justify-content:space-between;align-items:center">
            <div>
              <div style="font-size:16px;font-weight:600">{{ e.name }} ({{ e.type }})</div>
              <div style="color:#909399;margin-top:4px;font-size:12px">{{ infoText(e) }}</div>
            </div>
            <el-tag :type="tagType(e.health)" effect="dark">{{ healthText(e.health) }}</el-tag>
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

function infoText(e: EngineItem) {
  const info = e.info || {}
  const host = info.host || ''
  const port = info.port ? `:${info.port}` : ''
  return `${host}${port}`
}

function tagType(h?: string) {
  if (h === 'ok') return 'success'
  if (h === 'bad') return 'danger'
  return 'info'
}

function healthText(h?: string) {
  if (h === 'ok') return '健康'
  if (h === 'bad') return '异常'
  return '未知'
}

onMounted(load)
</script>
