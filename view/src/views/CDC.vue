<template>
  <div class="page-card">
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px;gap:12px;flex-wrap:wrap">
      <div>
        <h3 style="margin:0">CDC 管理</h3>
        <div style="color:#909399;font-size:12px;margin-top:4px">
          MySQL binlog / TiDB Canal-JSON → Kafka 短字段消息（o/t/s/b/a）
        </div>
      </div>
      <div style="display:flex;gap:8px;flex-wrap:wrap">
        <el-button type="primary" @click="openCreate">创建 CDC</el-button>
        <el-button :disabled="!isAdmin" :loading="exporting" @click="openExport">导出</el-button>
        <el-button :disabled="!isAdmin" @click="openImport">导入</el-button>
        <el-button :loading="loading" @click="load">刷新</el-button>
        <el-button plain @click="helpVisible = true">帮助</el-button>
      </div>
    </div>
    <HelpDrawer v-model="helpVisible" title="CDC 管理帮助" :sections="cdcHelpSections" />

    <el-table :data="items" border stripe size="small" v-loading="loading" empty-text="暂无 CDC 任务">
      <el-table-column prop="name" label="Name" min-width="120" show-overflow-tooltip />
      <el-table-column prop="kind" label="Kind" width="90">
        <template #default="{ row }">
          <el-tag size="small" :type="row.kind === 'tidb' ? 'warning' : 'success'">{{ row.kind }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="source" label="Source" min-width="180" show-overflow-tooltip />
      <el-table-column prop="destination" label="Destination" min-width="160" show-overflow-tooltip />
      <el-table-column label="Partitions" width="90">
        <template #default="{ row }">{{ row.topic_partitions || '-' }}</template>
      </el-table-column>
      <el-table-column label="RF" width="60">
        <template #default="{ row }">{{ row.topic_replication || '-' }}</template>
      </el-table-column>
      <el-table-column label="Retention" min-width="140" show-overflow-tooltip>
        <template #default="{ row }">
          {{ [row.retention_ms, row.retention_bytes].filter(Boolean).join(' / ') || '-' }}
        </template>
      </el-table-column>
      <el-table-column prop="key" label="Key" min-width="120" show-overflow-tooltip />
      <el-table-column prop="status" label="Status" width="100">
        <template #default="{ row }">
          <el-tag size="small" :type="row.status === 'running' ? 'success' : 'info'">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="Active" width="90">
        <template #default="{ row }">
          <el-tag size="small" :type="row.active ? 'success' : 'info'">{{ row.active ? 'yes' : 'no' }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="checkpoint" label="Checkpoint" min-width="180" show-overflow-tooltip />
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button
            v-if="row.status === 'running'"
            link
            type="warning"
            :disabled="!isAdmin || acting === row.name"
            @click="pause(row)"
          >暂停</el-button>
          <el-button
            v-else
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

    <el-dialog
      v-model="createVisible"
      title="创建 CDC"
      width="720px"
      destroy-on-close
      :close-on-click-modal="false"
      :close-on-press-escape="false"
    >
      <el-form label-width="110px" size="small">
        <el-form-item label="类型" required>
          <el-select v-model="createKind" style="width:100%" @change="onKindChange">
            <el-option label="TiDB CDC" value="tidb" />
            <el-option label="MySQL CDC" value="mysql" />
          </el-select>
        </el-form-item>

        <template v-if="createKind === 'tidb'">
          <el-form-item label="任务名" required>
            <el-input v-model="tidbForm.name" placeholder="tidb_orders" />
          </el-form-item>
          <el-form-item label="源 Kafka" required>
            <el-select v-model="tidbForm.src_engine" filterable style="width:100%" placeholder="kafka engine">
              <el-option v-for="e in kafkaEngines" :key="e.name" :label="`${e.name} (${e.type})`" :value="e.name" />
            </el-select>
          </el-form-item>
          <el-form-item label="源 Topic" required>
            <div class="tidb-src-row">
              <el-select
                v-model="tidbForm.src_topic"
                filterable
                allow-create
                default-first-option
                :disabled="!tidbForm.src_engine"
                class="tidb-src-topic"
                placeholder="TiCDC Canal-JSON topic"
                @focus="loadTopics(tidbForm.src_engine)"
              >
                <el-option v-for="t in topicOptions(tidbForm.src_engine)" :key="t" :label="t" :value="t" />
              </el-select>
              <div class="tidb-offset">
                <span class="tidb-offset-label">初始 Offset</span>
                <el-input
                  v-model="tidbForm.offset"
                  clearable
                  class="tidb-offset-input"
                  placeholder="数字"
                />
                <el-radio-group
                  :model-value="tidbOffsetPreset"
                  size="small"
                  @update:model-value="setTidbOffsetPreset"
                >
                  <el-radio-button value="earliest">earliest</el-radio-button>
                  <el-radio-button value="latest">latest</el-radio-button>
                </el-radio-group>
              </div>
            </div>
          </el-form-item>
          <el-form-item label="目标 Kafka" required>
            <el-select v-model="tidbForm.dst_engine" filterable style="width:100%" placeholder="kafka engine">
              <el-option v-for="e in kafkaEngines" :key="e.name" :label="`${e.name} (${e.type})`" :value="e.name" />
            </el-select>
          </el-form-item>
          <el-form-item label="目标 Topic" required>
            <el-input
              v-model="tidbForm.dst_topic"
              :disabled="!tidbForm.dst_engine"
              placeholder="归一化输出 topic（不存在则按下方参数创建）"
            />
          </el-form-item>
          <el-form-item label="分区 / 副本" required>
            <div class="topic-params-row">
              <div class="topic-param">
                <span class="topic-param-label">分区数</span>
                <el-input-number v-model="tidbForm.topic_partitions" :min="1" :max="1024" controls-position="right" class="topic-param-num" />
              </div>
              <div class="topic-param">
                <span class="topic-param-label">副本数</span>
                <el-input-number v-model="tidbForm.topic_replication" :min="1" :max="16" controls-position="right" class="topic-param-num" />
              </div>
            </div>
          </el-form-item>
          <el-form-item label="保留策略">
            <div class="topic-params-row">
              <div class="topic-param">
                <span class="topic-param-label">保留时间</span>
                <el-select
                  v-model="tidbForm.retention_ms"
                  filterable
                  allow-create
                  default-first-option
                  class="topic-param-select"
                  placeholder="如 3d / 7d / 不限"
                >
                  <el-option v-for="o in retentionMSOptions" :key="o" :label="o" :value="o" />
                </el-select>
              </div>
              <div class="topic-param">
                <span class="topic-param-label">保留 Bytes</span>
                <el-select
                  v-model="tidbForm.retention_bytes"
                  filterable
                  allow-create
                  default-first-option
                  class="topic-param-select"
                  placeholder="如 5gb / 不限"
                >
                  <el-option v-for="o in retentionBytesOptions" :key="o" :label="o" :value="o" />
                </el-select>
              </div>
            </div>
          </el-form-item>
          <el-form-item label="Key 模板">
            <el-input v-model="tidbForm.key_template" placeholder="可选，不填则不写 key；如 {table}_{.id}" />
          </el-form-item>
          <el-alert
            type="info"
            :closable="false"
            title="消费 TiCDC Canal-JSON → 短字段 JSON 写目标 topic；下游 topic 已存在则跳过创建；消费者组 cdc.<任务名>；初始 Offset 写入组位点。"
          />
        </template>

        <template v-else>
          <el-form-item label="任务名" required>
            <el-input v-model="mysqlForm.name" placeholder="orders_cdc" />
          </el-form-item>
          <el-form-item label="源引擎" required>
            <el-select v-model="mysqlForm.src_engine" filterable style="width:100%" placeholder="mysql / tidb">
              <el-option v-for="e in mysqlEngines" :key="e.name" :label="`${e.name} (${e.type})`" :value="e.name" />
            </el-select>
          </el-form-item>
          <el-form-item label="目标 Kafka" required>
            <el-select v-model="mysqlForm.dst_engine" filterable style="width:100%" placeholder="kafka engine">
              <el-option v-for="e in kafkaEngines" :key="e.name" :label="`${e.name} (${e.type})`" :value="e.name" />
            </el-select>
          </el-form-item>
          <el-form-item label="目标 Topic" required>
            <el-input
              v-model="mysqlForm.topic"
              :disabled="!mysqlForm.dst_engine"
              placeholder="目标 topic（不存在则按下方参数创建）"
            />
          </el-form-item>
          <el-form-item label="分区 / 副本" required>
            <div class="topic-params-row">
              <div class="topic-param">
                <span class="topic-param-label">分区数</span>
                <el-input-number v-model="mysqlForm.topic_partitions" :min="1" :max="1024" controls-position="right" class="topic-param-num" />
              </div>
              <div class="topic-param">
                <span class="topic-param-label">副本数</span>
                <el-input-number v-model="mysqlForm.topic_replication" :min="1" :max="16" controls-position="right" class="topic-param-num" />
              </div>
            </div>
          </el-form-item>
          <el-form-item label="保留策略">
            <div class="topic-params-row">
              <div class="topic-param">
                <span class="topic-param-label">保留时间</span>
                <el-select
                  v-model="mysqlForm.retention_ms"
                  filterable
                  allow-create
                  default-first-option
                  class="topic-param-select"
                  placeholder="如 3d / 7d / 不限"
                >
                  <el-option v-for="o in retentionMSOptions" :key="o" :label="o" :value="o" />
                </el-select>
              </div>
              <div class="topic-param">
                <span class="topic-param-label">保留 Bytes</span>
                <el-select
                  v-model="mysqlForm.retention_bytes"
                  filterable
                  allow-create
                  default-first-option
                  class="topic-param-select"
                  placeholder="如 5gb / 不限"
                >
                  <el-option v-for="o in retentionBytesOptions" :key="o" :label="o" :value="o" />
                </el-select>
              </div>
            </div>
          </el-form-item>
          <el-form-item label="Key 模板">
            <el-input v-model="mysqlForm.key_template" placeholder="可选，不填则不写 key；如 {table}_{.id}" />
          </el-form-item>
          <el-alert
            type="info"
            :closable="false"
            title="从源引擎配置的 database 当前位点起读 ROW binlog（不含历史全量），写入目标 Kafka；下游 topic 已存在则跳过创建。"
          />
        </template>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" :disabled="!isAdmin" @click="saveCreate">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="exportVisible" title="导出 CDC" width="720px" destroy-on-close>
      <el-alert
        type="info"
        :closable="false"
        style="margin-bottom:12px"
        title="仅导出任务定义，不含 checkpoint 位点。"
      />
      <el-input
        v-model="exportText"
        type="textarea"
        :rows="18"
        readonly
        placeholder="导出文本"
      />
      <template #footer>
        <el-button @click="exportVisible = false">关闭</el-button>
        <el-button @click="copyExportText">复制</el-button>
        <el-button type="primary" @click="downloadExportText">下载到文件</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="importVisible" title="导入 CDC" width="720px" destroy-on-close>
      <div style="display:flex;gap:8px;margin-bottom:12px;flex-wrap:wrap;align-items:center">
        <el-button @click="triggerImportFile">选择文件</el-button>
        <input
          ref="importInput"
          type="file"
          accept="application/json,.json,text/plain"
          style="display:none"
          @change="onImportFile"
        />
      </div>
      <el-input
        v-model="importText"
        type="textarea"
        :rows="18"
        placeholder="粘贴导出的 JSON 文本，或选择文件后自动填入"
      />
      <template #footer>
        <el-button @click="importVisible = false">取消</el-button>
        <el-button type="primary" :loading="importing" :disabled="!isAdmin" @click="confirmImport">确认导入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ws } from '@/ws'
import HelpDrawer from '@/components/HelpDrawer.vue'
import { cdcHelpSections } from './help/pageHelps'

const helpVisible = ref(false)
import { useEngines } from '@/stores/engines'

type CDCItem = {
  name: string
  kind: string
  source: string
  destination: string
  topic: string
  key: string
  offset: string
  topic_partitions: number
  topic_replication: number
  retention_ms: string
  retention_bytes: string
  status: string
  active: boolean
  checkpoint: string
}

const retentionMSOptions = ['1h', '12h', '1d', '3d', '7d', '14d', '30d', '90d', '不限']
const retentionBytesOptions = ['不限', '1gb', '5gb', '10gb', '50gb', '100gb', '500gb', '1tb']

type CreateKind = 'mysql' | 'tidb'

const engines = useEngines()
const loading = ref(false)
const saving = ref(false)
const exporting = ref(false)
const importing = ref(false)
const acting = ref('')
const items = ref<CDCItem[]>([])
const topicsByEngine = reactive<Record<string, string[]>>({})
const importInput = ref<HTMLInputElement | null>(null)

const exportVisible = ref(false)
const exportText = ref('')
const importVisible = ref(false)
const importText = ref('')

const createVisible = ref(false)
const createKind = ref<CreateKind>('tidb')
const mysqlForm = reactive({
  name: '',
  src_engine: '',
  dst_engine: '',
  topic: '',
  key_template: '',
  topic_partitions: 3,
  topic_replication: 1,
  retention_ms: '7d',
  retention_bytes: '不限',
})
const tidbForm = reactive({
  name: '',
  src_engine: '',
  src_topic: '',
  dst_engine: '',
  dst_topic: '',
  offset: 'earliest',
  key_template: '',
  topic_partitions: 3,
  topic_replication: 1,
  retention_ms: '7d',
  retention_bytes: '不限',
})

const isAdmin = computed(() => ws.getAuth()?.role === 'admin')
const mysqlEngines = computed(() =>
  engines.state.list.filter((e) => ['mysql', 'tidb'].includes(e.type)),
)
const kafkaEngines = computed(() => engines.state.list.filter((e) => e.type === 'kafka'))

const tidbOffsetPreset = computed(() => {
  const v = String(tidbForm.offset || '').trim().toLowerCase()
  if (v === 'earliest' || v === 'latest') return v
  return ''
})

function setTidbOffsetPreset(v: string | number | boolean | undefined) {
  const s = String(v || '').trim().toLowerCase()
  if (s === 'earliest' || s === 'latest') {
    tidbForm.offset = s
  }
}

function isValidOffsetSpec(raw: string) {
  const v = raw.trim().toLowerCase()
  if (!v || v === 'earliest' || v === 'latest' || v === 'beginning' || v === 'first' || v === 'end' || v === 'last') {
    return true
  }
  return /^\d+$/.test(v)
}

function isKafkaUnlimitedToken(input: string) {
  const s = String(input ?? '').trim().toLowerCase()
  return s === '-1' || s === '不限' || s === '无限' || s === 'unlimited' || s === 'inf' || s === 'infinity'
}

function isValidRetentionMS(input: string) {
  const raw = String(input ?? '').trim()
  if (!raw) return true
  if (isKafkaUnlimitedToken(raw)) return true
  const s = raw.toLowerCase()
  if (/^-?\d+$/.test(s)) return true
  return /^\d+(?:\.\d+)?(ms|s|m|h|d|w)$/.test(s)
}

function isValidRetentionBytes(input: string) {
  const raw = String(input ?? '').trim()
  if (!raw) return true
  if (isKafkaUnlimitedToken(raw)) return true
  const s = raw.toLowerCase()
  if (/^-?\d+$/.test(s)) return true
  return /^\d+(?:\.\d+)?(b|kb|mb|gb|tb)$/.test(s)
}

function topicOptions(engine: string) {
  return topicsByEngine[engine] || []
}

async function load() {
  loading.value = true
  try {
    const data = await ws.request('cdc_list')
    items.value = data?.items || []
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    loading.value = false
  }
}

async function loadTopics(engine: string) {
  if (!engine) return
  if (topicsByEngine[engine]?.length) return
  try {
    const data = await ws.request('browse', { engine, path: {} })
    const nodes: any[] = data?.nodes || []
    topicsByEngine[engine] = nodes
      .filter((n) => n.kind === 'topic')
      .map((n) => String(n.name || ''))
      .filter(Boolean)
      .sort()
  } catch {
    topicsByEngine[engine] = []
  }
}

function resetMySQLForm() {
  Object.assign(mysqlForm, {
    name: '',
    src_engine: mysqlEngines.value[0]?.name || '',
    dst_engine: kafkaEngines.value[0]?.name || '',
    topic: '',
    key_template: '',
    topic_partitions: 3,
    topic_replication: 1,
    retention_ms: '7d',
    retention_bytes: '不限',
  })
  if (mysqlForm.dst_engine) void loadTopics(mysqlForm.dst_engine)
}

function resetTiDBForm() {
  const kafka = kafkaEngines.value[0]?.name || ''
  Object.assign(tidbForm, {
    name: '',
    src_engine: kafka,
    src_topic: '',
    dst_engine: kafka,
    dst_topic: '',
    offset: 'earliest',
    key_template: '',
    topic_partitions: 3,
    topic_replication: 1,
    retention_ms: '7d',
    retention_bytes: '不限',
  })
  if (kafka) void loadTopics(kafka)
}

function openCreate() {
  createKind.value = 'tidb'
  resetMySQLForm()
  resetTiDBForm()
  createVisible.value = true
}

function onKindChange() {
  if (createKind.value === 'mysql') resetMySQLForm()
  else resetTiDBForm()
}

async function saveCreate() {
  if (createKind.value === 'mysql') await saveMySQL()
  else await saveTiDB()
}

async function saveMySQL() {
  if (!mysqlForm.name.trim() || !mysqlForm.src_engine || !mysqlForm.dst_engine || !mysqlForm.topic.trim()) {
    ElMessage.warning('请填写必填项')
    return
  }
  if (!isValidRetentionMS(mysqlForm.retention_ms) || !isValidRetentionBytes(mysqlForm.retention_bytes)) {
    ElMessage.warning('保留时间/Bytes 格式无效（如 3d、5gb、不限）')
    return
  }
  saving.value = true
  try {
    await ws.request('cdc_create_mysql', {
      payload: {
        name: mysqlForm.name.trim(),
        src_engine: mysqlForm.src_engine,
        dst_engine: mysqlForm.dst_engine,
        topic: mysqlForm.topic.trim(),
        key_template: mysqlForm.key_template.trim(),
        topic_partitions: mysqlForm.topic_partitions,
        topic_replication: mysqlForm.topic_replication,
        retention_ms: mysqlForm.retention_ms.trim(),
        retention_bytes: mysqlForm.retention_bytes.trim(),
      },
    })
    ElMessage.success(`已创建 MySQL CDC：${mysqlForm.name.trim()}`)
    createVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    saving.value = false
  }
}

async function saveTiDB() {
  if (
    !tidbForm.name.trim() ||
    !tidbForm.src_engine ||
    !tidbForm.src_topic.trim() ||
    !tidbForm.dst_engine ||
    !tidbForm.dst_topic.trim()
  ) {
    ElMessage.warning('请填写必填项')
    return
  }
  const offset = tidbForm.offset.trim() || 'earliest'
  if (!isValidOffsetSpec(offset)) {
    ElMessage.warning('初始 Offset 须为 earliest / latest 或非负整数')
    return
  }
  if (!isValidRetentionMS(tidbForm.retention_ms) || !isValidRetentionBytes(tidbForm.retention_bytes)) {
    ElMessage.warning('保留时间/Bytes 格式无效（如 3d、5gb、不限）')
    return
  }
  saving.value = true
  try {
    await ws.request('cdc_create_tidb', {
      payload: {
        name: tidbForm.name.trim(),
        src_engine: tidbForm.src_engine,
        src_topic: tidbForm.src_topic.trim(),
        dst_engine: tidbForm.dst_engine,
        dst_topic: tidbForm.dst_topic.trim(),
        offset,
        key_template: tidbForm.key_template.trim(),
        topic_partitions: tidbForm.topic_partitions,
        topic_replication: tidbForm.topic_replication,
        retention_ms: tidbForm.retention_ms.trim(),
        retention_bytes: tidbForm.retention_bytes.trim(),
      },
    })
    ElMessage.success(`已创建 TiDB CDC：${tidbForm.name.trim()}`)
    createVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    saving.value = false
  }
}

async function openExport() {
  exporting.value = true
  try {
    const data = await ws.request('cdc_export')
    // 明确去掉可能残留的位点字段
    const cleaned = {
      version: data?.version || 1,
      cdcs: (data?.cdcs || []).map((item: any) => {
        const { checkpoint, ...rest } = item || {}
        return rest
      }),
    }
    exportText.value = JSON.stringify(cleaned, null, 2)
    exportVisible.value = true
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    exporting.value = false
  }
}

async function copyExportText() {
  try {
    await navigator.clipboard.writeText(exportText.value)
    ElMessage.success('已复制导出文本')
  } catch {
    ElMessage.error('复制失败')
  }
}

function downloadExportText() {
  if (!exportText.value.trim()) {
    ElMessage.warning('没有可下载的内容')
    return
  }
  const blob = new Blob([exportText.value], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `cdc-export-${Date.now()}.json`
  a.click()
  URL.revokeObjectURL(url)
}

function openImport() {
  importText.value = ''
  importVisible.value = true
}

function triggerImportFile() {
  if (importInput.value) importInput.value.value = ''
  importInput.value?.click()
}

async function onImportFile(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  try {
    importText.value = await file.text()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  }
}

function parseImportBundle(text: string) {
  let parsed: any
  try {
    parsed = JSON.parse(text)
  } catch {
    throw new Error('JSON 解析失败')
  }
  const bundle = parsed?.cdcs ? parsed : { version: 1, cdcs: Array.isArray(parsed) ? parsed : [] }
  if (!Array.isArray(bundle.cdcs) || !bundle.cdcs.length) {
    throw new Error('没有可导入的 CDC')
  }
  return {
    version: bundle.version || 1,
    cdcs: bundle.cdcs.map((item: any) => {
      const { checkpoint, ...rest } = item || {}
      return rest
    }),
  }
}

async function confirmImport() {
  const raw = importText.value.trim()
  if (!raw) {
    ElMessage.warning('请粘贴导出文本，或选择文件')
    return
  }
  let bundle: { version: number; cdcs: any[] }
  try {
    bundle = parseImportBundle(raw)
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
    return
  }
  try {
    await ElMessageBox.confirm(
      `确认导入 ${bundle.cdcs.length} 条 CDC？不允许同名，存在同名将整批取消。`,
      '确认导入',
      { type: 'warning' },
    )
  } catch {
    return
  }
  importing.value = true
  try {
    const data = await ws.request('cdc_import', {
      payload: {
        version: bundle.version,
        cdcs: bundle.cdcs,
      },
    })
    const created = data?.created || 0
    const failed = data?.failed || 0
    if (failed > 0) {
      const firstErr = (data?.results || []).find((r: any) => !r.ok)?.error
      ElMessage.warning(`导入完成：成功 ${created}，失败 ${failed}${firstErr ? `（${firstErr}）` : ''}`)
    } else {
      ElMessage.success(`导入完成：成功 ${created}`)
    }
    importVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    importing.value = false
  }
}

async function pause(row: CDCItem) {
  acting.value = row.name
  try {
    await ws.request('cdc_pause', { payload: { name: row.name } })
    ElMessage.success(`已暂停：${row.name}`)
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    acting.value = ''
  }
}

async function resume(row: CDCItem) {
  acting.value = row.name
  try {
    await ws.request('cdc_resume', { payload: { name: row.name } })
    ElMessage.success(`已恢复：${row.name}`)
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    acting.value = ''
  }
}

async function drop(row: CDCItem) {
  let deleteGroup = false
  if (row.kind === 'tidb') {
    const group = `cdc.${row.name}`
    try {
      await ElMessageBox.confirm(
        `删除 TiDB CDC「${row.name}」？<br/>消费组：${group}`,
        '删除确认',
        {
          type: 'warning',
          dangerouslyUseHTMLString: true,
          distinguishCancelAndClose: true,
          customClass: 'sink-confirm-box',
          confirmButtonText: '删除任务并删除消费组',
          cancelButtonText: '仅删除任务，保留消费组',
        },
      )
      deleteGroup = true
    } catch (action) {
      if (action !== 'cancel') return
      deleteGroup = false
    }
  } else {
    try {
      await ElMessageBox.confirm(`确认删除 CDC「${row.name}」？`, '删除确认', { type: 'warning' })
    } catch {
      return
    }
  }
  acting.value = row.name
  try {
    await ws.request('cdc_drop', {
      payload: { name: row.name, delete_group: deleteGroup },
    })
    const tip =
      row.kind === 'tidb'
        ? deleteGroup
          ? `已删除任务并删除消费组：${row.name}`
          : `已删除任务（保留消费组）：${row.name}`
        : `已删除：${row.name}`
    ElMessage.success(tip)
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    acting.value = ''
  }
}

onMounted(async () => {
  if (!engines.state.list.length) {
    await engines.refresh()
  }
  await load()
})
</script>

<style scoped>
.tidb-src-row {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  flex-wrap: wrap;
}
.tidb-src-topic {
  flex: 1 1 220px;
  min-width: 180px;
}
.tidb-offset {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 0 0 auto;
}
.tidb-offset-label {
  color: var(--el-text-color-regular);
  font-size: 13px;
  white-space: nowrap;
}
.tidb-offset-input {
  width: 110px;
}
.topic-params-row {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 100%;
  flex-wrap: wrap;
}
.topic-param {
  display: flex;
  align-items: center;
  gap: 6px;
  flex: 0 0 auto;
}
.topic-param-label {
  color: var(--el-text-color-regular);
  font-size: 13px;
  white-space: nowrap;
}
.topic-param-num {
  width: 120px;
}
.topic-param-select {
  width: 120px;
}
</style>
