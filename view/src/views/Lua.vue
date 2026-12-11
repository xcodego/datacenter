<template>
  <div class="page-card lua-page">
    <div class="lua-layout">
      <!-- 左侧导航：scripts -->
      <div class="lua-nav">
        <div class="nav-header">
          <span class="nav-header-title">导航</span>
          <div style="display: flex; align-items: center; gap: 6px">
            <el-button link type="info" @click="helpVisible = true">帮助</el-button>
            <el-button link type="primary" :loading="navLoading" @click="loadScripts">刷新</el-button>
          </div>
        </div>

        <div class="tree-node">
          <div class="tree-node-label" @click="scriptsExpanded = !scriptsExpanded">
            <el-icon class="tree-caret">
              <Plus v-if="!scriptsExpanded" />
              <Minus v-else />
            </el-icon>
            <span>scripts</span>
            <span class="tree-count">({{ scripts.length }})</span>
          </div>

          <div v-show="scriptsExpanded" class="tree-children">
            <el-input
              v-model="keyword"
              clearable
              size="small"
              placeholder="搜索 script"
              style="margin-bottom: 8px"
            />
            <div style="display: flex; gap: 6px; margin-bottom: 8px">
              <el-button type="primary" size="small" style="flex: 1" @click="startNewScript">
                新增 script
              </el-button>
            </div>

            <div class="nav-list">
              <div
                v-for="s in filteredScripts"
                :key="s.id"
                class="nav-item"
                :class="{ active: currentId === s.id }"
                @click="selectScript(s)"
              >
                <span class="nav-item-name" :title="s.name">{{ s.name }}</span>
                <span v-if="s.task.status === 'running'" class="nav-status-badge is-running">running</span>
                <span v-else-if="s.task.status === 'stopping'" class="nav-status-badge is-stopping">stopping</span>
                <span v-else-if="s.task.status === 'error'" class="nav-status-badge is-error">error</span>
              </div>
              <div v-if="!filteredScripts.length" class="nav-empty">
                {{ keyword.trim() ? '无匹配 script' : '暂无 script，请点击「新增 script」' }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧工作区 -->
      <div class="lua-main">
        <template v-if="currentScript">
          <div class="lua-toolbar">
            <span class="current-query-name" :title="currentScript.name">
              {{ currentScript.name }}
            </span>

            <el-tag :type="statusTagType" size="small">
              {{ currentStatus }}
            </el-tag>

            <el-divider direction="vertical" />

            <!-- 运行状态控制：开始 / 停止 -->
            <el-button
              v-if="!isActive"
              size="small"
              type="success"
              :loading="starting"
              @click="startTask"
            >
              开始
            </el-button>
            <el-button
              v-else
              size="small"
              type="danger"
              :loading="stopping || currentStatus === 'stopping'"
              @click="stopTask"
            >
              {{ currentStatus === 'stopping' ? '停止中...' : '停止' }}
            </el-button>

            <el-divider direction="vertical" />

            <el-button
              size="small"
              type="primary"
              plain
              :disabled="isActive"
              :loading="saving"
              @click="saveScript"
            >
              保存
            </el-button>
            <el-button
              size="small"
              plain
              :disabled="isActive || saving"
              @click="formatCode"
            >
              格式化
            </el-button>
            <el-button
              size="small"
              type="danger"
              plain
              :disabled="isActive"
              :loading="deleting"
              @click="deleteScript"
            >
              删除
            </el-button>

            <div style="flex: 1" />

            <el-button size="small" plain @click="helpVisible = true">
              <el-icon style="margin-right: 4px"><QuestionFilled /></el-icon>
              帮助
            </el-button>
          </div>

          <div v-if="currentScript.task.last_error" class="exec-error-bar">
            最近异常：{{ currentScript.task.last_error }}
          </div>

          <!-- 编辑器：运行中/停止中严格只读，停止后可编辑 -->
          <div class="lua-editor-wrap" :class="{ 'is-readonly': isActive }">
            <div v-if="isActive" class="readonly-banner">
              任务运行中，代码只读（请先点击「停止」后再编辑）
            </div>
            <Codemirror
              v-model="code"
              placeholder="-- 顶层代码只执行一次；定义 function loop() 后由引擎持续循环调用，点击「停止」优雅退出"
              :style="{ height: '100%', width: '100%' }"
              :autofocus="false"
              :disabled="isActive"
              :indent-with-tab="true"
              :tab-size="2"
              :extensions="editorExtensions"
            />
          </div>

          <!-- 下半区：默认收起、可独立展开的 print 与 report 面板 -->
          <div class="lua-output-panels" :class="{ 'has-expanded': printExpanded || reportExpanded }">
            <!-- print 折叠面板 -->
            <div class="output-pane" :class="{ 'is-collapsed': !printExpanded }">
              <div class="output-header is-clickable" @click="togglePrint">
                <span class="output-title">
                  <el-icon class="pane-caret">
                    <ArrowDown v-if="printExpanded" />
                    <ArrowRight v-else />
                  </el-icon>
                  print 输出
                  <span class="output-sub">
                    ({{ displayedPrintCount }} / {{ maxPrintLines }} 行)
                  </span>
                </span>
                <div class="output-actions" @click.stop>
                  <el-button link size="small" @click="clearPrint">清空</el-button>
                </div>
              </div>
              <div v-if="printExpanded" ref="printScrollRef" class="print-body">
                <div v-if="!printLines.length" class="output-empty">
                  暂无 print 输出
                </div>
                <pre v-else class="print-pre">{{ printLines.join('\n') }}</pre>
              </div>
            </div>

            <!-- report 折叠面板 -->
            <div class="output-pane" :class="{ 'is-collapsed': !reportExpanded }">
              <div class="output-header is-clickable" @click="toggleReport">
                <span class="output-title">
                  <el-icon class="pane-caret">
                    <ArrowDown v-if="reportExpanded" />
                    <ArrowRight v-else />
                  </el-icon>
                  report 输出
                  <span class="output-sub">
                    ({{ currentScript.task.has_report || hasReport ? '有结果' : '无' }})
                  </span>
                </span>
                <div class="output-actions" @click.stop>
                  <el-radio-group
                    v-if="reportExpanded && reportTableData"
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
              <div v-if="reportExpanded" class="report-body">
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
import { acceptCompletion } from '@codemirror/autocomplete'
import { ws, type WSEvent } from '@/ws'
import { formatLua } from '@/utils/formatLua'
import { luaAutocompletion } from '@/utils/luaCompletion'
import LuaHelpDrawer from './LuaHelpDrawer.vue'

const LUA_ENGINE_KEY = '__lua__'

const DEFAULT_SCRIPT_TEMPLATE = `-- 顶层代码在启动时只执行一次（适合初始化状态、配置、工具函数）
-- 若定义了全局 function loop()，引擎会自动循环调用直到点击「停止」或 loop() 返回 false
-- 若未定义 loop()，顶层代码执行完毕后任务自动正常退出
-- sleep(ms) 在收到停止信号时会立即唤醒返回，方便本轮结束后优雅退出
local round = 0

function loop()
  round = round + 1
  print("第", round, "轮", os.date("%Y-%m-%d %H:%M:%S"))
  report({ round = round, updated_at = os.date("%H:%M:%S") })
  sleep(5000)
end
`

type LuaTaskSummary = {
  query_id: number
  status: 'stopped' | 'running' | 'stopping' | 'error'
  last_error: string
  print_count: number
  has_report: boolean
  started_at: string
}

type ScriptItem = {
  id: number
  engine: string
  name: string
  sql: string
  updated_at: string
  task: LuaTaskSummary
}

const scripts = ref<ScriptItem[]>([])
const navLoading = ref(false)
const scriptsExpanded = ref(true)
const keyword = ref('')
const maxPrintLines = ref(10000)

const currentId = ref<number | null>(null)
const code = ref('')

const starting = ref(false)
const stopping = ref(false)
const saving = ref(false)
const deleting = ref(false)
const helpVisible = ref(false)

// 折叠面板状态（默认收起）
const printExpanded = ref(false)
const reportExpanded = ref(false)

const printLines = ref<string[]>([])
const printScrollRef = ref<HTMLElement | null>(null)

const hasReport = ref(false)
const reportValue = ref<any>(null)
const reportViewMode = ref<'table' | 'json'>('table')

const currentScript = computed(() => {
  if (currentId.value === null) return null
  return scripts.value.find((s) => s.id === currentId.value) ?? null
})

const currentStatus = computed(() => currentScript.value?.task.status ?? 'stopped')
const isActive = computed(() => currentStatus.value === 'running' || currentStatus.value === 'stopping')

const statusTagType = computed(() => {
  switch (currentStatus.value) {
    case 'running':
      return 'success'
    case 'stopping':
      return 'warning'
    case 'error':
      return 'danger'
    default:
      return 'info'
  }
})

const displayedPrintCount = computed(() => {
  if (printExpanded.value) return printLines.value.length
  return currentScript.value?.task.print_count ?? 0
})

const filteredScripts = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return scripts.value
  return scripts.value.filter((s) => s.name.toLowerCase().includes(kw))
})

const editorExtensions = [
  StreamLanguage.define(lua),
  oneDark,
  luaAutocompletion,
  Prec.highest(
    keymap.of([
      {
        key: 'Tab',
        run: acceptCompletion,
      },
      {
        key: 'Mod-s',
        run: () => {
          if (currentScript.value && !isActive.value) {
            saveScript()
          }
          return true
        },
      },
    ]),
  ),
]

function scrollPrintToBottom() {
  nextTick(() => {
    const el = printScrollRef.value
    if (el) el.scrollTop = el.scrollHeight
  })
}

async function unsubscribeAll(qid: number | null) {
  if (qid === null) return
  if (printExpanded.value) {
    printExpanded.value = false
    printLines.value = []
    ws.request('lua_task_unsubscribe', { payload: { query_id: qid, channel: 'print' } }).catch(() => {})
  }
  if (reportExpanded.value) {
    reportExpanded.value = false
    hasReport.value = false
    reportValue.value = null
    ws.request('lua_task_unsubscribe', { payload: { query_id: qid, channel: 'report' } }).catch(() => {})
  }
}

async function loadScripts() {
  navLoading.value = true
  try {
    const res = await ws.request('lua_task_list')
    const list: ScriptItem[] = Array.isArray(res?.scripts) ? res.scripts : []
    scripts.value = list
    if (res?.max_print_lines) maxPrintLines.value = Number(res.max_print_lines)
    if (currentId.value !== null) {
      const found = list.find((s) => s.id === currentId.value)
      if (!found) {
        await unsubscribeAll(currentId.value)
        currentId.value = null
      }
    }
  } catch (e: any) {
    ElMessage.error(e?.message || '加载 script 列表失败')
  } finally {
    navLoading.value = false
  }
}

async function selectScript(s: ScriptItem) {
  if (currentId.value === s.id) return
  await unsubscribeAll(currentId.value)
  currentId.value = s.id
  code.value = s.sql
  printLines.value = []
  hasReport.value = false
  reportValue.value = null
}

async function startNewScript() {
  try {
    const { value } = await ElMessageBox.prompt('请输入新 script 名称', '新增 script', {
      confirmButtonText: '创建',
      cancelButtonText: '取消',
      inputPlaceholder: '例如：订单巡检任务',
      inputValidator: (v) => (v && v.trim() ? true : '名称不能为空'),
    })
    const name = value.trim()
    const created = await ws.request('saved_query_create', {
      engine: LUA_ENGINE_KEY,
      payload: { engine: LUA_ENGINE_KEY, name, sql: DEFAULT_SCRIPT_TEMPLATE },
    })
    await loadScripts()
    const target = scripts.value.find((s) => s.id === created.id)
    if (target) {
      await selectScript(target)
    }
    ElMessage.success('已创建')
  } catch (e: any) {
    if (e === 'cancel' || e === 'close') return
    ElMessage.error(e?.message || '创建失败')
  }
}

async function saveScript(silent = false): Promise<boolean> {
  if (!currentScript.value || isActive.value) return false
  saving.value = true
  try {
    const updated = await ws.request('saved_query_update', {
      engine: LUA_ENGINE_KEY,
      payload: {
        id: currentScript.value.id,
        engine: LUA_ENGINE_KEY,
        name: currentScript.value.name,
        sql: code.value,
      },
    })
    currentScript.value.sql = updated.sql
    currentScript.value.updated_at = updated.updated_at
    if (!silent) ElMessage.success('已保存')
    return true
  } catch (e: any) {
    ElMessage.error(e?.message || '保存失败')
    return false
  } finally {
    saving.value = false
  }
}

function formatCode() {
  if (isActive.value) return
  code.value = formatLua(code.value)
}

async function startTask() {
  if (!currentScript.value) return
  if (code.value !== currentScript.value.sql) {
    const ok = await saveScript(true)
    if (!ok) return
  }
  starting.value = true
  try {
    await ws.request('lua_task_start', {
      payload: { query_id: currentScript.value.id },
    })
    printLines.value = []
    hasReport.value = false
    reportValue.value = null
    ElMessage.success('任务已启动')
  } catch (e: any) {
    ElMessage.error(e?.message || '启动失败')
  } finally {
    starting.value = false
  }
}

async function stopTask() {
  if (!currentScript.value) return
  stopping.value = true
  try {
    await ws.request('lua_task_stop', {
      payload: { query_id: currentScript.value.id },
    })
    ElMessage.success('任务已停止')
  } catch (e: any) {
    ElMessage.error(e?.message || '停止失败')
  } finally {
    stopping.value = false
  }
}

async function deleteScript() {
  if (!currentScript.value || isActive.value) return
  try {
    await ElMessageBox.confirm(`确认删除 script「${currentScript.value.name}」及其日志与结果吗？`, '删除确认', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  deleting.value = true
  try {
    const id = currentScript.value.id
    await unsubscribeAll(id)
    await ws.request('saved_query_delete', {
      engine: LUA_ENGINE_KEY,
      payload: { id, engine: LUA_ENGINE_KEY },
    })
    currentId.value = null
    await loadScripts()
    ElMessage.success('已删除')
  } catch (e: any) {
    ElMessage.error(e?.message || '删除失败')
  } finally {
    deleting.value = false
  }
}

async function togglePrint() {
  if (!currentScript.value) return
  const qid = currentScript.value.id
  if (printExpanded.value) {
    printExpanded.value = false
    printLines.value = []
    ws.request('lua_task_unsubscribe', { payload: { query_id: qid, channel: 'print' } }).catch(() => {})
    return
  }
  printExpanded.value = true
  try {
    const res = await ws.request('lua_task_subscribe', {
      payload: { query_id: qid, channel: 'print' },
    })
    if (currentId.value === qid && printExpanded.value) {
      printLines.value = Array.isArray(res?.lines) ? res.lines : []
      scrollPrintToBottom()
    }
  } catch (e: any) {
    printExpanded.value = false
    ElMessage.error(e?.message || '订阅 print 失败')
  }
}

async function toggleReport() {
  if (!currentScript.value) return
  const qid = currentScript.value.id
  if (reportExpanded.value) {
    reportExpanded.value = false
    hasReport.value = false
    reportValue.value = null
    ws.request('lua_task_unsubscribe', { payload: { query_id: qid, channel: 'report' } }).catch(() => {})
    return
  }
  reportExpanded.value = true
  try {
    const res = await ws.request('lua_task_subscribe', {
      payload: { query_id: qid, channel: 'report' },
    })
    if (currentId.value === qid && reportExpanded.value) {
      hasReport.value = Boolean(res?.has_report)
      reportValue.value = res?.value ?? null
    }
  } catch (e: any) {
    reportExpanded.value = false
    ElMessage.error(e?.message || '订阅 report 失败')
  }
}

async function clearPrint() {
  if (!currentScript.value) return
  try {
    await ws.request('lua_task_clear_print', {
      payload: { query_id: currentScript.value.id },
    })
    printLines.value = []
  } catch (e: any) {
    ElMessage.error(e?.message || '清空 print 失败')
  }
}

async function clearReport() {
  if (!currentScript.value) return
  try {
    await ws.request('lua_task_clear_report', {
      payload: { query_id: currentScript.value.id },
    })
    hasReport.value = false
    reportValue.value = null
  } catch (e: any) {
    ElMessage.error(e?.message || '清空 report 失败')
  }
}

// Report 渲染辅助
const isReportScalar = computed(() => {
  if (!hasReport.value) return false
  const v = reportValue.value
  return v === null || typeof v !== 'object'
})

const reportTableData = computed<{ columns: string[]; rows: Record<string, any>[] } | null>(() => {
  if (!hasReport.value || !reportValue.value || typeof reportValue.value !== 'object') return null
  const v = reportValue.value
  if (Array.isArray(v.columns) && Array.isArray(v.rows)) {
    const cols = v.columns.map(String)
    const rows = v.rows.map((r: any) => {
      if (Array.isArray(r)) {
        const obj: Record<string, any> = {}
        cols.forEach((c: string, idx: number) => {
          obj[c] = r[idx]
        })
        return obj
      }
      return r
    })
    return { columns: cols, rows }
  }
  if (Array.isArray(v.docs) && v.docs.length && typeof v.docs[0] === 'object') {
    const colSet = new Set<string>()
    v.docs.forEach((d: any) => {
      if (d && typeof d === 'object') Object.keys(d).forEach((k) => colSet.add(k))
    })
    return { columns: Array.from(colSet), rows: v.docs }
  }
  if (Array.isArray(v) && v.length && typeof v[0] === 'object' && !Array.isArray(v[0])) {
    const colSet = new Set<string>()
    v.forEach((d: any) => {
      if (d && typeof d === 'object') Object.keys(d).forEach((k) => colSet.add(k))
    })
    return { columns: Array.from(colSet), rows: v }
  }
  return null
})

const formattedReportJson = computed(() => {
  if (!hasReport.value) return ''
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

// 监听服务端推送事件
let offEvent: (() => void) | null = null

function handleWSEvent(ev: WSEvent) {
  if (ev.event === 'lua_task_status' && ev.data) {
    const sum = ev.data as LuaTaskSummary
    const item = scripts.value.find((s) => s.id === sum.query_id)
    if (item) {
      item.task = { ...item.task, ...sum }
    }
    return
  }
  if (ev.event === 'lua_task_print' && ev.data) {
    const qid = Number(ev.data.query_id)
    if (qid !== currentId.value || !printExpanded.value) return
    if (ev.data.cleared) {
      printLines.value = []
      return
    }
    const incoming: string[] = Array.isArray(ev.data.lines) ? ev.data.lines : []
    if (!incoming.length) return
    printLines.value.push(...incoming)
    if (printLines.value.length > maxPrintLines.value) {
      printLines.value.splice(0, printLines.value.length - maxPrintLines.value)
    }
    scrollPrintToBottom()
    return
  }
  if (ev.event === 'lua_task_report' && ev.data) {
    const qid = Number(ev.data.query_id)
    if (qid !== currentId.value || !reportExpanded.value) return
    hasReport.value = Boolean(ev.data.has_report)
    reportValue.value = ev.data.value ?? null
  }
}

// 断线重连后服务端会清掉该连接的订阅，这里重新拉取列表状态并恢复已展开面板的订阅
async function resyncAfterReconnect() {
  await loadScripts()
  const qid = currentId.value
  if (qid === null) return
  if (printExpanded.value) {
    try {
      const res = await ws.request('lua_task_subscribe', { payload: { query_id: qid, channel: 'print' } })
      if (currentId.value === qid && printExpanded.value) {
        printLines.value = Array.isArray(res?.lines) ? res.lines : []
        scrollPrintToBottom()
      }
    } catch {
      /* 连接仍不稳定时忽略，下次重连会再次同步 */
    }
  }
  if (reportExpanded.value) {
    try {
      const res = await ws.request('lua_task_subscribe', { payload: { query_id: qid, channel: 'report' } })
      if (currentId.value === qid && reportExpanded.value) {
        hasReport.value = Boolean(res?.has_report)
        reportValue.value = res?.value ?? null
      }
    } catch {
      /* 同上 */
    }
  }
}

let offOpen: (() => void) | null = null

onMounted(() => {
  offEvent = ws.onEvent(handleWSEvent)
  offOpen = ws.onOpen(() => {
    resyncAfterReconnect()
  })
  loadScripts()
})

onBeforeUnmount(() => {
  if (offEvent) offEvent()
  if (offOpen) offOpen()
  unsubscribeAll(currentId.value)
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
  background: #fff;
  display: flex;
  flex-direction: column;
  padding: 10px;
  min-height: 0;
}

.nav-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.nav-header-title {
  font-size: 13px;
  font-weight: 600;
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
  font-size: 13px;
  font-weight: 600;
  color: #303133;
  cursor: pointer;
  padding: 4px 2px;
  user-select: none;
}

.tree-caret {
  font-size: 12px;
  color: #909399;
}

.tree-count {
  font-size: 12px;
  font-weight: 400;
  color: #909399;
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
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 6px 8px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
  color: #303133;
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
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.nav-status-badge {
  flex-shrink: 0;
  font-size: 11px;
  line-height: 16px;
  padding: 0 5px;
  border-radius: 999px;
  font-weight: 500;
}

.nav-status-badge.is-running {
  background: #e1f3d8;
  color: #67c23a;
}

.nav-status-badge.is-stopping {
  background: #faecd8;
  color: #e6a23c;
}

.nav-status-badge.is-error {
  background: #fde2e2;
  color: #f56c6c;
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
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 0 4px;
}

.lua-editor-wrap {
  flex: 1;
  min-height: 180px;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.lua-editor-wrap.is-readonly {
  border-color: #e4e7ed;
}

.readonly-banner {
  background: #f5f7fa;
  color: #606266;
  font-size: 12px;
  padding: 4px 10px;
  border-bottom: 1px solid #ebeef5;
  flex-shrink: 0;
}

.lua-output-panels {
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex-shrink: 0;
}

.lua-output-panels.has-expanded {
  flex: 0.9;
  min-height: 200px;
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
  flex: 1;
}

.output-pane.is-collapsed {
  flex: 0 0 auto;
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

.output-pane.is-collapsed .output-header {
  border-bottom: none;
}

.output-header.is-clickable {
  cursor: pointer;
  user-select: none;
}

.output-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: #303133;
}

.pane-caret {
  font-size: 12px;
  color: #909399;
}

.output-sub {
  font-weight: 400;
  color: #909399;
  font-size: 12px;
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
  border-radius: 4px;
  border: 1px solid #fde2e2;
  white-space: pre-wrap;
  word-break: break-all;
}

.print-body {
  flex: 1;
  min-height: 120px;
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
  min-height: 120px;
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
