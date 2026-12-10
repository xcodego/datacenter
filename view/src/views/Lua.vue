<template>
  <div class="page-card lua-page">
    <div class="lua-layout">
      <!-- 左侧导航：仅 queries -->
      <div class="lua-nav">
        <div class="nav-header">
          <span class="nav-header-title">导航</span>
          <div style="display: flex; align-items: center; gap: 6px">
            <el-button link type="info" @click="helpVisible = true">帮助</el-button>
            <el-button link type="primary" :loading="navLoading" @click="loadQueries">刷新</el-button>
          </div>
        </div>

        <div class="tree-node">
          <div class="tree-node-label" @click="queriesExpanded = !queriesExpanded">
            <el-icon class="tree-caret">
              <Plus v-if="!queriesExpanded" />
              <Minus v-else />
            </el-icon>
            <span>queries</span>
            <span class="tree-count">({{ queries.length }})</span>
          </div>

          <div v-show="queriesExpanded" class="tree-children">
            <el-input
              v-model="keyword"
              clearable
              size="small"
              placeholder="搜索 query"
              style="margin-bottom: 8px"
            />
            <div style="display: flex; gap: 6px; margin-bottom: 8px">
              <el-button type="primary" size="small" style="flex: 1" @click="startNewQuery">
                新增 query
              </el-button>
            </div>

            <div class="nav-list">
              <div
                v-for="q in filteredQueries"
                :key="q.id"
                class="nav-item"
                :class="{ active: currentId === q.id }"
                @click="selectQuery(q)"
              >
                <span class="nav-item-name" :title="q.name">{{ q.name }}</span>
              </div>
              <div v-if="!filteredQueries.length" class="nav-empty">
                {{ keyword.trim() ? '无匹配 query' : '暂无 query，请点击「新增 query」' }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧工作区：未选中脚本时为空白页面 -->
      <div class="lua-main">
        <template v-if="currentId !== null">
          <div class="lua-toolbar">
            <span class="current-query-name" :title="queryName">
              {{ queryName }}
            </span>

            <el-button
              size="small"
              type="primary"
              plain
              :disabled="running"
              :loading="saving"
              @click="saveQuery()"
            >
              保存
            </el-button>
            <el-button
              size="small"
              plain
              :disabled="running || saving"
              @click="formatAndSave"
            >
              格式化
            </el-button>
            <el-button
              size="small"
              type="danger"
              plain
              :disabled="running"
              :loading="deleting"
              @click="deleteQuery"
            >
              删除
            </el-button>

            <el-divider direction="vertical" />

            <el-button
              v-if="!running"
              size="small"
              type="success"
              @click="runScript"
            >
              执行 (⌘/Ctrl+Enter)
            </el-button>
            <el-button
              v-else
              size="small"
              type="danger"
              @click="cancelScript"
            >
              取消执行
            </el-button>

            <el-tag v-if="statusText" :type="statusTagType" size="small">
              {{ statusText }}
            </el-tag>

            <div style="flex: 1" />

            <el-button size="small" plain @click="helpVisible = true">
              <el-icon style="margin-right: 4px"><QuestionFilled /></el-icon>
              帮助
            </el-button>
          </div>

          <!-- 上半区：Lua CodeMirror 编辑器（执行期间不可编辑） -->
          <div class="lua-editor-wrap" :class="{ 'is-disabled': running }">
            <Codemirror
              v-model="code"
              placeholder="-- 在此编写 Lua 脚本，使用 print(...) 输出日志，使用 report(val) 输出结构化结果"
              :style="{ height: '100%', width: '100%' }"
              :autofocus="false"
              :disabled="running"
              :indent-with-tab="true"
              :tab-size="2"
              :extensions="editorExtensions"
            />
          </div>

          <!-- 下半区：左右分栏输出 -->
          <div class="lua-output-split">
            <!-- 左：print 标准输出 -->
            <div class="output-pane">
              <div class="output-header">
                <span class="output-title">
                  print 输出
                  <span class="output-sub">
                    ({{ printLines.length }} 行{{ printTruncated ? `，仅保留最新 ${MAX_PRINT_LINES} 行` : '' }})
                  </span>
                </span>
                <el-button link size="small" @click="clearPrint">清空</el-button>
              </div>
              <div v-if="execError" class="exec-error-bar">
                {{ execError }}
              </div>
              <div ref="printScrollRef" class="print-body">
                <div v-if="!printLines.length && !execError" class="output-empty">
                  暂无 print 输出
                </div>
                <pre v-else class="print-pre">{{ printLines.join('\n') }}</pre>
              </div>
            </div>

            <!-- 右：report 覆盖式结构化输出 -->
            <div class="output-pane">
              <div class="output-header">
                <span class="output-title">report 输出</span>
                <div class="output-actions">
                  <el-radio-group
                    v-if="reportTableData"
                    v-model="reportViewMode"
                    size="small"
                    style="margin-right: 8px"
                  >
                    <el-radio-button value="table">表格</el-radio-button>
                    <el-radio-button value="json">JSON</el-radio-button>
                  </el-radio-group>
                  <el-button link size="small" @click="clearReport">清空</el-button>
                </div>
              </div>
              <div class="report-body">
                <div v-if="!hasReport" class="output-empty">
                  暂无 report 输出（调用 report(val) 将覆盖展示在此处）
                </div>
                <template v-else-if="reportTableData && reportViewMode === 'table'">
                  <el-table
                    :data="reportTableData.rows"
                    border
                    stripe
                    size="small"
                    height="100%"
                    style="width: 100%"
                  >
                    <el-table-column
                      v-for="col in reportTableData.columns"
                      :key="col"
                      :prop="col"
                      :label="col"
                      min-width="120"
                      show-overflow-tooltip
                    >
                      <template #default="{ row }">
                        <span>{{ formatCell(row[col]) }}</span>
                      </template>
                    </el-table-column>
                  </el-table>
                </template>
                <template v-else-if="isReportScalar">
                  <div class="report-scalar">{{ formatScalar(reportValue) }}</div>
                </template>
                <template v-else>
                  <pre class="report-json">{{ formattedReportJson }}</pre>
                </template>
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>

    <!-- LUA 帮助抽屉 -->
    <LuaHelpDrawer v-model="helpVisible" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Codemirror } from 'vue-codemirror'
import { StreamLanguage } from '@codemirror/language'
import { lua } from '@codemirror/legacy-modes/mode/lua'
import { oneDark } from '@codemirror/theme-one-dark'
import { Prec } from '@codemirror/state'
import { keymap } from '@codemirror/view'
import { ws, type WSEvent } from '@/ws'
import { formatLua } from '@/utils/formatLua'
import LuaHelpDrawer from './LuaHelpDrawer.vue'

const LUA_ENGINE_KEY = '__lua__'

type SavedQuery = {
  id: number
  engine: string
  name: string
  sql: string
  updated_at: string
}

const queries = ref<SavedQuery[]>([])
const navLoading = ref(false)
const queriesExpanded = ref(true)
const keyword = ref('')

const currentId = ref<number | null>(null)
const queryName = ref('')
const code = ref(`-- 示例：print 输出到左侧，report 覆盖输出到右侧
local list = engine.list()
print("已配置引擎数:", #list)
report(list)
`)

const saving = ref(false)
const deleting = ref(false)
const running = ref(false)
const statusText = ref('')
const statusTagType = ref<'info' | 'success' | 'warning' | 'danger'>('info')
const execError = ref('')

const MAX_PRINT_LINES = 5000
const printLines = ref<string[]>([])
const printTruncated = ref(false)
const printScrollRef = ref<HTMLElement | null>(null)
let pendingPrintLines: string[] = []
let printFlushRaf: number | null = null

const hasReport = ref(false)
const reportValue = ref<any>(null)
const reportViewMode = ref<'table' | 'json'>('table')

const helpVisible = ref(false)

let abortCtrl: AbortController | null = null
let activeExec = false
let offEvent: (() => void) | null = null

const filteredQueries = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return queries.value
  return queries.value.filter((q) => q.name.toLowerCase().includes(kw))
})

const editorExtensions = [
  StreamLanguage.define(lua),
  oneDark,
  Prec.highest(
    keymap.of([
      {
        key: 'Mod-Enter',
        run: () => {
          runScript()
          return true
        },
      },
      {
        key: 'Shift-Alt-f',
        run: () => {
          formatAndSave()
          return true
        },
      },
    ]),
  ),
]

// 判断 reportValue 是否可结构化渲染为表格
const reportTableData = computed<{ columns: string[]; rows: Record<string, any>[] } | null>(() => {
  if (!hasReport.value || reportValue.value == null) return null
  const val = reportValue.value

  // 1) engine.query SQL 风格：{ columns: [...], rows: [[...], ...] }
  if (
    typeof val === 'object' &&
    !Array.isArray(val) &&
    Array.isArray(val.columns) &&
    val.columns.length > 0 &&
    Array.isArray(val.rows)
  ) {
    const cols: string[] = val.columns.map((c: any) => String(c))
    const rows = val.rows.map((r: any) => {
      const obj: Record<string, any> = {}
      if (Array.isArray(r)) {
        cols.forEach((c, idx) => {
          obj[c] = r[idx]
        })
      }
      return obj
    })
    return { columns: cols, rows }
  }

  // 2) engine.query 文档风格：{ docs: [ {...}, ... ] }
  if (
    typeof val === 'object' &&
    !Array.isArray(val) &&
    Array.isArray(val.docs) &&
    val.docs.length > 0 &&
    val.docs.every((d: any) => d && typeof d === 'object' && !Array.isArray(d))
  ) {
    return buildTableFromObjects(val.docs)
  }

  // 3) 普通对象数组：[ {...}, ... ]
  if (
    Array.isArray(val) &&
    val.length > 0 &&
    val.every((item: any) => item && typeof item === 'object' && !Array.isArray(item))
  ) {
    return buildTableFromObjects(val)
  }

  return null
})

function buildTableFromObjects(arr: Record<string, any>[]) {
  const colSet = new Set<string>()
  for (const item of arr) {
    for (const k of Object.keys(item)) colSet.add(k)
  }
  const columns = Array.from(colSet)
  if (!columns.length) return null
  return { columns, rows: arr }
}

const isReportScalar = computed(() => {
  if (!hasReport.value) return false
  const v = reportValue.value
  return v === null || typeof v !== 'object'
})

const formattedReportJson = computed(() => {
  try {
    return JSON.stringify(reportValue.value, null, 2)
  } catch {
    return String(reportValue.value)
  }
})

function formatCell(v: any): string {
  if (v === null || v === undefined) return ''
  if (typeof v === 'object') {
    try {
      return JSON.stringify(v)
    } catch {
      return String(v)
    }
  }
  return String(v)
}

function formatScalar(v: any): string {
  if (v === null) return 'null'
  if (v === undefined) return 'nil'
  return String(v)
}

function clearPrint() {
  pendingPrintLines = []
  if (printFlushRaf !== null) {
    cancelAnimationFrame(printFlushRaf)
    printFlushRaf = null
  }
  printLines.value = []
  printTruncated.value = false
  execError.value = ''
}

function clearReport() {
  hasReport.value = false
  reportValue.value = null
}

async function loadQueries() {
  navLoading.value = true
  try {
    const res = await ws.request('saved_query_list', { engine: LUA_ENGINE_KEY })
    queries.value = Array.isArray(res?.queries) ? res.queries : []
    if (currentId.value !== null) {
      const still = queries.value.find((q) => q.id === currentId.value)
      if (!still) {
        currentId.value = null
        queryName.value = ''
        code.value = ''
      }
    }
  } catch (e: any) {
    ElMessage.error(e?.message || '加载 Lua 脚本列表失败')
  } finally {
    navLoading.value = false
  }
}

async function startNewQuery() {
  let name = ''
  try {
    const { value } = await ElMessageBox.prompt('请输入新 Lua 脚本名称（创建后不可修改）', '新增 query', {
      confirmButtonText: '确认新建',
      cancelButtonText: '取消',
      inputPlaceholder: '例如：check_orders',
      inputValidator: (v) => {
        if (!v || !v.trim()) return '请输入脚本名称'
        return true
      },
    })
    name = value.trim()
  } catch {
    return
  }

  const defaultCode = `-- ${name}
local list = engine.list()
print("已配置引擎数:", #list)
report(list)
`
  try {
    const res = await ws.request('saved_query_create', {
      engine: LUA_ENGINE_KEY,
      payload: { name, sql: defaultCode },
    })
    const created: SavedQuery | undefined = res?.query
    await loadQueries()
    if (created) {
      selectQuery(created)
    }
    ElMessage.success('已新建')
  } catch (e: any) {
    ElMessage.error(e?.message || '新建失败')
  }
}

function selectQuery(q: SavedQuery) {
  currentId.value = q.id
  queryName.value = q.name
  code.value = q.sql
  execError.value = ''
  statusText.value = ''
}

async function saveQuery(successMsg = '已保存') {
  if (currentId.value === null) {
    ElMessage.warning('请先新建或选择一个脚本')
    return
  }
  saving.value = true
  try {
    await ws.request('saved_query_update', {
      engine: LUA_ENGINE_KEY,
      payload: { id: currentId.value, name: queryName.value, sql: code.value },
    })
    await loadQueries()
    ElMessage.success(successMsg)
  } catch (e: any) {
    ElMessage.error(e?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function formatAndSave() {
  if (running.value || saving.value || currentId.value === null) return
  code.value = formatLua(code.value)
  await saveQuery('已格式化并保存')
}

async function deleteQuery() {
  if (currentId.value === null) return
  try {
    await ElMessageBox.confirm(`确认删除脚本「${queryName.value}」吗？`, '删除确认', {
      type: 'warning',
    })
  } catch {
    return
  }
  deleting.value = true
  try {
    await ws.request('saved_query_delete', {
      engine: LUA_ENGINE_KEY,
      payload: { id: currentId.value },
    })
    ElMessage.success('已删除')
    currentId.value = null
    queryName.value = ''
    code.value = ''
    clearPrint()
    clearReport()
    statusText.value = ''
    await loadQueries()
  } catch (e: any) {
    ElMessage.error(e?.message || '删除失败')
  } finally {
    deleting.value = false
  }
}

async function runScript() {
  if (running.value || currentId.value === null) return

  // 执行前自动保存，哪怕脚本后续报错也已落库
  try {
    await ws.request('saved_query_update', {
      engine: LUA_ENGINE_KEY,
      payload: { id: currentId.value, name: queryName.value, sql: code.value },
    })
    const target = queries.value.find((q) => q.id === currentId.value)
    if (target) target.sql = code.value
  } catch (e: any) {
    ElMessage.error(e?.message || '自动保存失败')
  }

  if (!code.value.trim()) {
    ElMessage.warning('请先编写 Lua 脚本')
    return
  }
  clearPrint()
  clearReport()
  running.value = true
  activeExec = true
  statusText.value = '运行中…'
  statusTagType.value = 'info'

  abortCtrl = new AbortController()
  try {
    const res = await ws.request(
      'lua_exec',
      { payload: { code: code.value } },
      { signal: abortCtrl.signal },
    )
    const ms = res?.elapsed_ms ?? 0
    statusText.value = `已完成 (${ms} ms)`
    statusTagType.value = 'success'
  } catch (e: any) {
    const msg = e?.message || '执行失败'
    if (msg === '已取消' || msg.includes('已取消')) {
      statusText.value = '已取消'
      statusTagType.value = 'warning'
    } else {
      statusText.value = '执行失败'
      statusTagType.value = 'danger'
      execError.value = msg
    }
  } finally {
    running.value = false
    activeExec = false
    abortCtrl = null
  }
}

function cancelScript() {
  activeExec = false
  pendingPrintLines = []
  if (printFlushRaf !== null) {
    cancelAnimationFrame(printFlushRaf)
    printFlushRaf = null
  }
  statusText.value = '正在取消…'
  statusTagType.value = 'warning'
  if (abortCtrl) {
    abortCtrl.abort()
  }
}

function flushPendingPrints() {
  printFlushRaf = null
  if (!pendingPrintLines.length) return
  const merged = printLines.value.concat(pendingPrintLines)
  pendingPrintLines = []
  if (merged.length > MAX_PRINT_LINES) {
    printLines.value = merged.slice(merged.length - MAX_PRINT_LINES)
    printTruncated.value = true
  } else {
    printLines.value = merged
  }
  nextTick(() => {
    const el = printScrollRef.value
    if (el) el.scrollTop = el.scrollHeight
  })
}

function handleWSEvent(ev: WSEvent) {
  if (!activeExec) return
  if (ev.event === 'lua_print') {
    const text = String(ev.data?.text ?? '')
    const lines = text.split('\n')
    pendingPrintLines.push(...lines)
    if (pendingPrintLines.length > MAX_PRINT_LINES) {
      pendingPrintLines = pendingPrintLines.slice(pendingPrintLines.length - MAX_PRINT_LINES)
      printTruncated.value = true
    }
    if (printFlushRaf === null) {
      printFlushRaf = requestAnimationFrame(flushPendingPrints)
    }
  } else if (ev.event === 'lua_report') {
    hasReport.value = true
    reportValue.value = ev.data?.value ?? null
  }
}

onMounted(() => {
  offEvent = ws.onEvent(handleWSEvent)
  loadQueries()
})

onBeforeUnmount(() => {
  if (printFlushRaf !== null) {
    cancelAnimationFrame(printFlushRaf)
    printFlushRaf = null
  }
  if (abortCtrl) abortCtrl.abort()
  if (offEvent) offEvent()
})
</script>

<style scoped>
.lua-page {
  height: calc(100vh - 88px);
  display: flex;
  flex-direction: column;
  padding: 12px;
  box-sizing: border-box;
}

.lua-layout {
  flex: 1;
  min-height: 0;
  display: flex;
  gap: 12px;
}

.lua-nav {
  width: 240px;
  flex-shrink: 0;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  padding: 10px;
  display: flex;
  flex-direction: column;
  background: #fff;
  overflow: hidden;
}

.nav-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 8px;
  margin-bottom: 8px;
  border-bottom: 1px solid #ebeef5;
}

.nav-header-title {
  font-weight: 600;
  font-size: 14px;
  color: #303133;
}

.tree-node {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.tree-node-label {
  display: flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  font-size: 13px;
  font-weight: 600;
  color: #303133;
  padding: 4px 2px;
  user-select: none;
}

.tree-caret {
  font-size: 12px;
  color: #909399;
}

.tree-count {
  font-weight: 400;
  color: #909399;
  font-size: 12px;
}

.tree-children {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  margin-top: 6px;
}

.nav-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.nav-item {
  padding: 6px 8px;
  border-radius: 4px;
  font-size: 13px;
  color: #606266;
  cursor: pointer;
  display: flex;
  align-items: center;
}

.nav-item:hover {
  background: #f5f7fa;
}

.nav-item.active {
  background: #ecf5ff;
  color: #409eff;
  font-weight: 500;
}

.nav-item-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.nav-empty {
  color: #909399;
  font-size: 12px;
  text-align: center;
  padding: 16px 0;
}

.lua-main {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.lua-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.current-query-name {
  font-size: 14px;
  font-weight: 600;
  color: #303133;
  max-width: 240px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 0 4px;
}

.current-query-empty {
  font-size: 13px;
  color: #909399;
  padding: 0 4px;
}

.lua-editor-wrap {
  flex: 1.1;
  min-height: 180px;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  overflow: hidden;
}

.lua-editor-wrap.is-disabled {
  opacity: 0.78;
}

.lua-output-split {
  flex: 1;
  min-height: 200px;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
}

.output-pane {
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  background: #fff;
  overflow: hidden;
}

.output-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 10px;
  background: #f5f7fa;
  border-bottom: 1px solid #ebeef5;
  flex-shrink: 0;
}

.output-title {
  font-size: 13px;
  font-weight: 600;
  color: #303133;
}

.output-sub {
  font-weight: 400;
  color: #909399;
  font-size: 12px;
  margin-left: 4px;
}

.output-actions {
  display: flex;
  align-items: center;
}

.exec-error-bar {
  padding: 6px 10px;
  background: #fef0f0;
  color: #f56c6c;
  font-size: 12px;
  border-bottom: 1px solid #fde2e2;
  white-space: pre-wrap;
  word-break: break-all;
}

.print-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 8px 10px;
  background: #1e1e1e;
  color: #d4d4d4;
}

.print-pre {
  margin: 0;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-all;
}

.report-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 8px;
}

.report-json {
  margin: 0;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-word;
  color: #303133;
}

.report-scalar {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 14px;
  color: #303133;
  padding: 6px;
  white-space: pre-wrap;
  word-break: break-word;
}

.output-empty {
  color: #909399;
  font-size: 12px;
  padding: 12px 4px;
}
</style>
