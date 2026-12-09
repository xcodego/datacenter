<template>
  <div class="page-card">
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px;gap:12px;flex-wrap:wrap">
      <div>
        <h3 style="margin:0">TASK 管理</h3>
        <div style="color:#909399;font-size:12px;margin-top:4px">
          一次性重放任务：MySQL / TiDB 按索引范围与游标读取 → CDC 格式（o='c'）→ Kafka
        </div>
      </div>
      <div style="display:flex;gap:8px;flex-wrap:wrap">
        <el-button type="primary" :disabled="!isAdmin" @click="openCreate">创建 TASK</el-button>
        <el-button :loading="loading" @click="load(false)">刷新</el-button>
        <el-button plain @click="helpVisible = true">帮助</el-button>
      </div>
    </div>
    <HelpDrawer v-model="helpVisible" title="TASK 管理帮助" :sections="taskHelpSections" />

    <el-table :data="items" border stripe size="small" v-loading="loading" empty-text="暂无 TASK 任务">
      <el-table-column prop="name" label="Name" min-width="120" show-overflow-tooltip />
      <el-table-column label="Source" min-width="160" show-overflow-tooltip>
        <template #default="{ row }">{{ row.src_db }}.{{ row.src_table }}</template>
      </el-table-column>
      <el-table-column prop="cursor_cols" label="游标列" min-width="110" show-overflow-tooltip />
      <el-table-column label="Destination" min-width="160" show-overflow-tooltip>
        <template #default="{ row }">{{ row.dst_db }}.{{ row.topic }}</template>
      </el-table-column>
      <el-table-column label="限速" width="95">
        <template #default="{ row }">{{ row.rate_limit > 0 ? `${row.rate_limit}/s` : '不限' }}</template>
      </el-table-column>
      <el-table-column label="进度" min-width="210">
        <template #default="{ row }">
          <div style="display:flex;flex-direction:column;gap:2px">
            <el-progress
              :percentage="Math.round(row.progress || 0)"
              :status="progressStatus(row.status)"
              :stroke-width="10"
            />
            <div style="font-size:11px;color:#606266;display:flex;justify-content:space-between">
              <span>{{ row.written_rows }} / {{ row.total_rows || '?' }}</span>
              <span v-if="row.status === 'running' && row.speed > 0">{{ Math.round(row.speed) }} rows/s</span>
            </div>
          </div>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="Status" width="100">
        <template #default="{ row }">
          <el-tag size="small" :type="statusTagType(row.status)">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="260" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openDetail(row)">详情</el-button>
          <el-button
            v-if="row.status !== 'completed'"
            link
            type="primary"
            :disabled="!isAdmin || acting === row.name"
            @click="editRateLimit(row)"
          >改限速</el-button>
          <el-button
            v-if="row.status === 'running'"
            link
            type="warning"
            :disabled="!isAdmin || acting === row.name"
            @click="pause(row)"
          >暂停</el-button>
          <el-button
            v-else-if="row.status !== 'completed'"
            link
            type="success"
            :disabled="!isAdmin || acting === row.name"
            @click="resume(row)"
          >恢复</el-button>
          <el-button
            link
            type="danger"
            :disabled="!isAdmin || acting === row.name"
            @click="drop(row)"
          >删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 创建弹窗 -->
    <el-dialog v-model="createVisible" title="创建 TASK" width="640px" destroy-on-close>
      <el-form :model="form" label-width="120px" size="small">
        <el-form-item label="任务名称" required>
          <el-input v-model="form.name" placeholder="例如 replay_orders_1209" />
        </el-form-item>
        <el-form-item label="源引擎" required>
          <el-select
            v-model="form.src_engine"
            placeholder="请选择 MySQL / TiDB 引擎"
            style="width:100%"
            @change="onSrcEngineChange"
          >
            <el-option
              v-for="e in sqlEngines"
              :key="e.name"
              :label="`${e.name} (${e.type})`"
              :value="e.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="源表名" required>
          <el-select
            v-model="form.src_table"
            :placeholder="form.src_engine ? '请选择源表' : '请先选择源引擎'"
            :disabled="!form.src_engine"
            :loading="loadingTables"
            filterable
            style="width:100%"
          >
            <el-option v-for="t in srcTables" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-form-item label="游标列" required>
          <el-input v-model="form.cursor_cols" placeholder="例如 id、id desc、a,b 或 a,b desc" />
          <div class="field-hint">
            必须是表上某个索引的有序前缀，且最后一列须有 UNIQUE 或 PRIMARY KEY 索引；末尾可加 asc/desc（默认 asc，如 a,b desc 等价于 a desc, b desc）
          </div>
        </el-form-item>
        <el-form-item label="范围条件 WHERE">
          <el-input
            v-model="form.where_clause"
            type="textarea"
            :rows="2"
            placeholder="可选，留空读全表；填写时必须命中索引，例如 updated_at >= '2026-12-01' AND updated_at < '2026-12-02'"
          />
        </el-form-item>
        <el-form-item label="目标 Kafka" required>
          <el-select
            v-model="form.dst_engine"
            placeholder="请选择 Kafka 引擎"
            style="width:100%"
            @change="onDstEngineChange"
          >
            <el-option
              v-for="e in kafkaEngines"
              :key="e.name"
              :label="`${e.name} (${e.type})`"
              :value="e.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="目标 Topic" required>
          <el-select
            v-model="form.topic"
            :placeholder="form.dst_engine ? '请选择已存在的 Topic' : '请先选择目标 Kafka'"
            :disabled="!form.dst_engine"
            :loading="loadingTopics"
            filterable
            style="width:100%"
          >
            <el-option v-for="t in dstTopics" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-form-item label="Key 模板">
          <el-input v-model="form.key_template" placeholder="可选，例如 {table}:{.id}" />
        </el-form-item>
        <el-form-item label="限速 (条/秒)" required>
          <el-input v-model="form.rate_limit" placeholder="请输入大于 0 的整数，如 5000" style="width:220px" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitCreate">创建并运行</el-button>
      </template>
    </el-dialog>

    <!-- 详情弹窗 -->
    <el-dialog v-model="detailVisible" :title="`TASK 详情：${detail?.name || ''}`" width="680px" destroy-on-close>
      <template v-if="detail">
        <div style="margin-bottom:14px">
          <el-progress
            :percentage="Math.round(detail.progress || 0)"
            :status="progressStatus(detail.status)"
            :stroke-width="14"
          />
          <div style="font-size:12px;color:#606266;margin-top:6px;display:flex;justify-content:space-between">
            <span>已写入 {{ detail.written_rows }} / 总计 {{ detail.total_rows || '?' }} 行</span>
            <span v-if="detail.status === 'running' && detail.speed > 0">当前速率：{{ Math.round(detail.speed) }} rows/s</span>
          </div>
        </div>
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="任务名称">{{ detail.name }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag size="small" :type="statusTagType(detail.status)">{{ detail.status }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="源库 / 表">{{ detail.src_db }}.{{ detail.src_table }}</el-descriptions-item>
          <el-descriptions-item label="游标列">{{ detail.cursor_cols }}</el-descriptions-item>
          <el-descriptions-item label="WHERE 条件" :span="2">
            <code>{{ detail.where_clause || '(全表)' }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="目标 Kafka / Topic">{{ detail.dst_db }}.{{ detail.topic }}</el-descriptions-item>
          <el-descriptions-item label="Key 模板">{{ detail.key_template || '-' }}</el-descriptions-item>
          <el-descriptions-item label="限速" :span="2">{{ detail.rate_limit > 0 ? `${detail.rate_limit} rows/s` : '不限速' }}</el-descriptions-item>
          <el-descriptions-item label="当前游标值" :span="2">
            <code>{{ detail.last_cursor || '-' }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="开始时间">{{ detail.started_at || '-' }}</el-descriptions-item>
          <el-descriptions-item label="完成时间">{{ detail.finished_at || '-' }}</el-descriptions-item>
          <el-descriptions-item v-if="detail.error_msg" label="错误信息" :span="2">
            <span style="color:#f56c6c;word-break:break-all">{{ detail.error_msg }}</span>
          </el-descriptions-item>
        </el-descriptions>
      </template>
      <template #footer>
        <el-button @click="refreshDetail">刷新</el-button>
        <el-button type="primary" @click="detailVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ws } from '@/ws'
import HelpDrawer from '@/components/HelpDrawer.vue'
import { taskHelpSections } from './help/pageHelps'

const helpVisible = ref(false)
import { useEngines } from '@/stores/engines'

interface TaskItem {
  name: string
  src_db: string
  src_table: string
  where_clause: string
  cursor_cols: string
  dst_db: string
  topic: string
  key_template: string
  batch_size: number
  rate_limit: number
  topic_partitions: number
  topic_replication: number
  retention_ms: string
  retention_bytes: string
  status: string
  active: boolean
  total_rows: number
  written_rows: number
  progress: number
  speed: number
  last_cursor: string
  error_msg: string
  started_at: string
  finished_at: string
  create_time: string
}

const engines = useEngines()
const isAdmin = computed(() => ws.getAuth()?.role === 'admin')
const sqlEngines = computed(() =>
  engines.state.list.filter((e) => e.type === 'mysql' || e.type === 'tidb'),
)
const kafkaEngines = computed(() =>
  engines.state.list.filter((e) => e.type === 'kafka'),
)

const items = ref<TaskItem[]>([])
const loading = ref(false)
const acting = ref('')

const createVisible = ref(false)
const submitting = ref(false)
const srcTables = ref<string[]>([])
const loadingTables = ref(false)
const dstTopics = ref<string[]>([])
const loadingTopics = ref(false)
const form = reactive({
  name: '',
  src_engine: '',
  src_table: '',
  cursor_cols: '',
  where_clause: '',
  dst_engine: '',
  topic: '',
  key_template: '',
  rate_limit: '5000',
})

const detailVisible = ref(false)
const detail = ref<TaskItem | null>(null)

let pollTimer: number | null = null

function statusTagType(status: string) {
  switch (status) {
    case 'running':
      return 'primary'
    case 'completed':
      return 'success'
    case 'paused':
      return 'warning'
    case 'failed':
      return 'danger'
    default:
      return 'info'
  }
}

function progressStatus(status: string) {
  if (status === 'completed') return 'success'
  if (status === 'failed') return 'exception'
  if (status === 'paused') return 'warning'
  return ''
}

function schedulePoll() {
  stopPoll()
  const hasRunning = items.value.some((it) => it.status === 'running')
  if (hasRunning) {
    pollTimer = window.setInterval(() => {
      load(true)
    }, 2000)
  }
}

function stopPoll() {
  if (pollTimer !== null) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

async function load(silent = false) {
  if (!silent) loading.value = true
  try {
    const res = await ws.request('task_list')
    items.value = (res?.items || []) as TaskItem[]
    if (detailVisible.value && detail.value) {
      const updated = items.value.find((it) => it.name === detail.value?.name)
      if (updated) detail.value = updated
    }
    schedulePoll()
  } catch (e: any) {
    if (!silent) ElMessage.error(e?.message || '加载失败')
  } finally {
    if (!silent) loading.value = false
  }
}

function openCreate() {
  form.name = ''
  form.src_engine = ''
  form.src_table = ''
  form.cursor_cols = ''
  form.where_clause = ''
  form.dst_engine = ''
  form.topic = ''
  form.key_template = ''
  form.rate_limit = '5000'
  srcTables.value = []
  dstTopics.value = []
  createVisible.value = true
}

async function onSrcEngineChange(engine: string) {
  form.src_table = ''
  srcTables.value = []
  if (!engine) return
  loadingTables.value = true
  try {
    const data = await ws.request('browse', { engine, path: {} })
    const nodes = Array.isArray(data?.nodes) ? data.nodes : []
    srcTables.value = nodes
      .filter((n: any) => n?.kind === 'table' || !n?.kind)
      .map((n: any) => String(n.name || ''))
      .filter(Boolean)
  } catch (e: any) {
    ElMessage.error(e?.message || '获取表列表失败')
  } finally {
    loadingTables.value = false
  }
}

async function onDstEngineChange(engine: string) {
  form.topic = ''
  dstTopics.value = []
  if (!engine) return
  loadingTopics.value = true
  try {
    const data = await ws.request('browse', { engine, path: {} })
    const nodes = Array.isArray(data?.nodes) ? data.nodes : []
    dstTopics.value = nodes
      .filter((n: any) => !String(n?.name || '').startsWith('__'))
      .map((n: any) => String(n.name || ''))
      .filter(Boolean)
  } catch (e: any) {
    ElMessage.error(e?.message || '获取 Topic 列表失败')
  } finally {
    loadingTopics.value = false
  }
}

async function submitCreate() {
  if (!form.name.trim()) return ElMessage.warning('请输入任务名称')
  if (!form.src_engine) return ElMessage.warning('请选择源引擎')
  if (!form.src_table.trim()) return ElMessage.warning('请选择源表名')
  if (!form.cursor_cols.trim()) return ElMessage.warning('请输入游标列')
  if (!form.dst_engine) return ElMessage.warning('请选择目标 Kafka 引擎')
  if (!form.topic.trim()) return ElMessage.warning('请选择目标 Topic')
  const rateLimit = Number(String(form.rate_limit).trim())
  if (!Number.isInteger(rateLimit) || rateLimit <= 0) {
    return ElMessage.warning('限速必须为大于 0 的整数')
  }

  submitting.value = true
  try {
    await ws.request('task_create', {
      payload: {
        name: form.name.trim(),
        src_engine: form.src_engine,
        src_table: form.src_table.trim(),
        cursor_cols: form.cursor_cols.trim(),
        where_clause: form.where_clause.trim(),
        dst_engine: form.dst_engine,
        topic: form.topic.trim(),
        key_template: form.key_template.trim(),
        rate_limit: rateLimit,
      },
    })
    ElMessage.success('TASK 已创建并开始运行')
    createVisible.value = false
    await load(false)
  } catch (e: any) {
    ElMessage.error(e?.message || '创建失败')
  } finally {
    submitting.value = false
  }
}

async function openDetail(row: TaskItem) {
  detail.value = row
  detailVisible.value = true
  await refreshDetail()
}

async function refreshDetail() {
  if (!detail.value) return
  try {
    detail.value = (await ws.request('task_detail', { payload: { name: detail.value.name } })) as TaskItem
  } catch (e: any) {
    ElMessage.error(e?.message || '刷新详情失败')
  }
}

async function editRateLimit(row: TaskItem) {
  let value = ''
  try {
    const res = await ElMessageBox.prompt('请输入新的限速值（条/秒，必须为大于 0 的整数）', `修改限速：${row.name}`, {
      inputValue: String(row.rate_limit || 5000),
      inputValidator: (v: string) => {
        const n = Number(String(v).trim())
        if (!Number.isInteger(n) || n <= 0) return '限速必须为大于 0 的整数'
        return true
      },
    })
    value = res.value
  } catch {
    return
  }
  const rateLimit = Number(String(value).trim())
  acting.value = row.name
  try {
    await ws.request('task_update_rate_limit', { payload: { name: row.name, rate_limit: rateLimit } })
    ElMessage.success(`已将 ${row.name} 限速调整为 ${rateLimit}/s`)
    await load(false)
  } catch (e: any) {
    ElMessage.error(e?.message || '修改限速失败')
  } finally {
    acting.value = ''
  }
}

async function pause(row: TaskItem) {
  acting.value = row.name
  try {
    await ws.request('task_pause', { payload: { name: row.name } })
    ElMessage.success(`已暂停 ${row.name}`)
    await load(false)
  } catch (e: any) {
    ElMessage.error(e?.message || '暂停失败')
  } finally {
    acting.value = ''
  }
}

async function resume(row: TaskItem) {
  acting.value = row.name
  try {
    await ws.request('task_resume', { payload: { name: row.name } })
    ElMessage.success(`已恢复 ${row.name}`)
    await load(false)
  } catch (e: any) {
    ElMessage.error(e?.message || '恢复失败')
  } finally {
    acting.value = ''
  }
}

async function drop(row: TaskItem) {
  try {
    await ElMessageBox.confirm(`确认删除 TASK "${row.name}"？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  acting.value = row.name
  try {
    await ws.request('task_drop', { payload: { name: row.name } })
    ElMessage.success(`已删除 ${row.name}`)
    await load(false)
  } catch (e: any) {
    ElMessage.error(e?.message || '删除失败')
  } finally {
    acting.value = ''
  }
}

onMounted(() => {
  load(false)
})

onBeforeUnmount(() => {
  stopPoll()
})
</script>

<style scoped>
.field-hint {
  font-size: 11px;
  color: #909399;
  line-height: 1.4;
  margin-top: 2px;
}
</style>
