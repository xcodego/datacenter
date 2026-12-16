<template>
  <div class="page-card page-card--fill">
    <div class="engine-page-head" style="margin-bottom:12px;display:flex;gap:8px;align-items:center">
      <el-tag>{{ name }}</el-tag>
      <el-tag type="info">{{ engine?.type }}</el-tag>
      <el-tag :type="healthTagType(engine?.health)">
        {{ healthLabel(engine?.health) }}
      </el-tag>
      <div style="flex:1" />
      <el-button size="small" plain @click="helpVisible = true">帮助</el-button>
    </div>
    <HelpDrawer
      v-model="helpVisible"
      :title="`${name} (${engine?.type || '引擎'}) 帮助文档`"
      :sections="engineHelpSections"
    />

    <!-- TiDB 风格工作台：tables/collections + queries -->
    <div v-if="isWorkbench" class="engine-layout">
      <div class="engine-tree">
        <div class="nav-header">
          <span class="nav-header-title">导航</span>
          <div style="display:flex;align-items:center;gap:6px">
            <el-button link type="info" @click="helpVisible = true">帮助</el-button>
            <el-button
              link
              type="primary"
              :loading="navRefreshing"
              @click="refreshNav"
            >刷新</el-button>
          </div>
        </div>

        <!-- exchanges（RabbitMQ） -->
        <div v-if="caps.exchanges" class="tree-node">
          <div class="tree-node-label" @click="exchangesExpanded = !exchangesExpanded">
            <el-icon class="tree-caret">
              <Plus v-if="!exchangesExpanded" />
              <Minus v-else />
            </el-icon>
            <span>exchanges</span>
            <span class="tree-count">({{ allExchangeItems.length }})</span>
          </div>
          <div v-show="exchangesExpanded" class="tree-children">
            <el-input
              v-model="exchangeKeyword"
              clearable
              size="small"
              placeholder="搜索 exchange"
              style="margin-bottom: 8px"
            />
            <div style="display:flex;gap:6px;margin-bottom:8px">
              <el-button type="primary" size="small" style="flex:1" @click="startCreateExchange">新增 exchange</el-button>
              <el-button
                v-if="panel === 'create-exchange'"
                size="small"
                style="flex:1"
                @click="cancelCreateExchange"
              >取消</el-button>
            </div>
            <div class="nav-table-list">
              <div v-if="panel === 'create-exchange'" class="nav-table-item active">
                {{ newExchangeName.trim() || '新建 exchange…' }}
              </div>
              <div
                v-for="ex in filteredExchanges"
                :key="ex.key"
                class="nav-table-item"
                :class="{ active: panel === 'exchange' && currentExchange === ex.name }"
                @click="selectExchange(ex.name)"
              >
                <span class="nav-ex-name">{{ ex.display }}</span>
                <span class="nav-ex-rate">{{ formatRmqRate(ex.message_rate) }}</span>
              </div>
              <div v-if="!filteredExchanges.length && panel !== 'create-exchange'" class="nav-empty">
                {{ exchangeKeyword.trim() ? '无匹配 exchange' : '暂无 exchange' }}
              </div>
            </div>
          </div>
        </div>

        <!-- 对象列表：加号展开后再搜索（redis 等仅 queries 引擎不展示） -->
        <div v-if="caps.objects" class="tree-node">
          <div class="tree-node-label" @click="tablesExpanded = !tablesExpanded">
            <el-icon class="tree-caret">
              <Plus v-if="!tablesExpanded" />
              <Minus v-else />
            </el-icon>
            <span>{{ caps.objectLabel }}</span>
            <span class="tree-count">({{ allTableNames.length }})</span>
          </div>
          <div v-show="tablesExpanded" class="tree-children">
            <el-input
              v-model="tableKeyword"
              clearable
              size="small"
              :placeholder="`搜索 ${caps.objectKind}`"
              style="margin-bottom: 8px"
            />
            <div v-if="caps.createTable" style="display:flex;gap:6px;margin-bottom:8px">
              <el-button type="primary" size="small" style="flex:1" @click="startCreateTable">
                {{
                  caps.objectKind === 'index'
                    ? '新增 index'
                    : caps.objectKind === 'topic'
                      ? '新增 topic'
                      : caps.objectKind === 'queue'
                        ? '新增 queue'
                        : '新增表'
                }}
              </el-button>
              <el-button
                v-if="panel === 'create'"
                size="small"
                style="flex:1"
                @click="cancelCreateTable"
              >取消</el-button>
            </div>
            <div class="nav-table-list">
              <div
                v-if="panel === 'create'"
                class="nav-table-item active"
              >
                {{
                  newTableName.trim() ||
                  (caps.objectKind === 'index'
                    ? '新建 index…'
                    : caps.objectKind === 'topic'
                      ? '新建 topic…'
                      : caps.objectKind === 'queue'
                        ? '新建 queue…'
                        : '新建表…')
                }}
              </div>
              <div
                v-for="t in filteredTables"
                :key="t"
                class="nav-table-item"
                :class="{ active: panel === 'table' && currentTable === t }"
                @click="selectTable(t)"
              >
                <template v-if="caps.objectKind === 'queue'">
                  <span
                    class="nav-ex-name"
                    :class="{ 'is-backlog': (rmqQueueNavStats[t]?.messages || 0) > 10000 }"
                  >{{ t }}</span>
                  <span class="nav-ex-rate">{{ formatRmqRate(rmqQueueNavStats[t]?.publish_rate) }}</span>
                </template>
                <template v-else-if="caps.objectKind === 'topic'">
                  <span class="nav-ex-name">{{ t }}</span>
                  <span class="nav-ex-rate">{{ formatRmqRate(kafkaTopicNavStats[t]?.write_rate) }}</span>
                </template>
                <template v-else>{{ t }}</template>
              </div>
              <div v-if="!filteredTables.length && panel !== 'create'" class="nav-empty">
                {{ tableKeyword.trim() ? `无匹配 ${caps.objectKind}` : `暂无 ${caps.objectKind}` }}
              </div>
            </div>
          </div>
        </div>

        <!-- 物化视图（Doris 异步 MV / ClickHouse MATERIALIZED VIEW） -->
        <div v-if="caps.mviews" class="tree-node">
          <div class="tree-node-label" @click="mviewsExpanded = !mviewsExpanded">
            <el-icon class="tree-caret">
              <Plus v-if="!mviewsExpanded" />
              <Minus v-else />
            </el-icon>
            <span>mviews</span>
            <span class="tree-count">({{ allMViewNames.length }})</span>
          </div>
          <div v-show="mviewsExpanded" class="tree-children">
            <el-input
              v-model="mviewKeyword"
              clearable
              size="small"
              placeholder="搜索 mview"
              style="margin-bottom: 8px"
            />
            <div style="display:flex;gap:6px;margin-bottom:8px">
              <el-button type="primary" size="small" style="flex:1" @click="startCreateMView">新增 mview</el-button>
              <el-button
                v-if="panel === 'create-mview'"
                size="small"
                style="flex:1"
                @click="cancelCreateMView"
              >取消</el-button>
            </div>
            <div class="nav-table-list">
              <div
                v-if="panel === 'create-mview'"
                class="nav-table-item active"
              >
                {{ newMViewName.trim() || '新建 mview…' }}
              </div>
              <div
                v-for="mv in filteredMViews"
                :key="mv"
                class="nav-table-item"
                :class="{ active: panel === 'mview' && currentMView === mv }"
                @click="selectMView(mv)"
              >
                {{ mv }}
              </div>
              <div v-if="!filteredMViews.length && panel !== 'create-mview'" class="nav-empty">
                {{ mviewKeyword.trim() ? '无匹配 mview' : '暂无 mview' }}
              </div>
            </div>
          </div>
        </div>

        <!-- sinks（RisingWave） -->
        <div v-if="caps.sinks" class="tree-node">
          <div class="tree-node-label" @click="sinksExpanded = !sinksExpanded">
            <el-icon class="tree-caret">
              <Plus v-if="!sinksExpanded" />
              <Minus v-else />
            </el-icon>
            <span>sinks</span>
            <span class="tree-count">({{ allSinkNames.length }})</span>
          </div>
          <div v-show="sinksExpanded" class="tree-children">
            <el-input
              v-model="sinkKeyword"
              clearable
              size="small"
              placeholder="搜索 sink"
              style="margin-bottom: 8px"
            />
            <div style="display:flex;gap:6px;margin-bottom:8px">
              <el-button type="primary" size="small" style="flex:1" @click="startCreateSink">新增 sink</el-button>
              <el-button
                v-if="panel === 'create-sink'"
                size="small"
                style="flex:1"
                @click="cancelCreateSink"
              >取消</el-button>
            </div>
            <div class="nav-table-list">
              <div v-if="panel === 'create-sink'" class="nav-table-item active">
                {{ newSinkName.trim() || '新建 sink…' }}
              </div>
              <div
                v-for="sk in filteredSinks"
                :key="sk"
                class="nav-table-item"
                :class="{ active: panel === 'sink' && currentSink === sk }"
                @click="selectSink(sk)"
              >
                {{ sk }}
              </div>
              <div v-if="!filteredSinks.length && panel !== 'create-sink'" class="nav-empty">
                {{ sinkKeyword.trim() ? '无匹配 sink' : '暂无 sink' }}
              </div>
            </div>
          </div>
        </div>

        <!-- queries：加号展开（Kafka 等不展示） -->
        <div v-if="caps.queries" class="tree-node">
          <div class="tree-node-label" @click="queriesExpanded = !queriesExpanded">
            <el-icon class="tree-caret">
              <Plus v-if="!queriesExpanded" />
              <Minus v-else />
            </el-icon>
            <span>queries</span>
            <span class="tree-count">({{ savedQueries.length }})</span>
          </div>
          <div v-show="queriesExpanded" class="tree-children">
            <el-input
              v-model="queryKeyword"
              clearable
              size="small"
              placeholder="搜索 query"
              style="margin-bottom: 8px"
            />
            <el-button type="primary" size="small" style="width:100%;margin-bottom:8px" @click="startCreateQuery">
              新增 query
            </el-button>
            <div class="nav-table-list">
              <div
                v-for="q in filteredQueries"
                :key="q.id"
                class="nav-table-item"
                :class="{ active: panel === 'query' && currentQueryId === q.id }"
                @click="selectQuery(q)"
              >
                {{ q.name }}
              </div>
              <div v-if="!filteredQueries.length" class="nav-empty">
                {{ queryKeyword.trim() ? '无匹配 query' : '暂无 query' }}
              </div>
            </div>
          </div>
        </div>

      </div>

      <div class="engine-work">
        <template v-if="panel === 'query' && currentQuery">
          <div class="query-toolbar" style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
            <el-tag type="warning">{{ currentQuery.name }}</el-tag>
            <el-tag type="info">query</el-tag>
            <el-button
              type="primary"
              :loading="running"
              :disabled="requireQuerySelection && !hasSQLSelection"
              @click="runSavedQuery"
            >
              {{ hasSQLSelection || requireQuerySelection ? '执行选中' : '执行' }}
            </el-button>
            <el-button
              v-if="running"
              type="danger"
              plain
              :loading="queryCanceling"
              @click="cancelRun"
            >{{ queryCanceling ? '取消中…' : '取消' }}</el-button>
            <el-button :loading="running" @click="saveCurrentQuery()">保存</el-button>
            <el-button :disabled="running" @click="triggerImportCurrentQuery">导入</el-button>
            <el-button :disabled="running" @click="exportCurrentQuery">导出</el-button>
            <input
              ref="queryImportInput"
              type="file"
              accept=".json,.sql,.txt,text/plain,application/json"
              style="display:none"
              @change="onImportCurrentQueryFile"
            />
            <el-button
              v-if="canFormatQuery"
              :disabled="running || !hasSQLSelection"
              @click="formatCurrentQuery"
            >
              格式化选中
            </el-button>
            <el-button link type="danger" :disabled="running" @click="deleteCurrentQuery">删除</el-button>
            <span style="color:#909399;font-size:12px">
              <template v-if="requireQuerySelection">
                ⌘/Ctrl + Enter：必须选中后执行；⌘/Ctrl + S：保存
              </template>
              <template v-else>
                ⌘/Ctrl + Enter：有选中执行选中，否则执行全部；⌘/Ctrl + S：保存
              </template>
              <template v-if="caps.queryLang === 'mongo-js'">（mongo shell JS）</template>
              <template v-else-if="caps.queryLang === 'es-dsl'">（Dev Tools：GET/PUT/POST/DELETE）</template>
              <template v-else-if="caps.queryLang === 'redis'">（Redis 命令，一行一条；禁止 KEYS/管理命令）</template>
              <template v-else-if="caps.queryLang === 'kafka'">（JSON：consume / produce）</template>
            </span>
          </div>
          <div
            class="sql-editor-wrap query-editor-wrap"
            :style="{ height: queryEditorHeight + 'px' }"
            @mousedown="onQueryEditorMouseDown"
          >
            <Codemirror
              v-model="sql"
              :extensions="queryEditorExtensions"
              :style="{ height: '100%' }"
            />
          </div>
          <div v-if="queryStatusText || stmtResults.length || running" class="query-status-bar">
            <div class="query-status-left">
              <span v-if="running" style="color:#409eff">
                执行中… {{ stmtResults.length }}/{{ stmtTotal }}
              </span>
              <span v-else-if="queryStatusText" style="color:#606266">{{ queryStatusText }}</span>
            </div>
            <el-button
              size="small"
              :disabled="!stmtResults.length"
              @click="downloadResultJSON"
            >下载 JSON</el-button>
          </div>
          <div v-if="stmtResults.length" ref="stmtResultsRef" class="stmt-results">
            <div
              v-for="item in stmtResults"
              :key="item.index"
              class="stmt-result-item"
              :class="{ 'is-error': !item.ok }"
            >
              <div class="stmt-result-head">
                <span>#{{ item.index }}</span>
                <el-tag size="small" :type="item.ok ? 'success' : 'danger'">
                  {{ item.ok ? '成功' : '失败' }}
                </el-tag>
                <span v-if="item.ok && stmtResultRows(item).length" class="stmt-result-meta">
                  {{ stmtResultRows(item).length }} 行
                </span>
                <span class="stmt-result-ms">{{ item.ms }} ms</span>
              </div>
              <pre class="stmt-result-sql">{{ item.sql }}</pre>
              <template v-if="item.ok">
                <div
                  v-if="item.data?.raw && item.data.raw.cursor !== undefined"
                  class="stmt-result-cursor"
                >
                  <el-tag size="small" type="info">cursor: {{ item.data.raw.cursor }}</el-tag>
                </div>
                <el-table
                  v-if="stmtResultRows(item).length"
                  :data="stmtResultRows(item)"
                  border
                  stripe
                  :height="queryResultTableHeight"
                  size="small"
                  class="stmt-result-table"
                  @cell-dblclick="(row: any, column: any) => onStmtCellDblClick(item, row, column)"
                >
                  <el-table-column
                    v-for="col in stmtResultColumns(item)"
                    :key="col"
                    :prop="col"
                    :label="col"
                    min-width="120"
                  />
                </el-table>
                <div v-else class="stmt-result-empty">
                  {{ formatStmtSummary(item.data) }}
                </div>
              </template>
              <pre v-else class="stmt-result-error">{{ item.error }}</pre>
            </div>
          </div>
        </template>

        <template v-else-if="panel === 'mview' && currentMView">
          <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
            <el-tag type="warning">{{ currentMView }}</el-tag>
            <el-tag type="success">mview</el-tag>
            <el-button link type="primary" :loading="running" @click="loadMView">刷新</el-button>
            <el-button link type="danger" :disabled="running" @click="deleteCurrentMView">删除</el-button>
          </div>
          <div v-if="error" style="color:#f56c6c;margin-bottom:8px">{{ error }}</div>
          <el-tabs v-model="mviewTab">
            <el-tab-pane v-if="engine?.type === 'risingwave'" label="数据" name="data">
              <div class="table-data-panel">
                <div
                  class="sql-editor-wrap table-data-editor-wrap"
                  :style="{ height: tableDataEditorHeight + 'px' }"
                  @mousedown="onTableDataEditorMouseDown"
                >
                  <Codemirror
                    v-model="tableDataSQL"
                    :extensions="tableDataExtensions"
                    :style="{ height: '100%' }"
                  />
                </div>
                <div class="table-data-toolbar">
                  <el-button type="primary" size="small" :loading="tableDataRunning" @click="runTableData">
                    {{ tableDataHasSelection ? '执行选中' : '查询数据' }}
                  </el-button>
                  <span class="table-data-hint">⌘/Ctrl + Enter 执行（有选中执行选中），⌘/Ctrl + S 保存；仅支持单条查询语句</span>
                  <span v-if="tableDataResult?.ok" class="stmt-result-meta">
                    {{ tableDataRows.length }} 行 · {{ tableDataResult?.ms }} ms
                  </span>
                </div>
                <div v-if="tableDataResult && !tableDataResult.ok" class="table-data-error">
                  {{ tableDataResult.error }}
                </div>
                <div v-else-if="tableDataRows.length" ref="tableDataResultRef" class="table-data-result">
                  <el-table
                    :data="tableDataRows"
                    border
                    stripe
                    :height="tableDataResultTableHeight"
                    size="small"
                    class="stmt-result-table"
                    @cell-dblclick="(row: any, column: any) => tableDataResult && onStmtCellDblClick(tableDataResult, row, column)"
                  >
                    <el-table-column
                      v-for="col in tableDataColumns"
                      :key="col"
                      :prop="col"
                      :label="col"
                      min-width="120"
                    />
                  </el-table>
                </div>
                <div v-else-if="tableDataResult" class="stmt-result-empty">无数据</div>
              </div>
            </el-tab-pane>
            <el-tab-pane label="建表语句" name="ddl">
              <div class="sql-editor-wrap">
                <Codemirror
                  :model-value="mviewCreateSQL"
                  :extensions="sqlExtensions"
                  :style="{ height: '420px' }"
                  disabled
                />
              </div>
            </el-tab-pane>
            <el-tab-pane label="字段" name="columns">
              <el-table :data="schemaRows" border stripe max-height="480" size="small">
                <el-table-column prop="name" label="字段名" min-width="140" />
                <el-table-column prop="type" label="类型" min-width="160" />
                <el-table-column label="允许 NULL" width="100" align="center">
                  <template #default="{ row }">{{ row.nullable ? 'YES' : 'NO' }}</template>
                </el-table-column>
                <el-table-column prop="defaultValue" label="默认值" min-width="120" />
                <el-table-column prop="comment" label="注释" min-width="140" />
              </el-table>
            </el-tab-pane>
            <el-tab-pane label="详情" name="info">
              <el-descriptions :column="1" border size="small">
                <el-descriptions-item v-for="row in mviewInfoRows" :key="row.label" :label="row.label">
                  <pre v-if="row.pre" class="mview-pre">{{ row.value }}</pre>
                  <span v-else>{{ row.value }}</span>
                </el-descriptions-item>
              </el-descriptions>
            </el-tab-pane>
          </el-tabs>
        </template>

        <template v-else-if="panel === 'create-mview'">
          <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
            <el-tag type="success">新建 mview</el-tag>
            <el-input
              v-model="newMViewName"
              size="small"
              placeholder="mview 名"
              style="width:220px"
            />
            <el-button type="success" :loading="running" @click="saveMView">创建</el-button>
          </div>
          <div v-if="error" style="color:#f56c6c;margin-bottom:8px">{{ error }}</div>
          <el-form
            v-if="engine?.type === 'doris'"
            label-width="108px"
            size="small"
            class="mview-create-form"
          >
            <el-form-item label="BUILD">
              <el-radio-group v-model="mviewForm.buildMode">
                <el-radio-button value="IMMEDIATE">IMMEDIATE</el-radio-button>
                <el-radio-button value="DEFERRED">DEFERRED</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="REFRESH">
              <el-radio-group v-model="mviewForm.refreshMethod">
                <el-radio-button value="COMPLETE">COMPLETE</el-radio-button>
                <el-radio-button value="AUTO">AUTO</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="触发方式">
              <el-radio-group v-model="mviewForm.refreshTrigger">
                <el-radio-button value="MANUAL">ON MANUAL</el-radio-button>
                <el-radio-button value="SCHEDULE">ON SCHEDULE</el-radio-button>
                <el-radio-button value="COMMIT">ON COMMIT</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="mviewForm.refreshTrigger === 'SCHEDULE'" label="调度周期">
              <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                <el-input-number v-model="mviewForm.scheduleEvery" :min="1" :max="9999" controls-position="right" />
                <el-select v-model="mviewForm.scheduleUnit" style="width:120px">
                  <el-option label="MINUTE" value="MINUTE" />
                  <el-option label="HOUR" value="HOUR" />
                  <el-option label="DAY" value="DAY" />
                  <el-option label="WEEK" value="WEEK" />
                </el-select>
                <el-input
                  v-model="mviewForm.scheduleStarts"
                  placeholder="STARTS 可选，如 2026-12-08 00:00:00"
                  style="width:260px"
                  clearable
                />
              </div>
            </el-form-item>
            <el-form-item label="分桶">
              <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                <el-select v-model="mviewForm.distributeBy" style="width:140px">
                  <el-option label="RANDOM" value="RANDOM" />
                  <el-option label="HASH" value="HASH" />
                </el-select>
                <el-input
                  v-if="mviewForm.distributeBy === 'HASH'"
                  v-model="mviewForm.hashColumns"
                  placeholder="分桶列，逗号分隔"
                  style="width:220px"
                  clearable
                />
                <el-select v-model="mviewForm.bucketMode" style="width:120px">
                  <el-option label="固定数量" value="fixed" />
                  <el-option label="AUTO" value="auto" />
                </el-select>
                <el-input-number
                  v-if="mviewForm.bucketMode === 'fixed'"
                  v-model="mviewForm.buckets"
                  :min="1"
                  :max="1024"
                  controls-position="right"
                />
              </div>
            </el-form-item>
            <el-form-item label="分区">
              <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                <el-switch v-model="mviewForm.partitionEnabled" active-text="启用" />
                <el-input
                  v-if="mviewForm.partitionEnabled"
                  v-model="mviewForm.partitionCol"
                  placeholder="分区列"
                  style="width:160px"
                  clearable
                />
                <el-select
                  v-if="mviewForm.partitionEnabled"
                  v-model="mviewForm.partitionTrunc"
                  clearable
                  placeholder="DATE_TRUNC 可选"
                  style="width:140px"
                >
                  <el-option label="不截断" value="" />
                  <el-option label="HOUR" value="HOUR" />
                  <el-option label="DAY" value="DAY" />
                  <el-option label="WEEK" value="WEEK" />
                  <el-option label="MONTH" value="MONTH" />
                  <el-option label="QUARTER" value="QUARTER" />
                  <el-option label="YEAR" value="YEAR" />
                </el-select>
              </div>
            </el-form-item>
            <el-form-item label="副本数">
              <el-input-number v-model="mviewForm.replicationNum" :min="1" :max="10" controls-position="right" />
            </el-form-item>
            <el-form-item label="PROPERTIES">
              <div class="mview-props-grid">
                <div class="mview-prop-item">
                  <span>storage_medium</span>
                  <el-select v-model="mviewForm.storageMedium" style="width:120px">
                    <el-option label="hdd" value="hdd" />
                    <el-option label="ssd" value="ssd" />
                  </el-select>
                </div>
                <div class="mview-prop-item">
                  <span>min_load_replica_num</span>
                  <el-input-number v-model="mviewForm.minLoadReplicaNum" :min="-1" :max="10" controls-position="right" />
                </div>
                <div class="mview-prop-item">
                  <span>light_schema_change</span>
                  <el-switch v-model="mviewForm.lightSchemaChange" />
                </div>
                <div class="mview-prop-item">
                  <span>disable_auto_compaction</span>
                  <el-switch v-model="mviewForm.disableAutoCompaction" />
                </div>
                <div class="mview-prop-item">
                  <span>group_commit_interval_ms</span>
                  <el-input-number
                    v-model="mviewForm.groupCommitIntervalMs"
                    :min="1"
                    :max="3600000"
                    controls-position="right"
                  />
                </div>
                <div class="mview-prop-item">
                  <span>group_commit_data_bytes</span>
                  <el-input-number
                    v-model="mviewForm.groupCommitDataBytes"
                    :min="1024"
                    :max="1073741824"
                    controls-position="right"
                  />
                </div>
              </div>
            </el-form-item>
            <el-form-item label="COMMENT">
              <el-input v-model="mviewForm.comment" placeholder="可选" clearable style="max-width:420px" />
            </el-form-item>
            <el-form-item label="自定义属性">
              <div style="width:100%">
                <div v-if="mviewForm.customProperties.length" class="mview-custom-props">
                  <div v-for="(p, idx) in mviewForm.customProperties" :key="idx" class="mview-custom-prop-row">
                    <el-select
                      v-model="p.key"
                      size="small"
                      filterable
                      allow-create
                      default-first-option
                      clearable
                      placeholder="选择或输入 key"
                    >
                      <el-option
                        v-for="k in mviewPropertyKeyOptions"
                        :key="k"
                        :label="k"
                        :value="k"
                      />
                    </el-select>
                    <el-input v-model="p.value" size="small" placeholder="value，如 tag.location.default: 1" clearable />
                    <el-button link type="danger" @click="removeMViewProperty(idx)">删除</el-button>
                  </div>
                </div>
                <div class="mview-custom-add">
                  <el-button size="small" @click="addMViewProperty">新增自定义 property</el-button>
                </div>
              </div>
            </el-form-item>
            <el-form-item label="AS SELECT">
              <div class="sql-editor-wrap" style="width:100%">
                <Codemirror
                  v-model="mviewAsSQL"
                  :extensions="sqlExtensions"
                  :style="{ height: '260px' }"
                />
              </div>
            </el-form-item>
          </el-form>

          <!-- ClickHouse MATERIALIZED VIEW -->
          <el-form v-else-if="engine?.type === 'clickhouse'" label-width="108px" size="small" class="mview-create-form">
            <el-form-item label="类型">
              <el-radio-group v-model="chMViewForm.mode">
                <el-radio-button value="to">TO 已有目标表</el-radio-button>
                <el-radio-button value="engine">自带 ENGINE 存储</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="chMViewForm.mode === 'to'" label="目标表 TO">
              <el-select
                v-model="chMViewForm.toTable"
                filterable
                placeholder="选择目标表"
                style="width:260px"
              >
                <el-option v-for="t in allTableNames" :key="t" :label="t" :value="t" />
              </el-select>
              <span style="margin-left:8px;color:#909399;font-size:12px">
                SELECT 的结果列需与目标表字段一致
              </span>
            </el-form-item>
            <template v-else>
              <el-form-item label="ENGINE">
                <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                  <el-select v-model="chMViewForm.engine" style="width:240px">
                    <el-option v-for="e in chMViewEngineOptions" :key="e" :label="e" :value="e" />
                  </el-select>
                </div>
                <div v-if="chEngineHelp[chMViewForm.engine]" class="ch-engine-help">
                  {{ chEngineHelp[chMViewForm.engine] }}
                </div>
              </el-form-item>
              <el-form-item v-if="chMViewForm.engine === 'ReplacingMergeTree'" label="ver（版本列）">
                <el-select
                  v-model="chMViewForm.params.ver"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  placeholder="可选；列名需与 SELECT 结果一致"
                  style="width:320px"
                />
              </el-form-item>
              <el-form-item v-if="chMViewForm.engine === 'SummingMergeTree'" label="求和列 columns">
                <el-select
                  v-model="chMViewForm.params.sumColumns"
                  multiple
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  placeholder="可选；列名需与 SELECT 结果一致"
                  style="width:320px"
                />
              </el-form-item>
              <el-form-item v-if="chMViewForm.engine === 'CollapsingMergeTree' || chMViewForm.engine === 'VersionedCollapsingMergeTree'" label="sign（符号列）*">
                <el-select
                  v-model="chMViewForm.params.sign"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  placeholder="必选；列名需与 SELECT 结果一致"
                  style="width:320px"
                />
              </el-form-item>
              <el-form-item v-if="chMViewForm.engine === 'VersionedCollapsingMergeTree'" label="version（版本列）*">
                <el-select
                  v-model="chMViewForm.params.version"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  placeholder="必选；列名需与 SELECT 结果一致"
                  style="width:320px"
                />
              </el-form-item>
              <el-form-item label="ORDER BY">
                <el-input
                  v-model="chMViewForm.orderBy"
                  placeholder="排序键，如 id 或 a, b；留空为 tuple()"
                  clearable
                  style="max-width:420px"
                />
              </el-form-item>
              <el-form-item label="PARTITION BY">
                <el-input
                  v-model="chMViewForm.partitionBy"
                  placeholder="可选，如 toYYYYMM(created_at)"
                  clearable
                  style="max-width:420px"
                />
              </el-form-item>
              <el-form-item label="POPULATE">
                <el-switch v-model="chMViewForm.populate" />
                <span style="margin-left:8px;color:#909399;font-size:12px">
                  创建时用源表现有数据初始化（期间源表新写入的数据可能丢失）
                </span>
              </el-form-item>
              <el-form-item label="SETTINGS">
                <div class="mview-props-grid">
                  <div class="mview-prop-item">
                    <span>index_granularity</span>
                    <el-input-number
                      v-model="chMViewForm.indexGranularity"
                      :min="1"
                      :max="1048576"
                      controls-position="right"
                    />
                  </div>
                </div>
              </el-form-item>
              <el-form-item label="COMMENT">
                <el-input v-model="chMViewForm.comment" placeholder="可选" clearable style="max-width:420px" />
              </el-form-item>
              <el-form-item label="自定义属性">
                <div style="width:100%">
                  <div v-if="chMViewForm.customSettings.length" class="mview-custom-props">
                    <div
                      v-for="(p, idx) in chMViewForm.customSettings"
                      :key="idx"
                      class="mview-custom-prop-row"
                    >
                      <el-select
                        v-model="p.key"
                        size="small"
                        filterable
                        allow-create
                        default-first-option
                        clearable
                        placeholder="选择或输入 key"
                      >
                        <el-option v-for="k in chCustomSettingKeyOptions" :key="k" :label="k" :value="k" />
                      </el-select>
                      <el-input v-model="p.value" size="small" placeholder="value" clearable />
                      <el-button link type="danger" @click="removeCHMViewSetting(idx)">删除</el-button>
                    </div>
                  </div>
                  <div class="mview-custom-add">
                    <el-button size="small" @click="addCHMViewSetting">新增自定义 setting</el-button>
                  </div>
                </div>
              </el-form-item>
            </template>
            <el-form-item v-if="chMViewForm.mode === 'to'" label="COMMENT">
              <el-input v-model="chMViewForm.comment" placeholder="可选" clearable style="max-width:420px" />
            </el-form-item>
            <el-form-item label="AS SELECT">
              <div class="sql-editor-wrap" style="width:100%">
                <Codemirror
                  v-model="mviewAsSQL"
                  :extensions="sqlExtensions"
                  :style="{ height: '260px' }"
                />
              </div>
            </el-form-item>
          </el-form>

          <!-- RisingWave MATERIALIZED VIEW -->
          <el-form v-else label-width="108px" size="small" class="mview-create-form">
            <el-form-item label="后台构建">
              <el-switch v-model="rwMViewForm.backgroundDDL" />
              <span style="margin-left:8px;color:#909399;font-size:12px">
                SET BACKGROUND_DDL = true（回填存量数据在后台进行，CREATE 立即返回）
              </span>
            </el-form-item>
            <el-form-item label="输出模式">
              <el-switch v-model="rwMViewForm.emitOnWindowClose" active-text="EMIT ON WINDOW CLOSE" />
              <span style="margin-left:8px;color:#909399;font-size:12px">
                仅在窗口关闭时输出，需上游定义了 WATERMARK 且查询含窗口聚合
              </span>
            </el-form-item>
            <el-form-item label="AS SELECT">
              <div class="sql-editor-wrap" style="width:100%">
                <Codemirror
                  v-model="mviewAsSQL"
                  :extensions="sqlExtensions"
                  :style="{ height: '260px' }"
                />
              </div>
            </el-form-item>
          </el-form>
        </template>

        <template v-else-if="panel === 'sink' && currentSink">
          <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
            <el-tag type="warning">{{ currentSink }}</el-tag>
            <el-tag type="success">sink</el-tag>
            <el-button link type="primary" :loading="running" @click="loadSink">刷新</el-button>
            <el-button link type="danger" :disabled="running" @click="deleteCurrentSink">删除</el-button>
          </div>
          <div v-if="error" style="color:#f56c6c;margin-bottom:8px">{{ error }}</div>
          <el-tabs v-model="sinkTab">
            <el-tab-pane label="建表语句" name="ddl">
              <div class="sql-editor-wrap">
                <Codemirror
                  :model-value="sinkCreateSQL"
                  :extensions="sqlExtensions"
                  :style="{ height: '420px' }"
                  disabled
                />
              </div>
            </el-tab-pane>
            <el-tab-pane label="字段" name="columns">
              <el-table :data="schemaRows" border stripe max-height="480" size="small">
                <el-table-column prop="name" label="字段名" min-width="140" />
                <el-table-column prop="type" label="类型" min-width="160" />
                <el-table-column label="允许 NULL" width="100" align="center">
                  <template #default="{ row }">{{ row.nullable ? 'YES' : 'NO' }}</template>
                </el-table-column>
                <el-table-column prop="defaultValue" label="默认值" min-width="120" />
                <el-table-column prop="comment" label="注释" min-width="140" />
              </el-table>
            </el-tab-pane>
            <el-tab-pane label="详情" name="info">
              <el-descriptions :column="1" border size="small">
                <el-descriptions-item v-for="row in sinkInfoRows" :key="row.label" :label="row.label">
                  <pre v-if="row.pre" class="mview-pre">{{ row.value }}</pre>
                  <span v-else>{{ row.value }}</span>
                </el-descriptions-item>
              </el-descriptions>
            </el-tab-pane>
          </el-tabs>
        </template>

        <template v-else-if="panel === 'create-sink'">
          <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
            <el-tag type="success">新建 sink</el-tag>
            <el-input v-model="newSinkName" size="small" placeholder="sink 名" style="width:220px" />
            <el-button type="success" :loading="running" @click="saveSink">创建</el-button>
          </div>
          <div v-if="error" style="color:#f56c6c;margin-bottom:8px">{{ error }}</div>
          <el-form label-width="108px" size="small" class="mview-create-form">
            <el-form-item label="数据源">
              <el-radio-group v-model="rwSinkForm.sourceKind">
                <el-radio-button value="from">FROM 已有表 / mview</el-radio-button>
                <el-radio-button value="as">AS SELECT 自定义查询</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item v-if="rwSinkForm.sourceKind === 'from'" label="上游对象">
              <el-select
                v-model="rwSinkForm.fromName"
                filterable
                placeholder="选择 mview 或 table"
                style="width:280px"
              >
                <el-option
                  v-for="o in rwSinkUpstreamOptions"
                  :key="o.value"
                  :label="o.label"
                  :value="o.value"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="connector">
              <div>
                <el-select v-model="rwSinkForm.connector" style="width:240px">
                  <el-option v-for="c in rwSinkConnectors" :key="c" :label="c" :value="c" />
                </el-select>
                <div v-if="rwSinkConnectorHelp[rwSinkForm.connector]" class="ch-engine-help" style="margin-top:4px">
                  {{ rwSinkConnectorHelp[rwSinkForm.connector] }}
                </div>
              </div>
            </el-form-item>
            <el-form-item label="WITH 参数">
              <div class="mview-props-grid">
                <template v-if="rwSinkForm.connector === 'kafka'">
                  <div class="mview-prop-item">
                    <span>properties.bootstrap.server *</span>
                    <el-input v-model="rwSinkForm.kafkaBrokers" placeholder="如 127.0.0.1:9092" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>topic *</span>
                    <el-input v-model="rwSinkForm.kafkaTopic" placeholder="topic 名" clearable />
                  </div>
                </template>
                <template v-else-if="rwSinkForm.connector === 'jdbc'">
                  <div class="mview-prop-item">
                    <span>jdbc.url *</span>
                    <el-input v-model="rwSinkForm.jdbcUrl" placeholder="jdbc:mysql://host:3306/db" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>table.name *</span>
                    <el-input v-model="rwSinkForm.remoteTable" placeholder="下游表名" clearable />
                  </div>
                </template>
                <template v-else-if="rwSinkForm.connector === 'postgres'">
                  <div class="mview-prop-item">
                    <span>host *</span>
                    <el-input v-model="rwSinkForm.pgHost" placeholder="127.0.0.1" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>port</span>
                    <el-input v-model="rwSinkForm.pgPort" placeholder="5432" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>username</span>
                    <el-input v-model="rwSinkForm.pgUser" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>password</span>
                    <el-input v-model="rwSinkForm.pgPassword" type="password" show-password clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>database.name *</span>
                    <el-input v-model="rwSinkForm.pgDatabase" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>table.name *</span>
                    <el-input v-model="rwSinkForm.remoteTable" placeholder="下游表名" clearable />
                  </div>
                </template>
                <template v-else-if="rwSinkForm.connector === 'clickhouse'">
                  <div class="mview-prop-item">
                    <span>clickhouse.url *</span>
                    <el-input v-model="rwSinkForm.chUrl" placeholder="http://127.0.0.1:8123" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>clickhouse.user</span>
                    <el-input v-model="rwSinkForm.chUser" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>clickhouse.password</span>
                    <el-input v-model="rwSinkForm.chPassword" type="password" show-password clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>clickhouse.database *</span>
                    <el-input v-model="rwSinkForm.chDatabase" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>clickhouse.table *</span>
                    <el-input v-model="rwSinkForm.remoteTable" placeholder="下游表名" clearable />
                  </div>
                </template>
                <template v-else-if="rwSinkForm.connector === 'elasticsearch'">
                  <div class="mview-prop-item">
                    <span>es.url *</span>
                    <el-input v-model="rwSinkForm.esUrl" placeholder="http://127.0.0.1:9200" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>index *</span>
                    <el-input v-model="rwSinkForm.esIndex" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>username</span>
                    <el-input v-model="rwSinkForm.esUser" clearable />
                  </div>
                  <div class="mview-prop-item">
                    <span>password</span>
                    <el-input v-model="rwSinkForm.esPassword" type="password" show-password clearable />
                  </div>
                </template>
                <template v-else-if="rwSinkForm.connector === 'redis'">
                  <div class="mview-prop-item">
                    <span>redis.url *</span>
                    <el-input v-model="rwSinkForm.redisUrl" placeholder="redis://127.0.0.1:6379/" clearable />
                  </div>
                </template>
                <div class="mview-prop-item">
                  <span>type</span>
                  <el-select v-model="rwSinkForm.sinkType" clearable placeholder="默认（随上游）">
                    <el-option label="append-only" value="append-only" />
                    <el-option label="upsert" value="upsert" />
                    <el-option label="debezium" value="debezium" />
                  </el-select>
                </div>
                <div v-if="rwSinkForm.sinkType === 'upsert'" class="mview-prop-item">
                  <span>primary_key</span>
                  <el-input v-model="rwSinkForm.primaryKey" placeholder="逗号分隔，如 user_id" clearable />
                </div>
                <div v-if="rwSinkForm.sinkType === 'append-only'" class="mview-prop-item">
                  <span>force_append_only</span>
                  <el-switch v-model="rwSinkForm.forceAppendOnly" />
                </div>
              </div>
            </el-form-item>
            <el-form-item label="自定义参数">
              <div style="width:100%">
                <div v-if="rwSinkForm.customWith.length" class="mview-custom-props">
                  <div
                    v-for="(p, idx) in rwSinkForm.customWith"
                    :key="idx"
                    class="mview-custom-prop-row"
                  >
                    <el-select
                      v-model="p.key"
                      size="small"
                      filterable
                      allow-create
                      default-first-option
                      clearable
                      placeholder="选择或输入 key"
                    >
                      <el-option v-for="k in rwSinkCustomWithKeyOptions" :key="k" :label="k" :value="k" />
                    </el-select>
                    <el-input v-model="p.value" size="small" placeholder="value" clearable />
                    <el-button link type="danger" @click="removeRWSinkWith(idx)">删除</el-button>
                  </div>
                </div>
                <div class="mview-custom-add">
                  <el-button size="small" @click="addRWSinkWith">新增自定义参数</el-button>
                </div>
              </div>
            </el-form-item>
            <el-form-item v-if="rwSinkForm.sourceKind === 'as'" label="AS SELECT">
              <div class="sql-editor-wrap" style="width:100%">
                <Codemirror
                  v-model="rwSinkAsSQL"
                  :extensions="sqlExtensions"
                  :style="{ height: '240px' }"
                />
              </div>
            </el-form-item>
          </el-form>
        </template>

        <template v-else-if="panel === 'exchange' && currentExchange !== null">
          <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
            <el-tag type="warning">{{ exchangeDisplayName(currentExchange) }}</el-tag>
            <el-tag type="success">exchange</el-tag>
            <el-tag v-if="rmqExchangeInfo.type" type="info">{{ rmqExchangeInfo.type }}</el-tag>
            <el-tag type="warning">{{ formatRmqRate(rmqExchangeDisplayRate) }}</el-tag>
            <el-button link type="primary" :loading="running" @click="loadRmqExchange">刷新</el-button>
            <el-button
              v-if="canDeleteExchange(currentExchange)"
              link
              type="danger"
              :disabled="running"
              @click="deleteCurrentExchange"
            >删除</el-button>
          </div>
          <div v-if="error" style="color:#f56c6c;margin-bottom:8px">{{ error }}</div>
          <el-tabs v-model="rmqExchangeTab">
            <el-tab-pane label="消息速度" name="rates">
              <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                <el-switch v-model="rmqExchangeRateAutoRefresh" active-text="自动刷新" />
                <el-button size="small" :loading="running" @click="loadRmqExchange">刷新</el-button>
                <span style="color:#909399;font-size:13px">2s 刷新 · Management 采样 · 有流量时才会 > 0</span>
              </div>
              <div class="rmq-rate-cards">
                <div class="rmq-rate-card">
                  <div class="rmq-rate-label">Publish In</div>
                  <div class="rmq-rate-value">{{ formatRmqRate(Number(rmqExchangeInfo.publish_in_rate || 0)) }}</div>
                </div>
                <div class="rmq-rate-card">
                  <div class="rmq-rate-label">Publish Out</div>
                  <div class="rmq-rate-value">{{ formatRmqRate(Number(rmqExchangeInfo.publish_out_rate || 0)) }}</div>
                </div>
                <div class="rmq-rate-card primary">
                  <div class="rmq-rate-label">消息速度</div>
                  <div class="rmq-rate-value">{{ formatRmqRate(rmqExchangeDisplayRate) }}</div>
                </div>
              </div>
            </el-tab-pane>
            <el-tab-pane label="绑定" name="bindings">
              <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                <el-button type="primary" size="small" :disabled="running" @click="startBindFromExchange">新增绑定</el-button>
                <el-button size="small" :loading="running" @click="loadRmqExchange">刷新</el-button>
              </div>
              <div v-if="creatingBind" style="margin-bottom:12px;padding:12px;border:1px solid #ebeef5;border-radius:6px">
                <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                  <el-select v-model="bindForm.destination" filterable allow-create size="small" placeholder="目标 queue" style="width:220px">
                    <el-option v-for="q in allTableNames" :key="q" :label="q" :value="q" />
                  </el-select>
                  <el-input v-model="bindForm.routingKey" size="small" placeholder="routing key" style="width:180px" />
                  <el-button type="success" size="small" :loading="running" @click="saveBindFromExchange">绑定</el-button>
                  <el-button size="small" @click="creatingBind = false">取消</el-button>
                </div>
              </div>
              <el-table :data="rmqBindingRows" border stripe size="small" empty-text="暂无绑定">
                <el-table-column prop="destination" label="Destination" min-width="160" show-overflow-tooltip />
                <el-table-column prop="destination_type" label="Type" width="100" />
                <el-table-column prop="routing_key" label="Routing Key" min-width="140" show-overflow-tooltip />
                <el-table-column label="操作" width="90" fixed="right">
                  <template #default="{ row }">
                    <el-button link type="danger" @click="unbindRow(row)">解绑</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </el-tab-pane>
            <el-tab-pane label="发布" name="publish">
              <el-form label-width="100px" size="small" style="max-width:720px">
                <el-form-item label="Routing Key">
                  <el-input v-model="rmqPublishForm.routingKey" placeholder="routing key" clearable />
                </el-form-item>
                <el-form-item label="Content-Type">
                  <el-input v-model="rmqPublishForm.contentType" placeholder="text/plain" clearable />
                </el-form-item>
                <el-form-item label="Payload">
                  <el-input v-model="rmqPublishForm.payload" type="textarea" :rows="8" placeholder="消息内容" />
                </el-form-item>
                <el-form-item>
                  <el-button type="primary" :loading="running" @click="publishToExchange">发布</el-button>
                </el-form-item>
              </el-form>
            </el-tab-pane>
            <el-tab-pane label="详情" name="info">
              <el-descriptions :column="1" border size="small">
                <el-descriptions-item v-for="row in rmqExchangeInfoRows" :key="row.label" :label="row.label">
                  <pre v-if="row.pre" class="mview-pre">{{ row.value }}</pre>
                  <span v-else>{{ row.value }}</span>
                </el-descriptions-item>
              </el-descriptions>
            </el-tab-pane>
          </el-tabs>
        </template>

        <template v-else-if="panel === 'create-exchange'">
          <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
            <el-tag type="success">新建 exchange</el-tag>
            <el-input v-model="newExchangeName" size="small" placeholder="exchange 名" style="width:220px" />
            <el-button type="success" :loading="running" @click="saveCreateExchange">创建</el-button>
          </div>
          <div v-if="error" style="color:#f56c6c;margin-bottom:8px">{{ error }}</div>
          <el-form label-width="108px" size="small" style="max-width:520px">
            <el-form-item label="类型">
              <el-select v-model="rmqExchangeForm.type" style="width:100%">
                <el-option label="direct" value="direct" />
                <el-option label="fanout" value="fanout" />
                <el-option label="topic" value="topic" />
                <el-option label="headers" value="headers" />
              </el-select>
            </el-form-item>
            <el-form-item label="Durable">
              <el-switch v-model="rmqExchangeForm.durable" />
            </el-form-item>
            <el-form-item label="Auto Delete">
              <el-switch v-model="rmqExchangeForm.autoDelete" />
            </el-form-item>
            <el-form-item label="Internal">
              <el-switch v-model="rmqExchangeForm.internal" />
            </el-form-item>
          </el-form>
        </template>

        <template v-else-if="panel === 'create' || (panel === 'table' && currentTable)">
          <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px;flex-wrap:wrap">
            <template v-if="panel === 'create'">
              <el-tag type="success">
                {{
                  caps.objectKind === 'index'
                    ? '新建 index'
                    : caps.objectKind === 'topic'
                      ? '新建 topic'
                      : caps.objectKind === 'queue'
                        ? '新建 queue'
                        : '新建表'
                }}
              </el-tag>
              <el-input
                v-model="newTableName"
                size="small"
                :placeholder="
                  caps.objectKind === 'index'
                    ? 'index 名'
                    : caps.objectKind === 'topic'
                      ? 'topic 名'
                      : caps.objectKind === 'queue'
                        ? 'queue 名'
                        : '表名'
                "
                style="width:220px"
              />
            </template>
            <template v-else>
              <el-tag type="warning">{{ currentTable }}</el-tag>
              <el-tag type="info">
                {{
                  caps.objectKind === 'topic'
                    ? 'topic'
                    : caps.objectKind === 'queue'
                      ? 'queue'
                      : caps.objectKind === 'index'
                        ? 'mapping'
                        : '结构'
                }}
              </el-tag>
              <template v-if="caps.objectKind === 'queue'">
                <el-tag type="warning">{{ formatRmqCount(rmqQueueInfo.messages) }} msg</el-tag>
                <el-tag type="danger">unack {{ formatRmqCount(rmqQueueInfo.messages_unacked) }}</el-tag>
                <el-tag type="success">{{ formatRmqRate(rmqQueueDisplayRate) }}</el-tag>
              </template>
              <template v-else-if="caps.objectKind === 'topic'">
                <el-tag type="success">{{ formatRmqRate(Number(kafkaTopicInfo.write_rate || 0)) }}</el-tag>
              </template>
              <el-button
                link
                type="primary"
                :loading="running"
                @click="caps.objectKind === 'topic' ? loadKafkaTopic() : caps.objectKind === 'queue' ? loadRmqQueue() : loadTable()"
              >刷新</el-button>
              <el-button
                v-if="caps.createTable"
                link
                type="danger"
                :disabled="running"
                @click="deleteCurrentTable"
              >删除</el-button>
              <el-button
                v-if="caps.objectKind === 'queue'"
                link
                type="warning"
                :disabled="running"
                @click="purgeCurrentQueue"
              >清空</el-button>
            </template>
            <el-button
              v-if="showSaveSchemaButton"
              type="success"
              :loading="running"
              @click="saveSchema"
            >
              {{
                panel === 'create'
                  ? (caps.objectKind === 'index'
                    ? '创建 index'
                    : caps.objectKind === 'topic'
                      ? '创建 topic'
                      : caps.objectKind === 'queue'
                        ? '创建 queue'
                        : '创建表')
                  : '保存更改'
              }}
            </el-button>
          </div>
          <div v-if="error" style="color:#f56c6c;margin-bottom:8px">{{ error }}</div>
          <template v-if="caps.objectKind === 'queue' && panel === 'create'">
            <el-form label-width="108px" size="small" style="max-width:520px">
              <el-form-item label="Durable">
                <el-switch v-model="rmqQueueForm.durable" />
              </el-form-item>
              <el-form-item label="Auto Delete">
                <el-switch v-model="rmqQueueForm.autoDelete" />
              </el-form-item>
              <el-form-item label="Exclusive">
                <el-switch v-model="rmqQueueForm.exclusive" />
              </el-form-item>
            </el-form>
          </template>
          <template v-else-if="caps.objectKind === 'queue'">
            <el-tabs v-model="rmqQueueTab">
              <el-tab-pane label="消息速度" name="rates">
                <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                  <el-switch v-model="rmqQueueRateAutoRefresh" active-text="自动刷新" />
                  <el-button size="small" :loading="running" @click="loadRmqQueue()">刷新</el-button>
                  <span style="color:#909399;font-size:13px">2s 刷新 · Management 采样</span>
                </div>
                <div class="rmq-rate-cards" style="margin-bottom:12px">
                  <div class="rmq-rate-card primary">
                    <div class="rmq-rate-label">Messages</div>
                    <div class="rmq-rate-value">{{ formatRmqCount(rmqQueueInfo.messages) }}</div>
                    <div class="rmq-rate-sub">{{ formatRmqRate(Number(rmqQueueInfo.messages_rate || 0)) }}</div>
                  </div>
                  <div class="rmq-rate-card">
                    <div class="rmq-rate-label">Ready</div>
                    <div class="rmq-rate-value">{{ formatRmqCount(rmqQueueInfo.messages_ready) }}</div>
                    <div class="rmq-rate-sub">{{ formatRmqRate(Number(rmqQueueInfo.messages_ready_rate || 0)) }}</div>
                  </div>
                  <div class="rmq-rate-card">
                    <div class="rmq-rate-label">Unacked</div>
                    <div class="rmq-rate-value">{{ formatRmqCount(rmqQueueInfo.messages_unacked) }}</div>
                    <div class="rmq-rate-sub">{{ formatRmqRate(Number(rmqQueueInfo.messages_unacked_rate || 0)) }}</div>
                  </div>
                  <div class="rmq-rate-card">
                    <div class="rmq-rate-label">Consumers</div>
                    <div class="rmq-rate-value">{{ formatRmqCount(rmqQueueInfo.consumers) }}</div>
                  </div>
                </div>
                <div class="rmq-rate-cards">
                  <div class="rmq-rate-card">
                    <div class="rmq-rate-label">Publish</div>
                    <div class="rmq-rate-value">{{ formatRmqRate(Number(rmqQueueInfo.publish_rate || 0)) }}</div>
                  </div>
                  <div class="rmq-rate-card">
                    <div class="rmq-rate-label">Deliver / Get</div>
                    <div class="rmq-rate-value">{{ formatRmqRate(Number(rmqQueueInfo.deliver_get_rate || rmqQueueInfo.deliver_rate || 0)) }}</div>
                  </div>
                  <div class="rmq-rate-card">
                    <div class="rmq-rate-label">Ack</div>
                    <div class="rmq-rate-value">{{ formatRmqRate(Number(rmqQueueInfo.ack_rate || 0)) }}</div>
                  </div>
                </div>
              </el-tab-pane>
              <el-tab-pane label="数据" name="data">
                <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                  <el-button type="primary" size="small" :loading="rmqDataLoading" @click="loadRmqData">查询</el-button>
                  <el-button
                    type="danger"
                    size="small"
                    :loading="rmqDataLoading"
                    :disabled="!currentTable"
                    @click="consumeRmqData"
                  >消费并 ACK</el-button>
                  <span style="color:#909399;font-size:13px">查询=预览（requeue，最多 50）· 消费并 ACK=拉模式循环（每批≤1000）</span>
                </div>
                <el-table
                  :data="rmqDataRows"
                  border
                  stripe
                  size="small"
                  empty-text="暂无数据"
                  class="kafka-data-table"
                  @cell-dblclick="onRmqDataCellDblClick"
                >
                  <el-table-column prop="exchange" label="Exchange" width="140" show-overflow-tooltip />
                  <el-table-column prop="routing_key" label="Routing Key" width="140" show-overflow-tooltip />
                  <el-table-column prop="body" label="Body" min-width="280" class-name="is-dblclick-cell">
                    <template #default="{ row }">
                      <span class="kafka-data-cell">{{ row.body }}</span>
                    </template>
                  </el-table-column>
                  <el-table-column prop="content_type" label="Content-Type" width="120" show-overflow-tooltip />
                  <el-table-column prop="redelivered" label="Redelivered" width="110" />
                </el-table>
              </el-tab-pane>
              <el-tab-pane label="发布" name="publish">
                <el-form label-width="100px" size="small" style="max-width:720px">
                  <el-form-item label="说明">
                    <span style="color:#909399;font-size:13px">经 default exchange 按 queue 名作为 routing key 投递</span>
                  </el-form-item>
                  <el-form-item label="Content-Type">
                    <el-input v-model="rmqPublishForm.contentType" placeholder="text/plain" clearable />
                  </el-form-item>
                  <el-form-item label="Payload">
                    <el-input v-model="rmqPublishForm.payload" type="textarea" :rows="8" placeholder="消息内容" />
                  </el-form-item>
                  <el-form-item>
                    <el-button type="primary" :loading="running" @click="publishToQueue">发布</el-button>
                  </el-form-item>
                </el-form>
              </el-tab-pane>
              <el-tab-pane label="绑定" name="bindings">
                <el-table :data="rmqBindingRows" border stripe size="small" empty-text="暂无绑定">
                  <el-table-column prop="source" label="Source Exchange" min-width="160" show-overflow-tooltip>
                    <template #default="{ row }">{{ row.source || '(default)' }}</template>
                  </el-table-column>
                  <el-table-column prop="routing_key" label="Routing Key" min-width="140" show-overflow-tooltip />
                  <el-table-column label="操作" width="90" fixed="right">
                    <template #default="{ row }">
                      <el-button link type="danger" @click="unbindRow(row)">解绑</el-button>
                    </template>
                  </el-table-column>
                </el-table>
              </el-tab-pane>
              <el-tab-pane label="详情" name="info">
                <el-descriptions :column="1" border size="small">
                  <el-descriptions-item v-for="row in rmqQueueInfoRows" :key="row.label" :label="row.label">
                    <pre v-if="row.pre" class="mview-pre">{{ row.value }}</pre>
                    <span v-else>{{ row.value }}</span>
                  </el-descriptions-item>
                </el-descriptions>
              </el-tab-pane>
            </el-tabs>
          </template>
          <template v-else-if="caps.objectKind === 'topic' && panel === 'create'">
            <div style="margin-bottom:8px;color:#909399;font-size:13px">
              副本数不能超过 broker 数量；参数已填 Kafka 常见默认值，可按需修改。
            </div>
            <div style="margin-bottom:6px;font-weight:600">参数</div>
            <el-table :data="kafkaCommonConfigRows" border stripe size="small" table-layout="fixed">
              <el-table-column prop="name" label="Config" width="200" show-overflow-tooltip />
              <el-table-column label="Value" width="260">
                <template #default="{ row }">
                  <el-select
                    v-if="row.name === 'cleanup.policy'"
                    v-model="row.value"
                    size="small"
                    style="width:100%"
                  >
                    <el-option v-for="p in kafkaCommonPresets(row.name)" :key="p" :label="p" :value="p" />
                  </el-select>
                  <el-select
                    v-else
                    v-model="row.value"
                    size="small"
                    filterable
                    allow-create
                    default-first-option
                    clearable
                    style="width:100%"
                    :placeholder="kafkaCommonValuePlaceholder(row.name)"
                  >
                    <el-option v-for="p in kafkaCommonPresets(row.name)" :key="p" :label="p" :value="p" />
                  </el-select>
                </template>
              </el-table-column>
              <el-table-column prop="desc" label="含义" min-width="260" show-overflow-tooltip />
              <el-table-column label="操作" width="72" fixed="right">
                <template #default="{ row }">
                  <el-button
                    v-if="row.added"
                    link
                    type="danger"
                    @click="removeKafkaExtraConfig(row)"
                  >移除</el-button>
                </template>
              </el-table-column>
            </el-table>
            <div class="kafka-extra-configs">
              <div style="display:flex;gap:8px;align-items:flex-start;flex-wrap:wrap">
                <el-select
                  v-model="kafkaExtraConfigToAdd"
                  size="small"
                  filterable
                  clearable
                  placeholder="添加参数"
                  style="width:420px"
                  popper-class="kafka-config-select-dropdown"
                >
                  <el-option
                    v-for="n in kafkaCreateExtraConfigOptions"
                    :key="n"
                    :label="n"
                    :value="n"
                  >
                    <div class="kafka-config-option">
                      <div class="kafka-config-option-name">{{ n }}</div>
                      <div v-if="kafkaConfigDesc(n)" class="kafka-config-option-desc">{{ kafkaConfigDesc(n) }}</div>
                    </div>
                  </el-option>
                </el-select>
                <el-button type="primary" size="small" :disabled="!kafkaExtraConfigToAdd" @click="addKafkaExtraConfig">
                  添加
                </el-button>
              </div>
              <div v-if="kafkaExtraConfigToAdd && kafkaConfigDesc(kafkaExtraConfigToAdd)" class="kafka-config-selected-desc">
                {{ kafkaConfigDesc(kafkaExtraConfigToAdd) }}
              </div>
            </div>
          </template>
          <template v-else-if="caps.objectKind === 'topic'">
            <el-tabs v-model="kafkaTopicTab">
              <el-tab-pane label="消费组" name="groups">
                <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                  <el-button type="primary" size="small" :disabled="running" @click="startCreateGroup">新增消费组</el-button>
                  <el-button size="small" :loading="running" @click="loadTopicGroups">刷新</el-button>
                  <span style="color:#909399;font-size:13px">仅显示与当前 topic 相关的消费组</span>
                </div>
                <div v-if="creatingGroup" style="margin-bottom:12px;padding:12px;border:1px solid #ebeef5;border-radius:6px">
                  <div style="margin-bottom:8px;color:#909399;font-size:13px">
                    通过对当前 topic 各分区提交初始 offset 建立消费组。
                  </div>
                  <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                    <el-input v-model="newGroupId" size="small" placeholder="group id" style="width:220px" />
                    <el-radio-group v-model="createGroupForm.offset" size="small">
                      <el-radio-button value="earliest">earliest</el-radio-button>
                      <el-radio-button value="latest">latest</el-radio-button>
                    </el-radio-group>
                    <el-button type="success" size="small" :loading="running" @click="saveCreateGroup">创建</el-button>
                    <el-button size="small" @click="cancelCreateGroup">取消</el-button>
                  </div>
                </div>
                <el-table :data="topicGroupRows" border stripe size="small">
                  <el-table-column prop="name" label="Group ID" width="500" show-overflow-tooltip />
                  <el-table-column label="Lag" width="100">
                    <template #default="{ row }">{{ row.total_lag == null ? '-' : row.total_lag }}</template>
                  </el-table-column>
                  <el-table-column prop="state" label="State" width="110" />
                  <el-table-column prop="member_count" label="Members" width="90" />
                  <el-table-column label="操作" width="180" fixed="right">
                    <template #default="{ row }">
                      <el-button link type="primary" @click="openSetOffsets(row)">设置 offset</el-button>
                      <el-button link type="danger" @click="deleteGroupById(row.name)">删除</el-button>
                    </template>
                  </el-table-column>
                </el-table>
              </el-tab-pane>
              <el-tab-pane label="数据" name="data">
                <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                  <span>分区</span>
                  <el-select v-model="kafkaDataForm.partition" size="small" style="width:100px">
                    <el-option
                      v-for="p in kafkaDataPartitionOptions"
                      :key="p"
                      :label="String(p)"
                      :value="p"
                    />
                  </el-select>
                  <span>起始 offset</span>
                  <el-input
                    v-model="kafkaDataForm.startOffset"
                    size="small"
                    clearable
                    style="width:160px"
                    placeholder="earliest / latest / 数字"
                    @keyup.enter="loadKafkaData(true)"
                  />
                  <el-button link type="primary" size="small" @click="kafkaDataForm.startOffset = 'earliest'">earliest</el-button>
                  <el-button link type="primary" size="small" @click="kafkaDataForm.startOffset = 'latest'">latest</el-button>
                  <el-button type="primary" size="small" :loading="kafkaDataLoading" @click="loadKafkaData(true)">
                    查询
                  </el-button>
                  <el-button
                    size="small"
                    :disabled="kafkaDataLoading || !kafkaDataHasMore"
                    :loading="kafkaDataLoading"
                    @click="loadKafkaData(false)"
                  >
                    下一页
                  </el-button>
                  <span style="color:#909399;font-size:13px">按 offset 升序 · 每页 100 条</span>
                </div>
                <el-table
                  :data="kafkaDataRows"
                  border
                  stripe
                  size="small"
                  empty-text="暂无数据"
                  class="kafka-data-table"
                  @cell-dblclick="onKafkaDataCellDblClick"
                >
                  <el-table-column prop="partition" label="Partition" width="100" />
                  <el-table-column prop="offset" label="Offset" width="120" />
                  <el-table-column prop="key" label="Key" width="100" class-name="is-dblclick-cell">
                    <template #default="{ row }">
                      <span class="kafka-data-cell">{{ row.key }}</span>
                    </template>
                  </el-table-column>
                  <el-table-column prop="value" label="Value" min-width="280" class-name="is-dblclick-cell">
                    <template #default="{ row }">
                      <span class="kafka-data-cell">{{ row.value }}</span>
                    </template>
                  </el-table-column>
                  <el-table-column prop="time" label="Time" width="180" />
                </el-table>
                <div v-if="kafkaDataRows.length" style="margin-top:8px;color:#909399;font-size:13px">
                  本页 {{ kafkaDataRows.length }} 条
                  <template v-if="kafkaDataRows.length">
                    · offset {{ kafkaDataRows[0].offset }} → {{ kafkaDataRows[kafkaDataRows.length - 1].offset }}
                  </template>
                  <template v-if="kafkaDataHasMore"> · 还有更多</template>
                </div>
              </el-tab-pane>
              <el-tab-pane label="详情" name="configs">
                <div style="margin-bottom:8px;color:#909399;font-size:13px">
                  含 partitions / replication.factor；partitions 创建后只能增加。清空参数并保存表示删除覆盖值（恢复默认）。
                </div>
                <el-table :data="kafkaCommonConfigRows" border stripe size="small" table-layout="fixed">
                  <el-table-column prop="name" label="Config" width="200" show-overflow-tooltip />
                  <el-table-column label="Value" width="260">
                    <template #default="{ row }">
                      <el-select
                        v-if="row.name === 'cleanup.policy'"
                        v-model="row.value"
                        size="small"
                        style="width:100%"
                        :disabled="row.read_only || row.sensitive"
                      >
                        <el-option v-for="p in kafkaCommonPresets(row.name)" :key="p" :label="p" :value="p" />
                      </el-select>
                      <el-select
                        v-else
                        v-model="row.value"
                        size="small"
                        filterable
                        allow-create
                        default-first-option
                        clearable
                        style="width:100%"
                        :disabled="row.read_only || row.sensitive"
                        :placeholder="kafkaCommonValuePlaceholder(row.name)"
                      >
                        <el-option v-for="p in kafkaCommonPresets(row.name)" :key="p" :label="p" :value="p" />
                      </el-select>
                    </template>
                  </el-table-column>
                  <el-table-column prop="desc" label="含义" min-width="220" show-overflow-tooltip />
                  <el-table-column prop="source_name" label="Source" width="110" show-overflow-tooltip />
                  <el-table-column label="操作" width="120" fixed="right">
                    <template #default="{ row }">
                      <el-button
                        v-if="!row.read_only && !row.sensitive && row.value !== row.originValue"
                        link
                        type="primary"
                        @click="row.value = row.originValue"
                      >还原</el-button>
                      <el-button
                        v-if="row.added"
                        link
                        type="danger"
                        @click="removeKafkaExtraConfig(row)"
                      >移除</el-button>
                    </template>
                  </el-table-column>
                </el-table>
                <div class="kafka-extra-configs">
                  <div style="display:flex;gap:8px;align-items:flex-start;flex-wrap:wrap">
                    <el-select
                      v-model="kafkaExtraConfigToAdd"
                      size="small"
                      filterable
                      clearable
                      placeholder="添加参数"
                      style="width:420px"
                      popper-class="kafka-config-select-dropdown"
                    >
                      <el-option
                        v-for="n in kafkaExtraConfigOptions"
                        :key="n"
                        :label="n"
                        :value="n"
                      >
                        <div class="kafka-config-option">
                          <div class="kafka-config-option-name">{{ n }}</div>
                          <div v-if="kafkaConfigDesc(n)" class="kafka-config-option-desc">{{ kafkaConfigDesc(n) }}</div>
                        </div>
                      </el-option>
                    </el-select>
                    <el-button type="primary" size="small" :disabled="!kafkaExtraConfigToAdd" @click="addKafkaExtraConfig">
                      添加
                    </el-button>
                  </div>
                  <div v-if="kafkaExtraConfigToAdd && kafkaConfigDesc(kafkaExtraConfigToAdd)" class="kafka-config-selected-desc">
                    {{ kafkaConfigDesc(kafkaExtraConfigToAdd) }}
                  </div>
                </div>
              </el-tab-pane>
            </el-tabs>
          </template>
          <template v-else-if="caps.objectKind === 'collection'">
            <div style="margin-bottom:8px;color:#909399;font-size:13px">
              Mongo collection 无固定字段定义
            </div>
            <el-tabs v-model="mongoTab">
              <el-tab-pane label="索引" name="indexes">
                <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                  <el-button type="primary" size="small" :disabled="running" @click="addMongoIndex">
                    新增索引
                  </el-button>
                  <span style="color:#909399;font-size:13px">
                    _id_ 为系统索引不可修改；编辑后点击「保存更改」
                  </span>
                </div>
                <el-table :data="mongoIndexRows" row-key="key" border stripe max-height="560">
                  <el-table-column label="索引名" min-width="160">
                    <template #default="{ row }">
                      <el-input
                        v-model="row.name"
                        size="small"
                        :disabled="row.originName === '_id_'"
                        placeholder="索引名"
                      />
                    </template>
                  </el-table-column>
                  <el-table-column label="字段（字段名 / 排序方式）" min-width="340">
                    <template #default="{ row }">
                      <div class="mongo-keys">
                        <div v-for="(k, ki) in row.keys" :key="ki" class="mongo-key-row">
                          <el-input
                            v-model="k.field"
                            size="small"
                            placeholder="字段名，如 user.id"
                            :disabled="row.originName === '_id_'"
                          />
                          <el-select
                            v-model="k.dir"
                            size="small"
                            style="width:150px"
                            :disabled="row.originName === '_id_'"
                          >
                            <el-option label="升序 (1)" :value="1" />
                            <el-option label="降序 (-1)" :value="-1" />
                            <el-option label="text" value="text" />
                            <el-option label="hashed" value="hashed" />
                            <el-option label="2dsphere" value="2dsphere" />
                          </el-select>
                          <el-button
                            link
                            type="danger"
                            size="small"
                            :disabled="row.originName === '_id_' || row.keys.length <= 1"
                            @click="row.keys.splice(ki, 1)"
                          >移除</el-button>
                        </div>
                        <div>
                          <el-button
                            size="small"
                            :disabled="row.originName === '_id_'"
                            @click="row.keys.push({ field: '', dir: 1 })"
                          >添加字段</el-button>
                        </div>
                      </div>
                    </template>
                  </el-table-column>
                  <el-table-column label="唯一" width="80" align="center">
                    <template #default="{ row }">
                      <el-switch v-model="row.unique" :disabled="row.originName === '_id_'" />
                    </template>
                  </el-table-column>
                  <el-table-column label="稀疏" width="80" align="center">
                    <template #default="{ row }">
                      <el-switch v-model="row.sparse" :disabled="row.originName === '_id_'" />
                    </template>
                  </el-table-column>
                  <el-table-column label="TTL(秒)" width="130">
                    <template #default="{ row }">
                      <el-input-number
                        v-model="row.ttl"
                        size="small"
                        :min="0"
                        controls-position="right"
                        placeholder="不设置"
                        style="width:100%"
                        :disabled="row.originName === '_id_'"
                      />
                    </template>
                  </el-table-column>
                  <el-table-column label="操作" width="90" fixed="right">
                    <template #default="{ $index, row }">
                      <el-button
                        link
                        type="danger"
                        :disabled="row.originName === '_id_'"
                        @click="removeMongoIndex($index)"
                      >删除</el-button>
                    </template>
                  </el-table-column>
                </el-table>
              </el-tab-pane>
            </el-tabs>
          </template>
          <template v-else-if="caps.objectKind === 'index'">
            <el-tabs v-if="panel === 'table'" v-model="esIndexTab">
              <el-tab-pane label="数据" name="data">
                <div class="table-data-panel">
                  <div
                    class="sql-editor-wrap table-data-editor-wrap"
                    :style="{ height: tableDataEditorHeight + 'px' }"
                    @mousedown="onTableDataEditorMouseDown"
                  >
                    <Codemirror
                      v-model="tableDataSQL"
                      :extensions="tableDataExtensions"
                      :style="{ height: '100%' }"
                    />
                  </div>
                  <div class="table-data-toolbar">
                    <el-button type="primary" size="small" :loading="tableDataRunning" @click="runTableData">
                      {{ tableDataHasSelection ? '执行选中' : '查询数据' }}
                    </el-button>
                    <span class="table-data-hint">⌘/Ctrl + Enter 执行（有选中执行选中），⌘/Ctrl + S 保存；支持 GET /_search 查询</span>
                    <span v-if="tableDataResult?.ok" class="stmt-result-meta">
                      {{ tableDataRows.length }} 行 · {{ tableDataResult?.ms }} ms
                    </span>
                  </div>
                  <div v-if="tableDataResult && !tableDataResult.ok" class="table-data-error">
                    {{ tableDataResult.error }}
                  </div>
                  <div v-else-if="tableDataRows.length" ref="tableDataResultRef" class="table-data-result">
                    <el-table
                      :data="tableDataRows"
                      border
                      stripe
                      :height="tableDataResultTableHeight"
                      size="small"
                      class="stmt-result-table"
                      @cell-dblclick="(row: any, column: any) => tableDataResult && onStmtCellDblClick(tableDataResult, row, column)"
                    >
                      <el-table-column
                        v-for="col in tableDataColumns"
                        :key="col"
                        :prop="col"
                        :label="col"
                        min-width="120"
                      />
                    </el-table>
                  </div>
                  <div v-else-if="tableDataResult" class="stmt-result-empty">无数据</div>
                </div>
              </el-tab-pane>
              <el-tab-pane label="Mapping" name="mapping">
                <div style="margin-bottom:8px;color:#909399;font-size:13px">
                  Elasticsearch mapping：已有字段不可改类型/删除；可追加新字段。datetime 会写成 ES date，且必须指定 format。
                </div>
                <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                  <el-button type="primary" size="small" :disabled="running" @click="addEsField">
                    新增字段
                  </el-button>
                </div>
                <el-table :data="schemaRows" row-key="key" border stripe max-height="560">
                  <el-table-column label="字段名" min-width="180">
                    <template #default="{ row }">
                      <el-input
                        v-model="row.name"
                        size="small"
                        :disabled="!row.isNew"
                        placeholder="字段名，如 title"
                      />
                    </template>
                  </el-table-column>
                  <el-table-column label="类型" min-width="150">
                    <template #default="{ row }">
                      <el-select
                        v-model="row.type"
                        size="small"
                        filterable
                        allow-create
                        :disabled="!row.isNew"
                        style="width:100%"
                        @change="(v: string) => onEsFieldTypeChange(row, v)"
                      >
                        <el-option v-for="t in esFieldTypes" :key="t" :label="t" :value="t" />
                      </el-select>
                    </template>
                  </el-table-column>
                  <el-table-column label="格式" min-width="280">
                    <template #default="{ row }">
                      <el-select
                        v-if="isEsDatetimeType(row.type)"
                        v-model="row.extra"
                        size="small"
                        filterable
                        allow-create
                        clearable
                        default-first-option
                        :disabled="!row.isNew"
                        placeholder="必填，如 yyyy-MM-dd HH:mm:ss||epoch_millis"
                        style="width:100%"
                      >
                        <el-option
                          v-for="f in esDatetimeFormatPresets"
                          :key="f"
                          :label="f"
                          :value="f"
                        />
                      </el-select>
                      <span v-else style="color:#c0c4cc">—</span>
                    </template>
                  </el-table-column>
                  <el-table-column label="操作" width="90" fixed="right">
                    <template #default="{ $index, row }">
                      <el-button
                        link
                        type="danger"
                        :disabled="!row.isNew"
                        @click="schemaRows.splice($index, 1)"
                      >删除</el-button>
                    </template>
                  </el-table-column>
                </el-table>
              </el-tab-pane>
            </el-tabs>
            <template v-else>
              <div style="margin-bottom:8px;color:#909399;font-size:13px">
                Elasticsearch mapping：已有字段不可改类型/删除；可追加新字段。datetime 会写成 ES date，且必须指定 format。
              </div>
              <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                <el-button type="primary" size="small" :disabled="running" @click="addEsField">
                  新增字段
                </el-button>
              </div>
              <el-table :data="schemaRows" row-key="key" border stripe max-height="560">
                <el-table-column label="字段名" min-width="180">
                  <template #default="{ row }">
                    <el-input
                      v-model="row.name"
                      size="small"
                      :disabled="!row.isNew"
                      placeholder="字段名，如 title"
                    />
                  </template>
                </el-table-column>
                <el-table-column label="类型" min-width="150">
                  <template #default="{ row }">
                    <el-select
                      v-model="row.type"
                      size="small"
                      filterable
                      allow-create
                      :disabled="!row.isNew"
                      style="width:100%"
                      @change="(v: string) => onEsFieldTypeChange(row, v)"
                    >
                      <el-option v-for="t in esFieldTypes" :key="t" :label="t" :value="t" />
                    </el-select>
                  </template>
                </el-table-column>
                <el-table-column label="格式" min-width="280">
                  <template #default="{ row }">
                    <el-select
                      v-if="isEsDatetimeType(row.type)"
                      v-model="row.extra"
                      size="small"
                      filterable
                      allow-create
                      clearable
                      default-first-option
                      :disabled="!row.isNew"
                      placeholder="必填，如 yyyy-MM-dd HH:mm:ss||epoch_millis"
                      style="width:100%"
                    >
                      <el-option
                        v-for="f in esDatetimeFormatPresets"
                        :key="f"
                        :label="f"
                        :value="f"
                      />
                    </el-select>
                    <span v-else style="color:#c0c4cc">—</span>
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="90" fixed="right">
                  <template #default="{ $index, row }">
                    <el-button
                      link
                      type="danger"
                      :disabled="!row.isNew"
                      @click="schemaRows.splice($index, 1)"
                    >删除</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </template>
          </template>
          <template v-else>
          <div
            v-if="!canEditSchema && panel === 'table'"
            style="margin-bottom:8px;color:#909399;font-size:13px"
          >
            <template v-if="caps.indexEdit">
              {{ engine?.type === 'risingwave' ? '字段只读；可在「索引」页增删二级索引' : '字段只读；可在「索引」页编辑跳数索引' }}
            </template>
            <template v-else>
              <template v-if="caps.queries">
                该引擎结构只读，DDL 请在 queries 中执行
                <el-button link type="primary" @click="startQueryForObject">新建 query</el-button>
              </template>
              <template v-else>该引擎结构只读</template>
            </template>
          </div>
          <div
            v-else-if="panel === 'create' && (engine?.type === 'clickhouse' || engine?.type === 'doris' || engine?.type === 'risingwave')"
            style="margin-bottom:8px;color:#909399;font-size:13px"
          >
            <template v-if="engine?.type === 'clickhouse'">
              ClickHouse：PRIMARY 行 = ORDER BY；其它为跳数索引（TYPE bloom_filter/minmax/…）
            </template>
            <template v-else-if="engine?.type === 'risingwave'">
              RisingWave：PRIMARY = 主键；APPEND ONLY / WATERMARK / TTL 在「属性」页配置
            </template>
            <template v-else>
              Doris：按 DUPLICATE KEY 模型生成；确认 SQL 时可改分桶/副本等
            </template>
          </div>
          <el-tabs v-model="schemaTab">
            <el-tab-pane v-if="panel === 'table'" label="数据" name="data">
              <div class="table-data-panel">
                <div
                  class="sql-editor-wrap table-data-editor-wrap"
                  :style="{ height: tableDataEditorHeight + 'px' }"
                  @mousedown="onTableDataEditorMouseDown"
                >
                  <Codemirror
                    v-model="tableDataSQL"
                    :extensions="tableDataExtensions"
                    :style="{ height: '100%' }"
                  />
                </div>
                <div class="table-data-toolbar">
                  <el-button type="primary" size="small" :loading="tableDataRunning" @click="runTableData">
                    {{ tableDataHasSelection ? '执行选中' : '查询数据' }}
                  </el-button>
                  <span class="table-data-hint">⌘/Ctrl + Enter 执行（有选中执行选中），⌘/Ctrl + S 保存；仅支持单条查询语句</span>
                  <span v-if="tableDataResult?.ok" class="stmt-result-meta">
                    {{ tableDataRows.length }} 行 · {{ tableDataResult?.ms }} ms
                  </span>
                </div>
                <div v-if="tableDataResult && !tableDataResult.ok" class="table-data-error">
                  {{ tableDataResult.error }}
                </div>
                <div v-else-if="tableDataRows.length" ref="tableDataResultRef" class="table-data-result">
                  <el-table
                    :data="tableDataRows"
                    border
                    stripe
                    :height="tableDataResultTableHeight"
                    size="small"
                    class="stmt-result-table"
                    @cell-dblclick="(row: any, column: any) => tableDataResult && onStmtCellDblClick(tableDataResult, row, column)"
                  >
                    <el-table-column
                      v-for="col in tableDataColumns"
                      :key="col"
                      :prop="col"
                      :label="col"
                      min-width="120"
                    />
                  </el-table>
                </div>
                <div v-else-if="tableDataResult" class="stmt-result-empty">无数据</div>
              </div>
            </el-tab-pane>
            <el-tab-pane label="字段" name="columns">
              <div v-if="canEditSchema" style="margin-bottom:8px">
                <el-button type="primary" size="small" :disabled="running" @click="addColumn">新增字段</el-button>
              </div>
              <el-table
                ref="schemaTableRef"
                :data="schemaRows"
                row-key="key"
                border
                stripe
                max-height="560"
              >
                <el-table-column v-if="canEditSchema" label="" width="48" align="center" fixed>
                  <template #default>
                    <el-icon class="drag-handle" title="拖动排序"><Rank /></el-icon>
                  </template>
                </el-table-column>
                <el-table-column label="字段名" min-width="140">
                  <template #default="{ row }">
                    <el-input v-model="row.name" size="small" :disabled="!canEditSchema" />
                  </template>
                </el-table-column>
                <el-table-column label="类型" min-width="240">
                  <template #default="{ row }">
                    <div style="display:flex;gap:6px;align-items:center;width:100%">
                      <el-select
                        :model-value="getColumnBaseType(row)"
                        size="small"
                        filterable
                        allow-create
                        default-first-option
                        :disabled="!canEditSchema"
                        placeholder="选择类型"
                        style="flex:1;min-width:110px"
                        @update:model-value="(v: string) => onColumnBaseTypeChange(row, v)"
                      >
                        <el-option v-for="t in typeOptions" :key="t" :label="t" :value="t" />
                      </el-select>
                      <el-input
                        v-if="getColumnTypeParamSpec(row)"
                        :model-value="getColumnTypeParam(row)"
                        size="small"
                        :disabled="!canEditSchema"
                        :placeholder="getColumnTypeParamSpec(row)?.placeholder || '参数'"
                        style="width:100px;flex-shrink:0"
                        @update:model-value="(v: string) => onColumnTypeParamChange(row, v)"
                      />
                    </div>
                  </template>
                </el-table-column>
                <el-table-column label="允许 NULL" width="110" align="center">
                  <template #default="{ row }">
                    <el-switch v-model="row.nullable" :disabled="!canEditSchema" />
                  </template>
                </el-table-column>
                <el-table-column label="默认值" min-width="160">
                  <template #default="{ row }">
                    <el-autocomplete
                      v-model="row.defaultValue"
                      size="small"
                      clearable
                      :fetch-suggestions="queryDefaultValueSuggestions"
                      placeholder="可自填或选预设"
                      :disabled="!canEditSchema"
                      style="width:100%"
                    />
                  </template>
                </el-table-column>
                <el-table-column
                  v-if="engine?.type !== 'clickhouse' && engine?.type !== 'risingwave'"
                  label="Extra"
                  min-width="200"
                >
                  <template #default="{ row }">
                    <el-select
                      :model-value="extraSelectValue(row.extra)"
                      size="small"
                      filterable
                      allow-create
                      clearable
                      default-first-option
                      placeholder="无"
                      style="width:100%"
                      :disabled="!canEditSchema"
                      @update:model-value="(v: string | null) => onColumnExtraChange(row, v)"
                    >
                      <el-option v-for="e in extraOptions" :key="e.value || 'empty'" :label="e.label" :value="e.value" />
                    </el-select>
                  </template>
                </el-table-column>
                <el-table-column label="注释" min-width="160">
                  <template #default="{ row }">
                    <el-input v-model="row.comment" size="small" :disabled="!canEditSchema" />
                  </template>
                </el-table-column>
                <el-table-column v-if="canEditSchema" label="操作" width="90" fixed="right">
                  <template #default="{ $index }">
                    <el-button link type="danger" @click="removeColumn($index)">删除</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </el-tab-pane>
            <el-tab-pane
              v-if="caps.indexEdit"
              label="索引"
              name="indexes"
            >
              <div style="margin-bottom:8px;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
                <el-button type="primary" size="small" :disabled="running" @click="addIndex">
                  新增索引
                </el-button>
                <span v-if="engine?.type === 'doris'" style="color:#909399;font-size:13px">
                  Doris 二级索引为倒排索引（USING INVERTED）；建表时的 PRIMARY 行表示 DUPLICATE KEY
                </span>
                <span v-else-if="engine?.type === 'clickhouse'" style="color:#909399;font-size:13px">
                  PRIMARY = ORDER BY（建表用）；跳数索引可选 bloom_filter / minmax / set 等
                </span>
                <span v-else-if="engine?.type === 'risingwave'" style="color:#909399;font-size:13px">
                  主键仅在建表时指定；已有表可增删二级索引（CREATE INDEX / DROP INDEX）
                </span>
              </div>
              <el-table :data="indexRows" border stripe max-height="560">
                <el-table-column label="索引名" min-width="140">
                  <template #default="{ row }">
                    <el-input
                      v-model="row.name"
                      size="small"
                      :disabled="row.kind === 'PRIMARY'"
                      placeholder="索引名"
                    />
                  </template>
                </el-table-column>
                <el-table-column label="类型" width="150">
                  <template #default="{ row }">
                    <el-select
                      v-model="row.kind"
                      size="small"
                      style="width:100%"
                      :disabled="
                        (engine?.type === 'doris' ||
                          engine?.type === 'clickhouse' ||
                          engine?.type === 'risingwave') &&
                        row.kind === 'PRIMARY' &&
                        (panel === 'create' || !row.isNew)
                      "
                      @change="onIndexKindChange(row)"
                    >
                      <template v-if="engine?.type === 'doris'">
                        <el-option label="倒排索引" value="INDEX" />
                        <el-option v-if="panel === 'create'" label="DUPLICATE KEY" value="PRIMARY" />
                      </template>
                      <template v-else-if="engine?.type === 'clickhouse'">
                        <el-option label="跳数索引" value="INDEX" />
                        <el-option v-if="panel === 'create' || row.kind === 'PRIMARY'" label="ORDER BY" value="PRIMARY" />
                      </template>
                      <template v-else-if="engine?.type === 'risingwave'">
                        <el-option label="普通索引" value="INDEX" />
                        <el-option v-if="panel === 'create' || row.kind === 'PRIMARY'" label="主键" value="PRIMARY" />
                      </template>
                      <template v-else>
                        <el-option label="普通索引" value="INDEX" />
                        <el-option label="唯一索引" value="UNIQUE" />
                        <el-option label="主键" value="PRIMARY" />
                      </template>
                    </el-select>
                  </template>
                </el-table-column>
                <el-table-column
                  v-if="engine?.type === 'clickhouse'"
                  label="跳数类型"
                  width="140"
                >
                  <template #default="{ row }">
                    <el-select
                      v-if="row.kind === 'INDEX'"
                      v-model="row.skipType"
                      size="small"
                      style="width:100%"
                      :disabled="row.kind === 'PRIMARY'"
                    >
                      <el-option v-for="t in clickhouseSkipTypes" :key="t" :label="t" :value="t" />
                    </el-select>
                    <span v-else style="color:#909399">—</span>
                  </template>
                </el-table-column>
                <el-table-column
                  v-if="engine?.type === 'clickhouse'"
                  label="粒度"
                  width="100"
                >
                  <template #default="{ row }">
                    <el-input-number
                      v-if="row.kind === 'INDEX'"
                      v-model="row.granularity"
                      size="small"
                      :min="1"
                      :max="10000"
                      controls-position="right"
                      style="width:100%"
                    />
                    <span v-else style="color:#909399">—</span>
                  </template>
                </el-table-column>
                <el-table-column label="字段（拖动排序）" min-width="280">
                  <template #default="{ row }">
                    <div class="index-cols">
                      <div
                        :ref="(el) => bindIndexColsSortable(row, el as HTMLElement | null)"
                        class="index-cols-list"
                      >
                        <div
                          v-for="(col, ci) in row.columns"
                          :key="`${row.key}-${col}-${ci}`"
                          class="index-col-row"
                        >
                          <el-icon class="drag-handle" title="拖动排序"><Rank /></el-icon>
                          <span class="index-col-name">{{ Number(ci) + 1 }}. {{ col }}</span>
                          <el-button
                            link
                            type="danger"
                            size="small"
                            :disabled="
                              (engine?.type === 'clickhouse' || engine?.type === 'risingwave') &&
                              row.kind === 'PRIMARY' &&
                              panel === 'table'
                            "
                            @click="removeIndexColumn(row, Number(ci))"
                          >移除</el-button>
                        </div>
                      </div>
                      <el-select
                        size="small"
                        filterable
                        clearable
                        placeholder="添加字段"
                        style="width:100%;margin-top:4px"
                        :model-value="''"
                        :disabled="
                          (engine?.type === 'clickhouse' || engine?.type === 'risingwave') &&
                          row.kind === 'PRIMARY' &&
                          panel === 'table'
                        "
                        @change="(v: string) => addIndexColumn(row, v)"
                      >
                        <el-option
                          v-for="c in availableIndexColumns(row)"
                          :key="c"
                          :label="c"
                          :value="c"
                        />
                      </el-select>
                    </div>
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="90" fixed="right">
                  <template #default="{ row, $index }">
                    <el-button
                      link
                      type="danger"
                      :disabled="
                        (engine?.type === 'doris' || engine?.type === 'clickhouse') && row.kind === 'PRIMARY'
                          ? true
                          : engine?.type === 'risingwave' && row.kind === 'PRIMARY' && panel === 'table'
                      "
                      @click="removeIndex($index)"
                    >删除</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </el-tab-pane>
            <el-tab-pane
              v-if="panel === 'create' && engine?.type === 'doris'"
              label="属性"
              name="props"
            >
              <div class="doris-table-props">
                <div class="mview-props-grid">
                  <div class="mview-prop-item">
                    <span>replication_allocation</span>
                    <el-input
                      v-model="dorisTableForm.replicationAllocation"
                      size="small"
                      style="width:240px"
                      placeholder="tag.location.default: 1"
                    />
                  </div>
                  <div class="mview-prop-item">
                    <span>storage_medium</span>
                    <el-select v-model="dorisTableForm.storageMedium" size="small" style="width:120px">
                      <el-option label="hdd" value="hdd" />
                      <el-option label="ssd" value="ssd" />
                    </el-select>
                  </div>
                  <div class="mview-prop-item">
                    <span>min_load_replica_num</span>
                    <el-input-number
                      v-model="dorisTableForm.minLoadReplicaNum"
                      size="small"
                      :min="-1"
                      :max="10"
                      controls-position="right"
                    />
                  </div>
                  <div class="mview-prop-item">
                    <span>light_schema_change</span>
                    <el-switch v-model="dorisTableForm.lightSchemaChange" />
                  </div>
                  <div class="mview-prop-item">
                    <span>disable_auto_compaction</span>
                    <el-switch v-model="dorisTableForm.disableAutoCompaction" />
                  </div>
                  <div class="mview-prop-item">
                    <span>group_commit_interval_ms</span>
                    <el-input-number
                      v-model="dorisTableForm.groupCommitIntervalMs"
                      size="small"
                      :min="1"
                      :max="3600000"
                      controls-position="right"
                    />
                  </div>
                  <div class="mview-prop-item">
                    <span>group_commit_data_bytes</span>
                    <el-input-number
                      v-model="dorisTableForm.groupCommitDataBytes"
                      size="small"
                      :min="1024"
                      :max="1073741824"
                      controls-position="right"
                    />
                  </div>
                </div>
                <div style="margin-top:8px">
                  <div v-if="dorisTableForm.customProperties.length" class="mview-custom-props">
                    <div
                      v-for="(p, idx) in dorisTableForm.customProperties"
                      :key="idx"
                      class="mview-custom-prop-row"
                    >
                      <el-select
                        v-model="p.key"
                        size="small"
                        filterable
                        allow-create
                        default-first-option
                        clearable
                        placeholder="选择或输入 key"
                      >
                        <el-option
                          v-for="k in dorisTablePropertyKeyOptions"
                          :key="k"
                          :label="k"
                          :value="k"
                        />
                      </el-select>
                      <el-input v-model="p.value" size="small" placeholder="value" clearable />
                      <el-button link type="danger" @click="removeDorisTableProperty(idx)">删除</el-button>
                    </div>
                  </div>
                  <div style="margin-top:8px">
                    <el-button size="small" @click="addDorisTableProperty">新增自定义 property</el-button>
                  </div>
                </div>
              </div>
            </el-tab-pane>
            <el-tab-pane
              v-if="panel === 'create' && engine?.type === 'clickhouse'"
              label="属性"
              name="props"
            >
              <div class="doris-table-props">
                <div class="mview-props-grid">
                  <div class="mview-prop-item">
                    <span>ENGINE</span>
                    <el-select v-model="chTableForm.engine" size="small">
                      <el-option v-for="e in chTableEngineOptions" :key="e" :label="e" :value="e" />
                    </el-select>
                  </div>
                  <div v-if="chEngineHelp[chTableForm.engine]" class="ch-engine-help">
                    {{ chEngineHelp[chTableForm.engine] }}
                  </div>
                  <template v-if="chTableForm.engine === 'ReplacingMergeTree'">
                    <div class="mview-prop-item">
                      <span>ver（版本列）</span>
                      <el-select
                        v-model="chTableForm.params.ver"
                        size="small"
                        clearable
                        filterable
                        placeholder="可选，不填则保留最后写入"
                      >
                        <el-option v-for="c in columnNameOptions" :key="c" :label="c" :value="c" />
                      </el-select>
                    </div>
                  </template>
                  <template v-else-if="chTableForm.engine === 'SummingMergeTree'">
                    <div class="mview-prop-item">
                      <span>求和列 columns</span>
                      <el-select
                        v-model="chTableForm.params.sumColumns"
                        size="small"
                        multiple
                        clearable
                        filterable
                        placeholder="可选，不填则对所有非键数值列求和"
                      >
                        <el-option v-for="c in columnNameOptions" :key="c" :label="c" :value="c" />
                      </el-select>
                    </div>
                  </template>
                  <template v-else-if="chTableForm.engine === 'CollapsingMergeTree'">
                    <div class="mview-prop-item">
                      <span>sign（符号列）*</span>
                      <el-select v-model="chTableForm.params.sign" size="small" clearable filterable placeholder="必选">
                        <el-option v-for="c in columnNameOptions" :key="c" :label="c" :value="c" />
                      </el-select>
                    </div>
                  </template>
                  <template v-else-if="chTableForm.engine === 'VersionedCollapsingMergeTree'">
                    <div class="mview-prop-item">
                      <span>sign（符号列）*</span>
                      <el-select v-model="chTableForm.params.sign" size="small" clearable filterable placeholder="必选">
                        <el-option v-for="c in columnNameOptions" :key="c" :label="c" :value="c" />
                      </el-select>
                    </div>
                    <div class="mview-prop-item">
                      <span>version（版本列）*</span>
                      <el-select v-model="chTableForm.params.version" size="small" clearable filterable placeholder="必选">
                        <el-option v-for="c in columnNameOptions" :key="c" :label="c" :value="c" />
                      </el-select>
                    </div>
                  </template>
                  <template v-if="isMergeTreeEngine(chTableForm.engine)">
                    <div class="mview-prop-item">
                      <span>PARTITION BY</span>
                      <el-input
                        v-model="chTableForm.partitionBy"
                        size="small"
                        placeholder="可选，如 toYYYYMM(created_at)"
                        clearable
                      />
                    </div>
                    <div class="mview-prop-item">
                      <span>TTL</span>
                      <el-input
                        v-model="chTableForm.ttl"
                        size="small"
                        placeholder="可选，如 created_at + INTERVAL 30 DAY"
                        clearable
                      />
                    </div>
                  </template>
                  <div class="mview-prop-item">
                    <span>COMMENT</span>
                    <el-input v-model="chTableForm.comment" size="small" placeholder="可选" clearable />
                  </div>
                  <template v-if="isMergeTreeEngine(chTableForm.engine)">
                    <div class="mview-prop-item">
                      <span>index_granularity</span>
                      <el-input-number
                        v-model="chTableForm.indexGranularity"
                        size="small"
                        :min="1"
                        :max="1048576"
                        controls-position="right"
                      />
                    </div>
                    <div class="mview-prop-item">
                      <span>allow_nullable_key</span>
                      <el-switch v-model="chTableForm.allowNullableKey" />
                    </div>
                    <div class="mview-prop-item">
                      <span>ttl_only_drop_parts</span>
                      <el-switch v-model="chTableForm.ttlOnlyDropParts" />
                    </div>
                    <div class="mview-prop-item">
                      <span>storage_policy</span>
                      <el-input
                        v-model="chTableForm.storagePolicy"
                        size="small"
                        placeholder="可选，如 default"
                        clearable
                      />
                    </div>
                  </template>
                </div>
                <div v-if="isMergeTreeEngine(chTableForm.engine)" style="margin-top:8px">
                  <div v-if="chTableForm.customSettings.length" class="mview-custom-props">
                    <div
                      v-for="(p, idx) in chTableForm.customSettings"
                      :key="idx"
                      class="mview-custom-prop-row"
                    >
                      <el-select
                        v-model="p.key"
                        size="small"
                        filterable
                        allow-create
                        default-first-option
                        clearable
                        placeholder="选择或输入 key"
                      >
                        <el-option v-for="k in chCustomSettingKeyOptions" :key="k" :label="k" :value="k" />
                      </el-select>
                      <el-input v-model="p.value" size="small" placeholder="value" clearable />
                      <el-button link type="danger" @click="removeCHTableSetting(idx)">删除</el-button>
                    </div>
                  </div>
                  <div style="margin-top:8px">
                    <el-button size="small" @click="addCHTableSetting">新增自定义 setting</el-button>
                  </div>
                </div>
                <div v-else style="margin-top:8px;color:#909399;font-size:12px">
                  非 MergeTree 系引擎不支持 ORDER BY / PARTITION BY / TTL / SETTINGS，已隐藏
                </div>
              </div>
            </el-tab-pane>
            <el-tab-pane
              v-if="panel === 'create' && engine?.type === 'risingwave'"
              label="属性"
              name="props"
            >
              <div class="doris-table-props">
                <div class="mview-props-grid">
                  <div class="mview-prop-item">
                    <span>APPEND ONLY</span>
                    <el-switch v-model="rwTableForm.appendOnly" />
                  </div>
                  <div class="mview-prop-item">
                    <span>WATERMARK 时间列</span>
                    <el-select
                      v-model="rwTableForm.watermarkCol"
                      size="small"
                      clearable
                      filterable
                      placeholder="可选，选择时间列"
                    >
                      <el-option v-for="c in columnNameOptions" :key="c" :label="c" :value="c" />
                    </el-select>
                  </div>
                  <div v-if="rwTableForm.watermarkCol" class="mview-prop-item">
                    <span>WATERMARK 表达式</span>
                    <el-input
                      v-model="rwTableForm.watermarkExpr"
                      size="small"
                      :placeholder="`${rwTableForm.watermarkCol} - INTERVAL '5 SECOND'`"
                      clearable
                    />
                  </div>
                  <div class="mview-prop-item">
                    <span>ttl（WITH）</span>
                    <el-input
                      v-model="rwTableForm.ttl"
                      size="small"
                      placeholder="可选，如 7 days / 24 hours（需配合 WATERMARK）"
                      clearable
                    />
                  </div>
                  <div class="mview-prop-item">
                    <span>COMMENT</span>
                    <el-input v-model="rwTableForm.comment" size="small" placeholder="可选" clearable />
                  </div>
                </div>
                <div style="margin-top:8px">
                  <div v-if="rwTableForm.customWith.length" class="mview-custom-props">
                    <div
                      v-for="(p, idx) in rwTableForm.customWith"
                      :key="idx"
                      class="mview-custom-prop-row"
                    >
                      <el-select
                        v-model="p.key"
                        size="small"
                        filterable
                        allow-create
                        default-first-option
                        clearable
                        placeholder="选择或输入 key"
                      >
                        <el-option v-for="k in rwTableWithKeyOptions" :key="k" :label="k" :value="k" />
                      </el-select>
                      <el-input v-model="p.value" size="small" placeholder="value" clearable />
                      <el-button link type="danger" @click="removeRWTableWith(idx)">删除</el-button>
                    </div>
                  </div>
                  <div style="margin-top:8px">
                    <el-button size="small" @click="addRWTableWith">新增自定义 WITH</el-button>
                  </div>
                </div>
              </div>
            </el-tab-pane>
            <el-tab-pane v-if="panel === 'table'" label="建表语句" name="ddl">
              <div class="sql-editor-wrap">
                <Codemirror
                  :model-value="tableCreateSQL"
                  :extensions="sqlExtensions"
                  :style="{ height: '420px' }"
                  disabled
                />
              </div>
            </el-tab-pane>
          </el-tabs>
          </template>
        </template>

        <el-empty
          v-else
          :description="emptyNavHint"
        />
      </div>
    </div>

    <!-- 其他引擎：通用浏览/查询 -->
    <div v-else class="engine-layout">
      <div class="engine-tree">
        <div style="display:flex;justify-content:space-between;margin-bottom:8px">
          <strong>元数据</strong>
          <el-button link type="primary" @click="browseRoot">根目录</el-button>
        </div>
        <el-tree
          :data="treeData"
          :props="{ label: 'label', children: 'children' }"
          highlight-current
          @node-click="onNodeClick"
        />
      </div>
      <div class="engine-work">
        <el-tabs v-model="tab">
          <el-tab-pane label="查询" name="query" />
          <el-tab-pane label="变更" name="mutate" />
        </el-tabs>
        <el-input v-if="tab === 'query'" v-model="editor" type="textarea" :rows="10" />
        <el-input v-else v-model="mutateJSON" type="textarea" :rows="10" />
        <div>
          <el-button v-if="tab === 'query'" type="primary" :loading="running" @click="runQuery">执行查询</el-button>
          <el-button v-else type="danger" :loading="running" @click="runMutate">执行变更</el-button>
        </div>
        <div v-if="error" style="color:#f56c6c">{{ error }}</div>
        <pre v-if="result" class="result-box">{{ pretty(result) }}</pre>
      </div>
    </div>

    <el-dialog
      v-model="cellDialogVisible"
      :title="cellDialogTitle"
      width="720px"
      destroy-on-close
    >
      <pre class="cell-detail-box">{{ cellDialogContent }}</pre>
    </el-dialog>

    <el-dialog
      v-model="sqlDialogVisible"
      :title="confirmDialogTitle"
      width="720px"
      destroy-on-close
      :close-on-click-modal="false"
      :close-on-press-escape="!running"
      :show-close="!running"
      :before-close="beforeSQLDialogClose"
    >
      <div style="margin-bottom:8px;color:#909399;font-size:13px">{{ confirmDialogHint }}</div>
      <div class="sql-editor-wrap">
        <Codemirror
          v-model="confirmSQL"
          :extensions="confirmEditorExtensions"
          :disabled="running"
          :style="{ height: execSteps.length ? '200px' : '360px' }"
        />
      </div>
      <div v-if="execSteps.length" class="exec-progress">
        <div class="exec-progress-head">
          <el-icon v-if="running" class="is-loading"><Loading /></el-icon>
          <span v-if="running && execCanceling">正在取消…</span>
          <span v-else-if="running">
            正在执行 {{ Math.min(execDoneCount + 1, execSteps.length) }} / {{ execSteps.length }}
          </span>
          <span v-else-if="execSteps.some((s) => s.status === 'error')" style="color:#f56c6c">
            执行中断：已完成 {{ execDoneCount }} / {{ execSteps.length }}
          </span>
          <span v-else>已完成 {{ execDoneCount }} / {{ execSteps.length }}</span>
          <span class="exec-progress-time">已用时 {{ fmtDuration(execElapsedMs) }}</span>
        </div>
        <el-progress
          :percentage="Math.round((execDoneCount / execSteps.length) * 100)"
          :status="execSteps.some((s) => s.status === 'error') ? 'exception' : undefined"
          :indeterminate="running"
          :duration="2"
          :stroke-width="6"
          :show-text="false"
        />
        <el-alert
          v-if="execError"
          :title="execError"
          type="error"
          show-icon
          :closable="false"
          style="margin-top:8px"
        />
        <div v-if="running" class="exec-progress-tip">
          数据量较大时可能执行较久，无时间限制；可随时点击「取消执行」中止
        </div>
        <div v-for="(s, i) in execSteps" :key="i" class="exec-step">
          <el-icon v-if="s.status === 'running'" class="is-loading exec-step-icon"><Loading /></el-icon>
          <el-icon v-else-if="s.status === 'done'" class="exec-step-icon" style="color:#67c23a"><CircleCheck /></el-icon>
          <el-icon v-else-if="s.status === 'error'" class="exec-step-icon" style="color:#f56c6c"><CircleClose /></el-icon>
          <span v-else class="exec-step-icon exec-step-pending">·</span>
          <code class="exec-step-text" :title="s.text">{{ stepLabel(s.text) }}</code>
          <span v-if="s.ms != null" class="exec-step-ms">{{ fmtDuration(s.ms) }}</span>
        </div>
      </div>
      <template #footer>
        <el-button
          v-if="running && execSteps.length"
          type="danger"
          plain
          :loading="execCanceling"
          @click="cancelExec"
        >{{ execCanceling ? '取消中…' : '取消执行' }}</el-button>
        <el-button v-else :disabled="running" @click="sqlDialogVisible = false">取消</el-button>
        <el-button
          :type="sqlAction.startsWith('drop') || sqlAction === 'es-delete-index' || sqlAction === 'kafka-delete-group' || sqlAction === 'kafka-delete-topic' || sqlAction === 'rmq-delete-queue' || sqlAction === 'rmq-delete-exchange' || sqlAction === 'rmq-purge-queue' ? 'danger' : 'primary'"
          :loading="running"
          @click="executeConfirmSQL"
        >{{ sqlAction.startsWith('drop') || sqlAction === 'es-delete-index' || sqlAction === 'kafka-delete-group' || sqlAction === 'kafka-delete-topic' || sqlAction === 'rmq-delete-queue' || sqlAction === 'rmq-delete-exchange' || sqlAction === 'rmq-purge-queue' ? '确认删除' : '确认执行' }}</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="kafkaDataCellVisible"
      :title="kafkaDataCellTitle"
      width="720px"
      destroy-on-close
    >
      <pre class="kafka-data-cell-pre">{{ kafkaDataCellContent }}</pre>
      <template #footer>
        <el-button type="primary" @click="kafkaDataCellVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="setOffsetDialogVisible"
      :title="`设置 Offset${setOffsetGroupId ? ' · ' + setOffsetGroupId : ''}`"
      width="900px"
      destroy-on-close
      :close-on-click-modal="false"
    >
      <div style="margin-bottom:8px;color:#909399;font-size:13px">
        提交的是下一次要消费的 offset。可改「新 Offset」或「移动量」，二者联动；移动量默认 0，正数向后、负数向前。
      </div>
      <el-table :data="setOffsetRows" border stripe max-height="420" size="small">
        <el-table-column prop="topic" label="Topic" min-width="130" />
        <el-table-column prop="partition" label="Partition" width="90" />
        <el-table-column label="当前" width="110">
          <template #default="{ row }">{{ row.committed_display }}</template>
        </el-table-column>
        <el-table-column label="新 Offset" min-width="160">
          <template #default="{ row }">
            <el-input
              v-model="row.newOffset"
              size="small"
              placeholder="earliest / latest / 数字"
              @input="onSetOffsetNewChange(row)"
            />
          </template>
        </el-table-column>
        <el-table-column label="移动量" width="120">
          <template #default="{ row }">
            <el-input
              v-model="row.moveDelta"
              size="small"
              placeholder="0"
              :disabled="row.committed_offset == null"
              @input="onSetOffsetMoveChange(row)"
            />
          </template>
        </el-table-column>
        <el-table-column label="快捷" width="160">
          <template #default="{ row }">
            <el-button link type="primary" @click="applySetOffsetShortcut(row, 'earliest')">earliest</el-button>
            <el-button link type="primary" @click="applySetOffsetShortcut(row, 'latest')">latest</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="setOffsetDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="running" @click="confirmSetOffsets">确认提交</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Codemirror } from 'vue-codemirror'
import HelpDrawer from '@/components/HelpDrawer.vue'
import { getEngineHelpSections } from './help/engineHelp'

const helpVisible = ref(false)
const engineHelpSections = computed(() => getEngineHelpSections(engine.value?.type, name.value))
import { javascript } from '@codemirror/lang-javascript'
import { MySQL, PostgreSQL, sql as sqlLang } from '@codemirror/lang-sql'
import { acceptCompletion, autocompletion, completionStatus } from '@codemirror/autocomplete'
import { oneDark } from '@codemirror/theme-one-dark'
import { keymap, EditorView } from '@codemirror/view'
import { Prec } from '@codemirror/state'
import Sortable from 'sortablejs'
import { ws } from '@/ws'
import { parseJSONLossless } from '@/jsonLossless'
import { getEngineCaps, useEngines } from '@/stores/engines'
import {
  isMongoRead,
  parseMongoShell,
  splitMongoStatements,
  validateMongoShell,
  type MongoParsed,
} from '@/utils/mongoShell'
import { redisCompletionSource } from '@/utils/redisCommands'
import { formatEsDSLChecked, formatRedisChecked, formatSQLChecked, type FormatResult } from '@/utils/formatQuery'
import { formatRisingWaveSQL } from '@/utils/formatRisingWaveSql'

type ColumnDef = {
  key: string
  originName: string
  name: string
  type: string
  nullable: boolean
  defaultValue: string
  extra: string
  comment: string
  isNew?: boolean
}

type IndexKind = 'PRIMARY' | 'UNIQUE' | 'INDEX'

type IndexDef = {
  key: string
  originName: string
  name: string
  kind: IndexKind
  columns: string[]
  /** ClickHouse data skipping index type */
  skipType?: string
  /** ClickHouse INDEX GRANULARITY */
  granularity?: number
  isNew?: boolean
}

const clickhouseSkipTypes = ['bloom_filter', 'minmax', 'set', 'ngrambf_v1', 'tokenbf_v1']
const mviewBuiltInPropertyKeys = new Set([
  'replication_num',
  'storage_medium',
  'min_load_replica_num',
  'light_schema_change',
  'disable_auto_compaction',
  'group_commit_interval_ms',
  'group_commit_data_bytes',
])
const mviewPropertyKeyOptions = [
  'replication_allocation',
  'storage_format',
  'inverted_index_storage_format',
  'is_being_synced',
]

type SavedQueryItem = {
  id: number
  engine: string
  name: string
  sql: string
  updated_at: string
}

type TreeNode = {
  id: string
  label: string
  kind: string
  leaf?: boolean
  name?: string
  children?: TreeNode[]
}

const route = useRoute()
const engines = useEngines()
// 按路由实例固定引擎名（keep-alive 下每个 /engine/:name 一份实例）
const boundEngineName = String(route.params.name || '')
const name = computed(() => boundEngineName)
const engine = computed(() => engines.state.list.find((e) => e.name === name.value))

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

const caps = computed(() => getEngineCaps(engine.value?.type))
const isWorkbench = computed(() => caps.value.workbench)
const database = computed(() => String(engine.value?.info?.database || ''))
const emptyNavHint = computed(() => {
  const parts: string[] = []
  if (caps.value.exchanges) parts.push('exchanges')
  if (caps.value.objects) parts.push(caps.value.objectLabel)
  if (caps.value.mviews) parts.push('mviews')
  if (caps.value.sinks) parts.push('sinks')
  if (caps.value.queries) parts.push('queries')
  if (!parts.length) return '请从左侧选择对象'
  if (parts.length === 1) return `请选择 ${parts[0]} 下的对象`
  return `请选择 ${parts.join(' / ')}`
})

const panel = ref<'query' | 'table' | 'create' | 'mview' | 'create-mview' | 'sink' | 'create-sink' | 'exchange' | 'create-exchange' | ''>('')
/** 新建表向导里即使 schemaEdit=false（如 ClickHouse）也允许编辑字段 */
const canEditSchema = computed(
  () => caps.value.schemaEdit || panel.value === 'create',
)
/** 字段只读时仍允许保存索引变更（如 ClickHouse） */
const canSaveSchema = computed(
  () =>
    canEditSchema.value ||
    (caps.value.indexEdit && panel.value === 'table' && !!currentTable.value) ||
    (caps.value.objectKind === 'collection' && panel.value === 'table' && !!currentTable.value) ||
    (caps.value.objectKind === 'index' && panel.value === 'table' && !!currentTable.value) ||
    (caps.value.objectKind === 'topic' && panel.value === 'table' && !!currentTable.value) ||
    (caps.value.objectKind === 'queue' && panel.value === 'create'),
)
const esFieldTypes = [
  'text',
  'keyword',
  'long',
  'integer',
  'double',
  'float',
  'boolean',
  'datetime',
  'object',
  'nested',
]
const esDatetimeFormatPresets = [
  'yyyy-MM-dd HH:mm:ss||strict_date_optional_time||epoch_millis',
  'yyyy-MM-dd HH:mm:ss||epoch_millis',
  'yyyy-MM-dd\'T\'HH:mm:ss||strict_date_optional_time||epoch_millis',
  'strict_date_optional_time||epoch_millis',
  'epoch_millis',
]
const esDefaultDatetimeFormat = esDatetimeFormatPresets[0]

function isEsDatetimeType(type: string) {
  const t = String(type || '').trim().toLowerCase()
  return t === 'datetime' || t === 'date'
}

function onEsFieldTypeChange(row: ColumnDef, type: string) {
  if (isEsDatetimeType(type)) {
    if (!row.extra.trim()) row.extra = esDefaultDatetimeFormat
  } else if (row.isNew) {
    row.extra = ''
  }
}
const currentTable = ref('')
const newTableName = ref('')
const allTableNames = ref<string[]>([])
const tableKeyword = ref('')
const tablesExpanded = ref(false)
const queriesExpanded = ref(false)
const queryKeyword = ref('')
const mviewsExpanded = ref(false)
const mviewKeyword = ref('')
const allMViewNames = ref<string[]>([])
const currentMView = ref('')
const newMViewName = ref('')
const mviewAsSQL = ref('')
type MViewForm = {
  buildMode: 'IMMEDIATE' | 'DEFERRED'
  refreshMethod: 'COMPLETE' | 'AUTO'
  refreshTrigger: 'MANUAL' | 'SCHEDULE' | 'COMMIT'
  scheduleEvery: number
  scheduleUnit: 'MINUTE' | 'HOUR' | 'DAY' | 'WEEK'
  scheduleStarts: string
  distributeBy: 'RANDOM' | 'HASH'
  hashColumns: string
  bucketMode: 'fixed' | 'auto'
  buckets: number
  partitionEnabled: boolean
  partitionCol: string
  partitionTrunc: string
  replicationNum: number
  storageMedium: 'hdd' | 'ssd'
  minLoadReplicaNum: number
  lightSchemaChange: boolean
  disableAutoCompaction: boolean
  groupCommitIntervalMs: number
  groupCommitDataBytes: number
  customProperties: Array<{ key: string; value: string }>
  comment: string
}
function defaultMViewForm(): MViewForm {
  return {
    buildMode: 'IMMEDIATE',
    refreshMethod: 'COMPLETE',
    refreshTrigger: 'MANUAL',
    scheduleEvery: 1,
    scheduleUnit: 'DAY',
    scheduleStarts: '',
    distributeBy: 'RANDOM',
    hashColumns: '',
    bucketMode: 'fixed',
    buckets: 1,
    partitionEnabled: false,
    partitionCol: '',
    partitionTrunc: '',
    replicationNum: 1,
    storageMedium: 'hdd',
    minLoadReplicaNum: -1,
    lightSchemaChange: true,
    disableAutoCompaction: false,
    groupCommitIntervalMs: 10000,
    groupCommitDataBytes: 134217728,
    customProperties: [],
    comment: '',
  }
}
const mviewForm = ref<MViewForm>(defaultMViewForm())

type DorisTableForm = {
  replicationAllocation: string
  storageMedium: 'hdd' | 'ssd'
  minLoadReplicaNum: number
  lightSchemaChange: boolean
  disableAutoCompaction: boolean
  groupCommitIntervalMs: number
  groupCommitDataBytes: number
  customProperties: Array<{ key: string; value: string }>
}
function defaultDorisTableForm(): DorisTableForm {
  return {
    replicationAllocation: 'tag.location.default: 1',
    storageMedium: 'hdd',
    minLoadReplicaNum: -1,
    lightSchemaChange: true,
    disableAutoCompaction: false,
    groupCommitIntervalMs: 10000,
    groupCommitDataBytes: 134217728,
    customProperties: [],
  }
}
const dorisTableForm = ref<DorisTableForm>(defaultDorisTableForm())

// ---- ClickHouse：建表「属性」/ 物化视图表单 ----
type CHKV = { key: string; value: string }
/** 各 MergeTree 系引擎的可选参数（按引擎选择后展示对应输入项） */
type CHEngineParams = {
  ver: string
  sumColumns: string[]
  sign: string
  version: string
}
function defaultCHEngineParams(): CHEngineParams {
  return { ver: '', sumColumns: [], sign: '', version: '' }
}
type CHTableForm = {
  engine: string
  params: CHEngineParams
  partitionBy: string
  ttl: string
  indexGranularity: number
  allowNullableKey: boolean
  ttlOnlyDropParts: boolean
  storagePolicy: string
  customSettings: CHKV[]
  comment: string
}
function defaultCHTableForm(): CHTableForm {
  return {
    engine: 'MergeTree',
    params: defaultCHEngineParams(),
    partitionBy: '',
    ttl: '',
    indexGranularity: 8192,
    allowNullableKey: false,
    ttlOnlyDropParts: false,
    storagePolicy: '',
    customSettings: [],
    comment: '',
  }
}
const chTableForm = ref<CHTableForm>(defaultCHTableForm())

type CHMViewForm = {
  mode: 'to' | 'engine'
  toTable: string
  engine: string
  params: CHEngineParams
  orderBy: string
  partitionBy: string
  populate: boolean
  indexGranularity: number
  customSettings: CHKV[]
  comment: string
}
function defaultCHMViewForm(): CHMViewForm {
  return {
    mode: 'to',
    toTable: '',
    engine: 'MergeTree',
    params: defaultCHEngineParams(),
    orderBy: '',
    partitionBy: '',
    populate: false,
    indexGranularity: 8192,
    customSettings: [],
    comment: '',
  }
}
const chMViewForm = ref<CHMViewForm>(defaultCHMViewForm())

/** 引擎说明（选择引擎后展示在输入框下方） */
const chEngineHelp: Record<string, string> = {
  MergeTree: '基础引擎，无额外参数。',
  ReplacingMergeTree: '同排序键的行去重，保留版本列最大的一行；可选 ver 版本列，不填则保留最后写入的一行。',
  SummingMergeTree: '同排序键的数值列自动求和；可选指定求和列，不填则对所有非键数值列求和。',
  AggregatingMergeTree: '配合 AggregateFunction 类型做预聚合，无额外参数。',
  CollapsingMergeTree: '通过符号列 sign（+1 / -1）折叠成对的行，必须指定 sign 列。',
  VersionedCollapsingMergeTree: '带版本的折叠，必须指定 sign 列和 version 版本列。',
  Log: '无索引的小表引擎，适合临时数据，不支持 ORDER BY / PARTITION BY。',
  TinyLog: '最简单的文件型引擎，不支持并发读写优化，不支持 ORDER BY。',
  StripeLog: '适合小批量写入的文件型引擎，不支持 ORDER BY。',
  Memory: '数据只存在内存中，重启丢失，不支持 ORDER BY。',
}
const chTableEngineOptions = Object.keys(chEngineHelp)
const chMViewEngineOptions = chTableEngineOptions.filter((e) => /MergeTree$/.test(e))
/** 上方已有固定项的 SETTINGS key，自定义里不再出现 */
const chBuiltInSettingKeys = new Set([
  'index_granularity',
  'allow_nullable_key',
  'ttl_only_drop_parts',
  'storage_policy',
])
const chSettingKeyOptions = [
  'index_granularity_bytes',
  'min_bytes_for_wide_part',
  'min_rows_for_wide_part',
  'merge_with_ttl_timeout',
  'merge_max_block_size',
  'max_parts_in_total',
  'parts_to_delay_insert',
  'parts_to_throw_insert',
  'old_parts_lifetime',
  'enable_mixed_granularity_parts',
  'compress_marks',
  'compress_primary_key',
  'min_bytes_for_full_part_storage',
  'ratio_of_defaults_for_sparse_serialization',
  'disk',
]
const chCustomSettingKeyOptions = chSettingKeyOptions.filter((k) => !chBuiltInSettingKeys.has(k))

// ---- RisingWave：建表「属性」/ 物化视图 / sink ----
type RWTableForm = {
  appendOnly: boolean
  watermarkCol: string
  watermarkExpr: string
  ttl: string
  customWith: CHKV[]
  comment: string
}
function defaultRWTableForm(): RWTableForm {
  return {
    appendOnly: false,
    watermarkCol: '',
    watermarkExpr: '',
    ttl: '',
    customWith: [],
    comment: '',
  }
}
const rwTableForm = ref<RWTableForm>(defaultRWTableForm())
const rwTableBuiltInWithKeys = new Set(['ttl'])
const rwTableWithKeyOptions = ['retention_seconds', 'commit_checkpoint_interval']

type RWMViewForm = {
  emitOnWindowClose: boolean
  backgroundDDL: boolean
}
function defaultRWMViewForm(): RWMViewForm {
  return { emitOnWindowClose: false, backgroundDDL: false }
}
const rwMViewForm = ref<RWMViewForm>(defaultRWMViewForm())

type RWSinkForm = {
  sourceKind: 'from' | 'as'
  fromName: string
  connector: string
  sinkType: '' | 'append-only' | 'upsert' | 'debezium'
  primaryKey: string
  forceAppendOnly: boolean
  // kafka
  kafkaBrokers: string
  kafkaTopic: string
  // jdbc / postgres
  jdbcUrl: string
  pgHost: string
  pgPort: string
  pgUser: string
  pgPassword: string
  pgDatabase: string
  remoteTable: string
  // clickhouse
  chUrl: string
  chUser: string
  chPassword: string
  chDatabase: string
  // elasticsearch
  esUrl: string
  esIndex: string
  esUser: string
  esPassword: string
  // redis
  redisUrl: string
  customWith: CHKV[]
}
function defaultRWSinkForm(): RWSinkForm {
  return {
    sourceKind: 'from',
    fromName: '',
    connector: 'blackhole',
    sinkType: '',
    primaryKey: '',
    forceAppendOnly: false,
    kafkaBrokers: '',
    kafkaTopic: '',
    jdbcUrl: '',
    pgHost: '',
    pgPort: '5432',
    pgUser: '',
    pgPassword: '',
    pgDatabase: '',
    remoteTable: '',
    chUrl: '',
    chUser: '',
    chPassword: '',
    chDatabase: '',
    esUrl: '',
    esIndex: '',
    esUser: '',
    esPassword: '',
    redisUrl: '',
    customWith: [],
  }
}
const rwSinkForm = ref<RWSinkForm>(defaultRWSinkForm())
const rwSinkAsSQL = ref('')
const sinksExpanded = ref(false)
const sinkKeyword = ref('')
const allSinkNames = ref<string[]>([])
const currentSink = ref('')
const newSinkName = ref('')
const sinkTab = ref<'info' | 'columns' | 'ddl'>('ddl')
const sinkInfo = ref<Record<string, any>>({})
const sinkCreateSQL = ref('')

// ---- RabbitMQ exchanges / queues ----
type RmqNavItem = { key: string; name: string; display: string; message_rate: number }
const exchangesExpanded = ref(false)
const exchangeKeyword = ref('')
const allExchangeItems = ref<RmqNavItem[]>([])
const currentExchange = ref<string | null>(null)
const newExchangeName = ref('')
const rmqExchangeTab = ref<'rates' | 'bindings' | 'publish' | 'info'>('rates')
const rmqQueueTab = ref<'rates' | 'data' | 'publish' | 'bindings' | 'info'>('rates')
const rmqExchangeInfo = ref<Record<string, any>>({})
const rmqQueueInfo = ref<Record<string, any>>({})
const rmqQueueNavStats = ref<Record<string, { publish_rate: number; messages: number }>>({})
const kafkaTopicNavStats = ref<Record<string, { write_rate: number; end_offset: number }>>({})
const rmqBindingRows = ref<Array<Record<string, any>>>([])
const rmqDataRows = ref<Array<{
  exchange: string
  routing_key: string
  body: string
  content_type: string
  redelivered: string
}>>([])
const rmqDataLoading = ref(false)
const rmqConsumeLimitDefault = ref(50)
const creatingBind = ref(false)
const bindForm = ref({ destination: '', routingKey: '' })
const rmqQueueForm = ref({ durable: true, autoDelete: false, exclusive: false })
const rmqExchangeForm = ref({ type: 'direct', durable: true, autoDelete: false, internal: false })
const rmqPublishForm = ref({ routingKey: '', contentType: 'text/plain', payload: '' })
const rmqExchangeRateAutoRefresh = ref(true)
const rmqQueueRateAutoRefresh = ref(true)
let rmqExchangeRateTimer: ReturnType<typeof setInterval> | null = null
let rmqQueueRateTimer: ReturnType<typeof setInterval> | null = null
let rmqExchangeNavTimer: ReturnType<typeof setInterval> | null = null
let rmqQueueNavTimer: ReturnType<typeof setInterval> | null = null
let kafkaTopicNavTimer: ReturnType<typeof setInterval> | null = null
let rmqExchangeNavLoading = false
let rmqQueueNavLoading = false
let kafkaTopicNavLoading = false

function formatRmqRate(rate: number | null | undefined): string {
  const n = Number(rate)
  if (!Number.isFinite(n) || n <= 0) return '0.00/s'
  if (n >= 1000) return `${(n / 1000).toFixed(2)}k/s`
  return `${n.toFixed(2)}/s`
}

function formatRmqCount(v: unknown): string {
  const n = Number(v)
  if (!Number.isFinite(n)) return '0'
  return String(Math.round(n))
}

const rmqExchangeDisplayRate = computed(() => {
  const info = rmqExchangeInfo.value || {}
  const inRate = Number(info.publish_in_rate || 0)
  const outRate = Number(info.publish_out_rate || 0)
  if (inRate > 0) return inRate
  if (outRate > 0) return outRate
  return Number(info.message_rate || 0)
})

const rmqQueueDisplayRate = computed(() => {
  const info = rmqQueueInfo.value || {}
  const msgRate = Number(info.messages_rate || 0)
  if (msgRate > 0) return msgRate
  const pub = Number(info.publish_rate || 0)
  if (pub > 0) return pub
  return Number(info.message_rate || info.deliver_get_rate || info.deliver_rate || 0)
})

function exchangeDisplayName(name: string | null) {
  if (name === null) return ''
  return name === '' ? '(default)' : name
}

function canDeleteExchange(name: string | null) {
  if (name === null || name === '') return false
  return !name.startsWith('amq.')
}

function stopRmqExchangeRateTimer() {
  if (rmqExchangeRateTimer) {
    clearInterval(rmqExchangeRateTimer)
    rmqExchangeRateTimer = null
  }
}

function stopRmqQueueRateTimer() {
  if (rmqQueueRateTimer) {
    clearInterval(rmqQueueRateTimer)
    rmqQueueRateTimer = null
  }
}

function stopRmqExchangeNavTimer() {
  if (rmqExchangeNavTimer) {
    clearInterval(rmqExchangeNavTimer)
    rmqExchangeNavTimer = null
  }
}

function stopRmqQueueNavTimer() {
  if (rmqQueueNavTimer) {
    clearInterval(rmqQueueNavTimer)
    rmqQueueNavTimer = null
  }
}

function stopKafkaTopicNavTimer() {
  if (kafkaTopicNavTimer) {
    clearInterval(kafkaTopicNavTimer)
    kafkaTopicNavTimer = null
  }
}

function syncRmqExchangeNavTimer() {
  stopRmqExchangeNavTimer()
  if (!exchangesExpanded.value || !caps.value.exchanges) return
  rmqExchangeNavTimer = setInterval(() => {
    if (!running.value) void loadExchangeList()
  }, 2000)
}

function syncRmqQueueNavTimer() {
  stopRmqQueueNavTimer()
  if (!tablesExpanded.value || caps.value.objectKind !== 'queue') return
  rmqQueueNavTimer = setInterval(() => {
    if (!running.value) void loadRmqQueueList()
  }, 2000)
}

function syncKafkaTopicNavTimer() {
  stopKafkaTopicNavTimer()
  if (!tablesExpanded.value || caps.value.objectKind !== 'topic') return
  kafkaTopicNavTimer = setInterval(() => {
    if (!running.value) void loadKafkaTopicList()
  }, 2000)
}

function syncRmqExchangeRateTimer() {
  stopRmqExchangeRateTimer()
  if (
    panel.value === 'exchange' &&
    currentExchange.value !== null &&
    rmqExchangeTab.value === 'rates' &&
    rmqExchangeRateAutoRefresh.value
  ) {
    rmqExchangeRateTimer = setInterval(() => {
      if (!running.value) void loadRmqExchange({ silent: true })
    }, 2000)
  }
}

function syncRmqQueueRateTimer() {
  stopRmqQueueRateTimer()
  if (
    panel.value === 'table' &&
    caps.value.objectKind === 'queue' &&
    !!currentTable.value &&
    rmqQueueTab.value === 'rates' &&
    rmqQueueRateAutoRefresh.value
  ) {
    rmqQueueRateTimer = setInterval(() => {
      if (!running.value) void loadRmqQueue({ silent: true })
    }, 2000)
  }
}

const rmqExchangeInfoRows = computed(() => {
  const info = rmqExchangeInfo.value || {}
  const rows: Array<{ label: string; value: string; pre?: boolean }> = [
    { label: 'Name', value: exchangeDisplayName(String(info.name ?? currentExchange.value ?? '')) },
    { label: 'VHost', value: String(info.vhost ?? '/') },
    { label: 'Type', value: String(info.type ?? '-') },
    { label: 'Durable', value: String(!!info.durable) },
    { label: 'Auto Delete', value: String(!!info.auto_delete) },
    { label: 'Internal', value: String(!!info.internal) },
    { label: 'Publish In', value: formatRmqCount(info.publish_in) },
    { label: 'Publish In Rate', value: formatRmqRate(Number(info.publish_in_rate || 0)) },
    { label: 'Publish Out', value: formatRmqCount(info.publish_out) },
    { label: 'Publish Out Rate', value: formatRmqRate(Number(info.publish_out_rate || 0)) },
  ]
  if (info.arguments != null) {
    rows.push({
      label: 'Arguments',
      value: typeof info.arguments === 'string' ? info.arguments : JSON.stringify(info.arguments, null, 2),
      pre: true,
    })
  }
  return rows
})

const rmqQueueInfoRows = computed(() => {
  const info = rmqQueueInfo.value || {}
  const rows: Array<{ label: string; value: string; pre?: boolean }> = [
    { label: 'Name', value: String(info.name ?? currentTable.value ?? '') },
    { label: 'VHost', value: String(info.vhost ?? '/') },
    { label: 'Type', value: String(info.type ?? '-') },
    { label: 'State', value: String(info.state ?? '-') },
    { label: 'Durable', value: String(!!info.durable) },
    { label: 'Auto Delete', value: String(!!info.auto_delete) },
    { label: 'Exclusive', value: String(!!info.exclusive) },
    { label: 'Messages', value: `${formatRmqCount(info.messages)} (${formatRmqRate(Number(info.messages_rate || 0))})` },
    { label: 'Ready', value: `${formatRmqCount(info.messages_ready)} (${formatRmqRate(Number(info.messages_ready_rate || 0))})` },
    { label: 'Unacked', value: `${formatRmqCount(info.messages_unacked)} (${formatRmqRate(Number(info.messages_unacked_rate || 0))})` },
    { label: 'Consumers', value: formatRmqCount(info.consumers) },
    { label: 'Publish', value: `${formatRmqCount(info.publish)} (${formatRmqRate(Number(info.publish_rate || 0))})` },
    { label: 'Deliver/Get', value: `${formatRmqCount(info.deliver_get || info.deliver)} (${formatRmqRate(Number(info.deliver_get_rate || info.deliver_rate || 0))})` },
    { label: 'Ack', value: `${formatRmqCount(info.ack)} (${formatRmqRate(Number(info.ack_rate || 0))})` },
    { label: 'Node', value: String(info.node ?? '-') },
  ]
  if (info.arguments != null) {
    rows.push({
      label: 'Arguments',
      value: typeof info.arguments === 'string' ? info.arguments : JSON.stringify(info.arguments, null, 2),
      pre: true,
    })
  }
  return rows
})

// ---- Kafka topic / consumer group ----
type KafkaConfigRow = {
  name: string
  /** 界面展示/编辑值（常用参数为易读格式，如 7d / 10gb） */
  value: string
  /** 界面还原用的展示值 */
  originValue: string
  /** 服务端原始值，用于提交对比 */
  rawOrigin?: string
  read_only: boolean
  sensitive: boolean
  source_name: string
  placeholder?: string
  desc?: string
  /** 用户手动添加的参数（可从常用参数表移除） */
  added?: boolean
}
type KafkaConfigMeta = { defaultValue: string; desc: string }
/** Kafka topic 参数默认值与含义（Apache Kafka 常见默认） */
const kafkaConfigMeta: Record<string, KafkaConfigMeta> = {
  partitions: { defaultValue: '1', desc: '分区数（创建后只能增加，不能减少）' },
  'replication.factor': {
    defaultValue: '1',
    desc: '副本数（不能超过 broker 数量；创建后不可直接修改）',
  },
  'cleanup.policy': { defaultValue: 'delete', desc: '日志清理策略：delete / compact / delete,compact' },
  'compression.type': { defaultValue: 'producer', desc: '最终压缩类型：uncompressed/zstd/lz4/snappy/gzip/producer' },
  'delete.retention.ms': { defaultValue: '86400000', desc: 'compact 时删除标记（tombstone）保留时间（毫秒）' },
  'file.delete.delay.ms': { defaultValue: '60000', desc: '文件从文件系统删除前的等待时间（毫秒）' },
  'flush.messages': { defaultValue: '9223372036854775807', desc: '强制 fsync 前累积的消息数' },
  'flush.ms': { defaultValue: '9223372036854775807', desc: '强制 fsync 的时间间隔（毫秒）' },
  'follower.replication.throttled.replicas': { defaultValue: '', desc: '受限流的 follower 副本列表' },
  'index.interval.bytes': { defaultValue: '4096', desc: '新增索引项的字节间隔' },
  'leader.replication.throttled.replicas': { defaultValue: '', desc: '受限流的 leader 副本列表' },
  'local.retention.bytes': { defaultValue: '-2', desc: '开启远程存储时本地保留字节数（沿用 = 跟随 retention.bytes）' },
  'local.retention.ms': { defaultValue: '-2', desc: '开启远程存储时本地保留时间（沿用 = 跟随 retention.ms）' },
  'max.compaction.lag.ms': { defaultValue: '9223372036854775807', desc: '消息在可压缩前允许的最大延迟（毫秒）' },
  'max.message.bytes': { defaultValue: '1048588', desc: '单条消息（batch）最大字节数' },
  'message.downconversion.enable': { defaultValue: 'true', desc: '是否允许向低版本消费者降级消息格式' },
  'message.format.version': { defaultValue: '3.0-IV1', desc: '消息格式版本（通常无需改）' },
  'message.timestamp.after.max.ms': { defaultValue: '9223372036854775807', desc: '消息时间戳允许晚于 broker 时间的最大值' },
  'message.timestamp.before.max.ms': { defaultValue: '9223372036854775807', desc: '消息时间戳允许早于 broker 时间的最大值' },
  'message.timestamp.difference.max.ms': { defaultValue: '9223372036854775807', desc: '消息时间戳与 broker 时间最大差值' },
  'message.timestamp.type': { defaultValue: 'CreateTime', desc: '时间戳类型：CreateTime / LogAppendTime' },
  'min.cleanable.dirty.ratio': { defaultValue: '0.5', desc: '触发 log compaction 的脏数据比例阈值' },
  'min.compaction.lag.ms': { defaultValue: '0', desc: '消息在可压缩前必须保留的最短时间' },
  'min.insync.replicas': { defaultValue: '1', desc: 'acks=all 时写入成功所需最少 ISR 副本数' },
  preallocate: { defaultValue: 'false', desc: '是否预分配 segment 文件' },
  'remote.storage.enable': { defaultValue: 'false', desc: '是否启用分层远程存储' },
  'retention.bytes': { defaultValue: '10737418240', desc: '分区最大保留字节（不限 = 无大小上限，配合 delete 策略）' },
  'retention.ms': { defaultValue: '604800000', desc: '日志保留时间（默认 7 天；可填 7d / 1h / 不限）' },
  'segment.bytes': { defaultValue: '1073741824', desc: '单个 log segment 大小（字节，默认 1GB）' },
  'segment.index.bytes': { defaultValue: '10485760', desc: 'segment 索引文件最大大小（字节）' },
  'segment.jitter.ms': { defaultValue: '0', desc: 'segment 滚动抖动，避免同时滚动' },
  'segment.ms': { defaultValue: '604800000', desc: '强制滚动新 segment 的时间（毫秒）' },
  'unclean.leader.election.enable': { defaultValue: 'false', desc: '是否允许非 ISR 副本竞选 leader（有丢数据风险）' },
}
/** 结构参数（非 DescribeConfigs 项，创建时写入 topic，编辑时单独处理） */
const kafkaStructuralConfigNames = ['partitions', 'replication.factor'] as const
const kafkaStructuralConfigSet = new Set<string>(kafkaStructuralConfigNames)
/** 常用 topic 参数（固定展示） */
const kafkaCommonConfigNames = [
  'partitions',
  'replication.factor',
  'cleanup.policy',
  'retention.ms',
  'retention.bytes',
  'max.message.bytes',
  'min.insync.replicas',
]
const kafkaCommonConfigSet = new Set(kafkaCommonConfigNames)
/** 新建 topic 时可选添加的参数候选（无 DescribeConfigs 可用） */
const kafkaTopicConfigCatalog = Object.keys(kafkaConfigMeta).filter((n) => !kafkaStructuralConfigSet.has(n))

/** Kafka 特殊值：-1=不限，-2=沿用上级 retention */
const KAFKA_UNLIMITED_LABEL = '不限'
const KAFKA_FOLLOW_LABEL = '沿用'

function isKafkaUnlimitedToken(input: string): boolean {
  const s = String(input ?? '').trim().toLowerCase()
  return s === '-1' || s === '不限' || s === '无限' || s === 'unlimited' || s === 'inf' || s === 'infinity'
}

function isKafkaFollowToken(input: string): boolean {
  const s = String(input ?? '').trim().toLowerCase()
  return s === '-2' || s === '沿用' || s === 'follow' || s === 'inherit'
}

const kafkaCommonConfigPresets: Record<string, string[]> = {
  partitions: ['1', '3', '6', '12', '24'],
  'replication.factor': ['1', '2', '3'],
  'cleanup.policy': ['delete', 'compact', 'delete,compact'],
  'retention.ms': ['1h', '12h', '1d', '3d', '7d', '14d', '30d', '90d', KAFKA_UNLIMITED_LABEL],
  'retention.bytes': [KAFKA_UNLIMITED_LABEL, '1gb', '10gb', '50gb', '100gb', '500gb', '1tb'],
  'max.message.bytes': ['1mb', '10mb', '50mb', '100mb'],
  'min.insync.replicas': ['1', '2', '3'],
}

function kafkaCommonValuePlaceholder(name: string): string {
  if (name === 'partitions' || name === 'replication.factor' || name === 'min.insync.replicas') {
    return '正整数'
  }
  return '可选择或输入，如 7d / 10gb / 不限'
}

function kafkaConfigDesc(name: string): string {
  return kafkaConfigMeta[name]?.desc || ''
}

function kafkaConfigDefault(name: string): string {
  return kafkaConfigMeta[name]?.defaultValue ?? ''
}

function kafkaConfigDefaultDisplay(name: string): string {
  return formatKafkaConfigDisplay(name, kafkaConfigDefault(name))
}

/** 毫秒 -> 易读时长；-1→不限，-2→沿用 */
function formatDurationMs(raw: string): string {
  const s = String(raw ?? '').trim()
  if (!s) return ''
  if (s === '-1') return KAFKA_UNLIMITED_LABEL
  if (s === '-2') return KAFKA_FOLLOW_LABEL
  if (!/^-?\d+$/.test(s)) return s
  const n = Number(s)
  if (!Number.isFinite(n)) return s
  if (n < 0) return String(n)
  // 最大单位到 d，不转成 w / M
  const units: Array<[string, number]> = [
    ['d', 24 * 60 * 60 * 1000],
    ['h', 60 * 60 * 1000],
    ['m', 60 * 1000],
    ['s', 1000],
  ]
  for (const [u, size] of units) {
    if (n % size === 0 && n / size >= 1) return `${n / size}${u}`
  }
  return s
}

/** 字节 -> 易读大小；Kafka 默认 1048588 视为 1mb；-1→不限，-2→沿用 */
function formatBytes(raw: string): string {
  const s = String(raw ?? '').trim()
  if (!s) return ''
  if (s === '-1') return KAFKA_UNLIMITED_LABEL
  if (s === '-2') return KAFKA_FOLLOW_LABEL
  if (!/^-?\d+$/.test(s)) return s
  const n = Number(s)
  if (!Number.isFinite(n)) return s
  if (n < 0) return String(n)
  if (n === 1048588 || n === 1048576) return '1mb'
  const units: Array<[string, number]> = [
    ['tb', 1024 ** 4],
    ['gb', 1024 ** 3],
    ['mb', 1024 ** 2],
    ['kb', 1024],
  ]
  for (const [u, size] of units) {
    if (n % size === 0 && n / size >= 1) return `${n / size}${u}`
  }
  return s
}

function formatKafkaConfigDisplay(name: string, raw: string): string {
  const v = String(raw ?? '').trim()
  if (!v) return ''
  if (name === 'retention.ms' || name.endsWith('.ms')) return formatDurationMs(v)
  if (name === 'retention.bytes' || name === 'max.message.bytes' || name.endsWith('.bytes')) {
    return formatBytes(v)
  }
  return v
}

/** 解析易读时长为毫秒字符串；支持 7d/1h/30m/10s/1w/不限/-1/沿用/-2 */
function parseDurationMs(input: string): string | null {
  const raw = String(input ?? '').trim()
  if (!raw) return null
  if (isKafkaUnlimitedToken(raw)) return '-1'
  if (isKafkaFollowToken(raw)) return '-2'
  const s = raw.toLowerCase()
  if (/^-?\d+$/.test(s)) return s
  const m = s.match(/^(\d+(?:\.\d+)?)(ms|s|m|h|d|w)$/)
  if (!m) return null
  const n = Number(m[1])
  if (!Number.isFinite(n) || n < 0) return null
  const mult: Record<string, number> = {
    ms: 1,
    s: 1000,
    m: 60 * 1000,
    h: 60 * 60 * 1000,
    d: 24 * 60 * 60 * 1000,
    w: 7 * 24 * 60 * 60 * 1000,
  }
  return String(Math.round(n * mult[m[2]]))
}

/** 解析易读大小为字节字符串；支持 10gb/1mb/500kb/不限/-1/沿用/-2 */
function parseBytes(input: string): string | null {
  const raw = String(input ?? '').trim()
  if (!raw) return null
  if (isKafkaUnlimitedToken(raw)) return '-1'
  if (isKafkaFollowToken(raw)) return '-2'
  const s = raw.toLowerCase()
  if (/^-?\d+$/.test(s)) return s
  const m = s.match(/^(\d+(?:\.\d+)?)(b|kb|mb|gb|tb)$/)
  if (!m) return null
  const n = Number(m[1])
  if (!Number.isFinite(n) || n < 0) return null
  const mult: Record<string, number> = {
    b: 1,
    kb: 1024,
    mb: 1024 ** 2,
    gb: 1024 ** 3,
    tb: 1024 ** 4,
  }
  return String(Math.round(n * mult[m[2]]))
}

/** 将界面值规范成 Kafka 原始配置值 */
function normalizeKafkaConfigValue(name: string, display: string): string | null {
  const v = String(display ?? '').trim()
  if (!v) return null
  if (name === 'cleanup.policy') {
    const p = v.toLowerCase().replace(/\s+/g, '')
    if (p === 'delete' || p === 'compact' || p === 'delete,compact' || p === 'compact,delete') {
      return p === 'compact,delete' ? 'delete,compact' : p
    }
    return null
  }
  if (name === 'partitions' || name === 'replication.factor' || name === 'min.insync.replicas') {
    if (!/^\d+$/.test(v)) return null
    const n = Number(v)
    if (n < 1) return null
    if (name === 'partitions' && n > 1024) return null
    if (name === 'replication.factor' && n > 16) return null
    return String(n)
  }
  if (name === 'retention.ms' || name.endsWith('.ms')) return parseDurationMs(v)
  if (name === 'retention.bytes' || name === 'max.message.bytes' || name.endsWith('.bytes')) {
    return parseBytes(v)
  }
  return v
}

function topicReplicationFactorFromPartitions(parts: any[]): string {
  for (const p of parts || []) {
    const n = Array.isArray(p?.replicas) ? p.replicas.length : 0
    if (n > 0) return String(n)
  }
  return ''
}

function buildKafkaStructuralRows(opts: {
  partitions: string
  replication: string
  partitionsReadOnly?: boolean
  replicationReadOnly?: boolean
}): KafkaConfigRow[] {
  return [
    {
      name: 'partitions',
      value: opts.partitions,
      originValue: opts.partitions,
      rawOrigin: opts.partitions,
      read_only: !!opts.partitionsReadOnly,
      sensitive: false,
      source_name: 'topic',
      desc: kafkaConfigDesc('partitions'),
    },
    {
      name: 'replication.factor',
      value: opts.replication,
      originValue: opts.replication,
      rawOrigin: opts.replication,
      read_only: opts.replicationReadOnly !== false,
      sensitive: false,
      source_name: 'topic',
      desc: kafkaConfigDesc('replication.factor'),
    },
  ]
}

function kafkaCommonPresets(name: string): string[] {
  return kafkaCommonConfigPresets[name] || []
}
const kafkaTopicTab = ref<'configs' | 'groups' | 'data'>('groups')
const kafkaTopicInfo = ref<Record<string, any>>({})
const kafkaPartitionRows = ref<any[]>([])
const kafkaDataForm = ref({ partition: 0, startOffset: 'earliest' })
const kafkaDataRows = ref<Array<{
  partition: number
  offset: number
  key: string
  value: string
  time: string
}>>([])
const kafkaDataLoading = ref(false)
const kafkaDataHasMore = ref(false)
const kafkaDataNextOffset = ref<number | null>(null)
const kafkaDataPageSize = 100
const kafkaDataCellVisible = ref(false)
const kafkaDataCellTitle = ref('')
const kafkaDataCellContent = ref('')

/** Pretty-print JSON without losing integers beyond Number.MAX_SAFE_INTEGER. */
function prettyJsonPreserveInts(raw: string): string {
  const s = String(raw ?? '')
  const t = s.trim()
  if (!t) return s
  if (!(t.startsWith('{') || t.startsWith('['))) return s
  try {
    const max = BigInt(Number.MAX_SAFE_INTEGER)
    const min = BigInt(Number.MIN_SAFE_INTEGER)
    const marked = t.replace(
      /"(?:\\.|[^"\\])*"|(-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?)/g,
      (m, num?: string) => {
        if (num === undefined) return m
        if (/[.eE]/.test(num)) return m
        try {
          const bi = BigInt(num)
          if (bi > max || bi < min) return `"__I__${num}"`
        } catch {
          /* keep as-is */
        }
        return m
      },
    )
    return JSON.stringify(JSON.parse(marked), null, 2).replace(/"__I__(-?\d+)"/g, '$1')
  } catch {
    return s
  }
}

function formatKafkaDataCellText(raw: string): string {
  return prettyJsonPreserveInts(raw)
}

function openKafkaDataCell(kind: 'Key' | 'Value', raw: string) {
  kafkaDataCellTitle.value = kind
  kafkaDataCellContent.value = formatKafkaDataCellText(raw)
  kafkaDataCellVisible.value = true
}

function onKafkaDataCellDblClick(row: any, column: any) {
  const prop = String(column?.property || '')
  if (prop === 'key') openKafkaDataCell('Key', String(row?.key ?? ''))
  else if (prop === 'value') openKafkaDataCell('Value', String(row?.value ?? ''))
}

function onRmqDataCellDblClick(row: any, column: any) {
  if (String(column?.property || '') === 'body') {
    openKafkaDataCell('Value', String(row?.body ?? ''))
  }
}

const kafkaDataPartitionOptions = computed(() => {
  const fromRows = kafkaPartitionRows.value
    .map((r) => Number(r.partition))
    .filter((n) => Number.isFinite(n) && n >= 0)
  if (fromRows.length) return [...new Set(fromRows)].sort((a, b) => a - b)
  const n = Number(kafkaTopicInfo.value.partitions || 0)
  if (n > 0) return Array.from({ length: n }, (_, i) => i)
  return [0]
})
/** 服务端返回的全部配置（含未展示项，供下拉选择） */
const kafkaAllConfigRows = ref<KafkaConfigRow[]>([])
const kafkaCommonConfigRows = ref<KafkaConfigRow[]>([])
const kafkaExtraConfigToAdd = ref('')
type KafkaGroupOffsetRow = {
  topic: string
  partition: number
  committed_offset: number | null
  committed_display: string
  first_offset?: number
  last_offset?: number
  lag?: number | null
}
type KafkaGroupListRow = {
  name: string
  state: string
  member_count: number
  total_lag: number | null
  offsets: KafkaGroupOffsetRow[]
}
const topicGroupRows = ref<KafkaGroupListRow[]>([])
const currentGroup = ref('')
const newGroupId = ref('')
const creatingGroup = ref(false)
const createGroupForm = ref({ topic: '', offset: 'earliest' })
const setOffsetDialogVisible = ref(false)
const setOffsetGroupId = ref('')
const setOffsetRows = ref<Array<{
  topic: string
  partition: number
  committed_offset: number | null
  committed_display: string
  first_offset: number | null
  last_offset: number | null
  newOffset: string
  moveDelta: string
}>>([])

const rwSinkConnectorHelp: Record<string, string> = {
  blackhole: '丢弃所有输出，仅用于测试流计算链路，无额外连接参数。',
  kafka: '写入 Kafka topic，需要 properties.bootstrap.server 和 topic。',
  'postgres': '直连 PostgreSQL / RisingWave 下游表（postgres-cdc/原生连接器）。',
  jdbc: '通过 JDBC 写入 MySQL / TiDB / Postgres 等关系库。',
  clickhouse: '通过 HTTP 接口写入 ClickHouse 表。',
  elasticsearch: '写入 Elasticsearch / OpenSearch index。',
  redis: '写入 Redis。',
}
const rwSinkConnectors = Object.keys(rwSinkConnectorHelp)
const rwSinkBuiltInWithKeys = new Set([
  'connector',
  'type',
  'primary_key',
  'force_append_only',
  'properties.bootstrap.server',
  'topic',
  'jdbc.url',
  'table.name',
  'PGHOST',
  'pg.host',
  'host',
  'port',
  'username',
  'password',
  'database.name',
  'schema.name',
  'clickhouse.url',
  'clickhouse.user',
  'clickhouse.password',
  'clickhouse.database',
  'clickhouse.table',
  'es.url',
  'index',
  'redis.url',
])
const rwSinkCustomWithKeyOptions = [
  'timestamptz.handling.mode',
  'jsonb.handling.mode',
  'commit_checkpoint_interval',
  'batch.size',
  'delivery.timeout.ms',
  'properties.security.protocol',
  'properties.sasl.mechanism',
  'properties.sasl.username',
  'properties.sasl.password',
  'schema.name',
]

const mviewTab = ref<'data' | 'info' | 'columns' | 'ddl'>('ddl')
const mviewInfo = ref<Record<string, any>>({})
const mviewCreateSQL = ref('')
const savedQueries = ref<SavedQueryItem[]>([])
const currentQueryId = ref<number | null>(null)
const sql = ref('SELECT 1 LIMIT 100')
const schemaTab = ref<'data' | 'columns' | 'indexes' | 'props' | 'ddl'>('columns')
/** SQL 表：仅「字段 / 索引」tab 显示保存更改；其它引擎/新建向导保持原逻辑 */
const showSaveSchemaButton = computed(() => {
  if (panel.value !== 'create' && panel.value !== 'table') return false
  if (!canSaveSchema.value) return false
  if (panel.value === 'create') return true
  if (caps.value.objectKind === 'table' && caps.value.queryLang === 'sql') {
    return schemaTab.value === 'columns' || schemaTab.value === 'indexes'
  }
  return true
})
// 表「数据」标签：SQL 编辑 + 查询结果（与查询面板的执行状态相互独立）
const tableDataSQL = ref('')
const tableDataResult = ref<StmtResultItem | null>(null)
const tableDataRunning = ref(false)
const tableDataHasSelection = ref(false)
const tableDataEditorHeight = ref(100)
const tableDataResultRef = ref<HTMLElement | null>(null)
const tableDataResultTableHeight = ref(480)
let tableDataEditorView: EditorView | null = null
const tableDataRows = computed(() =>
  tableDataResult.value?.ok ? stmtResultRows(tableDataResult.value) : [],
)
const tableDataColumns = computed(() =>
  tableDataResult.value?.ok ? stmtResultColumns(tableDataResult.value) : [],
)

// 表「数据」结果表：贴 page-card 底边占满剩余高度
function updateTableDataResultTableHeight() {
  void nextTick(() => {
    requestAnimationFrame(() => {
      const el = tableDataResultRef.value
      if (!el) return
      const page = el.closest('.page-card') as HTMLElement | null
      const work = el.closest('.engine-work') as HTMLElement | null
      let bottom = window.innerHeight - 16
      if (page) {
        const pagePad = parseFloat(getComputedStyle(page).paddingBottom) || 0
        bottom = page.getBoundingClientRect().bottom - pagePad
      }
      if (work) {
        const workPad = parseFloat(getComputedStyle(work).paddingBottom) || 0
        bottom -= workPad
      }
      const available = Math.floor(bottom - el.getBoundingClientRect().top)
      if (available <= 0) return
      tableDataResultTableHeight.value = Math.max(160, available)
    })
  })
}
const schemaRows = ref<ColumnDef[]>([])
const originSchema = ref<ColumnDef[]>([])
const indexRows = ref<IndexDef[]>([])
const originIndexes = ref<IndexDef[]>([])
const tableCreateSQL = ref('')
const schemaTableRef = ref<any>(null)
const sqlDialogVisible = ref(false)
const confirmSQL = ref('')
type SQLAction =
  | 'create-table'
  | 'alter-table'
  | 'drop-table'
  | 'create-mview'
  | 'drop-mview'
  | 'create-sink'
  | 'drop-sink'
  | 'mongo-index'
  | 'es-create-index'
  | 'es-put-mapping'
  | 'es-delete-index'
  | 'kafka-alter-config'
  | 'kafka-create-partitions'
  | 'kafka-create-topic'
  | 'kafka-delete-topic'
  | 'kafka-delete-group'
  | 'kafka-set-offsets'
  | 'kafka-create-group'
  | 'rmq-create-queue'
  | 'rmq-delete-queue'
  | 'rmq-purge-queue'
  | 'rmq-create-exchange'
  | 'rmq-delete-exchange'
  | 'rmq-bind'
  | 'rmq-unbind'
  | 'rmq-publish'
const sqlAction = ref<SQLAction>('alter-table')
const queryEditorHeight = ref(360)
const hasSQLSelection = ref(false)
// redis / redis_cluster：必须选中命令才能执行，避免整页误跑
const requireQuerySelection = computed(() => caps.value.queryLang === 'redis')
let queryEditorView: EditorView | null = null
let runQueryHotkey: (() => void) | null = null

const isEsConfirmAction = computed(() => sqlAction.value.startsWith('es-'))
const isKafkaConfirmAction = computed(() => sqlAction.value.startsWith('kafka-'))
const isRmqConfirmAction = computed(() => sqlAction.value.startsWith('rmq-'))
const confirmDialogTitle = computed(() => {
  if (
    sqlAction.value.startsWith('drop') ||
    sqlAction.value === 'es-delete-index' ||
    sqlAction.value === 'kafka-delete-group' ||
    sqlAction.value === 'kafka-delete-topic' ||
    sqlAction.value === 'rmq-delete-queue' ||
    sqlAction.value === 'rmq-delete-exchange' ||
    sqlAction.value === 'rmq-purge-queue'
  ) {
    return '确认删除'
  }
  if (
    isEsConfirmAction.value ||
    isKafkaConfirmAction.value ||
    isRmqConfirmAction.value ||
    sqlAction.value === 'mongo-index'
  ) {
    return '确认执行'
  }
  return '确认执行 SQL'
})
const confirmDialogHint = computed(() => {
  if (sqlAction.value === 'rmq-delete-exchange') {
    return '仅删除 exchange（解绑），不会删除任何 queue'
  }
  if (sqlAction.value === 'rmq-delete-queue') {
    return '仅删除 queue，不会删除任何 exchange'
  }
  if (isEsConfirmAction.value || isKafkaConfirmAction.value || isRmqConfirmAction.value) {
    return '可直接编辑下方 JSON（mutate payload），确认后执行'
  }
  if (sqlAction.value === 'mongo-index') return '可直接编辑下方语句，确认后按语句顺序执行'
  return '可直接编辑下方 SQL，确认后按语句顺序执行'
})

function sqlDialectExt() {
  const d = caps.value.sqlDialect
  if (d === 'postgresql') return sqlLang({ dialect: PostgreSQL, upperCaseKeywords: true })
  return sqlLang({ dialect: MySQL, upperCaseKeywords: true })
}

function queryLangExt() {
  if (
    caps.value.queryLang === 'mongo-js' ||
    caps.value.queryLang === 'es-dsl' ||
    caps.value.queryLang === 'redis' ||
    caps.value.queryLang === 'kafka'
  ) {
    return javascript()
  }
  return sqlDialectExt()
}

const sqlExtensions = computed(() => [sqlDialectExt(), oneDark, EditorView.lineWrapping])
const tableDataExtensions = computed(() => [
  ...sqlExtensions.value,
  autocompletion(),
  EditorView.updateListener.of((update) => {
    tableDataEditorView = update.view
    if (update.selectionSet || update.docChanged || update.focusChanged) {
      const sel = update.state.selection.main
      tableDataHasSelection.value = sel.from !== sel.to
    }
  }),
  Prec.highest(
    keymap.of([
      {
        key: 'Tab',
        run: (view) => {
          if (completionStatus(view.state) === 'active') {
            return acceptCompletion(view)
          }
          return false
        },
      },
      {
        key: 'Mod-Enter',
        run: () => {
          void runTableData()
          return true
        },
      },
      // Mod-s 由窗口级 onGlobalSaveHotkey 统一处理，避免与全局监听重复触发
    ]),
  ),
])
const confirmEditorExtensions = computed(() => {
  if (
    isEsConfirmAction.value ||
    isKafkaConfirmAction.value ||
    isRmqConfirmAction.value ||
    sqlAction.value === 'mongo-index'
  ) {
    return [javascript(), oneDark, EditorView.lineWrapping]
  }
  return sqlExtensions.value
})

const queryEditorExtensions = computed(() => [
  queryLangExt(),
  caps.value.queryLang === 'redis'
    ? autocompletion({ override: [redisCompletionSource] })
    : autocompletion(),
  oneDark,
  EditorView.lineWrapping,
  EditorView.updateListener.of((update) => {
    queryEditorView = update.view
    if (update.selectionSet || update.docChanged || update.focusChanged) {
      const sel = update.state.selection.main
      hasSQLSelection.value = sel.from !== sel.to
    }
  }),
  Prec.highest(
    keymap.of([
      {
        key: 'Tab',
        run: (view) => {
          if (completionStatus(view.state) === 'active') {
            return acceptCompletion(view)
          }
          return false
        },
      },
      {
        key: 'Mod-Enter',
        run: () => {
          runQueryHotkey?.()
          return true
        },
      },
      // Mod-s 由窗口级 onGlobalSaveHotkey 统一处理，避免与全局监听重复触发
      {
        key: 'Shift-Alt-f',
        run: () => {
          if (canFormatQuery.value) {
            formatCurrentQuery()
            return true
          }
          return false
        },
      },
    ]),
  ),
])

const canFormatQuery = computed(() => {
  const lang = caps.value.queryLang
  return lang === 'sql' || lang === 'redis' || lang === 'es-dsl'
})
const columnNameOptions = computed(() =>
  schemaRows.value.map((c) => c.name.trim()).filter(Boolean),
)
const currentQuery = computed(
  () => savedQueries.value.find((q) => q.id === currentQueryId.value) || null,
)
const filteredQueries = computed(() => {
  const kw = queryKeyword.value.trim().toLowerCase()
  if (!kw) return savedQueries.value
  return savedQueries.value.filter((q) => q.name.toLowerCase().includes(kw))
})
let columnSortable: Sortable | null = null
const indexSortables = new Map<string, Sortable>()
const mysqlTypeOptions = [
  'bigint',
  'bigint unsigned',
  'int',
  'int unsigned',
  'mediumint',
  'smallint',
  'tinyint',
  'boolean',
  'varchar',
  'char',
  'text',
  'mediumtext',
  'longtext',
  'json',
  'decimal',
  'float',
  'double',
  'datetime',
  'timestamp',
  'timestamp(3)',
  'date',
  'time',
  'blob',
  'mediumblob',
  'longblob',
  'binary',
  'varbinary',
]
const clickhouseTypeOptions = [
  'UInt64',
  'UInt32',
  'UInt16',
  'UInt8',
  'Int64',
  'Int32',
  'Int16',
  'Int8',
  'Float64',
  'Float32',
  'String',
  'FixedString',
  'Date',
  'DateTime',
  'DateTime64',
  'UUID',
  'Bool',
  'Decimal',
  'JSON',
]
const risingwaveTypeOptions = [
  'bigint',
  'integer',
  'smallint',
  'real',
  'double precision',
  'numeric',
  'varchar',
  'boolean',
  'date',
  'time',
  'timestamp',
  'timestamptz',
  'interval',
  'jsonb',
  'bytea',
]
const typeOptions = computed(() => {
  if (engine.value?.type === 'clickhouse') return clickhouseTypeOptions
  if (engine.value?.type === 'risingwave') return risingwaveTypeOptions
  return mysqlTypeOptions
})

type TypeParamSpec = {
  defaultParam: string
  placeholder: string
  required: boolean
}

const mysqlTypeParamSpecs: Record<string, TypeParamSpec> = {
  varchar: { defaultParam: '255', placeholder: '长度', required: true },
  char: { defaultParam: '36', placeholder: '长度', required: true },
  varbinary: { defaultParam: '255', placeholder: '长度', required: true },
  binary: { defaultParam: '16', placeholder: '长度', required: true },
  decimal: { defaultParam: '18,2', placeholder: '精度,标度', required: true },
  numeric: { defaultParam: '18,2', placeholder: '精度,标度', required: true },
}

const clickhouseTypeParamSpecs: Record<string, TypeParamSpec> = {
  fixedstring: { defaultParam: '16', placeholder: '长度', required: true },
  datetime64: { defaultParam: '3', placeholder: '精度(0-9)', required: true },
  decimal: { defaultParam: '18, 2', placeholder: '精度,标度', required: true },
}

function getTypeParamSpecByBase(base: string): TypeParamSpec | null {
  const key = base.trim().toLowerCase()
  if (!key) return null
  if (engine.value?.type === 'clickhouse') {
    return clickhouseTypeParamSpecs[key] || null
  }
  if (engine.value?.type === 'risingwave') {
    return null
  }
  return mysqlTypeParamSpecs[key] || null
}

function splitColumnType(rawType: string): { base: string; param: string } {
  const raw = (rawType || '').trim()
  if (!raw) return { base: '', param: '' }

  // 已是下拉完整项（如 timestamp(3)）则不拆
  if (typeOptions.value.some((t) => t.toLowerCase() === raw.toLowerCase())) {
    return { base: raw, param: '' }
  }

  // varchar(255) / int(11) / bigint(20) unsigned
  const m = raw.match(/^([A-Za-z][A-Za-z0-9_]*)\s*\(([^)]*)\)(.*)$/)
  if (m) {
    const name = m[1]
    const param = m[2].trim()
    const suffix = m[3].replace(/\s+/g, ' ').trim()
    const baseWithSuffix = suffix ? `${name} ${suffix}` : name
    if (getTypeParamSpecByBase(name)) {
      return { base: name, param }
    }
    if (getTypeParamSpecByBase(baseWithSuffix)) {
      return { base: baseWithSuffix, param }
    }
    // MySQL/TiDB 整型显示宽度对下拉无意义，剥掉后对齐 int / bigint
    if (/^(tinyint|smallint|mediumint|int|integer|bigint)$/i.test(name)) {
      return { base: baseWithSuffix, param: '' }
    }
  }
  return { base: raw, param: '' }
}

function getColumnBaseType(row: ColumnDef): string {
  return splitColumnType(row.type).base
}

function getColumnTypeParam(row: ColumnDef): string {
  return splitColumnType(row.type).param
}

function getColumnTypeParamSpec(row: ColumnDef): TypeParamSpec | null {
  return getTypeParamSpecByBase(getColumnBaseType(row))
}

function onColumnBaseTypeChange(row: ColumnDef, newBase: string) {
  const v = (newBase || '').trim()
  if (!v) {
    row.type = ''
    return
  }
  if (/\(/.test(v)) {
    row.type = v
    return
  }
  const spec = getTypeParamSpecByBase(v)
  if (spec) {
    const prev = splitColumnType(row.type)
    const param = prev.base.toLowerCase() === v.toLowerCase() && prev.param.trim() ? prev.param.trim() : spec.defaultParam
    row.type = `${v}(${param})`
    return
  }
  row.type = v
}

function onColumnTypeParamChange(row: ColumnDef, newParam: string) {
  const base = getColumnBaseType(row)
  if (!base) return
  row.type = `${base}(${newParam})`
}
const extraOptions = [
  { label: '无', value: '' },
  { label: '自增（auto_increment）', value: 'auto_increment' },
  { label: '更新时自动刷新时间（on update CURRENT_TIMESTAMP）', value: 'on update CURRENT_TIMESTAMP' },
  { label: '更新时自动刷新时间（on update CURRENT_TIMESTAMP(3)）', value: 'on update CURRENT_TIMESTAMP(3)' },
]

/** TiDB AUTO_RANDOM 在 Extra 里是 auto_random，表结构 UI 按自增选中 */
function isTiDBAutoRandomExtra(extra: string): boolean {
  return /^auto_random\b/i.test((extra || '').trim())
}

function extraSelectValue(extra: string): string {
  if (isTiDBAutoRandomExtra(extra)) return 'auto_increment'
  return extra || ''
}

function onColumnExtraChange(row: ColumnDef, v: string | null) {
  const next = v || ''
  // 仍选「自增」时保留 auto_random，避免 MODIFY 误改成 AUTO_INCREMENT
  if (isTiDBAutoRandomExtra(row.extra) && next === 'auto_increment') return
  row.extra = next
}

/** TiDB SHOW CREATE 里 AUTO_RANDOM 只在注释中，SHOW FULL COLUMNS 的 Extra 为空 */
function parseTiDBAutoRandomColumns(createSQL: string): string[] {
  const start = createSQL.indexOf('(')
  const end = createSQL.lastIndexOf(')')
  if (start < 0 || end <= start) return []
  const body = createSQL.slice(start + 1, end)
  const re = /`([^`]+)`[^,]*?AUTO_RANDOM/gi
  const seen = new Set<string>()
  const out: string[] = []
  let m: RegExpExecArray | null
  while ((m = re.exec(body)) !== null) {
    const name = m[1]
    const key = name.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    out.push(name)
  }
  return out
}

function applyTiDBAutoRandomExtra(rows: ColumnDef[], createSQL: string): ColumnDef[] {
  const cols = parseTiDBAutoRandomColumns(createSQL)
  if (!cols.length) return rows
  const set = new Set(cols.map((c) => c.toLowerCase()))
  return rows.map((r) => {
    if (!set.has(r.name.toLowerCase())) return r
    if (isTiDBAutoRandomExtra(r.extra) || /^auto_increment\b/i.test(r.extra.trim())) return r
    return { ...r, extra: 'auto_random' }
  })
}

const defaultValueOptions = computed(() => {
  const t = engine.value?.type
  const common = [
    { label: 'NULL', value: 'NULL' },
    { label: "空字符串 ('')", value: "''" },
    { label: '2', value: '2' },
    { label: '1', value: '1' },
    { label: 'true', value: 'true' },
    { label: 'false', value: 'false' },
  ]
  if (t === 'clickhouse') {
    return [...common, { label: 'now()', value: 'now()' }, { label: 'today()', value: 'today()' }]
  }
  if (t === 'risingwave') {
    return [
      ...common,
      { label: 'CURRENT_TIMESTAMP', value: 'CURRENT_TIMESTAMP' },
      { label: 'now()', value: 'now()' },
    ]
  }
  return [
    ...common,
    { label: 'CURRENT_TIMESTAMP', value: 'CURRENT_TIMESTAMP' },
    { label: 'CURRENT_TIMESTAMP(3)', value: 'CURRENT_TIMESTAMP(3)' },
  ]
})

function queryDefaultValueSuggestions(
  queryString: string,
  cb: (items: { value: string }[]) => void,
) {
  const q = queryString.trim().toLowerCase()
  const items = defaultValueOptions.value
    .filter((opt) => {
      if (!q) return true
      return (
        opt.value.toLowerCase().includes(q) ||
        opt.label.toLowerCase().includes(q)
      )
    })
    .map((opt) => ({ value: opt.value }))
  cb(items)
}
let colSeq = 0
let indexSeq = 0

const filteredTables = computed(() => {
  const kw = tableKeyword.value.trim().toLowerCase()
  if (!kw) return allTableNames.value
  return allTableNames.value.filter((t) => t.toLowerCase().includes(kw))
})

const filteredMViews = computed(() => {
  const kw = mviewKeyword.value.trim().toLowerCase()
  if (!kw) return allMViewNames.value
  return allMViewNames.value.filter((t) => t.toLowerCase().includes(kw))
})

const filteredSinks = computed(() => {
  const kw = sinkKeyword.value.trim().toLowerCase()
  if (!kw) return allSinkNames.value
  return allSinkNames.value.filter((t) => t.toLowerCase().includes(kw))
})

const filteredExchanges = computed(() => {
  const kw = exchangeKeyword.value.trim().toLowerCase()
  if (!kw) return allExchangeItems.value
  return allExchangeItems.value.filter(
    (ex) => ex.display.toLowerCase().includes(kw) || ex.name.toLowerCase().includes(kw),
  )
})

const kafkaExtraConfigOptions = computed(() => {
  const shown = new Set(kafkaCommonConfigRows.value.map((r) => r.name))
  return kafkaAllConfigRows.value
    .map((r) => r.name)
    .filter((n) => !shown.has(n) && !kafkaCommonConfigSet.has(n) && !kafkaStructuralConfigSet.has(n))
    .sort((a, b) => a.localeCompare(b))
})

const kafkaCreateExtraConfigOptions = computed(() => {
  const shown = new Set(kafkaCommonConfigRows.value.map((r) => r.name))
  const names = kafkaAllConfigRows.value.length
    ? kafkaAllConfigRows.value.map((r) => r.name)
    : kafkaTopicConfigCatalog
  return names
    .filter((n) => !shown.has(n) && !kafkaCommonConfigSet.has(n) && !kafkaStructuralConfigSet.has(n))
    .sort((a, b) => a.localeCompare(b))
})

const rwSinkUpstreamOptions = computed(() => [
  ...allMViewNames.value.map((n) => ({ label: `mview · ${n}`, value: n })),
  ...allTableNames.value.map((n) => ({ label: `table · ${n}`, value: n })),
])

const sinkInfoRows = computed(() => {
  const info = sinkInfo.value || {}
  const order = ['name', 'id', 'connector', 'sink_type', 'created_at', 'initialized_at', 'connector_props', 'format_encode_options']
  const seen = new Set<string>()
  const rows: { label: string; value: string; pre?: boolean }[] = []
  for (const k of order) {
    if (info[k] == null || info[k] === '') continue
    seen.add(k)
    const pre = k === 'connector_props' || k === 'format_encode_options'
    rows.push({ label: k, value: String(info[k]), pre })
  }
  for (const [k, v] of Object.entries(info)) {
    if (seen.has(k) || k === 'CreateSQL' || k === 'schema' || k === 'database') continue
    if (v == null || v === '') continue
    rows.push({ label: k, value: String(v), pre: String(v).length > 80 })
  }
  return rows
})

const mviewInfoRows = computed(() => {
  const info = mviewInfo.value || {}
  const isCH = engine.value?.type === 'clickhouse'
  const isRW = engine.value?.type === 'risingwave'
  const order = isCH
    ? ['name', 'engine', 'comment', 'total_rows', 'total_bytes', 'metadata_modification_time', 'as_select']
    : isRW
      ? ['name', 'id', 'append_only', 'background_ddl', 'created_at', 'initialized_at']
      : [
        'Name',
        'Id',
        'State',
        'RefreshState',
        'RefreshInfo',
        'SyncWithBaseTables',
        'JobName',
        'SchemaChangeDetail',
        'MvPartitionInfo',
        'MvProperties',
        'QuerySql',
      ]
  const seen = new Set<string>()
  const rows: { label: string; value: string; pre?: boolean }[] = []
  for (const k of order) {
    if (info[k] == null || info[k] === '') continue
    seen.add(k)
    const pre =
      k === 'QuerySql' ||
      k === 'RefreshInfo' ||
      k === 'MvPartitionInfo' ||
      k === 'MvProperties' ||
      k === 'as_select'
    rows.push({ label: k, value: String(info[k]), pre })
  }
  for (const [k, v] of Object.entries(info)) {
    if (seen.has(k) || k === 'CreateSQL' || k === 'database') continue
    if (v == null || v === '') continue
    rows.push({ label: k, value: String(v), pre: String(v).length > 80 })
  }
  return rows
})

function defaultQueryText(objectName = ''): string {
  if (caps.value.queryLang === 'redis') {
    return 'PING'
  }
  if (caps.value.queryLang === 'kafka') {
    const topic = objectName || currentTable.value || 'demo'
    return JSON.stringify(
      {
        op: 'consume',
        topic,
        partition: 0,
        limit: 20,
      },
      null,
      2,
    )
  }
  if (caps.value.queryLang === 'mongo-js') {
    const col = objectName || currentTable.value || 'demo'
    const safe = /^[A-Za-z_][\w]*$/.test(col)
      ? `db.${col}`
      : `db.getCollection(${JSON.stringify(col)})`
    return `${safe}.find({}).limit(100)`
  }
  if (caps.value.queryLang === 'es-dsl') {
    const idx = objectName || currentTable.value || 'demo'
    return `GET /${idx}/_search\n${JSON.stringify({ query: { match_all: {} }, size: 100 }, null, 2)}`
  }
  if (caps.value.quoteStyle === 'pg') {
    const t = objectName || 'demo'
    return `SELECT * FROM ${quoteIdent('public')}.${quoteIdent(t)} LIMIT 100`
  }
  if (objectName && database.value) {
    return `SELECT * FROM ${quoteIdent(database.value)}.${quoteIdent(objectName)} LIMIT 100`
  }
  if (objectName) {
    return `SELECT * FROM ${quoteIdent(objectName)} LIMIT 100`
  }
  return 'SELECT 1 LIMIT 100'
}

function selectTable(t: string) {
  panel.value = 'table'
  currentTable.value = t
  currentMView.value = ''
  currentSink.value = ''
  currentExchange.value = null
  currentGroup.value = ''
  currentQueryId.value = null
  newTableName.value = ''
  if (caps.value.objectKind === 'collection') {
    schemaRows.value = []
    originSchema.value = []
    indexRows.value = []
    originIndexes.value = []
    error.value = ''
    mongoTab.value = 'indexes'
    loadMongoIndexes()
    return
  }
  if (caps.value.objectKind === 'index') {
    schemaRows.value = []
    originSchema.value = []
    indexRows.value = []
    originIndexes.value = []
    error.value = ''
    tableDataSQL.value = loadSavedTableDataSQL(t) || defaultQueryText(t)
    tableDataResult.value = null
    tableDataEditorHeight.value = 150
    esIndexTab.value = 'data'
    void loadEsMapping()
    return
  }
  if (caps.value.objectKind === 'topic') {
    schemaRows.value = []
    originSchema.value = []
    indexRows.value = []
    originIndexes.value = []
    error.value = ''
    kafkaTopicTab.value = 'groups'
    currentGroup.value = ''
    creatingGroup.value = false
    topicGroupRows.value = []
    resetKafkaDataState()
    void loadKafkaTopic()
    return
  }
  if (caps.value.objectKind === 'queue') {
    schemaRows.value = []
    originSchema.value = []
    indexRows.value = []
    originIndexes.value = []
    error.value = ''
    currentExchange.value = null
    stopRmqExchangeRateTimer()
    rmqQueueTab.value = 'rates'
    rmqQueueRateAutoRefresh.value = true
    rmqBindingRows.value = []
    rmqDataRows.value = []
    rmqPublishForm.value = { routingKey: '', contentType: 'text/plain', payload: '' }
    void loadRmqQueue().then(() => syncRmqQueueRateTimer())
    return
  }
  tableDataSQL.value = loadSavedTableDataSQL(t) || defaultQueryText(t)
  tableDataResult.value = null
  schemaTab.value = 'data'
  loadTable()
}

function tableDataStorageKey(table: string): string {
  return `datacenter:table-data-sql:${name.value}:${database.value || ''}:${table}`
}

function loadSavedTableDataSQL(table: string): string {
  if (!table) return ''
  try {
    return localStorage.getItem(tableDataStorageKey(table)) || ''
  } catch {
    return ''
  }
}

function saveTableDataSQL() {
  const table = panel.value === 'mview' ? currentMView.value : currentTable.value
  if (!table) return
  try {
    const key = tableDataStorageKey(table)
    if (!tableDataSQL.value.trim()) {
      localStorage.removeItem(key)
      ElMessage.success('已清空保存的 SQL，下次将使用默认语句')
      return
    }
    localStorage.setItem(key, tableDataSQL.value)
    ElMessage.success('已保存')
  } catch (e: any) {
    ElMessage.error(`保存失败: ${e?.message || String(e)}`)
  }
}

// 有选中执行选中，否则执行全部（与查询面板一致）
function getTableDataRunnableSQL(): string {
  const view = tableDataEditorView
  if (view && view.dom.isConnected) {
    const sel = view.state.selection.main
    if (sel.from !== sel.to) {
      return view.state.doc.sliceString(sel.from, sel.to)
    }
  }
  return tableDataSQL.value
}

async function runTableData() {
  if (tableDataRunning.value) return
  const text = getTableDataRunnableSQL().trim()
  if (!text) {
    ElMessage.warning(caps.value.queryLang === 'es-dsl' ? '请输入查询语句' : '请输入 SQL 语句')
    return
  }
  if (caps.value.queryLang === 'es-dsl') {
    let req: { action: 'query' | 'mutate'; payload: Record<string, unknown> }
    try {
      req = esRequestFromDevTools(text)
    } catch (e: any) {
      ElMessage.warning(e?.message || String(e))
      return
    }
    if (req.action !== 'query') {
      ElMessage.warning('数据页仅支持查询语句（GET / POST _search）')
      return
    }
    tableDataRunning.value = true
    const t0 = performance.now()
    try {
      const data = await ws.request('query', {
        engine: name.value,
        payload: req.payload,
      })
      tableDataResult.value = {
        index: 1,
        sql: text,
        ok: true,
        ms: Math.round(performance.now() - t0),
        data,
      }
    } catch (e: any) {
      tableDataResult.value = {
        index: 1,
        sql: text,
        ok: false,
        ms: Math.round(performance.now() - t0),
        error: e?.message || String(e),
      }
    } finally {
      tableDataRunning.value = false
    }
    return
  }
  const stmts = splitSQL(text)
  if (stmts.length !== 1) {
    ElMessage.warning('数据页一次只能执行一条查询语句')
    return
  }
  const stmt = stmts[0]
  if (!isReadSQL(stmt)) {
    ElMessage.warning('数据页仅支持查询语句（SELECT / WITH / SHOW / DESC / EXPLAIN）')
    return
  }
  const invalid = validateRunnableSQL(stmt)
  if (invalid) {
    ElMessage.warning(invalid)
    return
  }
  tableDataRunning.value = true
  const t0 = performance.now()
  try {
    const data = await ws.request('query', {
      engine: name.value,
      payload: { sql: stmt, limit: 1000 },
    })
    tableDataResult.value = {
      index: 1,
      sql: stmt,
      ok: true,
      ms: Math.round(performance.now() - t0),
      data,
    }
  } catch (e: any) {
    tableDataResult.value = {
      index: 1,
      sql: stmt,
      ok: false,
      ms: Math.round(performance.now() - t0),
      error: e?.message || String(e),
    }
  } finally {
    tableDataRunning.value = false
  }
}

// ---- Mongo collection 索引（与 TiDB 索引页一致：行内编辑 → 保存更改） ----
interface MongoIndexKey { field: string; dir: number | string }
interface MongoIndexRow {
  key: string
  /** 服务端现有索引名；新增行为空 */
  originName: string
  name: string
  keys: MongoIndexKey[]
  unique: boolean
  sparse: boolean
  ttl: number | undefined
  isNew?: boolean
}
const mongoTab = ref('indexes')
const esIndexTab = ref<'data' | 'mapping'>('data')
const mongoIndexRows = ref<MongoIndexRow[]>([])
const mongoOriginIndexes = ref<MongoIndexRow[]>([])
// ---- Elasticsearch mapping ----
function addEsField() {
  colSeq += 1
  schemaRows.value.push({
    key: `new-${colSeq}`,
    originName: '',
    name: '',
    type: 'keyword',
    nullable: true,
    defaultValue: '',
    extra: '',
    comment: '',
    isNew: true,
  })
}

function buildEsProperties(rows: ColumnDef[]): Record<string, Record<string, string>> {
  const props: Record<string, Record<string, string>> = {}
  for (const row of rows) {
    const name = row.name.trim()
    const type = row.type.trim()
    if (!name || !type) continue
    if (isEsDatetimeType(type)) {
      const format = row.extra.trim()
      props[name] = format ? { type: 'date', format } : { type: 'date' }
    } else {
      props[name] = { type }
    }
  }
  return props
}

function parseEsMappingProperties(meta: any, indexName: string): ColumnDef[] {
  const root = meta?.[indexName] || meta?.[Object.keys(meta || {})[0]] || meta
  const properties =
    root?.mappings?.properties ||
    root?.properties ||
    {}
  const rows: ColumnDef[] = []
  let i = 0
  for (const [fname, def] of Object.entries(properties as Record<string, any>)) {
    i += 1
    let typ =
      def && typeof def === 'object'
        ? String(def.type || (def.properties ? 'object' : 'keyword'))
        : 'keyword'
    let extra = ''
    if (typ === 'date') {
      typ = 'datetime'
      extra = String((def as any)?.format || '')
    }
    rows.push({
      key: `es-${i}-${fname}`,
      originName: fname,
      name: fname,
      type: typ,
      nullable: true,
      defaultValue: '',
      extra,
      comment: '',
      isNew: false,
    })
  }
  return rows
}

async function loadEsMapping() {
  const idx = currentTable.value
  if (!idx) return
  running.value = true
  error.value = ''
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: { index: idx },
    })
    if (currentTable.value !== idx) return
    const node = (data?.nodes || []).find((n: any) => n.kind === 'mapping') || (data?.nodes || [])[0]
    const rows = parseEsMappingProperties(node?.meta || {}, idx)
    schemaRows.value = rows
    originSchema.value = rows.map((r) => ({ ...r }))
  } catch (e: any) {
    schemaRows.value = []
    originSchema.value = []
    error.value = e.message
  } finally {
    running.value = false
  }
}

/** 与 TiDB 一致：先生成 mutate JSON，在确认框中可编辑后执行 */
function saveEsMapping(opts?: { quiet?: boolean }) {
  error.value = ''
  if (panel.value === 'create') {
    const iname = newTableName.value.trim()
    if (!iname) {
      ElMessage.warning('请填写 index 名')
      return
    }
    if (!/^[a-z0-9][a-z0-9_\-]*$/.test(iname)) {
      ElMessage.warning('index 名不合法（小写字母/数字开头，可含 _ -）')
      return
    }
    if (allTableNames.value.some((t) => t.toLowerCase() === iname.toLowerCase())) {
      ElMessage.warning(`index 已存在：${iname}`)
      return
    }
    const props = buildEsProperties(schemaRows.value)
    if (!Object.keys(props).length) {
      ElMessage.warning('请至少添加一个 mapping 字段')
      return
    }
    for (const row of schemaRows.value) {
      if (!row.name.trim() || !row.type.trim()) {
        ElMessage.warning('字段名和类型不能为空')
        return
      }
      if (isEsDatetimeType(row.type) && !row.extra.trim()) {
        ElMessage.warning(`datetime 字段「${row.name.trim() || '(未命名)'}」必须填写格式`)
        return
      }
    }
    confirmSQL.value = JSON.stringify(
      {
        op: 'create_index',
        index: iname,
        document: { mappings: { properties: props } },
      },
      null,
      2,
    )
    sqlAction.value = 'es-create-index'
    sqlDialogVisible.value = true
    return
  }

  // put_mapping：仅提交新增字段
  const added = schemaRows.value.filter((r) => r.isNew)
  if (!added.length) {
    if (!opts?.quiet) ElMessage.info('没有新增字段')
    return
  }
  for (const row of added) {
    if (!row.name.trim() || !row.type.trim()) {
      ElMessage.warning('新增字段的名称和类型不能为空')
      return
    }
    if (isEsDatetimeType(row.type) && !row.extra.trim()) {
      ElMessage.warning(`datetime 字段「${row.name.trim() || '(未命名)'}」必须填写格式`)
      return
    }
  }
  const names = new Set(originSchema.value.map((r) => r.name.trim()))
  for (const row of added) {
    const n = row.name.trim()
    if (names.has(n)) {
      ElMessage.warning(`字段已存在：${n}`)
      return
    }
  }
  const props = buildEsProperties(added)
  confirmSQL.value = JSON.stringify(
    {
      op: 'put_mapping',
      index: currentTable.value,
      document: { properties: props },
    },
    null,
    2,
  )
  sqlAction.value = 'es-put-mapping'
  sqlDialogVisible.value = true
}

function deleteEsIndex() {
  const idx = currentTable.value
  if (!idx) return
  confirmSQL.value = JSON.stringify({ op: 'delete_index', index: idx }, null, 2)
  sqlAction.value = 'es-delete-index'
  sqlDialogVisible.value = true
}

async function executeEsMutateSQL() {
  let payload: Record<string, unknown>
  try {
    payload = parseJSONLossless(confirmSQL.value.trim())
  } catch {
    ElMessage.warning('不是合法 JSON')
    return
  }
  if (!payload || typeof payload !== 'object' || Array.isArray(payload)) {
    ElMessage.warning('须为 JSON 对象')
    return
  }
  if (!payload.op || !payload.index) {
    ElMessage.warning('须包含 op 与 index')
    return
  }
  const action = sqlAction.value
  const createdIndex =
    action === 'es-create-index' ? String(payload.index || newTableName.value.trim()) : ''
  const label = JSON.stringify(payload)
  running.value = true
  error.value = ''
  execBegin([label])
  try {
    await execRunSteps((_i, signal) =>
      ws.request('mutate', { engine: name.value, payload }, { signal }),
    )
    execEnd()
    sqlDialogVisible.value = false
    if (action === 'es-create-index') {
      ElMessage.success(`已创建 index：${createdIndex}`)
      await loadSQLTree()
      tablesExpanded.value = true
      if (createdIndex) selectTable(createdIndex)
    } else if (action === 'es-delete-index') {
      ElMessage.success(`已删除 index：${payload.index}`)
      panel.value = ''
      currentTable.value = ''
      schemaRows.value = []
      originSchema.value = []
      await loadSQLTree()
      tablesExpanded.value = true
    } else {
      ElMessage.success(`mapping 已更新（耗时 ${fmtDuration(execElapsedMs.value)}）`)
      await loadEsMapping()
    }
  } catch (e: any) {
    if (sqlDialogVisible.value) {
      execError.value = e?.message || String(e)
    } else {
      error.value = e.message
      ElMessage.error(e.message)
    }
  } finally {
    execEnd()
    running.value = false
  }
}

async function loadKafkaTopic() {
  const topic = currentTable.value
  if (!topic) return
  running.value = true
  error.value = ''
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: { topic },
    })
    if (currentTable.value !== topic) return
    const nodes: any[] = data?.nodes || []
    const info = nodes.find((n) => n.kind === 'topic_info')
    kafkaTopicInfo.value = { ...(info?.meta || {}) }
    kafkaTopicNavStats.value = {
      ...kafkaTopicNavStats.value,
      [topic]: {
        write_rate: Number(info?.meta?.write_rate || 0),
        end_offset: Number(info?.meta?.end_offset || 0),
      },
    }
    kafkaPartitionRows.value = nodes
      .filter((n) => n.kind === 'partition')
      .map((n) => ({ ...(n.meta || {}) }))
      .sort((a, b) => Number(a.partition) - Number(b.partition))
    const allConfigs: KafkaConfigRow[] = nodes
      .filter((n) => n.kind === 'topic_config')
      .map((n) => {
        const m = n.meta || {}
        const value = m.sensitive ? '' : String(m.value ?? '')
        return {
          name: String(m.name || n.name || ''),
          value,
          originValue: value,
          read_only: !!m.read_only,
          sensitive: !!m.sensitive,
          source_name: String(m.source_name || m.source || ''),
        }
      })
    applyKafkaConfigs(allConfigs)
    kafkaExtraConfigToAdd.value = ''
    const parts = kafkaDataPartitionOptions.value
    if (!parts.includes(kafkaDataForm.value.partition)) {
      kafkaDataForm.value.partition = parts[0] ?? 0
    }
    void loadTopicGroups()
    if (kafkaTopicTab.value === 'data' && !kafkaDataRows.value.length) {
      void loadKafkaData(true)
    }
  } catch (e: any) {
    kafkaTopicInfo.value = {}
    kafkaPartitionRows.value = []
    kafkaAllConfigRows.value = []
    kafkaCommonConfigRows.value = []
    topicGroupRows.value = []
    resetKafkaDataState()
    error.value = e.message
  } finally {
    running.value = false
  }
}

function resetKafkaDataState() {
  kafkaDataForm.value = { partition: 0, startOffset: 'earliest' }
  kafkaDataRows.value = []
  kafkaDataHasMore.value = false
  kafkaDataNextOffset.value = null
  kafkaDataLoading.value = false
}

function resolveKafkaDataQueryOffset(reset: boolean): number {
  if (!reset && kafkaDataNextOffset.value != null) {
    return kafkaDataNextOffset.value
  }
  const raw = String(kafkaDataForm.value.startOffset ?? '').trim().toLowerCase()
  if (!raw || raw === 'earliest' || raw === 'first') return 0
  if (raw === 'latest' || raw === 'last') return -1
  if (!/^\d+$/.test(raw)) {
    throw new Error('起始 offset 须为 earliest / latest 或非负整数')
  }
  const n = Number(raw)
  // 后端：0=earliest；绝对 0 与 earliest 等价；>0 为绝对 offset
  return n
}

async function loadKafkaData(reset: boolean) {
  const topic = currentTable.value
  if (!topic) return
  let offset: number
  try {
    offset = resolveKafkaDataQueryOffset(reset)
  } catch (e: any) {
    ElMessage.warning(e?.message || String(e))
    return
  }
  kafkaDataLoading.value = true
  error.value = ''
  try {
    const data = await ws.request('query', {
      engine: name.value,
      payload: {
        topic,
        partition: Number(kafkaDataForm.value.partition) || 0,
        offset,
        limit: kafkaDataPageSize,
      },
    })
    const cols: string[] = data?.columns || []
    const rowsRaw: any[][] = data?.rows || []
    const idx = (name: string) => cols.indexOf(name)
    const iPart = idx('partition')
    const iOff = idx('offset')
    const iKey = idx('key')
    const iVal = idx('value')
    const iTime = idx('time')
    const mapped = rowsRaw.map((r) => ({
      partition: Number(iPart >= 0 ? r[iPart] : 0),
      offset: Number(iOff >= 0 ? r[iOff] : 0),
      key: String(iKey >= 0 ? r[iKey] ?? '' : ''),
      value: String(iVal >= 0 ? r[iVal] ?? '' : ''),
      time: String(iTime >= 0 ? r[iTime] ?? '' : ''),
    }))
    // 保证本页按 offset 升序
    mapped.sort((a, b) => a.offset - b.offset || a.partition - b.partition)
    kafkaDataRows.value = mapped
    kafkaDataHasMore.value = !!data?.has_more && mapped.length >= kafkaDataPageSize
    if (mapped.length) {
      kafkaDataNextOffset.value = mapped[mapped.length - 1].offset + 1
    } else {
      kafkaDataNextOffset.value = null
      kafkaDataHasMore.value = false
    }
  } catch (e: any) {
    if (reset) kafkaDataRows.value = []
    kafkaDataHasMore.value = false
    error.value = e.message
    ElMessage.error(e.message)
  } finally {
    kafkaDataLoading.value = false
  }
}

watch(kafkaTopicTab, (tab) => {
  if (tab === 'data' && caps.value.objectKind === 'topic' && currentTable.value) {
    if (!kafkaDataRows.value.length && !kafkaDataLoading.value) {
      void loadKafkaData(true)
    }
  }
})

watch(rmqQueueTab, (tab) => {
  if (tab === 'data' && caps.value.objectKind === 'queue' && currentTable.value) {
    if (!rmqDataRows.value.length && !rmqDataLoading.value) {
      void loadRmqData()
    }
  }
  syncRmqQueueRateTimer()
})

watch(
  [rmqExchangeTab, rmqExchangeRateAutoRefresh, panel, currentExchange],
  () => {
    syncRmqExchangeRateTimer()
  },
)

watch(
  [rmqQueueRateAutoRefresh, panel, currentTable],
  () => {
    syncRmqQueueRateTimer()
  },
)

watch(exchangesExpanded, (expanded) => {
  if (expanded && caps.value.exchanges) {
    void loadExchangeList()
    syncRmqExchangeNavTimer()
  } else {
    stopRmqExchangeNavTimer()
  }
})

watch(tablesExpanded, (expanded) => {
  if (expanded && caps.value.objectKind === 'queue') {
    void loadRmqQueueList()
    syncRmqQueueNavTimer()
  } else {
    stopRmqQueueNavTimer()
  }
  if (expanded && caps.value.objectKind === 'topic') {
    void loadKafkaTopicList()
    syncKafkaTopicNavTimer()
  } else {
    stopKafkaTopicNavTimer()
  }
})

function applyKafkaConfigs(allConfigs: KafkaConfigRow[]) {
  kafkaAllConfigRows.value = allConfigs
  const byName = new Map(allConfigs.map((c) => [c.name, c]))
  const partitionCount =
    kafkaTopicInfo.value.partitions ??
    (kafkaPartitionRows.value.length > 0 ? kafkaPartitionRows.value.length : undefined)
  const partitions = String(partitionCount ?? kafkaConfigDefault('partitions'))
  const replication =
    topicReplicationFactorFromPartitions(kafkaPartitionRows.value) ||
    kafkaConfigDefault('replication.factor')
  const structural = buildKafkaStructuralRows({
    partitions,
    replication,
    partitionsReadOnly: false,
    replicationReadOnly: true,
  })
  const structuralByName = new Map(structural.map((r) => [r.name, r]))
  const fixedRows = kafkaCommonConfigNames.map((name) => {
    if (kafkaStructuralConfigSet.has(name)) {
      return structuralByName.get(name)!
    }
    const c = byName.get(name)
    if (c) {
      const raw = c.value
      const display = formatKafkaConfigDisplay(name, raw)
      return {
        ...c,
        value: display,
        originValue: display,
        rawOrigin: raw,
        desc: kafkaConfigDesc(name),
      }
    }
    const raw = kafkaConfigDefault(name)
    const display = formatKafkaConfigDisplay(name, raw)
    return {
      name,
      value: display,
      originValue: display,
      rawOrigin: raw,
      read_only: false,
      sensitive: false,
      source_name: '',
      desc: kafkaConfigDesc(name),
    }
  })
  // topic 级覆盖与其它已添加参数并入同一张常用参数表
  const extraRows = allConfigs
    .filter(
      (c) =>
        !kafkaCommonConfigSet.has(c.name) &&
        !kafkaStructuralConfigSet.has(c.name) &&
        c.source_name === 'topic',
    )
    .map((c) => {
      const raw = String(c.value ?? '')
      const display = formatKafkaConfigDisplay(c.name, raw)
      return {
        ...c,
        value: display,
        originValue: display,
        rawOrigin: raw,
        desc: kafkaConfigDesc(c.name),
        added: false,
      }
    })
  kafkaCommonConfigRows.value = [...fixedRows, ...extraRows]
}

function addKafkaExtraConfig() {
  const name = kafkaExtraConfigToAdd.value.trim()
  if (!name) return
  if (kafkaCommonConfigRows.value.some((r) => r.name === name)) {
    ElMessage.warning(`参数已存在：${name}`)
    return
  }
  const base = kafkaAllConfigRows.value.find((r) => r.name === name)
  const def = kafkaConfigDefault(name)
  if (base) {
    const raw = String(base.rawOrigin ?? base.value ?? def)
    const display = formatKafkaConfigDisplay(name, raw)
    kafkaCommonConfigRows.value.push({
      ...base,
      value: display,
      originValue: display,
      rawOrigin: raw,
      desc: kafkaConfigDesc(name) || base.desc,
      added: true,
    })
  } else {
    const display = formatKafkaConfigDisplay(name, def)
    kafkaCommonConfigRows.value.push({
      name,
      value: display || def,
      originValue: display || def,
      rawOrigin: def,
      read_only: false,
      sensitive: false,
      source_name: '',
      desc: kafkaConfigDesc(name),
      added: true,
    })
  }
  kafkaExtraConfigToAdd.value = ''
}

function removeKafkaExtraConfig(row: KafkaConfigRow) {
  if (!row?.added) return
  const idx = kafkaCommonConfigRows.value.indexOf(row)
  if (idx >= 0) kafkaCommonConfigRows.value.splice(idx, 1)
}

function initCreateTopicConfigs() {
  kafkaAllConfigRows.value = []
  const structural = buildKafkaStructuralRows({
    partitions: kafkaConfigDefault('partitions'),
    replication: kafkaConfigDefault('replication.factor'),
    partitionsReadOnly: false,
    replicationReadOnly: false,
  })
  const structuralByName = new Map(structural.map((r) => [r.name, r]))
  kafkaCommonConfigRows.value = kafkaCommonConfigNames.map((name) => {
    if (kafkaStructuralConfigSet.has(name)) {
      return { ...structuralByName.get(name)! }
    }
    const raw = kafkaConfigDefault(name)
    const display = kafkaConfigDefaultDisplay(name)
    return {
      name,
      value: display,
      originValue: display,
      rawOrigin: raw,
      read_only: false,
      sensitive: false,
      source_name: '',
      desc: kafkaConfigDesc(name),
    }
  })
  kafkaExtraConfigToAdd.value = ''
}

function collectKafkaCreateTopicParams(): {
  partitions: number
  replicationFactor: number
  configs: Array<{ name: string; value: string }>
} | null {
  const rows = kafkaCommonConfigRows.value
  let partitions = 0
  let replicationFactor = 0
  const out: Array<{ name: string; value: string }> = []
  for (const r of rows) {
    const name = r.name.trim()
    const display = r.value.trim()
    if (!name) continue
    if (kafkaStructuralConfigSet.has(name)) {
      if (!display) {
        ElMessage.warning(`${name} 不能为空`)
        return null
      }
      const raw = normalizeKafkaConfigValue(name, display)
      if (raw == null) {
        ElMessage.warning(`${name} 格式无效：${display}`)
        return null
      }
      if (name === 'partitions') partitions = Number(raw)
      if (name === 'replication.factor') replicationFactor = Number(raw)
      continue
    }
    if (!display) {
      if (kafkaCommonConfigSet.has(name)) {
        ElMessage.warning(`${name} 不能为空`)
        return null
      }
      continue
    }
    if (kafkaCommonConfigSet.has(name) || name.endsWith('.ms') || name.endsWith('.bytes')) {
      const raw = normalizeKafkaConfigValue(name, display)
      if (raw == null) {
        ElMessage.warning(`${name} 格式无效：${display}（可用 7d / 10gb / 不限 等）`)
        return null
      }
      out.push({ name, value: raw })
      continue
    }
    out.push({ name, value: display })
  }
  if (partitions < 1) {
    ElMessage.warning('partitions 至少为 1')
    return null
  }
  if (replicationFactor < 1) {
    ElMessage.warning('replication.factor 至少为 1')
    return null
  }
  return { partitions, replicationFactor, configs: out }
}

function collectKafkaConfigChanges(): Array<{ name: string; value: string; op: string }> | null {
  const rows = kafkaCommonConfigRows.value
  const changes: Array<{ name: string; value: string; op: string }> = []
  for (const r of rows) {
    if (r.read_only || r.sensitive) continue
    const name = r.name.trim()
    if (kafkaStructuralConfigSet.has(name)) continue
    const display = r.value.trim()
    const useReadable =
      kafkaCommonConfigSet.has(name) || name.endsWith('.ms') || name.endsWith('.bytes')
    if (useReadable) {
      if (!display) {
        // 清空常用参数 = 删除覆盖，恢复 broker 默认
        if ((r.rawOrigin ?? '') !== '') {
          changes.push({ name, value: '', op: 'delete' })
        }
        continue
      }
      const raw = normalizeKafkaConfigValue(name, display)
      if (raw == null) {
        ElMessage.warning(`${name} 格式无效：${display}（可用 7d / 10gb / 不限 等）`)
        return null
      }
      const originRaw = r.rawOrigin ?? ''
      // 1048588 与 1mb(1048576) 等同展示时视为未改
      if (raw === originRaw) continue
      if (formatKafkaConfigDisplay(name, raw) === formatKafkaConfigDisplay(name, originRaw)) continue
      changes.push({ name, value: raw, op: 'set' })
      continue
    }
    if (display === r.originValue) continue
    if (!display && r.originValue) {
      changes.push({ name, value: '', op: 'delete' })
    } else if (display) {
      changes.push({ name, value: display, op: 'set' })
    }
  }
  return changes
}

function collectKafkaPartitionChange(): { count: number } | null | undefined {
  const row = kafkaCommonConfigRows.value.find((r) => r.name === 'partitions')
  if (!row || row.read_only) return undefined
  const display = row.value.trim()
  if (!display) {
    ElMessage.warning('partitions 不能为空')
    return null
  }
  const raw = normalizeKafkaConfigValue('partitions', display)
  if (raw == null) {
    ElMessage.warning(`partitions 格式无效：${display}`)
    return null
  }
  const next = Number(raw)
  const origin = Number(row.rawOrigin || row.originValue || 0)
  if (next === origin) return undefined
  if (next < origin) {
    ElMessage.warning(`partitions 只能增加（当前 ${origin}）`)
    return null
  }
  return { count: next }
}

function saveKafkaTopicConfigs() {
  if (panel.value === 'create') {
    const topic = newTableName.value.trim()
    if (!topic) {
      ElMessage.warning('请填写 topic 名')
      return
    }
    if (topic.startsWith('__')) {
      ElMessage.warning('topic 名不能以 __ 开头')
      return
    }
    if (allTableNames.value.includes(topic)) {
      ElMessage.warning(`topic 已存在：${topic}`)
      return
    }
    for (const r of kafkaCommonConfigRows.value) {
      if (!r.added) continue
      if (!r.name.trim() || !r.value.trim()) {
        ElMessage.warning('添加的参数名称和值都不能为空')
        return
      }
    }
    const params = collectKafkaCreateTopicParams()
    if (!params) return
    confirmSQL.value = JSON.stringify(
      {
        op: 'create_topic',
        topic,
        document: {
          partitions: params.partitions,
          replication_factor: params.replicationFactor,
          configs: params.configs,
        },
      },
      null,
      2,
    )
    sqlAction.value = 'kafka-create-topic'
    sqlDialogVisible.value = true
    return
  }

  const topic = currentTable.value
  if (!topic) return
  const rfRow = kafkaCommonConfigRows.value.find((r) => r.name === 'replication.factor')
  if (rfRow && !rfRow.read_only && rfRow.value.trim() !== String(rfRow.originValue ?? '').trim()) {
    ElMessage.warning('replication.factor 创建后不可直接修改')
    return
  }
  const partitionChange = collectKafkaPartitionChange()
  if (partitionChange === null) return
  const configs = collectKafkaConfigChanges()
  if (!configs) return
  const ops: Array<Record<string, unknown>> = []
  if (partitionChange) {
    ops.push({ op: 'create_partitions', topic, document: { count: partitionChange.count } })
  }
  if (configs.length) {
    ops.push({ op: 'alter_topic_config', topic, document: { configs } })
  }
  if (!ops.length) {
    ElMessage.info('没有配置变更')
    return
  }
  confirmSQL.value = JSON.stringify(ops.length === 1 ? ops[0] : ops, null, 2)
  sqlAction.value = partitionChange && !configs.length ? 'kafka-create-partitions' : 'kafka-alter-config'
  sqlDialogVisible.value = true
}

function mapKafkaGroupOffsets(raw: any): KafkaGroupOffsetRow[] {
  if (!Array.isArray(raw)) return []
  return raw.map((o: any) => ({
    topic: String(o.topic || ''),
    partition: Number(o.partition),
    committed_offset: o.committed_offset == null ? null : Number(o.committed_offset),
    committed_display: String(o.committed_display ?? (o.committed_offset == null ? '未提交' : o.committed_offset)),
    first_offset: o.first_offset == null ? undefined : Number(o.first_offset),
    last_offset: o.last_offset == null ? undefined : Number(o.last_offset),
    lag: o.lag == null ? null : Number(o.lag),
  }))
}

async function loadTopicGroups() {
  const topic = currentTable.value
  if (!topic) return
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: { kind: 'consumer_group', topic },
    })
    topicGroupRows.value = (data?.nodes || [])
      .filter((n: any) => n.kind === 'consumer_group')
      .map((n: any) => ({
        name: String(n.name),
        state: String(n.meta?.state || ''),
        member_count: Number(n.meta?.member_count ?? 0),
        total_lag: n.meta?.total_lag == null ? null : Number(n.meta.total_lag),
        offsets: mapKafkaGroupOffsets(n.meta?.offsets),
      }))
  } catch (e: any) {
    topicGroupRows.value = []
    if (!error.value) error.value = e.message
  }
}

function startCreateGroup() {
  creatingGroup.value = true
  currentGroup.value = ''
  newGroupId.value = ''
  createGroupForm.value = { topic: currentTable.value || '', offset: 'earliest' }
  kafkaTopicTab.value = 'groups'
  error.value = ''
}

function cancelCreateGroup() {
  creatingGroup.value = false
  newGroupId.value = ''
}

function saveCreateGroup() {
  const gid = newGroupId.value.trim()
  const topic = (createGroupForm.value.topic || currentTable.value).trim()
  if (!gid) {
    ElMessage.warning('请填写 group id')
    return
  }
  if (!topic) {
    ElMessage.warning('请先选择 topic')
    return
  }
  if (topicGroupRows.value.some((g) => g.name === gid)) {
    ElMessage.warning(`消费组已存在：${gid}`)
    return
  }
  confirmSQL.value = JSON.stringify(
    {
      op: 'create_consumer_group',
      group_id: gid,
      document: { topic, offset: createGroupForm.value.offset },
    },
    null,
    2,
  )
  sqlAction.value = 'kafka-create-group'
  sqlDialogVisible.value = true
}

function deleteGroupById(gid: string) {
  if (!gid) return
  confirmSQL.value = JSON.stringify({ op: 'delete_consumer_group', group_id: gid }, null, 2)
  sqlAction.value = 'kafka-delete-group'
  sqlDialogVisible.value = true
}

function prepareOffsetDialog(row: KafkaGroupListRow | string | undefined) {
  const gid = typeof row === 'string' ? row : row?.name || currentGroup.value
  if (!gid) return null
  const fromList = typeof row === 'object' && row ? row.offsets : null
  const offsets = fromList?.length
    ? fromList
    : topicGroupRows.value.find((g) => g.name === gid)?.offsets || []
  if (!offsets.length) {
    ElMessage.warning('该消费组暂无位点信息')
    return null
  }
  return { gid, offsets }
}

type SetOffsetRow = {
  topic: string
  partition: number
  committed_offset: number | null
  committed_display: string
  first_offset: number | null
  last_offset: number | null
  newOffset: string
  moveDelta: string
}

function openSetOffsets(row?: KafkaGroupListRow | string) {
  const prepared = prepareOffsetDialog(row)
  if (!prepared) return
  currentGroup.value = prepared.gid
  setOffsetGroupId.value = prepared.gid
  setOffsetRows.value = prepared.offsets.map((r) => {
    const committed = r.committed_offset == null ? null : Number(r.committed_offset)
    return {
      topic: String(r.topic || currentTable.value),
      partition: Number(r.partition),
      committed_offset: committed,
      committed_display: String(r.committed_display ?? '-'),
      first_offset: r.first_offset == null || Number(r.first_offset) < 0 ? null : Number(r.first_offset),
      last_offset: r.last_offset == null || Number(r.last_offset) < 0 ? null : Number(r.last_offset),
      newOffset: committed == null ? 'earliest' : String(committed),
      moveDelta: committed == null ? '' : '0',
    }
  })
  setOffsetDialogVisible.value = true
}

function parseOffsetMoveDelta(raw: string): number | null {
  const s = String(raw ?? '').trim()
  if (!s) return null
  if (!/^[+-]?\d+$/.test(s)) return null
  const n = Number(s)
  if (!Number.isFinite(n)) return null
  return n
}

function formatMoveDelta(n: number): string {
  if (n > 0) return `+${n}`
  return String(n)
}

function absoluteOffsetOf(row: SetOffsetRow, raw: string): number | null {
  const s = String(raw ?? '').trim().toLowerCase()
  if (!s) return null
  if (s === 'earliest' || s === 'first') return row.first_offset
  if (s === 'latest' || s === 'last') return row.last_offset
  if (!/^\d+$/.test(s)) return null
  return Number(s)
}

function syncMoveFromNewOffset(row: SetOffsetRow) {
  if (row.committed_offset == null || !Number.isFinite(row.committed_offset)) {
    row.moveDelta = ''
    return
  }
  const abs = absoluteOffsetOf(row, row.newOffset)
  if (abs == null) {
    row.moveDelta = ''
    return
  }
  row.moveDelta = formatMoveDelta(abs - row.committed_offset)
}

function onSetOffsetNewChange(row: SetOffsetRow) {
  const raw = String(row.newOffset ?? '').trim()
  if (!raw) {
    row.moveDelta = ''
    return
  }
  const lower = raw.toLowerCase()
  // 输入过程中仅在可解析时联动；中间态不打断、不弹窗
  if (lower === 'earliest' || lower === 'latest' || lower === 'first' || lower === 'last' || /^\d+$/.test(raw)) {
    syncMoveFromNewOffset(row)
  }
}

function onSetOffsetMoveChange(row: SetOffsetRow) {
  if (row.committed_offset == null || !Number.isFinite(row.committed_offset)) return
  const raw = String(row.moveDelta ?? '').trim()
  if (!raw || raw === '+' || raw === '-') return
  const delta = parseOffsetMoveDelta(raw)
  if (delta == null) return
  const next = row.committed_offset + delta
  if (next < 0) return
  row.newOffset = String(next)
}

function applySetOffsetShortcut(row: SetOffsetRow, kind: 'earliest' | 'latest') {
  row.newOffset = kind
  syncMoveFromNewOffset(row)
}

function resolveSetOffsetValue(row: SetOffsetRow): string | null {
  const raw = String(row.newOffset ?? '').trim()
  if (!raw) return null
  const lower = raw.toLowerCase()
  if (lower === 'earliest' || lower === 'latest' || lower === 'first' || lower === 'last') return lower
  if (!/^\d+$/.test(raw)) return null
  return raw
}

function confirmSetOffsets() {
  const gid = setOffsetGroupId.value || currentGroup.value
  if (!gid) return
  const offsets: Array<{ topic: string; partition: number; offset: string }> = []
  for (const r of setOffsetRows.value) {
    const offset = resolveSetOffsetValue(r)
    if (offset == null) {
      if (!String(r.newOffset ?? '').trim()) continue
      ElMessage.warning(`分区 ${r.partition} 的 offset 无效：${r.newOffset}`)
      return
    }
    offsets.push({ topic: r.topic, partition: r.partition, offset })
  }
  if (!offsets.length) {
    ElMessage.warning('没有可提交的 offset')
    return
  }
  setOffsetDialogVisible.value = false
  confirmSQL.value = JSON.stringify(
    { op: 'set_offsets', group_id: gid, document: { offsets } },
    null,
    2,
  )
  sqlAction.value = 'kafka-set-offsets'
  sqlDialogVisible.value = true
}

async function executeKafkaMutateSQL() {
  let parsed: unknown
  try {
    parsed = parseJSONLossless(confirmSQL.value.trim())
  } catch {
    ElMessage.warning('不是合法 JSON')
    return
  }
  const payloads: Array<Record<string, unknown>> = Array.isArray(parsed)
    ? parsed.filter((p): p is Record<string, unknown> => !!p && typeof p === 'object' && !Array.isArray(p))
    : parsed && typeof parsed === 'object'
      ? [parsed as Record<string, unknown>]
      : []
  if (!payloads.length) {
    ElMessage.warning('须为 JSON 对象或对象数组')
    return
  }
  for (const p of payloads) {
    if (!p.op) {
      ElMessage.warning('每项须包含 op')
      return
    }
  }
  const action = sqlAction.value
  const first = payloads[0]
  const createdGroup =
    action === 'kafka-create-group' ? String(first.group_id || newGroupId.value.trim()) : ''
  const createdTopic =
    action === 'kafka-create-topic' ? String(first.topic || newTableName.value.trim()) : ''
  const labels = payloads.map((p) => JSON.stringify(p))
  running.value = true
  error.value = ''
  execBegin(labels)
  try {
    await execRunSteps((i, signal) =>
      ws.request('mutate', { engine: name.value, payload: payloads[i] }, { signal }),
    )
    execEnd()
    sqlDialogVisible.value = false
    if (action === 'kafka-alter-config' || action === 'kafka-create-partitions') {
      ElMessage.success(`topic 配置已更新（耗时 ${fmtDuration(execElapsedMs.value)}）`)
      await loadKafkaTopic()
    } else if (action === 'kafka-create-topic') {
      ElMessage.success(`已创建 topic：${createdTopic}`)
      await loadSQLTree()
      tablesExpanded.value = true
      if (createdTopic) selectTable(createdTopic)
    } else if (action === 'kafka-delete-topic') {
      ElMessage.success(`已删除 topic：${first.topic}`)
      panel.value = ''
      currentTable.value = ''
      kafkaTopicInfo.value = {}
      kafkaPartitionRows.value = []
      kafkaAllConfigRows.value = []
      kafkaCommonConfigRows.value = []
      topicGroupRows.value = []
      await loadSQLTree()
      tablesExpanded.value = true
    } else if (action === 'kafka-delete-group') {
      ElMessage.success(`已删除消费组：${first.group_id}`)
      if (currentGroup.value === String(first.group_id || '')) {
        currentGroup.value = ''
      }
      await loadTopicGroups()
      kafkaTopicTab.value = 'groups'
    } else if (action === 'kafka-create-group') {
      ElMessage.success(`已创建消费组：${createdGroup}`)
      creatingGroup.value = false
      await loadTopicGroups()
      kafkaTopicTab.value = 'groups'
    } else if (action === 'kafka-set-offsets') {
      ElMessage.success(`offsets 已提交（耗时 ${fmtDuration(execElapsedMs.value)}）`)
      await loadTopicGroups()
    } else {
      ElMessage.success(`已执行（耗时 ${fmtDuration(execElapsedMs.value)}）`)
    }
  } catch (e: any) {
    if (sqlDialogVisible.value) {
      execError.value = e?.message || String(e)
    } else {
      error.value = e.message
      ElMessage.error(e.message)
    }
  } finally {
    execEnd()
    running.value = false
  }
}

function parseKafkaQuery(text: string): { action: 'query' | 'mutate'; payload: Record<string, unknown> } {
  const raw = text.trim()
  if (!raw) throw new Error('Kafka 查询为空')
  let obj: any
  try {
    obj = parseJSONLossless(raw)
  } catch {
    throw new Error('须为合法 JSON 对象')
  }
  if (!obj || typeof obj !== 'object' || Array.isArray(obj)) {
    throw new Error('须为 JSON 对象')
  }
  const op = String(obj.op || 'consume').toLowerCase()
  const topic = String(obj.topic || '').trim()
  if (!topic) throw new Error('topic 必填')
  if (op === 'consume' || op === 'query' || op === 'read') {
    const payload: Record<string, unknown> = {
      topic,
      limit: Number(obj.limit) > 0 ? Number(obj.limit) : 20,
    }
    if (obj.partition != null && obj.partition !== '') payload.partition = Number(obj.partition)
    if (obj.offset != null && obj.offset !== '') payload.offset = Number(obj.offset)
    return { action: 'query', payload }
  }
  if (op === 'produce' || op === 'write') {
    return {
      action: 'mutate',
      payload: {
        op: 'produce',
        topic,
        key: obj.key != null ? String(obj.key) : '',
        body: obj.body != null ? String(obj.body) : (obj.value != null ? String(obj.value) : ''),
      },
    }
  }
  throw new Error(`不支持的 Kafka op：${op}（可用 consume / produce）`)
}

let mongoIndexSeq = 0

function cloneMongoRow(r: MongoIndexRow): MongoIndexRow {
  return { ...r, keys: r.keys.map((k) => ({ ...k })) }
}

function mongoIndexSignature(r: MongoIndexRow): string {
  return JSON.stringify({
    name: r.name.trim(),
    keys: r.keys.map((k) => [k.field.trim(), k.dir]),
    unique: !!r.unique,
    sparse: !!r.sparse,
    ttl: r.ttl ?? null,
  })
}

async function loadMongoIndexes() {
  const col = currentTable.value
  if (!col) return
  running.value = true
  error.value = ''
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: { database: database.value, collection: col },
    })
    if (currentTable.value !== col) return
    const rows: MongoIndexRow[] = (data?.nodes || []).map((n: any) => ({
      key: `orig-${n.name}`,
      originName: String(n.name),
      name: String(n.name),
      keys: (n.meta?.keys || []).map((k: any) => ({ field: String(k.field), dir: k.dir })),
      unique: !!n.meta?.unique,
      sparse: !!n.meta?.sparse,
      ttl: n.meta?.ttl ?? undefined,
    }))
    mongoIndexRows.value = rows.map(cloneMongoRow)
    mongoOriginIndexes.value = rows.map(cloneMongoRow)
  } catch (e: any) {
    mongoIndexRows.value = []
    mongoOriginIndexes.value = []
    error.value = e.message
  } finally {
    running.value = false
  }
}

function addMongoIndex() {
  mongoIndexSeq += 1
  mongoIndexRows.value.push({
    key: `new-mongo-idx-${mongoIndexSeq}`,
    originName: '',
    name: `idx_${mongoIndexSeq}`,
    keys: [{ field: '', dir: 1 }],
    unique: false,
    sparse: false,
    ttl: undefined,
    isNew: true,
  })
  mongoTab.value = 'indexes'
}

function removeMongoIndex(index: number) {
  mongoIndexRows.value.splice(index, 1)
}

function validateMongoIndexRows(): string | null {
  const names = new Set<string>()
  const rows = mongoIndexRows.value
  for (let i = 0; i < rows.length; i++) {
    const r = rows[i]
    const label = `第 ${i + 1} 个索引`
    const idxName = r.name.trim()
    if (!idxName) return `${label}：索引名不能为空`
    if (names.has(idxName)) return `索引名重复：${idxName}`
    names.add(idxName)
    if (!r.keys.length) return `${label}：至少需要一个字段`
    const fields = new Set<string>()
    for (const k of r.keys) {
      const f = k.field.trim()
      if (!f) return `${label}：字段名不能为空`
      if (fields.has(f)) return `${label}：字段重复 ${f}`
      fields.add(f)
    }
    if (r.ttl !== undefined && r.ttl !== null && r.ttl < 0) return `${label}：TTL 不能为负数`
  }
  return null
}

function mongoColRef(col: string): string {
  return /^[A-Za-z_]\w*$/.test(col) ? `db.${col}` : `db.getCollection(${JSON.stringify(col)})`
}

/** 与 TiDB 一致：先生成待执行语句（mongo shell），在确认框中可编辑后执行 */
function mongoIndexStatement(r: MongoIndexRow): string {
  const keys = r.keys
    .map((k) => `${JSON.stringify(k.field.trim())}: ${typeof k.dir === 'number' ? k.dir : JSON.stringify(k.dir)}`)
    .join(', ')
  const opts = [`"name": ${JSON.stringify(r.name.trim())}`]
  if (r.unique) opts.push('"unique": true')
  if (r.sparse) opts.push('"sparse": true')
  if (r.ttl !== undefined && r.ttl !== null) opts.push(`"expireAfterSeconds": ${r.ttl}`)
  return `${mongoColRef(currentTable.value)}.createIndex({ ${keys} }, { ${opts.join(', ')} });`
}

function mongoDropIndexStatement(indexName: string): string {
  return `${mongoColRef(currentTable.value)}.dropIndex(${JSON.stringify(indexName)});`
}

function buildMongoIndexSQL(): string[] {
  const stmts: string[] = []
  const currentByKey = new Map(mongoIndexRows.value.map((r) => [r.key, r]))
  const originByKey = new Map(mongoOriginIndexes.value.map((r) => [r.key, r]))

  for (const old of mongoOriginIndexes.value) {
    if (old.originName === '_id_') continue
    const cur = currentByKey.get(old.key)
    if (!cur || mongoIndexSignature(cur) !== mongoIndexSignature(old)) {
      stmts.push(mongoDropIndexStatement(old.originName))
    }
  }
  for (const cur of mongoIndexRows.value) {
    const old = originByKey.get(cur.key)
    if (old && mongoIndexSignature(old) === mongoIndexSignature(cur)) continue
    stmts.push(mongoIndexStatement(cur))
  }
  return stmts
}

function saveMongoIndexes() {
  const invalid = validateMongoIndexRows()
  if (invalid) {
    ElMessage.warning(invalid)
    return
  }
  const stmts = buildMongoIndexSQL()
  if (!stmts.length) {
    ElMessage.info('没有索引变更')
    return
  }
  confirmSQL.value = stmts.join('\n\n')
  sqlAction.value = 'mongo-index'
  sqlDialogVisible.value = true
}

async function executeMongoIndexSQL() {
  const stmts = splitMongoStatements(confirmSQL.value)
  let parsed: MongoParsed[]
  try {
    parsed = stmts.map((s) => parseMongoShell(s))
  } catch (e: any) {
    ElMessage.warning(e.message)
    return
  }
  if (!parsed.length) {
    ElMessage.warning('没有可执行的语句')
    return
  }
  const payloads: Record<string, unknown>[] = []
  try {
    for (const p of parsed) {
      if (p.kind !== 'createIndex' && p.kind !== 'dropIndex') {
        throw new Error('索引页仅支持 createIndex / dropIndex 语句')
      }
      payloads.push(mongoPayloadFromParsed(p).payload)
    }
  } catch (e: any) {
    ElMessage.warning(e.message)
    return
  }
  running.value = true
  error.value = ''
  execBegin(stmts)
  try {
    await execRunSteps((i, signal) =>
      ws.request('mutate', { engine: name.value, payload: payloads[i] }, { signal }),
    )
    execEnd()
    sqlDialogVisible.value = false
    ElMessage.success(`索引已保存（耗时 ${fmtDuration(execElapsedMs.value)}）`)
  } catch (e: any) {
    // 执行失败只在弹窗内展示，不污染页面
    execError.value = e?.message || String(e)
  } finally {
    execEnd()
    running.value = false
  }
  // 失败时也刷新，让索引列表反映已执行的实际状态（弹窗保留以便查看失败原因）
  await loadMongoIndexes()
}

function selectMView(mv: string) {
  panel.value = 'mview'
  currentMView.value = mv
  currentTable.value = ''
  currentSink.value = ''
  currentGroup.value = ''
  currentQueryId.value = null
  newTableName.value = ''
  if (engine.value?.type === 'risingwave') {
    tableDataSQL.value = loadSavedTableDataSQL(mv) || defaultQueryText(mv)
    tableDataResult.value = null
    mviewTab.value = 'data'
  } else {
    mviewTab.value = 'ddl'
  }
  loadMView()
}

function selectSink(sk: string) {
  panel.value = 'sink'
  currentSink.value = sk
  currentTable.value = ''
  currentMView.value = ''
  currentGroup.value = ''
  currentQueryId.value = null
  newTableName.value = ''
  sinkTab.value = 'ddl'
  loadSink()
}

async function startQueryForObject() {
  const obj = currentTable.value
  queriesExpanded.value = true
  let qname = ''
  try {
    const { value } = await ElMessageBox.prompt('请输入 query 名称', '新增 query', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputValue: obj ? `q_${obj}` : '',
      inputPlaceholder: '随便填，如 查用户 / demo',
      inputValidator: (v: string) => {
        if (/^\s*$/.test(String(v ?? ''))) return '名称不能为空或全是空格'
        const name = String(v).trim()
        if (name.length > 128) return '名称最多 128 个字符'
        return true
      },
    })
    qname = String(value || '').trim()
  } catch {
    return
  }
  if (!qname) {
    ElMessage.warning('名称不能为空或全是空格')
    return
  }
  try {
    const q = await ws.request('saved_query_create', {
      engine: name.value,
      payload: {
        engine: name.value,
        name: qname,
        sql: defaultQueryText(obj),
      },
    })
    await loadSavedQueries()
    selectQuery(q)
    ElMessage.success('已创建 query')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

function selectQuery(q: SavedQueryItem) {
  panel.value = 'query'
  currentTable.value = ''
  currentMView.value = ''
  currentSink.value = ''
  currentGroup.value = ''
  newTableName.value = ''
  currentQueryId.value = q.id
  sql.value = q.sql ?? ''
  result.value = null
  stmtResults.value = []
  stmtTotal.value = 0
  queryElapsedMs.value = null
  error.value = ''
}

async function loadSavedQueries() {
  try {
    const data = await ws.request('saved_query_list', {
      engine: name.value,
      payload: { engine: name.value },
    })
    savedQueries.value = data?.queries || []
  } catch (e: any) {
    savedQueries.value = []
    error.value = e.message
  }
}

async function startCreateQuery() {
  queriesExpanded.value = true
  let qname = ''
  try {
    const { value } = await ElMessageBox.prompt('请输入 query 名称', '新增 query', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputValue: '',
      inputPlaceholder: '随便填，如 查用户 / demo',
      inputValidator: (v: string) => {
        if (/^\s*$/.test(String(v ?? ''))) return '名称不能为空或全是空格'
        const name = String(v).trim()
        if (name.length > 128) return '名称最多 128 个字符'
        return true
      },
    })
    qname = String(value || '').trim()
  } catch {
    return
  }
  if (!qname) {
    ElMessage.warning('名称不能为空或全是空格')
    return
  }
  try {
    const q = await ws.request('saved_query_create', {
      engine: name.value,
      payload: {
        engine: name.value,
        name: qname,
        sql: '',
      },
    })
    await loadSavedQueries()
    selectQuery(q)
    ElMessage.success('已创建 query')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

const queryImportInput = ref<HTMLInputElement | null>(null)

type QueryExportFile = {
  format: 'datacenter-query'
  version: 1
  engine: string
  engine_type: string
  name: string
  sql: string
  exported_at: string
}

function buildCurrentQueryExport(): { blob: Blob; filename: string; mime: string; ext: string } {
  const q = currentQuery.value
  const text = sql.value ?? ''
  const qname = q?.name || 'query'
  const safe = qname.replace(/[\\/:*?"<>|]+/g, '_').slice(0, 80) || 'query'
  if (caps.value.queryLang === 'sql') {
    return {
      blob: new Blob([text], { type: 'text/plain;charset=utf-8' }),
      filename: `${safe}.sql`,
      mime: 'text/plain',
      ext: '.sql',
    }
  }
  if (caps.value.queryLang === 'redis') {
    return {
      blob: new Blob([text], { type: 'text/plain;charset=utf-8' }),
      filename: `${safe}.txt`,
      mime: 'text/plain',
      ext: '.txt',
    }
  }
  const payload: QueryExportFile = {
    format: 'datacenter-query',
    version: 1,
    engine: name.value,
    engine_type: engine.value?.type || '',
    name: qname,
    sql: text,
    exported_at: new Date().toISOString(),
  }
  return {
    blob: new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json;charset=utf-8' }),
    filename: `${safe}.json`,
    mime: 'application/json',
    ext: '.json',
  }
}

async function exportCurrentQuery() {
  if (!currentQuery.value) return
  const { blob, filename, mime, ext } = buildCurrentQueryExport()
  const savePicker = (window as any).showSaveFilePicker as
    | undefined
    | ((opts?: any) => Promise<any>)
  if (typeof savePicker !== 'function') {
    ElMessage.error('当前环境不支持另存为，请使用支持文件保存对话框的浏览器')
    return
  }
  try {
    const handle = await savePicker({
      suggestedName: filename,
      types: [
        {
          description: 'Query 文件',
          accept: { [mime]: [ext] },
        },
      ],
    })
    const writable = await handle.createWritable()
    await writable.write(blob)
    await writable.close()
    ElMessage.success('已保存文件')
  } catch (e: any) {
    if (e?.name === 'AbortError') return
    ElMessage.error(e?.message || String(e))
  }
}

function triggerImportCurrentQuery() {
  if (!currentQuery.value) return
  const el = queryImportInput.value
  if (!el) return
  el.value = ''
  el.click()
}

function parseImportedQueryContent(raw: string, fileName: string): string {
  const lower = fileName.toLowerCase()
  const trimmed = raw.replace(/^\uFEFF/, '')
  if (lower.endsWith('.json')) {
    const data = JSON.parse(trimmed)
    if (typeof data === 'string') return data
    if (data && typeof data === 'object') {
      if (typeof data.sql === 'string') return data.sql
      if (typeof data.content === 'string') return data.content
      if (Array.isArray(data.queries) && data.queries[0]) {
        const first = data.queries[0]
        if (typeof first?.sql === 'string') return first.sql
        if (typeof first?.content === 'string') return first.content
      }
    }
    throw new Error('JSON 中找不到 sql/content 字段')
  }
  return trimmed
}

async function onImportCurrentQueryFile(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || !currentQuery.value) return
  let content: string
  try {
    content = parseImportedQueryContent(await file.text(), file.name)
  } catch (e: any) {
    ElMessage.error(e?.message || String(e))
    return
  }
  if (sql.value.trim() && sql.value !== content) {
    try {
      await ElMessageBox.confirm('导入将覆盖当前编辑器内容，是否继续？', '导入', {
        type: 'warning',
        confirmButtonText: '覆盖导入',
        cancelButtonText: '取消',
      })
    } catch {
      return
    }
  }
  sql.value = content
  ElMessage.success('已导入到编辑器，记得保存')
}

async function saveCurrentQuery(successMsg = '已保存') {
  const q = currentQuery.value
  if (!q) return
  try {
    const updated = await ws.request('saved_query_update', {
      engine: name.value,
      payload: {
        id: q.id,
        engine: name.value,
        name: q.name,
        sql: sql.value,
      },
    })
    const idx = savedQueries.value.findIndex((item) => item.id === q.id)
    if (idx >= 0) savedQueries.value[idx] = updated
    ElMessage.success(successMsg)
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

function formatQueryTextByLang(raw: string): FormatResult {
  const lang = caps.value.queryLang
  if (lang === 'redis') return formatRedisChecked(raw)
  if (lang === 'es-dsl') return formatEsDSLChecked(raw)
  return formatSQLChecked(raw)
}

async function formatCurrentQuery() {
  if (running.value || !canFormatQuery.value) return
  const view = queryEditorView
  if (!view) return
  const sel = view.state.selection.main
  if (sel.from === sel.to) {
    ElMessage.warning('请先选中要格式化的内容')
    return
  }
  const selected = view.state.sliceDoc(sel.from, sel.to)
  const res = formatQueryTextByLang(selected)
  if (!res.ok) {
    ElMessage.error(res.error)
    return
  }
  view.dispatch({
    changes: { from: sel.from, to: sel.to, insert: res.text },
    selection: { anchor: sel.from, head: sel.from + res.text.length },
  })
  sql.value = view.state.doc.toString()
  await saveCurrentQuery('已格式化选中并保存')
}

async function deleteCurrentQuery() {
  const q = currentQuery.value
  if (!q) return
  try {
    await ElMessageBox.confirm(`删除 query ${q.name}？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  try {
    await ws.request('saved_query_delete', {
      engine: name.value,
      payload: { id: q.id, engine: name.value },
    })
    currentQueryId.value = null
    panel.value = ''
    sql.value = defaultQueryText()
    result.value = null
    await loadSavedQueries()
    ElMessage.success('已删除')
  } catch (e: any) {
    ElMessage.error(e.message)
  }
}

/** 仅用于校验/判断读写；真正发给服务器的 SQL 不剥注释 */
function stripSQLComments(text: string): string {
  return text
    .replace(/\/\*[\s\S]*?\*\//g, ' ')
    .replace(/--[^\n]*/g, ' ')
    .replace(/#[^\n]*/g, ' ')
}

/** 去掉 // 单行注释；字符串内的 // 保留 */
function stripEsComments(src: string): string {
  let out = ''
  let quote: '"' | "'" | null = null
  let escape = false
  for (let i = 0; i < src.length; i++) {
    const ch = src[i]
    if (quote) {
      out += ch
      if (escape) {
        escape = false
        continue
      }
      if (ch === '\\') {
        escape = true
        continue
      }
      if (ch === quote) quote = null
      continue
    }
    if (ch === '"' || ch === "'") {
      quote = ch
      out += ch
      continue
    }
    if (ch === '/' && src[i + 1] === '/') {
      while (i < src.length && src[i] !== '\n') i++
      if (i < src.length) out += '\n'
      continue
    }
    out += ch
  }
  return out
}

/** 解析 Kibana Dev Tools 风格：METHOD /path + 可选 JSON body */
function parseEsDevTools(text: string): {
  method: string
  index: string
  endpoint: string
  body: Record<string, unknown>
  hasBody: boolean
} {
  const trimmed = stripEsComments(text).trim()
  if (!trimmed) throw new Error('查询为空')
  const m = trimmed.match(/^(GET|POST|PUT|DELETE)\s+(\S+)\s*([\s\S]*)$/i)
  if (!m) {
    throw new Error('格式须为：METHOD /path\\n{ ... }')
  }
  const method = m[1].toUpperCase()
  let path = m[2].trim()
  if (path.startsWith('/')) path = path.slice(1)
  // 去掉 querystring，仅用于路由判断
  const pathOnly = path.split('?')[0]
  const parts = pathOnly.split('/').filter(Boolean)
  if (!parts.length) {
    throw new Error('路径不能为空')
  }
  const index = parts[0]
  const endpoint = parts.slice(1).join('/')
  const bodyText = (m[3] || '').trim()
  let body: Record<string, unknown> = {}
  if (bodyText) {
    try {
      const parsed = parseJSONLossless(bodyText)
      if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
        throw new Error('body 须为 JSON 对象')
      }
      body = parsed
    } catch (e: any) {
      if (e?.message === 'body 须为 JSON 对象') throw e
      throw new Error('body 不是合法 JSON')
    }
  }
  return { method, index, endpoint, body, hasBody: !!bodyText }
}

function esRequestFromDevTools(text: string): {
  action: 'query' | 'mutate'
  payload: Record<string, unknown>
} {
  const { method, index, endpoint, body, hasBody } = parseEsDevTools(text)
  const segs = endpoint ? endpoint.split('/') : []

  // GET|POST /index/_search
  if (
    (method === 'GET' || method === 'POST') &&
    (endpoint === '_search' || endpoint.startsWith('_search'))
  ) {
    const dsl =
      body.dsl && typeof body.dsl === 'object'
        ? (body.dsl as Record<string, unknown>)
        : body
    return {
      action: 'query',
      payload: {
        index,
        dsl,
        limit: typeof dsl.size === 'number' ? dsl.size : 100,
        offset: typeof dsl.from === 'number' ? dsl.from : 0,
      },
    }
  }

  // PUT /index  → create_index
  if (method === 'PUT' && !endpoint) {
    return {
      action: 'mutate',
      payload: {
        op: 'create_index',
        index,
        document: hasBody ? body : {},
      },
    }
  }

  // DELETE /index → delete_index
  if (method === 'DELETE' && !endpoint) {
    return {
      action: 'mutate',
      payload: { op: 'delete_index', index },
    }
  }

  // PUT /index/_mapping → put_mapping
  if (method === 'PUT' && (endpoint === '_mapping' || endpoint === '_mappings')) {
    if (!hasBody) throw new Error('put_mapping 需要 JSON body')
    return {
      action: 'mutate',
      payload: { op: 'put_mapping', index, document: body },
    }
  }

  // PUT|POST /index/_doc[/{id}] 或 /index/_create/{id} → index/insert
  if (
    (method === 'PUT' || method === 'POST') &&
    (segs[0] === '_doc' || segs[0] === '_create')
  ) {
    if (!hasBody) throw new Error('写入文档需要 JSON body')
    const docId = segs[1] || ''
    const payload: Record<string, unknown> = {
      op: 'index',
      index,
      document: body,
    }
    if (docId) payload.doc_id = docId
    return { action: 'mutate', payload }
  }

  // POST /index/_update/{id}
  if (method === 'POST' && segs[0] === '_update' && segs[1]) {
    if (!hasBody) throw new Error('update 需要 JSON body')
    return {
      action: 'mutate',
      payload: {
        op: 'update',
        index,
        doc_id: segs[1],
        document: body,
      },
    }
  }

  // DELETE /index/_doc/{id}
  if (method === 'DELETE' && segs[0] === '_doc' && segs[1]) {
    return {
      action: 'mutate',
      payload: { op: 'delete', index, doc_id: segs[1] },
    }
  }

  throw new Error(
    `暂不支持：${method} /${index}${endpoint ? '/' + endpoint : ''}；支持 _search / _doc / _update / _mapping / 建删 index`,
  )
}

function validateEsDsl(text: string): string | null {
  try {
    esRequestFromDevTools(text)
    return null
  } catch (e: any) {
    return e?.message || String(e)
  }
}

function splitRedisCommands(text: string): string[] {
  return text
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter((line) => line && !line.startsWith('#') && !line.startsWith('//'))
}

function validateRunnableSQL(text: string): string | null {
  if (caps.value.queryLang === 'mongo-js') {
    return validateMongoShell(text)
  }
  if (caps.value.queryLang === 'es-dsl') {
    return validateEsDsl(text)
  }
  if (caps.value.queryLang === 'redis') {
    if (!splitRedisCommands(text).length) return 'Redis 命令为空'
    return null
  }
  if (caps.value.queryLang === 'kafka') {
    try {
      parseKafkaQuery(text)
      return null
    } catch (e: any) {
      return e?.message || String(e)
    }
  }
  const stmts = splitSQL(stripSQLComments(text))
  if (!stmts.length) return 'SQL 为空'
  for (const raw of stmts) {
    const stmt = raw.replace(/\s+/g, ' ').trim()
    if (!stmt) continue
    if (!balancedParens(stmt)) return `SQL 括号/引号不匹配：${stmt.slice(0, 80)}`
    const upper = stmt.toUpperCase()
    const isSelect = upper.startsWith('SELECT') || upper.startsWith('WITH')
    const isUpdate = upper.startsWith('UPDATE')
    const isDelete = upper.startsWith('DELETE')
    if (caps.value.requireLimit && isSelect && !/\bLIMIT\s+\d+/i.test(stmt)) {
      return 'SELECT 必须带 LIMIT，例如 LIMIT 100'
    }
    if (caps.value.requireWhere && (isUpdate || isDelete) && !/\bWHERE\b/i.test(stmt)) {
      return 'UPDATE/DELETE 必须带 WHERE'
    }
  }
  return null
}

function isReadSQL(stmt: string): boolean {
  const upper = stripSQLComments(stmt).replace(/\s+/g, ' ').trim().toUpperCase()
  return (
    upper.startsWith('SELECT') ||
    upper.startsWith('WITH') ||
    upper.startsWith('SHOW') ||
    upper.startsWith('DESC') ||
    upper.startsWith('DESCRIBE') ||
    upper.startsWith('EXPLAIN')
  )
}

function getRunnableSQL(): string {
  const view = queryEditorView
  if (view) {
    const sel = view.state.selection.main
    if (sel.from !== sel.to) {
      return view.state.doc.sliceString(sel.from, sel.to)
    }
  }
  return sql.value
}

function onQueryEditorMouseDown(e: MouseEvent) {
  const el = e.currentTarget as HTMLElement
  const rect = el.getBoundingClientRect()
  // 仅在底部 6px 边缘拖动调高
  if (rect.bottom - e.clientY > 6) return
  e.preventDefault()
  const startY = e.clientY
  const startH = queryEditorHeight.value
  const onMove = (ev: MouseEvent) => {
    const next = startH + (ev.clientY - startY)
    queryEditorHeight.value = Math.min(900, Math.max(180, next))
    updateQueryResultTableHeight()
  }
  const onUp = () => {
    window.removeEventListener('mousemove', onMove)
    window.removeEventListener('mouseup', onUp)
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
    updateQueryResultTableHeight()
  }
  document.body.style.cursor = 'ns-resize'
  document.body.style.userSelect = 'none'
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseup', onUp)
}

function onTableDataEditorMouseDown(e: MouseEvent) {
  const el = e.currentTarget as HTMLElement
  const rect = el.getBoundingClientRect()
  if (rect.bottom - e.clientY > 6) return
  e.preventDefault()
  const startY = e.clientY
  const startH = tableDataEditorHeight.value
  const onMove = (ev: MouseEvent) => {
    const next = startH + (ev.clientY - startY)
    tableDataEditorHeight.value = Math.min(700, Math.max(100, next))
    updateTableDataResultTableHeight()
  }
  const onUp = () => {
    window.removeEventListener('mousemove', onMove)
    window.removeEventListener('mouseup', onUp)
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
    updateTableDataResultTableHeight()
  }
  document.body.style.cursor = 'ns-resize'
  document.body.style.userSelect = 'none'
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseup', onUp)
}

function mongoPayloadFromParsed(p: MongoParsed): { action: 'query' | 'mutate'; payload: Record<string, unknown> } {
  const dbName = database.value
  if (!dbName) {
    throw new Error('引擎未配置 database')
  }
  switch (p.kind) {
    case 'find': {
      const payload: Record<string, unknown> = {
        database: dbName,
        collection: p.collection,
        command: p.findOne ? 'findOne' : 'find',
        filter: p.filter ?? {},
        limit: p.limit ?? 100,
      }
      if (p.projection != null) payload.projection = p.projection
      if (p.skip != null) payload.offset = p.skip
      if (p.sort != null) payload.sort = p.sort
      return { action: 'query', payload }
    }
    case 'aggregate':
      return {
        action: 'query',
        payload: {
          database: dbName,
          collection: p.collection,
          command: 'aggregate',
          pipeline: p.pipeline,
          limit: p.limit ?? 1000,
        },
      }
    case 'count':
      return {
        action: 'query',
        payload: {
          database: dbName,
          collection: p.collection,
          command: 'count',
          filter: p.filter ?? {},
        },
      }
    case 'distinct':
      return {
        action: 'query',
        payload: {
          database: dbName,
          collection: p.collection,
          command: 'distinct',
          field: p.field,
          filter: p.filter ?? {},
        },
      }
    case 'insertOne':
      return {
        action: 'mutate',
        payload: {
          op: 'insertOne',
          database: dbName,
          collection: p.collection,
          document: p.document,
        },
      }
    case 'insertMany':
      return {
        action: 'mutate',
        payload: {
          op: 'insertMany',
          database: dbName,
          collection: p.collection,
          document: p.documents,
        },
      }
    case 'updateOne':
    case 'updateMany':
      return {
        action: 'mutate',
        payload: {
          op: p.kind,
          database: dbName,
          collection: p.collection,
          filter: p.filter,
          document: p.update,
        },
      }
    case 'deleteOne':
    case 'deleteMany':
      return {
        action: 'mutate',
        payload: {
          op: p.kind,
          database: dbName,
          collection: p.collection,
          filter: p.filter,
        },
      }
    case 'replaceOne':
      return {
        action: 'mutate',
        payload: {
          op: 'replaceOne',
          database: dbName,
          collection: p.collection,
          filter: p.filter,
          document: p.replacement,
        },
      }
    case 'createIndex': {
      const keyObj = (p.keys ?? {}) as Record<string, unknown>
      const keys = Object.entries(keyObj).map(([field, dir]) => ({
        field,
        dir: typeof dir === 'number' ? dir : String(dir),
      }))
      const opts = (p.options ?? {}) as Record<string, unknown>
      const document: Record<string, unknown> = {
        keys,
        unique: !!opts.unique,
        sparse: !!opts.sparse,
      }
      if (opts.name) document.name = String(opts.name)
      if (opts.expireAfterSeconds != null) document.ttl = Number(opts.expireAfterSeconds)
      return {
        action: 'mutate',
        payload: { op: 'createIndex', database: dbName, collection: p.collection, document },
      }
    }
    case 'dropIndex':
      return {
        action: 'mutate',
        payload: { op: 'dropIndex', database: dbName, collection: p.collection, index: p.index },
      }
    default:
      throw new Error('不支持的 mongo 语句')
  }
}

async function runMongoStatement(stmt: string, signal?: AbortSignal) {
  const parsed = parseMongoShell(stmt)
  if (!isMongoRead(parsed)) {
    try {
      await ElMessageBox.confirm(`确认执行变更？\n${stmt.slice(0, 120)}`, '提示', { type: 'warning' })
    } catch {
      throw new Error('已取消')
    }
  }
  const { action, payload } = mongoPayloadFromParsed(parsed)
  return ws.request(action, { engine: name.value, payload }, { signal })
}

// 手动执行的 query：不限时，可随时取消
let queryAbort: AbortController | null = null
const queryCanceling = ref(false)

function cancelRun() {
  if (!queryAbort || queryCanceling.value) return
  queryCanceling.value = true
  queryAbort.abort()
}

async function runSavedQuery() {
  if (requireQuerySelection.value && !hasSQLSelection.value) {
    ElMessage.warning('请先选中要执行的命令')
    return
  }
  const text = getRunnableSQL()
  const invalid = validateRunnableSQL(text)
  if (invalid) {
    ElMessage.warning(invalid)
    return
  }

  if (caps.value.queryLang === 'mongo-js') {
    const stmts = splitMongoStatements(text)
    if (!stmts.length) {
      ElMessage.warning('没有可执行的语句')
      return
    }
    running.value = true
    error.value = ''
    result.value = null
    stmtResults.value = []
    stmtTotal.value = stmts.length
    queryElapsedMs.value = null
    queryAbort = new AbortController()
    queryCanceling.value = false
    const started = performance.now()
    let stopped = false
    for (let i = 0; i < stmts.length; i++) {
      const stmt = stmts[i]
      const t0 = performance.now()
      try {
        const data = await runMongoStatement(stmt, queryAbort.signal)
        stmtResults.value.push({
          index: i + 1,
          sql: stmt,
          ok: true,
          ms: Math.round(performance.now() - t0),
          data,
        })
        result.value = data
        await nextTick()
      } catch (e: any) {
        const msg = e?.message || String(e)
        stmtResults.value.push({
          index: i + 1,
          sql: stmt,
          ok: false,
          ms: Math.round(performance.now() - t0),
          error: msg,
        })
        stopped = true
        await nextTick()
        break
      }
    }
    queryElapsedMs.value = Math.round(performance.now() - started)
    running.value = false
    queryCanceling.value = false
    if (!stopped && currentQuery.value) {
      await saveCurrentQueryQuiet()
    }
    return
  }

  if (caps.value.queryLang === 'es-dsl') {
    let req: { action: 'query' | 'mutate'; payload: Record<string, unknown> }
    try {
      req = esRequestFromDevTools(text)
    } catch (e: any) {
      ElMessage.warning(e?.message || String(e))
      return
    }
    if (req.action === 'mutate') {
      try {
        await ElMessageBox.confirm(
          `确认执行变更？\n${text.trim().split('\n')[0]}`,
          '提示',
          { type: 'warning' },
        )
      } catch {
        return
      }
    }
    running.value = true
    error.value = ''
    result.value = null
    stmtResults.value = []
    stmtTotal.value = 1
    queryElapsedMs.value = null
    queryAbort = new AbortController()
    queryCanceling.value = false
    const started = performance.now()
    const t0 = performance.now()
    try {
      const data = await ws.request(
        req.action,
        { engine: name.value, payload: req.payload },
        { signal: queryAbort.signal },
      )
      stmtResults.value.push({
        index: 1,
        sql: text.trim(),
        ok: true,
        ms: Math.round(performance.now() - t0),
        data,
      })
      result.value = data
      queryElapsedMs.value = Math.round(performance.now() - started)
      if (currentQuery.value) await saveCurrentQueryQuiet()
    } catch (e: any) {
      const msg = e?.message || String(e)
      stmtResults.value.push({
        index: 1,
        sql: text.trim(),
        ok: false,
        ms: Math.round(performance.now() - t0),
        error: msg,
      })
      queryElapsedMs.value = Math.round(performance.now() - started)
    } finally {
      running.value = false
      queryCanceling.value = false
    }
    return
  }

  if (caps.value.queryLang === 'kafka') {
    let req: { action: 'query' | 'mutate'; payload: Record<string, unknown> }
    try {
      req = parseKafkaQuery(text)
    } catch (e: any) {
      ElMessage.warning(e?.message || String(e))
      return
    }
    if (req.action === 'mutate') {
      try {
        await ElMessageBox.confirm(
          `确认生产消息到 topic ${req.payload.topic}？`,
          '提示',
          { type: 'warning' },
        )
      } catch {
        return
      }
    }
    running.value = true
    error.value = ''
    result.value = null
    stmtResults.value = []
    stmtTotal.value = 1
    queryElapsedMs.value = null
    queryAbort = new AbortController()
    queryCanceling.value = false
    const started = performance.now()
    const t0 = performance.now()
    try {
      const data = await ws.request(
        req.action,
        { engine: name.value, payload: req.payload },
        { signal: queryAbort.signal },
      )
      stmtResults.value.push({
        index: 1,
        sql: text.trim(),
        ok: true,
        ms: Math.round(performance.now() - t0),
        data,
      })
      result.value = data
      queryElapsedMs.value = Math.round(performance.now() - started)
      if (currentQuery.value) await saveCurrentQueryQuiet()
    } catch (e: any) {
      const msg = e?.message || String(e)
      stmtResults.value.push({
        index: 1,
        sql: text.trim(),
        ok: false,
        ms: Math.round(performance.now() - t0),
        error: msg,
      })
      queryElapsedMs.value = Math.round(performance.now() - started)
    } finally {
      running.value = false
      queryCanceling.value = false
    }
    return
  }

  if (caps.value.queryLang === 'redis') {
    const cmds = splitRedisCommands(text)
    if (!cmds.length) {
      ElMessage.warning('没有可执行的命令')
      return
    }
    running.value = true
    error.value = ''
    result.value = null
    stmtResults.value = []
    stmtTotal.value = cmds.length
    queryElapsedMs.value = null
    queryAbort = new AbortController()
    queryCanceling.value = false
    const signal = queryAbort.signal
    const started = performance.now()
    let stopped = false
    for (let i = 0; i < cmds.length; i++) {
      const cmd = cmds[i]
      const t0 = performance.now()
      try {
        const data = await ws.request(
          'query',
          { engine: name.value, payload: { command: cmd } },
          { signal },
        )
        stmtResults.value.push({
          index: i + 1,
          sql: cmd,
          ok: true,
          ms: Math.round(performance.now() - t0),
          data,
        })
        result.value = data
        await nextTick()
      } catch (e: any) {
        const msg = e?.message || String(e)
        stmtResults.value.push({
          index: i + 1,
          sql: cmd,
          ok: false,
          ms: Math.round(performance.now() - t0),
          error: msg,
        })
        stopped = true
        await nextTick()
        break
      }
    }
    queryElapsedMs.value = Math.round(performance.now() - started)
    running.value = false
    queryCanceling.value = false
    if (!stopped && currentQuery.value) {
      await saveCurrentQueryQuiet()
    }
    return
  }

  // 原样拆分；同连接串行执行（事务由语句自身 BEGIN/COMMIT 决定）
  const stmts = splitSQL(text)
  if (!stmts.length) {
    ElMessage.warning('没有可执行的语句')
    return
  }
  running.value = true
  error.value = ''
  result.value = null
  stmtResults.value = []
  stmtTotal.value = stmts.length
  queryElapsedMs.value = null
  queryAbort = new AbortController()
  queryCanceling.value = false
  const signal = queryAbort.signal
  const started = performance.now()
  let stopped = false
  try {
    const batch = await ws.request(
      'sql_batch',
      {
        engine: name.value,
        payload: { statements: stmts, limit: 1000 },
      },
      { signal },
    )
    const results: any[] = Array.isArray(batch?.results) ? batch.results : []
    stopped = !!batch?.stopped
    for (const r of results) {
      const ok = !!r?.ok
      const item: StmtResultItem = {
        index: Number(r?.index) || stmtResults.value.length + 1,
        sql: String(r?.sql || ''),
        ok,
        ms: Number(r?.ms) || 0,
      }
      if (ok) {
        if (r?.kind === 'mutate') {
          item.data = { affected: r.affected, message: r.message || 'ok' }
        } else {
          item.data = {
            columns: r.columns || [],
            rows: r.rows || [],
            limit: r.limit,
            offset: r.offset,
            has_more: r.has_more,
            message: r.message,
          }
        }
        result.value = item.data
      } else {
        item.error = String(r?.error || '执行失败')
      }
      stmtResults.value.push(item)
    }
    if (!results.length) {
      stopped = true
      stmtResults.value.push({
        index: 1,
        sql: stmts[0] || '',
        ok: false,
        ms: 0,
        error: '没有返回结果',
      })
    }
  } catch (e: any) {
    stopped = true
    stmtResults.value.push({
      index: stmtResults.value.length + 1,
      sql: stmts[stmtResults.value.length] || stmts[0] || '',
      ok: false,
      ms: Math.round(performance.now() - started),
      error: e?.message || String(e),
    })
  }
  queryElapsedMs.value = Math.round(performance.now() - started)
  running.value = false
  queryCanceling.value = false
  if (!stopped && currentQuery.value) {
    await saveCurrentQueryQuiet()
  }
}

async function saveCurrentQueryQuiet() {
  const q = currentQuery.value
  if (!q) return
  try {
    const updated = await ws.request('saved_query_update', {
      engine: name.value,
      payload: {
        id: q.id,
        engine: name.value,
        name: q.name,
        sql: sql.value,
      },
    })
    const idx = savedQueries.value.findIndex((item) => item.id === q.id)
    if (idx >= 0) savedQueries.value[idx] = updated
  } catch {
    /* ignore auto-save errors */
  }
}

function startCreateTable() {
  dorisTableForm.value = defaultDorisTableForm()
  chTableForm.value = defaultCHTableForm()
  rwTableForm.value = defaultRWTableForm()
  tablesExpanded.value = true
  panel.value = 'create'
  currentTable.value = ''
  currentMView.value = ''
  currentSink.value = ''
  currentExchange.value = null
  currentGroup.value = ''
  currentQueryId.value = null
  newTableName.value = ''
  schemaTab.value = 'columns'
  error.value = ''
  result.value = null
  colSeq = 1
  indexSeq = 0
  if (caps.value.objectKind === 'topic') {
    kafkaTopicInfo.value = {}
    kafkaPartitionRows.value = []
    topicGroupRows.value = []
    initCreateTopicConfigs()
    schemaRows.value = []
    originSchema.value = []
    indexRows.value = []
    originIndexes.value = []
    return
  }
  if (caps.value.objectKind === 'queue') {
    currentExchange.value = null
    rmqQueueForm.value = { durable: true, autoDelete: false, exclusive: false }
    schemaRows.value = []
    originSchema.value = []
    indexRows.value = []
    originIndexes.value = []
    return
  }
  if (caps.value.objectKind === 'index') {
    schemaRows.value = [
      {
        key: 'new-1',
        originName: '',
        name: 'title',
        type: 'text',
        nullable: true,
        defaultValue: '',
        extra: '',
        comment: '',
        isNew: true,
      },
      {
        key: 'new-2',
        originName: '',
        name: 'created_at',
        type: 'datetime',
        nullable: true,
        defaultValue: '',
        extra: esDefaultDatetimeFormat,
        comment: '',
        isNew: true,
      },
    ]
    colSeq = 2
    originSchema.value = []
    indexRows.value = []
    originIndexes.value = []
    return
  }
  const isCH = engine.value?.type === 'clickhouse'
  const isRW = engine.value?.type === 'risingwave'
  if (isCH) {
    schemaRows.value = [
      {
        key: 'new-1',
        originName: '',
        name: 'id',
        type: 'UInt64',
        nullable: false,
        defaultValue: '',
        extra: '',
        comment: '',
        isNew: true,
      },
      {
        key: 'new-2',
        originName: '',
        name: 'name',
        type: 'String',
        nullable: false,
        defaultValue: '',
        extra: '',
        comment: '',
        isNew: true,
      },
    ]
    colSeq = 2
    indexRows.value = [
      {
        key: 'new-idx-primary',
        originName: '',
        name: 'PRIMARY',
        kind: 'PRIMARY',
        columns: ['id'],
        isNew: true,
      },
    ]
  } else if (isRW) {
    schemaRows.value = [
      {
        key: 'new-1',
        originName: '',
        name: 'id',
        type: 'bigint',
        nullable: false,
        defaultValue: '',
        extra: '',
        comment: '',
        isNew: true,
      },
      {
        key: 'new-2',
        originName: '',
        name: 'name',
        type: 'varchar',
        nullable: true,
        defaultValue: '',
        extra: '',
        comment: '',
        isNew: true,
      },
    ]
    colSeq = 2
    indexRows.value = [
      {
        key: 'new-idx-primary',
        originName: '',
        name: 'PRIMARY',
        kind: 'PRIMARY',
        columns: ['id'],
        isNew: true,
      },
    ]
  } else {
    // MySQL / TiDB / Doris：auto_id 自增主键 + id 唯一索引
    schemaRows.value = [
      {
        key: 'new-1',
        originName: '',
        name: 'auto_id',
        type: 'bigint',
        nullable: false,
        defaultValue: '',
        extra: 'auto_increment',
        comment: '',
        isNew: true,
      },
      {
        key: 'new-2',
        originName: '',
        name: 'id',
        type: 'bigint',
        nullable: false,
        defaultValue: '',
        extra: '',
        comment: '',
        isNew: true,
      },
    ]
    colSeq = 2
    indexRows.value = [
      {
        key: 'new-idx-primary',
        originName: '',
        name: 'PRIMARY',
        kind: 'PRIMARY',
        columns: ['auto_id'],
        isNew: true,
      },
      {
        key: 'new-idx-uk-id',
        originName: '',
        name: 'idx_id',
        kind: 'UNIQUE',
        columns: ['id'],
        isNew: true,
      },
    ]
  }
  originSchema.value = []
  originIndexes.value = []
  nextTick(() => initColumnSortable())
}

function cancelCreateTable() {
  panel.value = ''
  currentTable.value = ''
  currentQueryId.value = null
  newTableName.value = ''
  schemaRows.value = []
  originSchema.value = []
  indexRows.value = []
  originIndexes.value = []
  error.value = ''
  result.value = null
  sqlDialogVisible.value = false
  destroyColumnSortable()
  destroyIndexSortables()
}

const tab = ref<'query' | 'mutate'>('query')
const editor = ref('')
const mutateJSON = ref('')
const treeData = ref<TreeNode[]>([])
const path = ref<Record<string, string>>({})

type StmtResultItem = {
  index: number
  sql: string
  ok: boolean
  ms: number
  data?: any
  error?: string
}

const running = ref(false)
const navRefreshing = ref(false)
const error = ref('')
const result = ref<any>(null)
const queryElapsedMs = ref<number | null>(null)
const stmtResults = ref<StmtResultItem[]>([])
const stmtResultsRef = ref<HTMLElement | null>(null)
const queryResultTableHeight = ref(320)
const stmtTotal = ref(0)
const cellDialogVisible = ref(false)
const cellDialogTitle = ref('')
const cellDialogContent = ref('')

const queryStatusText = computed(() => {
  if (running.value) return ''
  if (!stmtResults.value.length) return ''
  const okCount = stmtResults.value.filter((s) => s.ok).length
  const failCount = stmtResults.value.length - okCount
  const parts = [`完成 ${okCount}/${stmtTotal.value || stmtResults.value.length}`]
  if (failCount) parts.push(`失败 ${failCount}`)
  if (queryElapsedMs.value != null) parts.push(`总耗时 ${queryElapsedMs.value} ms`)
  return parts.join(' · ')
})

// 贴 page-card 内容底边测算，让表格占满屏幕剩余高度
function updateQueryResultTableHeight() {
  void nextTick(() => {
    requestAnimationFrame(() => {
      const el = stmtResultsRef.value
      if (!el) return
      const page = el.closest('.page-card') as HTMLElement | null
      const work = el.closest('.engine-work') as HTMLElement | null
      let bottom = window.innerHeight - 16
      if (page) {
        const pagePad = parseFloat(getComputedStyle(page).paddingBottom) || 0
        bottom = page.getBoundingClientRect().bottom - pagePad
      }
      if (work) {
        const workPad = parseFloat(getComputedStyle(work).paddingBottom) || 0
        bottom -= workPad
      }
      const available = Math.floor(bottom - el.getBoundingClientRect().top)
      if (available <= 0) return
      const headEl = el.querySelector('.stmt-result-head') as HTMLElement | null
      const sqlEl = el.querySelector('.stmt-result-sql') as HTMLElement | null
      const cursorEl = el.querySelector('.stmt-result-cursor') as HTMLElement | null
      const overhead =
        (headEl?.offsetHeight || 36) +
        (sqlEl?.offsetHeight || 0) +
        (cursorEl?.offsetHeight || 0) +
        2
      const tableCount = stmtResults.value.filter(
        (s) => s.ok && stmtResultRows(s).length > 0,
      ).length
      const next =
        tableCount <= 1
          ? available - overhead
          : Math.floor((available - 12 * (tableCount - 1)) / tableCount) - overhead
      queryResultTableHeight.value = Math.max(160, next)
    })
  })
}

watch(
  [stmtResults, queryEditorHeight],
  () => {
    updateQueryResultTableHeight()
  },
  { deep: true },
)

watch(
  [tableDataRows, tableDataEditorHeight, schemaTab, esIndexTab, mviewTab, panel],
  () => {
    updateTableDataResultTableHeight()
  },
)

function pretty(v: any) {
  return JSON.stringify(v, null, 2)
}

function stmtResultColumns(item: StmtResultItem): string[] {
  const cols = item.data?.columns
  if (Array.isArray(cols) && cols.length) return cols.map(String)
  const docs = item.data?.docs
  if (Array.isArray(docs) && docs.length) {
    const keys = new Set<string>()
    for (const d of docs.slice(0, 50)) {
      if (d && typeof d === 'object') {
        Object.keys(d).forEach((k) => keys.add(k))
      }
    }
    return Array.from(keys)
  }
  return []
}

function formatCellDisplay(v: any): string {
  if (v === null || v === undefined) return 'NULL'
  if (typeof v === 'object') {
    try {
      return JSON.stringify(v)
    } catch {
      return String(v)
    }
  }
  const s = String(v)
  return s.length > 200 ? `${s.slice(0, 200)}…` : s
}

function stmtResultRows(item: StmtResultItem): Record<string, any>[] {
  const docs = item.data?.docs
  if (Array.isArray(docs) && docs.length) {
    const cols = stmtResultColumns(item)
    return docs.map((d: any, idx: number) => {
      const obj: Record<string, any> = { __rawDoc: d, __i: idx }
      cols.forEach((c) => {
        obj[c] = formatCellDisplay(d?.[c])
      })
      return obj
    })
  }
  const cols = stmtResultColumns(item)
  const rows = item.data?.rows
  if (!cols.length || !Array.isArray(rows)) return []
  return rows.map((r: any[], idx: number) => {
    const obj: Record<string, any> = { __raw: r, __i: idx }
    cols.forEach((c, i) => {
      obj[c] = formatCellDisplay(r?.[i])
    })
    return obj
  })
}

function formatStmtSummary(data: any): string {
  if (!data) return '无结果'
  if (Array.isArray(data.docs)) return data.docs.length ? `${data.docs.length} 文档` : '无文档'
  if (data.affected != null) return `影响 ${data.affected} 行`
  if (data.message) return String(data.message)
  return '执行完成（无结果集）'
}

function formatMaybeJSON(v: any): string {
  if (v === null || v === undefined) return 'NULL'
  if (typeof v === 'object') {
    try {
      return JSON.stringify(v, null, 2)
    } catch {
      return String(v)
    }
  }
  const s = String(v)
  const t = s.trim()
  if (
    (t.startsWith('{') && t.endsWith('}')) ||
    (t.startsWith('[') && t.endsWith(']'))
  ) {
    return prettyJsonPreserveInts(s)
  }
  return s
}

function onStmtCellDblClick(
  item: StmtResultItem,
  row: Record<string, any>,
  column: { property?: string },
) {
  const prop = column.property
  if (!prop || prop.startsWith('__')) return
  let raw: any
  if (row.__rawDoc) {
    raw = row.__rawDoc?.[prop]
  } else {
    const cols = stmtResultColumns(item)
    const idx = cols.indexOf(prop)
    raw = idx >= 0 ? row.__raw?.[idx] : row[prop]
  }
  cellDialogTitle.value = `#${item.index} · ${prop}`
  cellDialogContent.value = formatMaybeJSON(raw)
  cellDialogVisible.value = true
}

function downloadResultJSON() {
  if (!stmtResults.value.length) {
    ElMessage.warning('没有可下载的结果')
    return
  }
  const payload = stmtResults.value.map((s) => ({
    index: s.index,
    ok: s.ok,
    ms: s.ms,
    sql: s.sql,
    data: s.data ?? null,
    error: s.error ?? null,
  }))
  const blob = new Blob([JSON.stringify(payload, null, 2)], { type: 'application/json;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  const qname = currentQuery.value?.name || 'query'
  a.href = url
  a.download = `${qname}-${Date.now()}.json`
  a.click()
  URL.revokeObjectURL(url)
}

function quoteIdent(s: string) {
  if (caps.value.quoteStyle === 'pg') {
    return '"' + s.replace(/"/g, '""') + '"'
  }
  return '`' + s.replace(/`/g, '``') + '`'
}

function tableRef() {
  const t = panel.value === 'create' ? newTableName.value.trim() : currentTable.value
  if (caps.value.quoteStyle === 'pg') {
    // RisingWave: database 是库名，schema 固定为 public
    return `${quoteIdent('public')}.${quoteIdent(t)}`
  }
  const db = database.value
  return db ? `${quoteIdent(db)}.${quoteIdent(t)}` : quoteIdent(t)
}

function balancedParens(text: string): boolean {
  let depth = 0
  let inQuote = false
  for (let i = 0; i < text.length; i++) {
    const ch = text[i]
    if (ch === "'" ) {
      if (inQuote && text[i + 1] === "'") {
        i += 1
        continue
      }
      inQuote = !inQuote
      continue
    }
    if (inQuote) continue
    if (ch === '(') depth += 1
    else if (ch === ')') {
      depth -= 1
      if (depth < 0) return false
    }
  }
  return depth === 0 && !inQuote
}

function validateColumn(c: ColumnDef, index: number): string | null {
  const label = `第 ${index + 1} 列`
  const name = c.name.trim()
  const type = c.type.trim()
  if (!name) return `${label}：字段名不能为空`
  if (!/^[A-Za-z_][A-Za-z0-9_$]*$/.test(name)) {
    return `${label}：字段名不合法（需以字母或下划线开头）`
  }
  if (!type) return `${label}：类型不能为空`
  if (!balancedParens(type)) {
    return `${label}：类型括号/引号不匹配，例如应为 varchar(64) / decimal(18,5)`
  }
  if (!/^[A-Za-z][A-Za-z0-9]*(?:\s*\([\s\S]*\))?(?:\s+[A-Za-z0-9_]+)*$/.test(type)) {
    return `${label}：类型格式不合法`
  }
  if (engine.value?.type === 'risingwave') {
    // RisingWave 实测：CHAR 不支持；varchar / numeric / timestamp 等不接受长度/精度参数
    if (/^char(?!acter\s+varying\b)/i.test(type)) {
      return `${label}：RisingWave 不支持 CHAR，请使用 varchar`
    }
    if (/^(varchar|character\s+varying|numeric|decimal|timestamp|timestamptz|time|varbinary|bit)\s*\(/i.test(type)) {
      return `${label}：RisingWave 的 ${type.split('(')[0].trim()} 不支持参数，请去掉括号（如 varchar、numeric）`
    }
  }
  const { base: typeBase, param: typeParam } = splitColumnType(type)
  const paramSpec = getTypeParamSpecByBase(typeBase)
  if (paramSpec?.required && !typeParam.trim()) {
    return `${label}：${typeBase} 必须填写参数（例如 ${paramSpec.defaultParam}）`
  }
  if (/\(\s*\)/.test(type) && !/^(enum|set)\s*\(/i.test(type)) {
    return `${label}：类型括号内不能为空`
  }
  const lengthTypes = /^(varchar|char|varbinary|binary|decimal|numeric|fixedstring|datetime64)\b/i
  // RisingWave（PG 风格）的 varchar / numeric 等不要求写长度
  if (engine.value?.type !== 'risingwave' && lengthTypes.test(type) && !/\(/.test(type)) {
    return `${label}：${type.split(/\s+/)[0]} 需要参数，例如 ${paramSpec?.defaultParam || '64'}`
  }
  const lenMatch = type.match(/^(varchar|char|varbinary|binary|fixedstring)\s*\(\s*(\d+)\s*\)/i)
  if (lenMatch) {
    const n = Number(lenMatch[2])
    if (!Number.isFinite(n) || n <= 0) return `${label}：长度必须为正整数`
  }
  const dt64Match = type.match(/^datetime64\s*\(\s*(\d+)\s*\)/i)
  if (dt64Match) {
    const p = Number(dt64Match[1])
    if (!Number.isFinite(p) || p < 0 || p > 9) return `${label}：DateTime64 精度需在 0~9`
  }
  const decMatch = type.match(/^(decimal|numeric)\s*\(\s*(\d+)\s*(?:,\s*(\d+)\s*)?\)/i)
  if (decMatch) {
    const p = Number(decMatch[2])
    const s = decMatch[3] === undefined ? 0 : Number(decMatch[3])
    if (!Number.isFinite(p) || p <= 0 || p > 65) return `${label}：decimal 精度需在 1~65`
    if (!Number.isFinite(s) || s < 0 || s > p) return `${label}：decimal 标度需在 0~精度之间`
  }
  if (c.defaultValue.trim() !== '' && !c.nullable && /^null$/i.test(c.defaultValue.trim())) {
    return `${label}：NOT NULL 字段不能默认 NULL`
  }
  return null
}

function validateSchemaRows(rows: ColumnDef[]): string | null {
  if (!rows.length) return '至少保留一个字段'
  const names = new Set<string>()
  for (let i = 0; i < rows.length; i++) {
    const err = validateColumn(rows[i], i)
    if (err) return err
    const lower = rows[i].name.trim().toLowerCase()
    if (names.has(lower)) return `字段名重复：${rows[i].name.trim()}`
    names.add(lower)
  }
  return null
}

function validateSQLText(text: string): string | null {
  const stmts = splitSQL(text)
  if (!stmts.length) return 'SQL 为空'
  for (const stmt of stmts) {
    if (!balancedParens(stmt)) {
      return `SQL 括号/引号不匹配：${stmt.slice(0, 80)}`
    }
    if (/\b(varchar|char|decimal|numeric|varbinary|binary)\s*\([^)]*$/i.test(stmt)) {
      return `类型定义不完整：${stmt.slice(0, 80)}`
    }
  }
  return null
}

function formatDefaultExpr(raw: string, engineType?: string): string {
  const v = raw.trim()
  if (v === "''") return "''"
  if (/^(NULL|true|false)$/i.test(v) || /^-?\d+(\.\d+)?$/.test(v)) return v
  if (engineType === 'clickhouse' && /^(now\(\)|today\(\))$/i.test(v)) return v
  if (engineType === 'risingwave' && /^(now\(\)|current_timestamp)$/i.test(v)) return v
  if (/^CURRENT_TIMESTAMP(\(\d*\))?$/i.test(v)) return v
  return `'${v.replace(/'/g, "''")}'`
}

function columnSQL(c: ColumnDef) {
  const name = quoteIdent(c.name.trim())
  let type = c.type.trim()
  if (engine.value?.type === 'clickhouse') {
    // ClickHouse：可空用 Nullable(T)
    if (c.nullable && !/^Nullable\s*\(/i.test(type)) {
      type = `Nullable(${type})`
    }
    let sql = `${name} ${type}`
    if (c.defaultValue !== '') {
      sql += ` DEFAULT ${formatDefaultExpr(c.defaultValue, 'clickhouse')}`
    }
    if (c.comment) sql += ` COMMENT '${c.comment.replace(/'/g, "''")}'`
    return sql
  }
  if (engine.value?.type === 'risingwave') {
    // RisingWave 列定义不支持 COMMENT 子句（用 COMMENT ON COLUMN）
    let sql = `${name} ${type}`
    if (!c.nullable) sql += ' NOT NULL'
    if (c.defaultValue !== '') {
      sql += ` DEFAULT ${formatDefaultExpr(c.defaultValue, 'risingwave')}`
    }
    return sql
  }
  let sql = `${name} ${type}`
  sql += c.nullable ? ' NULL' : ' NOT NULL'
  if (c.defaultValue !== '') {
    sql += ` DEFAULT ${formatDefaultExpr(c.defaultValue, engine.value?.type)}`
  }
  const extra = (c.extra || '').trim()
  if (extra) sql += ` ${extra}`
  if (c.comment) sql += ` COMMENT '${c.comment.replace(/'/g, "''")}'`
  return sql
}

function keyColumnsForCreate(): string[] {
  const primary = indexRows.value.find((i) => i.kind === 'PRIMARY')
  const cols = (primary?.columns || []).map((c) => c.trim()).filter(Boolean)
  if (cols.length) return cols
  const first = schemaRows.value[0]?.name.trim()
  return first ? [first] : []
}

function positionSQL(i: number): string {
  if (i === 0) return ' FIRST'
  return ` AFTER ${quoteIdent(schemaRows.value[i - 1].name.trim())}`
}

function originPrevKey(key: string, currentKeys: Set<string>): string | null {
  const idx = originSchema.value.findIndex((c) => c.key === key)
  if (idx < 0) return null
  for (let j = idx - 1; j >= 0; j--) {
    if (currentKeys.has(originSchema.value[j].key)) return originSchema.value[j].key
  }
  return null
}

function buildAlterSQL(): string[] {
  const stmts: string[] = []
  const table = tableRef()
  const originMap = new Map(originSchema.value.map((c) => [c.key, c]))
  const currentKeys = new Set(schemaRows.value.map((c) => c.key))

  for (const old of originSchema.value) {
    if (!currentKeys.has(old.key)) {
      stmts.push(`ALTER TABLE ${table} DROP COLUMN ${quoteIdent(old.originName)}`)
    }
  }

  if (engine.value?.type === 'risingwave') {
    for (const cur of schemaRows.value) {
      const colName = quoteIdent(cur.name.trim())
      if (cur.isNew || !originMap.has(cur.key)) {
        stmts.push(`ALTER TABLE ${table} ADD COLUMN ${columnSQL(cur)}`)
        if (cur.comment.trim()) {
          stmts.push(
            `COMMENT ON COLUMN ${table}.${colName} IS '${cur.comment.trim().replace(/'/g, "''")}'`,
          )
        }
        continue
      }
      const old = originMap.get(cur.key)!
      if (cur.name !== old.originName) {
        stmts.push(`ALTER TABLE ${table} RENAME COLUMN ${quoteIdent(old.originName)} TO ${colName}`)
      }
      if (cur.type.trim() !== old.type.trim()) {
        stmts.push(`ALTER TABLE ${table} ALTER COLUMN ${colName} TYPE ${cur.type.trim()}`)
      }
      if (cur.nullable !== old.nullable) {
        stmts.push(`ALTER TABLE ${table} ALTER COLUMN ${colName} ${cur.nullable ? 'DROP NOT NULL' : 'SET NOT NULL'}`)
      }
      if (cur.defaultValue !== old.defaultValue) {
        const v = cur.defaultValue.trim()
        if (v === '') {
          stmts.push(`ALTER TABLE ${table} ALTER COLUMN ${colName} DROP DEFAULT`)
        } else {
          stmts.push(`ALTER TABLE ${table} ALTER COLUMN ${colName} SET DEFAULT ${formatDefaultExpr(v, 'risingwave')}`)
        }
      }
      if (cur.comment !== old.comment) {
        const cmt = cur.comment.trim()
        stmts.push(
          cmt
            ? `COMMENT ON COLUMN ${table}.${colName} IS '${cmt.replace(/'/g, "''")}'`
            : `COMMENT ON COLUMN ${table}.${colName} IS NULL`,
        )
      }
    }
    return stmts
  }

  for (let i = 0; i < schemaRows.value.length; i++) {
    const cur = schemaRows.value[i]
    const pos = positionSQL(i)
    if (cur.isNew || !originMap.has(cur.key)) {
      stmts.push(`ALTER TABLE ${table} ADD COLUMN ${columnSQL(cur)}${pos}`)
      continue
    }
    const old = originMap.get(cur.key)!
    const renamed = cur.name !== old.originName
    const moved = originPrevKey(cur.key, currentKeys) !== (i === 0 ? null : schemaRows.value[i - 1].key)
    const changed =
      renamed ||
      moved ||
      cur.type !== old.type ||
      cur.nullable !== old.nullable ||
      cur.defaultValue !== old.defaultValue ||
      (cur.extra || '') !== (old.extra || '') ||
      cur.comment !== old.comment
    if (!changed) continue
    if (renamed) {
      stmts.push(
        `ALTER TABLE ${table} CHANGE COLUMN ${quoteIdent(old.originName)} ${columnSQL(cur)}${pos}`,
      )
    } else {
      stmts.push(`ALTER TABLE ${table} MODIFY COLUMN ${columnSQL(cur)}${pos}`)
    }
  }
  return stmts
}

function dropIndexSQL(idx: IndexDef): string {
  const table = tableRef()
  if (engine.value?.type === 'risingwave') {
    return `DROP INDEX ${objectRef(idx.originName)}`
  }
  if (engine.value?.type === 'doris' || engine.value?.type === 'clickhouse') {
    // KEY / ORDER BY 不能靠 DROP INDEX 改；只处理二级/跳数索引
    return `ALTER TABLE ${table} DROP INDEX ${quoteIdent(idx.originName)}`
  }
  if (idx.kind === 'PRIMARY' || idx.originName.toUpperCase() === 'PRIMARY') {
    return `ALTER TABLE ${table} DROP PRIMARY KEY`
  }
  return `ALTER TABLE ${table} DROP INDEX ${quoteIdent(idx.originName)}`
}

function clickhouseSkipExpr(idx: IndexDef): string {
  // 跳数索引表达式：单列直接用标识符；多列用 tuple
  const cols = idx.columns.map((c) => c.trim()).filter(Boolean)
  if (cols.length === 1) return quoteIdent(cols[0])
  return `(${cols.map((c) => quoteIdent(c)).join(', ')})`
}

function addIndexSQL(idx: IndexDef): string {
  const table = tableRef()
  const cols = idx.columns.map((c) => quoteIdent(c.trim())).join(', ')
  if (engine.value?.type === 'risingwave') {
    return `CREATE INDEX ${quoteIdent(idx.name.trim())} ON ${table} (${cols})`
  }
  if (engine.value?.type === 'doris') {
    return `ALTER TABLE ${table} ADD INDEX ${quoteIdent(idx.name.trim())} (${cols}) USING INVERTED`
  }
  if (engine.value?.type === 'clickhouse') {
    const typ = (idx.skipType || 'bloom_filter').trim() || 'bloom_filter'
    const gran = Number(idx.granularity) > 0 ? Number(idx.granularity) : 1
    const name = quoteIdent(idx.name.trim())
    // ADD 后 MATERIALIZE，否则索引元数据在但未构建
    return [
      `ALTER TABLE ${table} ADD INDEX ${name} ${clickhouseSkipExpr(idx)} TYPE ${typ} GRANULARITY ${gran}`,
      `ALTER TABLE ${table} MATERIALIZE INDEX ${name}`,
    ].join(';\n')
  }
  if (idx.kind === 'PRIMARY') {
    return `ALTER TABLE ${table} ADD PRIMARY KEY (${cols})`
  }
  if (idx.kind === 'UNIQUE') {
    return `ALTER TABLE ${table} ADD UNIQUE INDEX ${quoteIdent(idx.name.trim())} (${cols})`
  }
  return `ALTER TABLE ${table} ADD INDEX ${quoteIdent(idx.name.trim())} (${cols})`
}

function indexSignature(idx: IndexDef): string {
  const name = idx.kind === 'PRIMARY' ? 'primary' : idx.name.trim().toLowerCase()
  return [
    idx.kind,
    name,
    idx.columns.map((c) => c.trim()).join(','),
    idx.skipType || '',
    String(idx.granularity ?? ''),
  ].join('|')
}

function buildIndexSQL(): string[] {
  const stmts: string[] = []
  const typ = engine.value?.type
  const skipPrimary = typ === 'doris' || typ === 'clickhouse' || typ === 'risingwave'
  const originMap = new Map(originIndexes.value.map((i) => [i.key, i]))
  const currentKeys = new Set(indexRows.value.map((i) => i.key))

  for (const old of originIndexes.value) {
    if (!currentKeys.has(old.key)) {
      if (skipPrimary && old.kind === 'PRIMARY') continue
      stmts.push(dropIndexSQL(old))
    }
  }

  for (const cur of indexRows.value) {
    if (skipPrimary && cur.kind === 'PRIMARY') continue
    if (cur.isNew || !originMap.has(cur.key)) {
      const sql = addIndexSQL(cur)
      for (const part of splitSQL(sql)) stmts.push(part)
      continue
    }
    const old = originMap.get(cur.key)!
    if (indexSignature(old) === indexSignature(cur)) continue
    stmts.push(dropIndexSQL(old))
    for (const part of splitSQL(addIndexSQL(cur))) stmts.push(part)
  }
  return stmts
}

function validateIndexes(rows: IndexDef[]): string | null {
  const names = new Set<string>()
  let primaryCount = 0
  const typ = engine.value?.type
  const isDoris = typ === 'doris'
  const isCH = typ === 'clickhouse'
  const isRW = typ === 'risingwave'
  for (let i = 0; i < rows.length; i++) {
    const idx = rows[i]
    const label = `第 ${i + 1} 个索引`
    if (!idx.columns.length) return `${label}：至少选择一个字段`
    if (idx.kind === 'PRIMARY') {
      primaryCount += 1
      if (primaryCount > 1) {
        if (isDoris) return '只能有一个 DUPLICATE KEY'
        if (isCH) return '只能有一个 ORDER BY'
        return '只能有一个主键'
      }
      continue
    }
    if (isRW && idx.kind !== 'INDEX') {
      return `${label}：RisingWave 二级索引仅支持普通索引`
    }
    if (isDoris && idx.kind !== 'INDEX') {
      return `${label}：Doris 仅支持倒排索引`
    }
    if (isCH && idx.kind !== 'INDEX') {
      return `${label}：ClickHouse 二级索引请用跳数索引`
    }
    if (isCH) {
      const st = (idx.skipType || '').trim()
      if (!st) return `${label}：请选择跳数类型`
      if (!clickhouseSkipTypes.includes(st) && !/^[A-Za-z_][\w]*$/.test(st)) {
        return `${label}：跳数类型不合法`
      }
      const g = Number(idx.granularity)
      if (!Number.isFinite(g) || g < 1) return `${label}：粒度需为正整数`
    }
    const name = idx.name.trim()
    if (!name) return `${label}：索引名不能为空`
    if (!/^[A-Za-z_][A-Za-z0-9_$]*$/.test(name)) return `${label}：索引名不合法`
    const lower = name.toLowerCase()
    if (names.has(lower)) return `索引名重复：${name}`
    names.add(lower)
  }
  if (isDoris && panel.value === 'create' && primaryCount < 1) {
    return '请设置 DUPLICATE KEY（至少一个字段）'
  }
  if (isCH && panel.value === 'create' && primaryCount < 1) {
    return '请设置 ORDER BY（至少一个字段）'
  }
  return null
}

function addColumn() {
  colSeq += 1
  const typ = engine.value?.type
  schemaRows.value.push({
    key: `new-${colSeq}`,
    originName: '',
    name: `col_${colSeq}`,
    type: typ === 'clickhouse' ? 'String' : typ === 'risingwave' ? 'varchar' : 'varchar(255)',
    nullable: typ !== 'clickhouse',
    defaultValue: '',
    extra: '',
    comment: '',
    isNew: true,
  })
  schemaTab.value = 'columns'
}

function removeColumn(index: number) {
  const removed = schemaRows.value[index]
  schemaRows.value.splice(index, 1)
  if (removed) {
    for (const idx of indexRows.value) {
      idx.columns = idx.columns.filter((c) => c !== removed.name)
    }
  }
}

function destroyColumnSortable() {
  columnSortable?.destroy()
  columnSortable = null
}

function initColumnSortable() {
  destroyColumnSortable()
  nextTick(() => {
    const root = schemaTableRef.value?.$el as HTMLElement | undefined
    const tbody = root?.querySelector('.el-table__body-wrapper tbody') as HTMLElement | null
    if (!tbody) return
    columnSortable = Sortable.create(tbody, {
      handle: '.drag-handle',
      animation: 150,
      ghostClass: 'drag-ghost',
      onEnd(evt) {
        const { oldIndex, newIndex } = evt
        if (oldIndex == null || newIndex == null || oldIndex === newIndex) return
        const rows = schemaRows.value.slice()
        const [item] = rows.splice(oldIndex, 1)
        rows.splice(newIndex, 0, item)
        schemaRows.value = rows
        nextTick(() => initColumnSortable())
      },
    })
  })
}

function destroyIndexSortables() {
  for (const s of indexSortables.values()) s.destroy()
  indexSortables.clear()
}

function bindIndexColsSortable(row: IndexDef, el: HTMLElement | null) {
  const prev = indexSortables.get(row.key)
  prev?.destroy()
  indexSortables.delete(row.key)
  if (!el) return
  indexSortables.set(
    row.key,
    Sortable.create(el, {
      handle: '.drag-handle',
      animation: 150,
      ghostClass: 'drag-ghost',
      onEnd(evt) {
        const { oldIndex, newIndex } = evt
        if (oldIndex == null || newIndex == null || oldIndex === newIndex) return
        const cols = row.columns.slice()
        const [item] = cols.splice(oldIndex, 1)
        cols.splice(newIndex, 0, item)
        row.columns = cols
      },
    }),
  )
}

function addIndex() {
  indexSeq += 1
  const isCH = engine.value?.type === 'clickhouse'
  indexRows.value.push({
    key: `new-idx-${indexSeq}`,
    originName: '',
    name: `idx_${indexSeq}`,
    kind: 'INDEX',
    columns: [],
    skipType: isCH ? 'bloom_filter' : undefined,
    granularity: isCH ? 1 : undefined,
    isNew: true,
  })
  schemaTab.value = 'indexes'
}

function removeIndex(index: number) {
  indexRows.value.splice(index, 1)
}

function onIndexKindChange(row: IndexDef) {
  if (row.kind === 'PRIMARY') {
    row.name = 'PRIMARY'
  } else if (row.name === 'PRIMARY') {
    indexSeq += 1
    row.name = `idx_${indexSeq}`
  }
}

function availableIndexColumns(row: IndexDef) {
  const used = new Set(row.columns)
  return columnNameOptions.value.filter((c) => !used.has(c))
}

function addIndexColumn(row: IndexDef, col: string) {
  if (!col || row.columns.includes(col)) return
  row.columns = [...row.columns, col]
}

function removeIndexColumn(row: IndexDef, index: number) {
  row.columns = row.columns.filter((_, i) => i !== index)
}

function parseIndexes(result: any): IndexDef[] {
  const cols: string[] = result?.columns || []
  const rows: any[][] = result?.rows || []
  const col = (name: string) => cols.findIndex((c) => c.toLowerCase() === name.toLowerCase())
  const iKey = col('Key_name')
  const iNonUnique = col('Non_unique')
  const iSeq = col('Seq_in_index')
  const iColumn = col('Column_name')
  const iType = col('Index_type')
  const iExpr = col('expression')
  if (iKey < 0) return []

  const grouped = new Map<
    string,
    IndexDef & { seq: { seq: number; col: string }[]; skipType?: string }
  >()
  let rowOrd = 0
  for (const r of rows) {
    rowOrd += 1
    const keyName = String(r[iKey] ?? '').trim()
    if (!keyName) continue
    const rawNU = iNonUnique >= 0 ? r[iNonUnique] : null
    // Doris 倒排索引 Non_unique/Seq 常为空，空串 Number('')===0 会误判 UNIQUE
    const nonUnique =
      rawNU === '' || rawNU == null || rawNU === undefined ? 1 : Number(rawNU)
    const rawSeq = iSeq >= 0 ? r[iSeq] : null
    const seq =
      rawSeq === '' || rawSeq == null || rawSeq === undefined ? rowOrd : Number(rawSeq)
    let column = iColumn >= 0 ? String(r[iColumn] ?? '').trim() : ''
    // ClickHouse 跳数索引 Column_name 常为空，字段在 expression
    if ((!column || column === '<nil>' || column === 'null') && iExpr >= 0) {
      column = String(r[iExpr] ?? '').trim()
    }
    if (column === '<nil>' || column === 'null') column = ''
    const indexType = iType >= 0 ? String(r[iType] ?? '').toUpperCase() : ''
    let kind: IndexKind = 'INDEX'
    let skipType: string | undefined
    if (keyName.toUpperCase() === 'PRIMARY' || indexType === 'PRIMARY') {
      kind = 'PRIMARY'
    } else if (indexType === 'INVERTED') {
      kind = 'INDEX'
    } else if (
      indexType === 'BLOOM_FILTER' ||
      indexType === 'MINMAX' ||
      indexType === 'SET' ||
      indexType === 'NGRAMBF_V1' ||
      indexType === 'TOKENBF_V1'
    ) {
      kind = 'INDEX'
      skipType = indexType.toLowerCase()
    } else if (nonUnique === 0) {
      kind = 'UNIQUE'
    }
    let g = grouped.get(keyName)
    if (!g) {
      g = {
        key: `idx-${keyName}`,
        originName: keyName,
        name: keyName,
        kind,
        columns: [],
        skipType,
        granularity: skipType ? 1 : undefined,
        seq: [],
      }
      grouped.set(keyName, g)
    }
    if (column) g.seq.push({ seq, col: column })
  }
  return [...grouped.values()].map((g) => {
    g.seq.sort((a, b) => a.seq - b.seq)
    return {
      key: g.key,
      originName: g.originName,
      name: g.name,
      kind: g.kind,
      columns: g.seq.map((s) => s.col),
      skipType: g.skipType,
      granularity: g.granularity,
    }
  })
}

function parseShowCreateSQL(result: any): string {
  const cols: string[] = Array.isArray(result?.columns) ? result.columns : []
  const rows: any[][] = Array.isArray(result?.rows) ? result.rows : []
  if (!rows.length || !Array.isArray(rows[0])) return ''
  const row = rows[0]
  let idx = cols.findIndex((c) => /create\s*table/i.test(String(c)))
  if (idx < 0) idx = cols.findIndex((c) => /create/i.test(String(c)))
  if (idx < 0) idx = row.findIndex((v: any) => /^\s*create\s+table\b/i.test(String(v ?? '')))
  if (idx < 0) idx = Math.min(1, row.length - 1)
  return String(row[idx] ?? '').trim()
}

function buildCreateTableSQL(): string {
  const typ = engine.value?.type
  const lines: string[] = []
  for (const c of schemaRows.value) {
    lines.push(`  ${columnSQL(c)}`)
  }

  if (typ === 'clickhouse') {
    for (const idx of indexRows.value) {
      if (idx.kind === 'PRIMARY') continue
      const typName = (idx.skipType || 'bloom_filter').trim() || 'bloom_filter'
      const gran = Number(idx.granularity) > 0 ? Number(idx.granularity) : 1
      lines.push(
        `  INDEX ${quoteIdent(idx.name.trim())} ${clickhouseSkipExpr(idx)} TYPE ${typName} GRANULARITY ${gran}`,
      )
    }
    const orderCols = keyColumnsForCreate().map((c) => quoteIdent(c)).join(', ')
    const f = chTableForm.value
    const mt = isMergeTreeEngine(f.engine)
    // 子句顺序需符合 ClickHouse 语法：PARTITION BY → ORDER BY → TTL → SETTINGS → COMMENT
    const tail: string[] = [`ENGINE = ${chEngineExpr(f.engine, f.params)}`]
    if (mt) {
      if (f.partitionBy.trim()) tail.push(`PARTITION BY ${f.partitionBy.trim()}`)
      tail.push(`ORDER BY (${orderCols || quoteIdent('id')})`)
      if (f.ttl.trim()) tail.push(`TTL ${f.ttl.trim()}`)
      tail.push(`SETTINGS ${buildCHTableSettings().join(', ')}`)
    }
    if (f.comment.trim()) tail.push(`COMMENT '${f.comment.trim().replace(/\\/g, '\\\\').replace(/'/g, "''")}'`)
    return [`CREATE TABLE ${tableRef()} (`, lines.join(',\n'), `)`, ...tail].join('\n')
  }

  if (typ === 'doris') {
    const keyCols = keyColumnsForCreate()
    const keyList = keyCols.map((c) => quoteIdent(c)).join(', ')
    const hashCol = quoteIdent(keyCols[0] || schemaRows.value[0]?.name.trim() || 'id')
    for (const idx of indexRows.value) {
      if (idx.kind === 'PRIMARY') continue
      const cols = idx.columns.map((c) => quoteIdent(c.trim())).join(', ')
      lines.push(`  INDEX ${quoteIdent(idx.name.trim())} (${cols}) USING INVERTED`)
    }
    return [
      `CREATE TABLE ${tableRef()} (`,
      lines.join(',\n'),
      `) ENGINE=OLAP`,
      `DUPLICATE KEY(${keyList})`,
      `DISTRIBUTED BY HASH(${hashCol}) BUCKETS 10`,
      ...propertiesBlock(buildDorisTableProperties()),
    ].join('\n')
  }

  if (typ === 'risingwave') {
    const f = rwTableForm.value
    const pk = indexRows.value.find((i) => i.kind === 'PRIMARY')
    const pkCols = (pk?.columns || []).map((c) => quoteIdent(c.trim())).filter(Boolean)
    if (pkCols.length) {
      lines.push(`  PRIMARY KEY (${pkCols.join(', ')})`)
    }
    if (f.watermarkCol.trim() && f.watermarkExpr.trim()) {
      lines.push(`  WATERMARK FOR ${quoteIdent(f.watermarkCol.trim())} AS ${f.watermarkExpr.trim()}`)
    }
    const createLines: string[] = [`CREATE TABLE ${tableRef()} (`, lines.join(',\n'), `)`]
    if (f.appendOnly) createLines.push('APPEND ONLY')
    const withItems = buildRWTableWith()
    if (withItems.length) {
      createLines.push('WITH (', ...withItems.map((p, i) => `  ${p}${i < withItems.length - 1 ? ',' : ''}`), ')')
    }
    const stmts: string[] = [createLines.join('\n')]
    // 二级索引和注释在建表之后执行
    for (const idx of indexRows.value) {
      if (idx.kind === 'PRIMARY') continue
      const cols = idx.columns.map((c) => quoteIdent(c.trim())).join(', ')
      stmts.push(`CREATE INDEX ${quoteIdent(idx.name.trim())} ON ${tableRef()} (${cols})`)
    }
    if (f.comment.trim()) {
      stmts.push(`COMMENT ON TABLE ${tableRef()} IS '${f.comment.trim().replace(/'/g, "''")}'`)
    }
    for (const c of schemaRows.value) {
      if (c.comment.trim()) {
        stmts.push(
          `COMMENT ON COLUMN ${tableRef()}.${quoteIdent(c.name.trim())} IS '${c.comment.trim().replace(/'/g, "''")}'`,
        )
      }
    }
    return stmts.join(';\n\n')
  }

  for (const idx of indexRows.value) {
    const cols = idx.columns.map((c) => quoteIdent(c.trim())).join(', ')
    if (idx.kind === 'PRIMARY') {
      lines.push(`  PRIMARY KEY (${cols})`)
    } else if (idx.kind === 'UNIQUE') {
      lines.push(`  UNIQUE INDEX ${quoteIdent(idx.name.trim())} (${cols})`)
    } else {
      lines.push(`  INDEX ${quoteIdent(idx.name.trim())} (${cols})`)
    }
  }
  return `CREATE TABLE ${tableRef()} (\n${lines.join(',\n')}\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`
}

function saveSchema(opts?: { quiet?: boolean }) {
  if (caps.value.objectKind === 'collection') {
    void saveMongoIndexes()
    return
  }
  if (caps.value.objectKind === 'index') {
    void saveEsMapping(opts)
    return
  }
  if (caps.value.objectKind === 'topic') {
    void saveKafkaTopicConfigs()
    return
  }
  if (caps.value.objectKind === 'queue') {
    void saveCreateQueue()
    return
  }
  error.value = ''
  if (panel.value === 'create') {
    const tname = newTableName.value.trim()
    if (!tname) {
      ElMessage.warning('请填写表名')
      return
    }
    if (!/^[A-Za-z_][A-Za-z0-9_$]*$/.test(tname)) {
      ElMessage.warning('表名不合法（需以字母或下划线开头）')
      return
    }
    if (allTableNames.value.some((t) => t.toLowerCase() === tname.toLowerCase())) {
      ElMessage.warning(`表已存在：${tname}`)
      return
    }
  }
  if (panel.value === 'create' && engine.value?.type === 'doris') {
    const dorisErr = validateDorisTableForm()
    if (dorisErr) {
      ElMessage.warning(dorisErr)
      return
    }
  }
  if (panel.value === 'create' && engine.value?.type === 'clickhouse') {
    const chErr = validateCHTableForm()
    if (chErr) {
      ElMessage.warning(chErr)
      schemaTab.value = 'props'
      return
    }
  }
  if (panel.value === 'create' && engine.value?.type === 'risingwave') {
    const rwErr = validateRWTableForm()
    if (rwErr) {
      ElMessage.warning(rwErr)
      schemaTab.value = 'props'
      return
    }
  }
  if (panel.value === 'create') {
    const invalidCols = validateSchemaRows(schemaRows.value)
    if (invalidCols) {
      ElMessage.warning(invalidCols)
      schemaTab.value = 'columns'
      return
    }
    if (caps.value.indexEdit || engine.value?.type === 'clickhouse') {
      const invalidIdx = validateIndexes(indexRows.value)
      if (invalidIdx) {
        ElMessage.warning(invalidIdx)
        schemaTab.value = 'indexes'
        return
      }
    }
    confirmSQL.value = `${buildCreateTableSQL()};`
    sqlAction.value = 'create-table'
    sqlDialogVisible.value = true
    return
  }

  // 已有表：SQL 引擎只保存当前 tab（字段 / 索引），避免在索引页 Ctrl+S 误提交字段更改
  const saveColumnsOnly =
    caps.value.queryLang === 'sql' &&
    caps.value.objectKind === 'table' &&
    schemaTab.value === 'columns'
  const saveIndexesOnly =
    caps.value.queryLang === 'sql' &&
    caps.value.objectKind === 'table' &&
    schemaTab.value === 'indexes'

  const stmts: string[] = []
  if (saveColumnsOnly) {
    const invalidCols = validateSchemaRows(schemaRows.value)
    if (invalidCols) {
      ElMessage.warning(invalidCols)
      return
    }
    if (caps.value.schemaEdit) stmts.push(...buildAlterSQL())
  } else if (saveIndexesOnly) {
    const invalidIdx = validateIndexes(indexRows.value)
    if (invalidIdx) {
      ElMessage.warning(invalidIdx)
      return
    }
    if (caps.value.indexEdit) stmts.push(...buildIndexSQL())
  } else {
    const invalidCols = validateSchemaRows(schemaRows.value)
    if (invalidCols) {
      ElMessage.warning(invalidCols)
      schemaTab.value = 'columns'
      return
    }
    if (caps.value.indexEdit) {
      const invalidIdx = validateIndexes(indexRows.value)
      if (invalidIdx) {
        ElMessage.warning(invalidIdx)
        schemaTab.value = 'indexes'
        return
      }
    }
    if (caps.value.schemaEdit) stmts.push(...buildAlterSQL())
    if (caps.value.indexEdit) stmts.push(...buildIndexSQL())
  }
  if (!stmts.length) {
    if (!caps.value.schemaEdit && !caps.value.indexEdit) {
      ElMessage.warning('该引擎不支持可视化改表，请用 queries')
      return
    }
    if (!opts?.quiet) {
      ElMessage.info(saveIndexesOnly ? '没有索引变更' : saveColumnsOnly ? '没有字段变更' : '没有结构变更')
    }
    return
  }
  confirmSQL.value = stmts.map((s) => `${s};`).join('\n\n')
  sqlAction.value = 'alter-table'
  sqlDialogVisible.value = true
}

function splitSQL(text: string): string[] {
  const out: string[] = []
  let cur = ''
  let inSingle = false
  let inDouble = false
  let inBacktick = false
  let inLineComment: false | '-' | '#' = false
  let inBlockComment = false
  for (let i = 0; i < text.length; i++) {
    const ch = text[i]
    const next = text[i + 1]
    if (inLineComment) {
      cur += ch
      if (ch === '\n') inLineComment = false
      continue
    }
    if (inBlockComment) {
      cur += ch
      if (ch === '*' && next === '/') {
        cur += '/'
        i += 1
        inBlockComment = false
      }
      continue
    }
    if (inSingle) {
      cur += ch
      if (ch === "'" && next === "'") {
        cur += "'"
        i += 1
      } else if (ch === "'") {
        inSingle = false
      }
      continue
    }
    if (inDouble) {
      cur += ch
      if (ch === '"') inDouble = false
      continue
    }
    if (inBacktick) {
      cur += ch
      if (ch === '`') inBacktick = false
      continue
    }
    if (ch === '-' && next === '-') {
      inLineComment = '-'
      cur += ch
      continue
    }
    if (ch === '#') {
      inLineComment = '#'
      cur += ch
      continue
    }
    if (ch === '/' && next === '*') {
      inBlockComment = true
      cur += ch
      continue
    }
    if (ch === "'") {
      inSingle = true
      cur += ch
      continue
    }
    if (ch === '"') {
      inDouble = true
      cur += ch
      continue
    }
    if (ch === '`') {
      inBacktick = true
      cur += ch
      continue
    }
    if (ch === ';') {
      const s = cur.trim()
      if (s) out.push(s)
      cur = ''
      continue
    }
    cur += ch
  }
  const last = cur.trim()
  if (last) out.push(last)
  return out
}

function objectRef(objectName: string) {
  const db = database.value
  if (caps.value.quoteStyle === 'pg') {
    return `${quoteIdent('public')}.${quoteIdent(objectName)}`
  }
  return db ? `${quoteIdent(db)}.${quoteIdent(objectName)}` : quoteIdent(objectName)
}

function validObjectName(name: string): boolean {
  return /^[A-Za-z_][A-Za-z0-9_$]*$/.test(name)
}

function splitCSVIdents(text: string): string[] {
  return text
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
}

function quotePropString(s: string): string {
  return s.replace(/\\/g, '\\\\').replace(/"/g, '\\"')
}

function addMViewProperty() {
  mviewForm.value.customProperties.push({ key: '', value: '' })
}

function removeMViewProperty(index: number) {
  mviewForm.value.customProperties.splice(index, 1)
}

const dorisTableBuiltInPropertyKeys = new Set([
  'replication_allocation',
  'storage_medium',
  'min_load_replica_num',
  'light_schema_change',
  'disable_auto_compaction',
  'group_commit_interval_ms',
  'group_commit_data_bytes',
])
const dorisTablePropertyKeyOptions = [
  'storage_format',
  'inverted_index_storage_format',
  'compression',
  'bloom_filter_columns',
  'colocate_with',
]

function intOr(v: unknown, fallback: number): number {
  const n = Number(v)
  return Number.isFinite(n) ? Math.trunc(n) : fallback
}

function addDorisTableProperty() {
  dorisTableForm.value.customProperties.push({ key: '', value: '' })
}

function removeDorisTableProperty(index: number) {
  dorisTableForm.value.customProperties.splice(index, 1)
}

function validateDorisTableForm(): string | null {
  const f = dorisTableForm.value
  if (!f.replicationAllocation.trim()) return '请填写 replication_allocation'
  const bad = f.customProperties.find(
    (p) => (p.key.trim() && !p.value.trim()) || (!p.key.trim() && p.value.trim()),
  )
  if (bad) return '自定义 property 的 key 和 value 都要填写'
  const dup = f.customProperties.find((p) =>
    dorisTableBuiltInPropertyKeys.has(p.key.trim().toLowerCase()),
  )
  if (dup) return `属性 ${dup.key.trim()} 已在上方固定项中，请勿重复配置`
  return null
}

function buildDorisTableProperties(): string[] {
  const f = dorisTableForm.value
  const props: string[] = [
    `"replication_allocation" = "${quotePropString(f.replicationAllocation.trim())}"`,
    `"storage_medium" = "${f.storageMedium}"`,
    `"min_load_replica_num" = "${intOr(f.minLoadReplicaNum, -1)}"`,
    `"light_schema_change" = "${f.lightSchemaChange ? 'true' : 'false'}"`,
    `"disable_auto_compaction" = "${f.disableAutoCompaction ? 'true' : 'false'}"`,
    `"group_commit_interval_ms" = "${Math.max(1, intOr(f.groupCommitIntervalMs, 10000))}"`,
    `"group_commit_data_bytes" = "${Math.max(1024, intOr(f.groupCommitDataBytes, 134217728))}"`,
  ]
  for (const p of f.customProperties) {
    const key = p.key.trim()
    const value = p.value.trim()
    if (!key || !value) continue
    props.push(`"${quotePropString(key)}" = "${quotePropString(value)}"`)
  }
  return props
}

function propertiesBlock(props: string[]): string[] {
  const out = ['PROPERTIES (']
  props.forEach((p, i) => out.push(`  ${p}${i < props.length - 1 ? ',' : ''}`))
  out.push(')')
  return out
}

// ---- ClickHouse 辅助 ----
function isMergeTreeEngine(e: string): boolean {
  return /MergeTree$/i.test(e.trim())
}

/** 按引擎拼接构造参数：仅当前引擎支持的参数会输出 */
function chEngineArgs(engineName: string, p: CHEngineParams): string {
  const q = (s: string) => quoteIdent(s.trim())
  switch (engineName.trim()) {
    case 'ReplacingMergeTree':
      return p.ver.trim() ? q(p.ver) : ''
    case 'SummingMergeTree': {
      const cols = p.sumColumns.map((c) => c.trim()).filter(Boolean)
      return cols.length ? `(${cols.map((c) => q(c)).join(', ')})` : ''
    }
    case 'CollapsingMergeTree':
      return p.sign.trim() ? q(p.sign) : ''
    case 'VersionedCollapsingMergeTree':
      return p.sign.trim() && p.version.trim() ? `${q(p.sign)}, ${q(p.version)}` : ''
    default:
      return ''
  }
}

function chEngineExpr(engineName: string, p: CHEngineParams): string {
  const e = engineName.trim() || 'MergeTree'
  const a = chEngineArgs(e, p)
  return a ? `${e}(${a})` : e
}

function validateCHEngineParams(engineName: string, p: CHEngineParams): string | null {
  const e = engineName.trim()
  if (e === 'CollapsingMergeTree' && !p.sign.trim()) return 'CollapsingMergeTree 需要指定 sign 列'
  if (e === 'VersionedCollapsingMergeTree') {
    if (!p.sign.trim()) return 'VersionedCollapsingMergeTree 需要指定 sign 列'
    if (!p.version.trim()) return 'VersionedCollapsingMergeTree 需要指定 version 列'
  }
  return null
}

/** SETTINGS 值：数字/布尔原样，其余按字符串加引号 */
function chSettingValue(v: string): string {
  const s = v.trim()
  if (/^-?\d+(\.\d+)?$/.test(s) || /^(true|false)$/i.test(s)) return s
  return `'${s.replace(/\\/g, '\\\\').replace(/'/g, "\\'")}'`
}

function chSQLString(s: string): string {
  return `'${s.replace(/\\/g, '\\\\').replace(/'/g, "''")}'`
}

function validateCHCustomSettings(list: CHKV[]): string | null {
  for (const p of list) {
    const k = p.key.trim()
    const v = p.value.trim()
    if ((k && !v) || (!k && v)) return '自定义 setting 的 key 和 value 都要填写'
    if (!k) continue
    if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(k)) return `setting 名不合法：${k}`
    if (chBuiltInSettingKeys.has(k.toLowerCase())) {
      return `setting ${k} 已在上方固定项中，请勿重复配置`
    }
  }
  return null
}

function validateCHTableForm(): string | null {
  const f = chTableForm.value
  if (!f.engine.trim()) return '请选择 ENGINE'
  if (!chTableEngineOptions.includes(f.engine.trim())) return `不支持的 ENGINE：${f.engine}`
  const paramErr = validateCHEngineParams(f.engine, f.params)
  if (paramErr) return paramErr
  if (isMergeTreeEngine(f.engine)) {
    if (!(Number(f.indexGranularity) >= 1)) return 'index_granularity 需为正整数'
    return validateCHCustomSettings(f.customSettings)
  }
  return null
}

function buildCHTableSettings(): string[] {
  const f = chTableForm.value
  const out = [`index_granularity = ${Math.max(1, intOr(f.indexGranularity, 8192))}`]
  if (f.allowNullableKey) out.push('allow_nullable_key = 1')
  if (f.ttlOnlyDropParts) out.push('ttl_only_drop_parts = 1')
  if (f.storagePolicy.trim()) out.push(`storage_policy = ${chSettingValue(f.storagePolicy)}`)
  for (const p of f.customSettings) {
    if (!p.key.trim() || !p.value.trim()) continue
    out.push(`${p.key.trim()} = ${chSettingValue(p.value)}`)
  }
  return out
}

function addCHTableSetting() {
  chTableForm.value.customSettings.push({ key: '', value: '' })
}
function removeCHTableSetting(index: number) {
  chTableForm.value.customSettings.splice(index, 1)
}
function addCHMViewSetting() {
  chMViewForm.value.customSettings.push({ key: '', value: '' })
}
function removeCHMViewSetting(index: number) {
  chMViewForm.value.customSettings.splice(index, 1)
}

function validateCHMViewForm(): string | null {
  const f = chMViewForm.value
  if (f.mode === 'to') {
    if (!f.toTable.trim()) return '请选择目标表（TO）'
    if (!allTableNames.value.some((t) => t === f.toTable)) return `目标表不存在：${f.toTable}`
  } else {
    if (!f.engine.trim()) return '请选择 ENGINE'
    const paramErr = validateCHEngineParams(f.engine, f.params)
    if (paramErr) return paramErr
    if (!(Number(f.indexGranularity) >= 1)) return 'index_granularity 需为正整数'
    const err = validateCHCustomSettings(f.customSettings)
    if (err) return err
  }
  if (!mviewAsSQL.value.trim()) return '请填写 AS SELECT'
  return null
}

function buildCreateCHMViewSQL(): string {
  const f = chMViewForm.value
  const ref = objectRef(newMViewName.value.trim())
  const asSql = mviewAsSQL.value.trim().replace(/;+\s*$/, '')
  const lines: string[] = [`CREATE MATERIALIZED VIEW ${ref}`]
  if (f.mode === 'to') {
    lines.push(`TO ${objectRef(f.toTable)}`)
  } else {
    lines.push(`ENGINE = ${chEngineExpr(f.engine, f.params)}`)
    if (f.partitionBy.trim()) lines.push(`PARTITION BY ${f.partitionBy.trim()}`)
    const ob = f.orderBy.trim()
    lines.push(`ORDER BY ${ob ? (ob.startsWith('(') ? ob : `(${ob})`) : 'tuple()'}`)
    const settings = [`index_granularity = ${Math.max(1, intOr(f.indexGranularity, 8192))}`]
    for (const p of f.customSettings) {
      if (!p.key.trim() || !p.value.trim()) continue
      settings.push(`${p.key.trim()} = ${chSettingValue(p.value)}`)
    }
    lines.push(`SETTINGS ${settings.join(', ')}`)
    if (f.populate) lines.push('POPULATE')
  }
  const comment = f.comment.trim()
  if (comment) {
    // COMMENT 必须跟在 SELECT 之后；SELECT 用括号包住避免被解析成表别名
    lines.push('AS (', asSql, ')', `COMMENT ${chSQLString(comment)}`)
  } else {
    lines.push('AS', asSql)
  }
  return lines.join('\n')
}

// ---- RisingWave 辅助 ----
function rwWithKey(k: string): string {
  const s = k.trim()
  return /^[A-Za-z_][A-Za-z0-9_]*$/.test(s) ? s : `'${s.replace(/'/g, "''")}'`
}
function rwWithVal(v: string): string {
  return `'${v.trim().replace(/'/g, "''")}'`
}

function addRWTableWith() {
  rwTableForm.value.customWith.push({ key: '', value: '' })
}
function removeRWTableWith(index: number) {
  rwTableForm.value.customWith.splice(index, 1)
}
function addRWSinkWith() {
  rwSinkForm.value.customWith.push({ key: '', value: '' })
}
function removeRWSinkWith(index: number) {
  rwSinkForm.value.customWith.splice(index, 1)
}

function validateRWTableForm(): string | null {
  const f = rwTableForm.value
  if ((f.watermarkCol.trim() && !f.watermarkExpr.trim()) || (!f.watermarkCol.trim() && f.watermarkExpr.trim())) {
    return 'WATERMARK 请同时填写时间列和表达式'
  }
  for (const p of f.customWith) {
    const k = p.key.trim()
    const v = p.value.trim()
    if ((k && !v) || (!k && v)) return '自定义 WITH 的 key 和 value 都要填写'
    if (k && rwTableBuiltInWithKeys.has(k.toLowerCase())) {
      return `属性 ${k} 已在上方固定项中，请勿重复配置`
    }
  }
  return null
}

function buildRWTableWith(): string[] {
  const f = rwTableForm.value
  const out: string[] = []
  if (f.ttl.trim()) out.push(`ttl = ${rwWithVal(f.ttl)}`)
  for (const p of f.customWith) {
    if (!p.key.trim() || !p.value.trim()) continue
    out.push(`${rwWithKey(p.key)} = ${rwWithVal(p.value)}`)
  }
  return out
}

function buildCreateRWMViewSQL(): string {
  const f = rwMViewForm.value
  const ref = objectRef(newMViewName.value.trim())
  const asSql = mviewAsSQL.value.trim().replace(/;+\s*$/, '')
  const stmts: string[] = []
  if (f.backgroundDDL) {
    stmts.push('SET BACKGROUND_DDL = true')
  }
  const lines: string[] = [`CREATE MATERIALIZED VIEW ${ref}`, 'AS', asSql]
  if (f.emitOnWindowClose) {
    lines.push('EMIT ON WINDOW CLOSE')
  }
  stmts.push(lines.join('\n'))
  if (f.backgroundDDL) {
    stmts.push('SET BACKGROUND_DDL = false')
  }
  return stmts.join(';\n\n')
}

function validateRWSinkForm(): string | null {
  const f = rwSinkForm.value
  if (f.sourceKind === 'from') {
    if (!f.fromName.trim()) return '请选择上游表或 mview（FROM）'
  } else if (!rwSinkAsSQL.value.trim()) {
    return '请填写 AS SELECT'
  }
  const c = f.connector.trim()
  if (!c) return '请选择 connector'
  if (c === 'kafka') {
    if (!f.kafkaBrokers.trim()) return '请填写 properties.bootstrap.server'
    if (!f.kafkaTopic.trim()) return '请填写 topic'
  } else if (c === 'jdbc') {
    if (!f.jdbcUrl.trim()) return '请填写 jdbc.url'
    if (!f.remoteTable.trim()) return '请填写 table.name'
  } else if (c === 'postgres') {
    if (!f.pgHost.trim()) return '请填写 host'
    if (!f.pgDatabase.trim()) return '请填写 database.name'
    if (!f.remoteTable.trim()) return '请填写 table.name'
  } else if (c === 'clickhouse') {
    if (!f.chUrl.trim()) return '请填写 clickhouse.url'
    if (!f.chDatabase.trim()) return '请填写 clickhouse.database'
    if (!f.remoteTable.trim()) return '请填写 clickhouse.table'
  } else if (c === 'elasticsearch') {
    if (!f.esUrl.trim()) return '请填写 es.url'
    if (!f.esIndex.trim()) return '请填写 index'
  } else if (c === 'redis') {
    if (!f.redisUrl.trim()) return '请填写 redis.url'
  }
  if (f.sinkType === 'upsert' && !f.primaryKey.trim() && c !== 'blackhole') {
    return 'upsert 模式请填写 primary_key'
  }
  for (const p of f.customWith) {
    const k = p.key.trim()
    const v = p.value.trim()
    if ((k && !v) || (!k && v)) return '自定义 WITH 的 key 和 value 都要填写'
    if (k && rwSinkBuiltInWithKeys.has(k)) {
      return `参数 ${k} 已在上方固定项中，请勿重复配置`
    }
  }
  return null
}

function buildCreateRWSinkSQL(): string {
  const f = rwSinkForm.value
  const ref = objectRef(newSinkName.value.trim())
  const lines: string[] = []
  if (f.sourceKind === 'from') {
    lines.push(`CREATE SINK ${ref} FROM ${objectRef(f.fromName.trim())}`)
  } else {
    lines.push(`CREATE SINK ${ref}`, 'AS', rwSinkAsSQL.value.trim().replace(/;+\s*$/, ''))
  }
  const items: string[] = [`connector = ${rwWithVal(f.connector)}`]
  const c = f.connector
  const push = (k: string, v: string) => {
    if (v.trim()) items.push(`${rwWithKey(k)} = ${rwWithVal(v)}`)
  }
  if (c === 'kafka') {
    push('properties.bootstrap.server', f.kafkaBrokers)
    push('topic', f.kafkaTopic)
  } else if (c === 'jdbc') {
    push('jdbc.url', f.jdbcUrl)
    push('table.name', f.remoteTable)
  } else if (c === 'postgres') {
    push('host', f.pgHost)
    push('port', f.pgPort)
    push('username', f.pgUser)
    push('password', f.pgPassword)
    push('database.name', f.pgDatabase)
    push('table.name', f.remoteTable)
  } else if (c === 'clickhouse') {
    push('clickhouse.url', f.chUrl)
    push('clickhouse.user', f.chUser)
    push('clickhouse.password', f.chPassword)
    push('clickhouse.database', f.chDatabase)
    push('clickhouse.table', f.remoteTable)
  } else if (c === 'elasticsearch') {
    push('es.url', f.esUrl)
    push('index', f.esIndex)
    push('username', f.esUser)
    push('password', f.esPassword)
  } else if (c === 'redis') {
    push('redis.url', f.redisUrl)
  }
  if (f.sinkType) push('type', f.sinkType)
  if (f.primaryKey.trim()) push('primary_key', f.primaryKey)
  if (f.forceAppendOnly) push('force_append_only', 'true')
  for (const p of f.customWith) {
    if (!p.key.trim() || !p.value.trim()) continue
    items.push(`${rwWithKey(p.key)} = ${rwWithVal(p.value)}`)
  }
  lines.push('WITH (')
  items.forEach((it, i) => lines.push(`  ${it}${i < items.length - 1 ? ',' : ''}`))
  lines.push(')')
  return lines.join('\n')
}

function startCreateSink() {
  sinksExpanded.value = true
  panel.value = 'create-sink'
  currentTable.value = ''
  currentMView.value = ''
  currentSink.value = ''
  currentQueryId.value = null
  newSinkName.value = ''
  rwSinkForm.value = defaultRWSinkForm()
  rwSinkAsSQL.value = ''
  error.value = ''
}

function cancelCreateSink() {
  panel.value = ''
  newSinkName.value = ''
  rwSinkForm.value = defaultRWSinkForm()
  rwSinkAsSQL.value = ''
  error.value = ''
  sqlDialogVisible.value = false
}

function saveSink() {
  error.value = ''
  const sname = newSinkName.value.trim()
  if (!sname) {
    ElMessage.warning('请填写 sink 名')
    return
  }
  if (!validObjectName(sname)) {
    ElMessage.warning('sink 名不合法（需以字母或下划线开头）')
    return
  }
  const taken = [...allSinkNames.value, ...allTableNames.value, ...allMViewNames.value].some(
    (n) => n.toLowerCase() === sname.toLowerCase(),
  )
  if (taken) {
    ElMessage.warning(`同名对象已存在：${sname}`)
    return
  }
  const err = validateRWSinkForm()
  if (err) {
    ElMessage.warning(err)
    return
  }
  confirmSQL.value = `${buildCreateRWSinkSQL()};`
  sqlAction.value = 'create-sink'
  sqlDialogVisible.value = true
}

function deleteCurrentSink() {
  if (!currentSink.value) return
  confirmSQL.value = `DROP SINK ${objectRef(currentSink.value)};`
  sqlAction.value = 'drop-sink'
  sqlDialogVisible.value = true
}

function buildCreateMViewSQL(): string {
  const f = mviewForm.value
  const ref = objectRef(newMViewName.value.trim())
  const asSql = mviewAsSQL.value.trim().replace(/;+\s*$/, '')
  const lines: string[] = [`CREATE MATERIALIZED VIEW ${ref}`]

  let refresh = `BUILD ${f.buildMode} REFRESH ${f.refreshMethod}`
  if (f.refreshTrigger === 'MANUAL') {
    refresh += ' ON MANUAL'
  } else if (f.refreshTrigger === 'COMMIT') {
    refresh += ' ON COMMIT'
  } else {
    refresh += ` ON SCHEDULE EVERY ${Math.max(1, Number(f.scheduleEvery) || 1)} ${f.scheduleUnit}`
    const starts = f.scheduleStarts.trim()
    if (starts) refresh += ` STARTS '${starts.replace(/'/g, "''")}'`
  }
  lines.push(refresh)

  const comment = f.comment.trim()
  if (comment) {
    lines.push(`COMMENT '${comment.replace(/'/g, "''")}'`)
  }

  if (f.partitionEnabled) {
    const col = f.partitionCol.trim()
    if (col) {
      const trunc = f.partitionTrunc.trim()
      if (trunc) {
        lines.push(`PARTITION BY (DATE_TRUNC(${quoteIdent(col)}, '${trunc}'))`)
      } else {
        lines.push(`PARTITION BY (${quoteIdent(col)})`)
      }
    }
  }

  if (f.distributeBy === 'HASH') {
    const cols = splitCSVIdents(f.hashColumns).map((c) => quoteIdent(c))
    const buckets =
      f.bucketMode === 'auto' ? 'AUTO' : String(Math.max(1, Number(f.buckets) || 1))
    lines.push(`DISTRIBUTED BY HASH(${cols.join(', ')}) BUCKETS ${buckets}`)
  } else {
    const buckets =
      f.bucketMode === 'auto' ? 'AUTO' : String(Math.max(1, Number(f.buckets) || 1))
    lines.push(`DISTRIBUTED BY RANDOM BUCKETS ${buckets}`)
  }

  const repl = Math.max(1, Number(f.replicationNum) || 1)
  const props: string[] = [
    `"replication_num" = "${repl}"`,
    `"storage_medium" = "${quotePropString(f.storageMedium)}"`,
    `"min_load_replica_num" = "${Math.max(-1, Number(f.minLoadReplicaNum) || -1)}"`,
    `"light_schema_change" = "${f.lightSchemaChange ? 'true' : 'false'}"`,
    `"disable_auto_compaction" = "${f.disableAutoCompaction ? 'true' : 'false'}"`,
    `"group_commit_interval_ms" = "${Math.max(1, Number(f.groupCommitIntervalMs) || 10000)}"`,
    `"group_commit_data_bytes" = "${Math.max(1024, Number(f.groupCommitDataBytes) || 134217728)}"`,
  ]
  for (const p of f.customProperties) {
    const key = p.key.trim()
    const value = p.value.trim()
    if (!key || !value) continue
    props.push(`"${quotePropString(key)}" = "${quotePropString(value)}"`)
  }
  lines.push('PROPERTIES (')
  for (let i = 0; i < props.length; i++) {
    lines.push(`  ${props[i]}${i < props.length - 1 ? ',' : ''}`)
  }
  lines.push(')')
  lines.push('AS')
  lines.push(asSql)
  return lines.join('\n')
}

function startCreateMView() {
  mviewsExpanded.value = true
  panel.value = 'create-mview'
  currentTable.value = ''
  currentMView.value = ''
  currentSink.value = ''
  currentQueryId.value = null
  newMViewName.value = ''
  mviewForm.value = defaultMViewForm()
  chMViewForm.value = defaultCHMViewForm()
  rwMViewForm.value = defaultRWMViewForm()
  mviewAsSQL.value = ''
  error.value = ''
}

function cancelCreateMView() {
  panel.value = ''
  newMViewName.value = ''
  mviewForm.value = defaultMViewForm()
  chMViewForm.value = defaultCHMViewForm()
  rwMViewForm.value = defaultRWMViewForm()
  error.value = ''
  sqlDialogVisible.value = false
}

function saveMView() {
  error.value = ''
  const mvName = newMViewName.value.trim()
  if (!mvName) {
    ElMessage.warning('请填写 mview 名')
    return
  }
  if (!validObjectName(mvName)) {
    ElMessage.warning('mview 名不合法（需以字母或下划线开头）')
    return
  }
  if (allMViewNames.value.some((n) => n.toLowerCase() === mvName.toLowerCase())) {
    ElMessage.warning(`mview 已存在：${mvName}`)
    return
  }
  if (engine.value?.type === 'clickhouse') {
    if (allTableNames.value.some((n) => n.toLowerCase() === mvName.toLowerCase())) {
      ElMessage.warning(`已存在同名表：${mvName}`)
      return
    }
    const chErr = validateCHMViewForm()
    if (chErr) {
      ElMessage.warning(chErr)
      return
    }
    confirmSQL.value = `${buildCreateCHMViewSQL()};`
    sqlAction.value = 'create-mview'
    sqlDialogVisible.value = true
    return
  }
  if (engine.value?.type === 'risingwave') {
    if ([...allTableNames.value, ...allSinkNames.value].some((n) => n.toLowerCase() === mvName.toLowerCase())) {
      ElMessage.warning(`同名对象已存在：${mvName}`)
      return
    }
    if (!mviewAsSQL.value.trim()) {
      ElMessage.warning('请填写 AS SELECT')
      return
    }
    confirmSQL.value = `${buildCreateRWMViewSQL()};`
    sqlAction.value = 'create-mview'
    sqlDialogVisible.value = true
    return
  }
  const f = mviewForm.value
  if (f.refreshTrigger === 'SCHEDULE' && !(Number(f.scheduleEvery) > 0)) {
    ElMessage.warning('请填写调度周期')
    return
  }
  if (f.distributeBy === 'HASH' && !splitCSVIdents(f.hashColumns).length) {
    ElMessage.warning('HASH 分桶请填写分桶列')
    return
  }
  if (f.partitionEnabled && !f.partitionCol.trim()) {
    ElMessage.warning('启用分区时请填写分区列')
    return
  }
  const badProp = f.customProperties.find((p) => (p.key.trim() && !p.value.trim()) || (!p.key.trim() && p.value.trim()))
  if (badProp) {
    ElMessage.warning('自定义 property 的 key 和 value 都要填写')
    return
  }
  const duplicatedBuiltIn = f.customProperties.find((p) => mviewBuiltInPropertyKeys.has(p.key.trim().toLowerCase()))
  if (duplicatedBuiltIn) {
    ElMessage.warning(`属性 ${duplicatedBuiltIn.key.trim()} 已在上方固定项中，请勿重复配置`)
    return
  }
  if (!mviewAsSQL.value.trim()) {
    ElMessage.warning('请填写 AS SELECT')
    return
  }
  confirmSQL.value = `${buildCreateMViewSQL()};`
  sqlAction.value = 'create-mview'
  sqlDialogVisible.value = true
}

function deleteCurrentTable() {
  if (panel.value !== 'table' || !currentTable.value) return
  if (caps.value.objectKind === 'index') {
    void deleteEsIndex()
    return
  }
  if (caps.value.objectKind === 'topic') {
    confirmSQL.value = JSON.stringify(
      { op: 'delete_topic', topic: currentTable.value },
      null,
      2,
    )
    sqlAction.value = 'kafka-delete-topic'
    sqlDialogVisible.value = true
    return
  }
  if (caps.value.objectKind === 'queue') {
    confirmSQL.value = JSON.stringify(
      { op: 'delete_queue', queue: currentTable.value },
      null,
      2,
    )
    sqlAction.value = 'rmq-delete-queue'
    sqlDialogVisible.value = true
    return
  }
  confirmSQL.value = `DROP TABLE ${tableRef()};`
  sqlAction.value = 'drop-table'
  sqlDialogVisible.value = true
}

function deleteCurrentMView() {
  if (!currentMView.value) return
  confirmSQL.value =
    engine.value?.type === 'clickhouse'
      ? `DROP VIEW ${objectRef(currentMView.value)};`
      : `DROP MATERIALIZED VIEW ${objectRef(currentMView.value)};`
  sqlAction.value = 'drop-mview'
  sqlDialogVisible.value = true
}

// ---- 确认框执行进度（大表/大集合改索引可能很久） ----
interface ExecStep {
  text: string
  status: 'pending' | 'running' | 'done' | 'error'
  ms?: number
  error?: string
}
const execSteps = ref<ExecStep[]>([])
const execElapsedMs = ref(0)
let execTimer: ReturnType<typeof setInterval> | null = null
let execStartedAt = 0
let execAbort: AbortController | null = null
const execCanceling = ref(false)
/** 确认框内展示的执行错误（不写入页面级 error） */
const execError = ref('')

/** 执行期间禁止关闭弹窗（只能取消执行） */
function beforeSQLDialogClose(done: () => void) {
  if (running.value) return
  done()
}

/** 手动取消确认框里正在执行的语句（服务端会中止，剩余语句不再执行） */
function cancelExec() {
  if (!execAbort || execCanceling.value) return
  execCanceling.value = true
  execAbort.abort()
}

function fmtDuration(ms: number): string {
  if (ms < 1000) return `${Math.round(ms)} ms`
  const s = ms / 1000
  if (s < 60) return `${s.toFixed(1)} s`
  const m = Math.floor(s / 60)
  return `${m} 分 ${Math.round(s - m * 60)} 秒`
}

function stepLabel(text: string): string {
  const s = text.replace(/\s+/g, ' ').trim()
  return s.length > 160 ? `${s.slice(0, 160)}…` : s
}

function execBegin(stmts: string[]) {
  execSteps.value = stmts.map((text) => ({ text, status: 'pending' }))
  execAbort = new AbortController()
  execCanceling.value = false
  execError.value = ''
  execStartedAt = performance.now()
  execElapsedMs.value = 0
  if (execTimer) clearInterval(execTimer)
  execTimer = setInterval(() => {
    execElapsedMs.value = performance.now() - execStartedAt
  }, 200)
}

function execEnd() {
  execCanceling.value = false
  if (execTimer) {
    clearInterval(execTimer)
    execTimer = null
  }
  if (execStartedAt) execElapsedMs.value = performance.now() - execStartedAt
}

/** 依次执行每个步骤，实时更新状态；某步失败则抛出，后续步骤保持 pending */
async function execRunSteps(run: (index: number, signal: AbortSignal) => Promise<unknown>) {
  const signal = execAbort!.signal
  for (let i = 0; i < execSteps.value.length; i++) {
    const step = execSteps.value[i]
    step.status = 'running'
    const t0 = performance.now()
    try {
      await run(i, signal)
      step.status = 'done'
      step.ms = performance.now() - t0
    } catch (e: any) {
      step.status = 'error'
      step.ms = performance.now() - t0
      step.error = e?.message || String(e)
      throw e
    }
  }
}

const execDoneCount = computed(() => execSteps.value.filter((s) => s.status === 'done').length)

watch(sqlDialogVisible, (v) => {
  if (v) {
    execError.value = ''
    execSteps.value = []
    execElapsedMs.value = 0
    execStartedAt = 0
  }
})

async function executeConfirmSQL() {
  if (sqlAction.value === 'mongo-index') {
    await executeMongoIndexSQL()
    return
  }
  if (sqlAction.value.startsWith('es-')) {
    await executeEsMutateSQL()
    return
  }
  if (sqlAction.value.startsWith('kafka-')) {
    await executeKafkaMutateSQL()
    return
  }
  if (sqlAction.value.startsWith('rmq-')) {
    await executeRmqMutateSQL()
    return
  }
  const invalid = validateSQLText(confirmSQL.value)
  if (invalid) {
    ElMessage.warning(invalid)
    return
  }
  const stmts = splitSQL(confirmSQL.value)
  const action = sqlAction.value
  const createdTable = action === 'create-table' ? newTableName.value.trim() : ''
  const createdMView = action === 'create-mview' ? newMViewName.value.trim() : ''
  const createdSink = action === 'create-sink' ? newSinkName.value.trim() : ''
  running.value = true
  error.value = ''
  execBegin(stmts)
  try {
    await execRunSteps((i, signal) =>
      ws.request(
        'mutate',
        {
          engine: name.value,
          payload: { sql: stmts[i] },
        },
        { signal },
      ),
    )
    execEnd()
    sqlDialogVisible.value = false
    if (action === 'create-table') {
      ElMessage.success('表已创建')
      await loadSQLTree()
      tablesExpanded.value = true
      if (createdTable) selectTable(createdTable)
    } else if (action === 'create-mview') {
      ElMessage.success('mview 已创建')
      await loadSQLTree()
      mviewsExpanded.value = true
      if (createdMView && allMViewNames.value.some((n) => n.toLowerCase() === createdMView.toLowerCase())) {
        selectMView(createdMView)
      } else {
        panel.value = ''
      }
    } else if (action === 'drop-table') {
      ElMessage.success('表已删除')
      panel.value = ''
      currentTable.value = ''
      await loadSQLTree()
      tablesExpanded.value = true
    } else if (action === 'drop-mview') {
      ElMessage.success('mview 已删除')
      panel.value = ''
      currentMView.value = ''
      await loadSQLTree()
      mviewsExpanded.value = true
    } else if (action === 'create-sink') {
      ElMessage.success('sink 已创建')
      await loadSQLTree()
      sinksExpanded.value = true
      if (createdSink && allSinkNames.value.some((n) => n.toLowerCase() === createdSink.toLowerCase())) {
        selectSink(createdSink)
      } else {
        panel.value = ''
      }
    } else if (action === 'drop-sink') {
      ElMessage.success('sink 已删除')
      panel.value = ''
      currentSink.value = ''
      await loadSQLTree()
      sinksExpanded.value = true
    } else {
      ElMessage.success(`结构已更新（耗时 ${fmtDuration(execElapsedMs.value)}）`)
      await loadTable()
    }
  } catch (e: any) {
    if (sqlDialogVisible.value) {
      // 执行失败只在弹窗内展示，不污染页面
      execError.value = e?.message || String(e)
    } else {
      error.value = e.message
      ElMessage.error(e.message)
    }
  } finally {
    execEnd()
    running.value = false
  }
}

async function loadSQLTree() {
  error.value = ''
  tableKeyword.value = ''
  queryKeyword.value = ''
  mviewKeyword.value = ''
  sinkKeyword.value = ''
  exchangeKeyword.value = ''
  tablesExpanded.value = false
  queriesExpanded.value = caps.value.queries && !caps.value.objects
  mviewsExpanded.value = false
  sinksExpanded.value = false
  exchangesExpanded.value = false
  allTableNames.value = []
  await reloadNavLists()
}

/** 刷新导航数据：保留展开/选中，只重拉列表与当前详情 */
async function refreshNav() {
  if (navRefreshing.value) return
  navRefreshing.value = true
  error.value = ''
  try {
    await reloadNavLists()
    await refreshCurrentSelection()
  } catch (e: any) {
    const msg = e?.message || String(e)
    error.value = msg
    ElMessage.error(msg)
  } finally {
    navRefreshing.value = false
  }
}

async function reloadNavLists() {
  if (caps.value.exchanges) {
    await loadExchangeList()
  } else {
    allExchangeItems.value = []
  }
  if (caps.value.objects) {
    if (caps.value.objectKind === 'queue') {
      await loadRmqQueueList()
    } else if (caps.value.objectKind === 'topic') {
      await loadKafkaTopicList()
    } else {
      try {
        const data = await ws.request('browse', { engine: name.value, path: {} })
        const kind = caps.value.objectKind
        const nodes = (data?.nodes || []).filter((n: any) => n.kind === kind)
        allTableNames.value = nodes.map((n: any) => String(n.name))
        rmqQueueNavStats.value = {}
        kafkaTopicNavStats.value = {}
      } catch (e: any) {
        error.value = e.message
        allTableNames.value = []
        rmqQueueNavStats.value = {}
        kafkaTopicNavStats.value = {}
        throw e
      }
    }
  }
  if (caps.value.mviews) {
    await loadMViewList()
  } else {
    allMViewNames.value = []
  }
  if (caps.value.sinks) {
    await loadSinkList()
  } else {
    allSinkNames.value = []
  }
  if (caps.value.queries) {
    await loadSavedQueries()
  } else {
    savedQueries.value = []
  }
}

async function refreshCurrentSelection() {
  if (panel.value === 'table' && currentTable.value) {
    if (caps.value.objectKind === 'topic') await loadKafkaTopic()
    else if (caps.value.objectKind === 'queue') await loadRmqQueue()
    else await loadTable()
    return
  }
  if (panel.value === 'exchange' && currentExchange.value) {
    await loadRmqExchange()
    return
  }
  if (panel.value === 'mview' && currentMView.value) {
    await loadMView()
    return
  }
  if (panel.value === 'sink' && currentSink.value) {
    await loadSink()
  }
}

function browseObjPath(kind: string, table?: string): Record<string, string> {
  const p: Record<string, string> = { kind }
  if (caps.value.quoteStyle === 'pg') {
    p.schema = 'public'
  } else if (database.value) {
    p.database = database.value
  }
  if (table) p.table = table
  return p
}

async function loadMViewList() {
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: browseObjPath('materialized_view'),
    })
    allMViewNames.value = (data?.nodes || [])
      .filter((n: any) => n.kind === 'materialized_view')
      .map((n: any) => String(n.name))
  } catch (e: any) {
    allMViewNames.value = []
    // 不阻断 tables/queries
    if (!error.value) error.value = e.message
  }
}

async function loadMView() {
  if (!currentMView.value) return
  running.value = true
  error.value = ''
  mviewInfo.value = {}
  mviewCreateSQL.value = ''
  schemaRows.value = []
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: browseObjPath('materialized_view', currentMView.value),
    })
    const nodes: any[] = data?.nodes || []
    const infoNode = nodes.find((n) => n.kind === 'materialized_view_info')
    const meta = infoNode?.meta || {}
    mviewInfo.value = { ...meta }
    const rawMViewSQL = String(meta.CreateSQL || '')
    mviewCreateSQL.value =
      engine.value?.type === 'risingwave' ? formatRisingWaveSQL(rawMViewSQL) : rawMViewSQL
    schemaRows.value = nodes
      .filter((n) => n.kind === 'column')
      .map((n: any, i: number) => {
        const m = n.meta || {}
        const def = m.Default
        return {
          key: `mv-col-${i}-${n.name}`,
          originName: String(n.name),
          name: String(n.name),
          type: String(m.Type || m.data_type || ''),
          nullable: String(m.Null || '').toUpperCase() === 'YES',
          defaultValue: def === null || def === undefined ? '' : String(def),
          extra: String(m.Extra || ''),
          comment: String(m.Comment || ''),
        }
      })
  } catch (e: any) {
    error.value = e.message
  } finally {
    running.value = false
  }
}

async function loadSinkList() {
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: browseObjPath('sink'),
    })
    allSinkNames.value = (data?.nodes || [])
      .filter((n: any) => n.kind === 'sink')
      .map((n: any) => String(n.name))
  } catch (e: any) {
    allSinkNames.value = []
    if (!error.value) error.value = e.message
  }
}

async function loadSink() {
  if (!currentSink.value) return
  running.value = true
  error.value = ''
  sinkInfo.value = {}
  sinkCreateSQL.value = ''
  schemaRows.value = []
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: browseObjPath('sink', currentSink.value),
    })
    const nodes: any[] = data?.nodes || []
    const infoNode = nodes.find((n) => n.kind === 'sink_info')
    const meta = infoNode?.meta || {}
    sinkInfo.value = { ...meta }
    const rawSinkSQL = String(meta.CreateSQL || '')
    sinkCreateSQL.value =
      engine.value?.type === 'risingwave' ? formatRisingWaveSQL(rawSinkSQL) : rawSinkSQL
    schemaRows.value = nodes
      .filter((n) => n.kind === 'column')
      .map((n: any, i: number) => {
        const m = n.meta || {}
        const def = m.Default
        return {
          key: `sink-col-${i}-${n.name}`,
          originName: String(n.name),
          name: String(n.name),
          type: String(m.Type || m.data_type || ''),
          nullable: String(m.Null || '').toUpperCase() === 'YES',
          defaultValue: def === null || def === undefined ? '' : String(def),
          extra: String(m.Extra || ''),
          comment: String(m.Comment || ''),
        }
      })
  } catch (e: any) {
    error.value = e.message
  } finally {
    running.value = false
  }
}

async function loadExchangeList() {
  if (rmqExchangeNavLoading) return
  rmqExchangeNavLoading = true
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: { kind: 'exchange' },
    })
    allExchangeItems.value = (data?.nodes || [])
      .filter((n: any) => n.kind === 'exchange')
      .map((n: any) => {
        const metaName = n.meta?.name
        const name = metaName == null ? String(n.name ?? '') : String(metaName)
        const display = name === '' ? '(default)' : String(n.name || name)
        const inRate = Number(n.meta?.publish_in_rate || 0)
        const outRate = Number(n.meta?.publish_out_rate || 0)
        const message_rate = inRate > 0 ? inRate : outRate > 0 ? outRate : Number(n.meta?.message_rate || 0)
        return { key: `${n.id || display}`, name, display, message_rate }
      })
  } catch (e: any) {
    allExchangeItems.value = []
    if (!error.value) error.value = e.message
  } finally {
    rmqExchangeNavLoading = false
  }
}

async function loadRmqQueueList() {
  if (caps.value.objectKind !== 'queue') return
  if (rmqQueueNavLoading) return
  rmqQueueNavLoading = true
  try {
    const data = await ws.request('browse', { engine: name.value, path: {} })
    const nodes = (data?.nodes || []).filter((n: any) => n.kind === 'queue')
    allTableNames.value = nodes.map((n: any) => String(n.name))
    const stats: Record<string, { publish_rate: number; messages: number }> = {}
    for (const n of nodes) {
      const m = n.meta || {}
      stats[String(n.name)] = {
        publish_rate: Number(m.publish_rate || 0),
        messages: Number(m.messages || 0),
      }
    }
    rmqQueueNavStats.value = stats
  } catch (e: any) {
    allTableNames.value = []
    rmqQueueNavStats.value = {}
    if (!error.value) error.value = e.message
  } finally {
    rmqQueueNavLoading = false
  }
}

async function loadKafkaTopicList() {
  if (caps.value.objectKind !== 'topic') return
  if (kafkaTopicNavLoading) return
  kafkaTopicNavLoading = true
  try {
    const data = await ws.request('browse', { engine: name.value, path: {} })
    const nodes = (data?.nodes || []).filter((n: any) => n.kind === 'topic')
    allTableNames.value = nodes.map((n: any) => String(n.name))
    const stats: Record<string, { write_rate: number; end_offset: number }> = {}
    for (const n of nodes) {
      const m = n.meta || {}
      stats[String(n.name)] = {
        write_rate: Number(m.write_rate || 0),
        end_offset: Number(m.end_offset || 0),
      }
    }
    kafkaTopicNavStats.value = stats
    const cur = currentTable.value
    if (cur && stats[cur] && panel.value === 'table') {
      kafkaTopicInfo.value = {
        ...kafkaTopicInfo.value,
        write_rate: stats[cur].write_rate,
        end_offset: stats[cur].end_offset,
      }
    }
  } catch (e: any) {
    allTableNames.value = []
    kafkaTopicNavStats.value = {}
    if (!error.value) error.value = e.message
  } finally {
    kafkaTopicNavLoading = false
  }
}

function selectExchange(exName: string) {
  panel.value = 'exchange'
  currentExchange.value = exName
  currentTable.value = ''
  currentMView.value = ''
  currentSink.value = ''
  currentGroup.value = ''
  currentQueryId.value = null
  creatingBind.value = false
  stopRmqQueueRateTimer()
  rmqExchangeTab.value = 'rates'
  rmqExchangeRateAutoRefresh.value = true
  rmqPublishForm.value = { routingKey: '', contentType: 'text/plain', payload: '' }
  void loadRmqExchange().then(() => syncRmqExchangeRateTimer())
}

function startCreateExchange() {
  stopRmqExchangeRateTimer()
  exchangesExpanded.value = true
  panel.value = 'create-exchange'
  currentExchange.value = null
  currentTable.value = ''
  newExchangeName.value = ''
  rmqExchangeForm.value = { type: 'direct', durable: true, autoDelete: false, internal: false }
  error.value = ''
}

function cancelCreateExchange() {
  stopRmqExchangeRateTimer()
  panel.value = ''
  currentExchange.value = null
  newExchangeName.value = ''
  error.value = ''
}

function saveCreateExchange() {
  const ex = newExchangeName.value.trim()
  if (!ex) {
    ElMessage.warning('请填写 exchange 名')
    return
  }
  if (ex.startsWith('amq.')) {
    ElMessage.warning('不能使用 amq. 前缀（系统保留）')
    return
  }
  if (allExchangeItems.value.some((item) => item.name === ex)) {
    ElMessage.warning(`exchange 已存在：${ex}`)
    return
  }
  confirmSQL.value = JSON.stringify(
    {
      op: 'create_exchange',
      exchange: ex,
      document: {
        type: rmqExchangeForm.value.type,
        durable: rmqExchangeForm.value.durable,
        auto_delete: rmqExchangeForm.value.autoDelete,
        internal: rmqExchangeForm.value.internal,
      },
    },
    null,
    2,
  )
  sqlAction.value = 'rmq-create-exchange'
  sqlDialogVisible.value = true
}

function deleteCurrentExchange() {
  if (currentExchange.value === null || !canDeleteExchange(currentExchange.value)) return
  confirmSQL.value = JSON.stringify(
    { op: 'delete_exchange', exchange: currentExchange.value },
    null,
    2,
  )
  sqlAction.value = 'rmq-delete-exchange'
  sqlDialogVisible.value = true
}

async function loadRmqExchange(opts?: { silent?: boolean }) {
  if (currentExchange.value === null) return
  const silent = !!opts?.silent
  if (!silent) {
    running.value = true
    error.value = ''
  }
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: { kind: 'exchange', exchange: currentExchange.value },
    })
    if (panel.value !== 'exchange') return
    const nodes: any[] = data?.nodes || []
    const info = nodes.find((n) => n.kind === 'exchange_info')
    rmqExchangeInfo.value = { ...(info?.meta || {}), name: currentExchange.value }
    rmqBindingRows.value = nodes
      .filter((n) => n.kind === 'binding')
      .map((n: any) => ({ ...(n.meta || {}) }))
    // 同步左侧列表速率
    const rate = Number(
      rmqExchangeInfo.value.publish_in_rate ||
        rmqExchangeInfo.value.publish_out_rate ||
        rmqExchangeInfo.value.message_rate ||
        0,
    )
    const idx = allExchangeItems.value.findIndex((x) => x.name === currentExchange.value)
    if (idx >= 0) {
      allExchangeItems.value[idx] = { ...allExchangeItems.value[idx], message_rate: rate }
    }
  } catch (e: any) {
    if (!silent) {
      error.value = e.message
      rmqExchangeInfo.value = {}
      rmqBindingRows.value = []
    }
  } finally {
    if (!silent) running.value = false
  }
}

async function loadRmqQueue(opts?: { silent?: boolean }) {
  const queue = currentTable.value
  if (!queue) return
  const silent = !!opts?.silent
  if (!silent) {
    running.value = true
    error.value = ''
  }
  try {
    const data = await ws.request('browse', {
      engine: name.value,
      path: { queue },
    })
    if (currentTable.value !== queue) return
    const nodes: any[] = data?.nodes || []
    const info = nodes.find((n) => n.kind === 'queue_info')
    rmqQueueInfo.value = { ...(info?.meta || {}), name: queue }
    rmqBindingRows.value = nodes
      .filter((n) => n.kind === 'binding')
      .map((n: any) => ({ ...(n.meta || {}) }))
    rmqQueueNavStats.value = {
      ...rmqQueueNavStats.value,
      [queue]: {
        publish_rate: Number(rmqQueueInfo.value.publish_rate || 0),
        messages: Number(rmqQueueInfo.value.messages || 0),
      },
    }
    if (!silent && rmqQueueTab.value === 'data' && !rmqDataRows.value.length) {
      void loadRmqData()
    }
  } catch (e: any) {
    if (!silent) {
      error.value = e.message
      rmqQueueInfo.value = {}
      rmqBindingRows.value = []
    }
  } finally {
    if (!silent) running.value = false
  }
}

function mapRmqDataRows(data: any) {
  const cols: string[] = data?.columns || []
  const idx = (name: string) => cols.indexOf(name)
  return (data?.rows || []).map((r: any[]) => ({
    exchange: String(r[idx('exchange')] ?? ''),
    routing_key: String(r[idx('routing_key')] ?? ''),
    body: String(r[idx('body')] ?? ''),
    content_type: String(r[idx('content_type')] ?? ''),
    redelivered: String(r[idx('redelivered')] ?? ''),
  }))
}

async function loadRmqData() {
  const queue = currentTable.value
  if (!queue) return
  rmqDataLoading.value = true
  error.value = ''
  try {
    const data = await ws.request('query', {
      engine: name.value,
      payload: { queue, limit: 50 },
    })
    rmqDataRows.value = mapRmqDataRows(data)
  } catch (e: any) {
    rmqDataRows.value = []
    error.value = e.message
  } finally {
    rmqDataLoading.value = false
  }
}

async function consumeRmqData() {
  const queue = currentTable.value
  if (!queue) return
  const queued = Math.max(0, Math.floor(Number(rmqQueueInfo.value?.messages || 0)))
  const defaultN = queued > 0
    ? Math.min(rmqConsumeLimitDefault.value, queued)
    : rmqConsumeLimitDefault.value
  let limit = defaultN
  try {
    const { value } = await ElMessageBox.prompt(
      `从 queue「${queue}」拉模式循环消费并 ACK（删除且不可恢复）。\n每批最多 1000，ACK 完再拉；超过队列消息数则消费至空即停。\n当前约 ${queued} 条，请输入要消费的条数（≥1）：`,
      '消费并 ACK',
      {
        type: 'warning',
        confirmButtonText: '确认消费',
        cancelButtonText: '取消',
        confirmButtonClass: 'el-button--danger',
        inputValue: String(Math.max(1, defaultN)),
        inputErrorMessage: '请输入 ≥1 的整数',
        inputValidator: (v) => {
          const n = Math.floor(Number(String(v || '').trim()))
          if (!Number.isFinite(n) || n < 1) return '请输入 ≥1 的整数'
          return true
        },
      },
    )
    limit = Math.floor(Number(String(value || '').trim()))
    if (!Number.isFinite(limit) || limit < 1) limit = 1
    rmqConsumeLimitDefault.value = limit
  } catch {
    return
  }
  rmqDataLoading.value = true
  error.value = ''
  try {
    const data = await ws.request('query', {
      engine: name.value,
      payload: { queue, limit, command: 'ack' },
    })
    rmqDataRows.value = mapRmqDataRows(data)
    const msgMatch = String(data?.message || '').match(/(\d+)/)
    const acked = Number(data?.raw?.acked ?? msgMatch?.[1] ?? 0)
    if (acked > 0) {
      ElMessage.success(`已消费并 ACK ${acked} 条` + (acked < limit ? '（队列已空或不足）' : ''))
    } else {
      ElMessage.success('队列暂无消息')
    }
    void loadRmqQueue({ silent: true })
    if (tablesExpanded.value) void loadRmqQueueList()
  } catch (e: any) {
    error.value = e.message
    ElMessage.error(e.message || '消费失败')
  } finally {
    rmqDataLoading.value = false
  }
}

function saveCreateQueue() {
  if (panel.value !== 'create') {
    ElMessage.info('queue 创建后属性不可在此修改，请删除重建')
    return
  }
  const queue = newTableName.value.trim()
  if (!queue) {
    ElMessage.warning('请填写 queue 名')
    return
  }
  if (allTableNames.value.includes(queue)) {
    ElMessage.warning(`queue 已存在：${queue}`)
    return
  }
  confirmSQL.value = JSON.stringify(
    {
      op: 'create_queue',
      queue,
      document: {
        durable: rmqQueueForm.value.durable,
        auto_delete: rmqQueueForm.value.autoDelete,
        exclusive: rmqQueueForm.value.exclusive,
      },
    },
    null,
    2,
  )
  sqlAction.value = 'rmq-create-queue'
  sqlDialogVisible.value = true
}

function purgeCurrentQueue() {
  if (!currentTable.value) return
  confirmSQL.value = JSON.stringify(
    { op: 'purge_queue', queue: currentTable.value },
    null,
    2,
  )
  sqlAction.value = 'rmq-purge-queue'
  sqlDialogVisible.value = true
}

function startBindFromExchange() {
  creatingBind.value = true
  bindForm.value = { destination: '', routingKey: '' }
}

function saveBindFromExchange() {
  if (currentExchange.value === null) return
  const destination = bindForm.value.destination.trim()
  if (!destination) {
    ElMessage.warning('请填写目标 queue')
    return
  }
  confirmSQL.value = JSON.stringify(
    {
      op: 'bind',
      exchange: currentExchange.value,
      queue: destination,
      document: {
        source: currentExchange.value,
        destination,
        destination_type: 'queue',
        routing_key: bindForm.value.routingKey,
      },
    },
    null,
    2,
  )
  sqlAction.value = 'rmq-bind'
  sqlDialogVisible.value = true
}

function unbindRow(row: Record<string, any>) {
  const source = String(row.source ?? '')
  const destination = String(row.destination ?? '')
  const destType = String(row.destination_type || 'queue')
  const propsKey = String(row.properties_key || row.routing_key || '~')
  confirmSQL.value = JSON.stringify(
    {
      op: 'unbind',
      exchange: source,
      queue: destination,
      document: {
        source,
        destination,
        destination_type: destType,
        properties_key: propsKey,
        routing_key: row.routing_key,
      },
    },
    null,
    2,
  )
  sqlAction.value = 'rmq-unbind'
  sqlDialogVisible.value = true
}

function publishToExchange() {
  if (currentExchange.value === null) return
  confirmSQL.value = JSON.stringify(
    {
      op: 'publish',
      exchange: currentExchange.value,
      key: rmqPublishForm.value.routingKey,
      body: rmqPublishForm.value.payload,
      content_type: rmqPublishForm.value.contentType || 'text/plain',
    },
    null,
    2,
  )
  sqlAction.value = 'rmq-publish'
  sqlDialogVisible.value = true
}

function publishToQueue() {
  if (!currentTable.value) return
  confirmSQL.value = JSON.stringify(
    {
      op: 'publish',
      exchange: '',
      queue: currentTable.value,
      key: currentTable.value,
      body: rmqPublishForm.value.payload,
      content_type: rmqPublishForm.value.contentType || 'text/plain',
    },
    null,
    2,
  )
  sqlAction.value = 'rmq-publish'
  sqlDialogVisible.value = true
}

async function executeRmqMutateSQL() {
  let parsed: unknown
  try {
    parsed = parseJSONLossless(confirmSQL.value.trim())
  } catch {
    ElMessage.warning('不是合法 JSON')
    return
  }
  const payloads: Array<Record<string, unknown>> = Array.isArray(parsed)
    ? parsed.filter((p): p is Record<string, unknown> => !!p && typeof p === 'object' && !Array.isArray(p))
    : parsed && typeof parsed === 'object'
      ? [parsed as Record<string, unknown>]
      : []
  if (!payloads.length) {
    ElMessage.warning('须为 JSON 对象或对象数组')
    return
  }
  for (const p of payloads) {
    if (!p.op) {
      ElMessage.warning('每项须包含 op')
      return
    }
  }
  const action = sqlAction.value
  const first = payloads[0]
  const createdQueue =
    action === 'rmq-create-queue' ? String(first.queue || newTableName.value.trim()) : ''
  const createdExchange =
    action === 'rmq-create-exchange' ? String(first.exchange || newExchangeName.value.trim()) : ''
  const labels = payloads.map((p) => JSON.stringify(p))
  running.value = true
  error.value = ''
  execBegin(labels)
  try {
    await execRunSteps((i, signal) =>
      ws.request('mutate', { engine: name.value, payload: payloads[i] }, { signal }),
    )
    execEnd()
    sqlDialogVisible.value = false
    if (action === 'rmq-create-queue') {
      ElMessage.success(`已创建 queue：${createdQueue}`)
      await loadRmqQueueList()
      tablesExpanded.value = true
      if (createdQueue) selectTable(createdQueue)
    } else if (action === 'rmq-delete-queue') {
      ElMessage.success(`已删除 queue：${first.queue}（未删除 exchange）`)
      panel.value = ''
      currentTable.value = ''
      await loadRmqQueueList()
      tablesExpanded.value = true
    } else if (action === 'rmq-purge-queue') {
      ElMessage.success(`已清空 queue：${first.queue}`)
      rmqDataRows.value = []
      await loadRmqQueue()
    } else if (action === 'rmq-create-exchange') {
      ElMessage.success(`已创建 exchange：${createdExchange}`)
      await loadExchangeList()
      exchangesExpanded.value = true
      if (createdExchange) selectExchange(createdExchange)
    } else if (action === 'rmq-delete-exchange') {
      ElMessage.success(`已删除 exchange：${first.exchange}（未删除 queue）`)
      panel.value = ''
      currentExchange.value = null
      await loadExchangeList()
      exchangesExpanded.value = true
    } else if (action === 'rmq-bind') {
      ElMessage.success('绑定已创建')
      creatingBind.value = false
      if (panel.value === 'exchange') await loadRmqExchange()
      else await loadRmqQueue()
    } else if (action === 'rmq-unbind') {
      ElMessage.success('已解绑')
      if (panel.value === 'exchange') await loadRmqExchange()
      else await loadRmqQueue()
    } else if (action === 'rmq-publish') {
      ElMessage.success('消息已发布')
      if (panel.value === 'table' && caps.value.objectKind === 'queue') {
        void loadRmqData()
      }
    } else {
      ElMessage.success(`执行完成（耗时 ${fmtDuration(execElapsedMs.value)}）`)
      await loadSQLTree()
    }
  } catch (e: any) {
    if (sqlDialogVisible.value) {
      execError.value = e?.message || String(e)
    } else {
      error.value = e.message
      ElMessage.error(e.message)
    }
  } finally {
    execEnd()
    running.value = false
  }
}

runQueryHotkey = () => {
  void runSavedQuery()
}

async function loadRisingWaveIndexes(): Promise<IndexDef[]> {
  const out: IndexDef[] = []
  // 1. 主键从 DESCRIBE 的 "primary key" 行读取
  try {
    const d = await ws.request('query', {
      engine: name.value,
      payload: { sql: `DESCRIBE ${tableRef()}`, limit: 200 },
    })
    for (const r of d?.rows || []) {
      if (String(r[0] ?? '').toLowerCase() === 'primary key') {
        const cols = String(r[1] ?? '')
          .split(',')
          .map((s) => s.trim())
          .filter(Boolean)
        if (cols.length) {
          out.push({
            key: 'idx-PRIMARY',
            originName: 'PRIMARY',
            name: 'PRIMARY',
            kind: 'PRIMARY',
            columns: cols,
          })
        }
      }
    }
  } catch {
    /* ignore */
  }
  // 2. 二级索引从 SHOW INDEXES 读取；Key 列末尾自动附带主键列，用 rw_indexes.definition 取用户声明的列
  try {
    const res = await ws.request('query', {
      engine: name.value,
      payload: { sql: `SHOW INDEXES FROM ${tableRef()}`, limit: 1000 },
    })
    const cols: string[] = res?.columns || []
    const iName = cols.findIndex((c) => c.toLowerCase() === 'name')
    const iKey = cols.findIndex((c) => c.toLowerCase() === 'key')
    let defs = new Map<string, string>()
    try {
      const dr = await ws.request('query', {
        engine: name.value,
        payload: { sql: `SELECT name, definition FROM rw_catalog.rw_indexes`, limit: 1000 },
      })
      for (const r of dr?.rows || []) {
        defs.set(String(r[0] ?? ''), String(r[1] ?? ''))
      }
    } catch {
      defs = new Map()
    }
    for (const r of res?.rows || []) {
      const idxName = String(r[iName] ?? '').trim()
      if (!idxName) continue
      const def = defs.get(idxName) || ''
      const m = /\bon\s+\S+\s*\(([^)]+)\)/i.exec(def)
      let keyCols: string[] = []
      if (m) {
        keyCols = m[1]
          .split(',')
          .map((s) => s.replace(/\b(ASC|DESC|NULLS\s+(FIRST|LAST))\b/gi, '').replace(/["`]/g, '').trim())
          .filter(Boolean)
      }
      if (!keyCols.length && iKey >= 0) {
        keyCols = String(r[iKey] ?? '')
          .split(',')
          .map((s) => s.replace(/\b(ASC|DESC|NULLS\s+(FIRST|LAST))\b/gi, '').trim())
          .filter(Boolean)
      }
      out.push({
        key: `idx-${idxName}`,
        originName: idxName,
        name: idxName,
        kind: 'INDEX',
        columns: keyCols,
      })
    }
  } catch {
    /* ignore */
  }
  return out
}

async function enrichClickHouseIndexes(indexes: IndexDef[]): Promise<IndexDef[]> {
  const db = database.value
  const table = currentTable.value
  if (!db || !table) return indexes
  try {
    const res = await ws.request('query', {
      engine: name.value,
      payload: {
        sql: `SELECT name, type, expr, granularity FROM system.data_skipping_indices WHERE database = '${db.replace(/'/g, "''")}' AND table = '${table.replace(/'/g, "''")}'`,
        limit: 1000,
      },
    })
    const cols: string[] = res?.columns || []
    const rows: any[][] = res?.rows || []
    const iName = cols.findIndex((c) => c.toLowerCase() === 'name')
    const iType = cols.findIndex((c) => c.toLowerCase() === 'type')
    const iExpr = cols.findIndex((c) => c.toLowerCase() === 'expr')
    const iGran = cols.findIndex((c) => c.toLowerCase() === 'granularity')
    if (iName < 0) return indexes
    const byName = new Map<string, { type: string; expr: string; gran: number }>()
    for (const r of rows) {
      const n = String(r[iName] ?? '').trim()
      if (!n) continue
      byName.set(n, {
        type: String(r[iType] ?? '').trim(),
        expr: String(r[iExpr] ?? '').trim(),
        gran: Number(r[iGran] ?? 1) || 1,
      })
    }
    return indexes.map((idx) => {
      if (idx.kind === 'PRIMARY') return idx
      const meta = byName.get(idx.originName) || byName.get(idx.name)
      if (!meta) return { ...idx, skipType: idx.skipType || 'bloom_filter', granularity: idx.granularity || 1 }
      const exprCols = meta.expr
        ? meta.expr.replace(/[()`]/g, '').split(',').map((s) => s.trim()).filter(Boolean)
        : idx.columns
      return {
        ...idx,
        skipType: meta.type || idx.skipType || 'bloom_filter',
        granularity: meta.gran,
        columns: exprCols.length ? exprCols : idx.columns,
      }
    })
  } catch {
    return indexes.map((idx) =>
      idx.kind === 'PRIMARY'
        ? idx
        : { ...idx, skipType: idx.skipType || 'bloom_filter', granularity: idx.granularity || 1 },
    )
  }
}

async function loadTable() {
  if (!currentTable.value) return
  if (caps.value.objectKind === 'collection') {
    await loadMongoIndexes()
    return
  }
  if (caps.value.objectKind === 'index') {
    await loadEsMapping()
    return
  }
  running.value = true
  error.value = ''
  tableCreateSQL.value = ''
  try {
    const path: Record<string, string> = { table: currentTable.value }
    if (caps.value.quoteStyle === 'pg') {
      // RisingWave：database 是库名，browse 用 schema（默认 public）
      path.schema = 'public'
    } else if (database.value) {
      path.database = database.value
    }
    const schema = await ws.request('browse', {
      engine: name.value,
      path,
    })
    let rows: ColumnDef[] = (schema?.nodes || []).map((n: any, i: number) => {
      const meta = n.meta || {}
      const def = meta.Default
      return {
        key: `col-${i}-${n.name}`,
        originName: String(n.name),
        name: String(n.name),
        type: String(meta.Type || meta.data_type || ''),
        nullable: String(meta.Null || '').toUpperCase() === 'YES',
        defaultValue: def === null || def === undefined ? '' : String(def),
        extra: String(meta.Extra || ''),
        comment: String(meta.Comment || ''),
      }
    })

    if (!caps.value.indexEdit) {
      indexRows.value = []
      originIndexes.value = []
    } else if (engine.value?.type === 'risingwave') {
      const indexes = await loadRisingWaveIndexes()
      indexRows.value = indexes
      originIndexes.value = indexes.map((i) => ({ ...i, columns: [...i.columns] }))
    } else {
      try {
        const indexResult = await ws.request('query', {
          engine: name.value,
          payload: { sql: `SHOW INDEX FROM ${tableRef()}`, limit: 1000 },
        })
        let indexes = parseIndexes(indexResult)
        if (engine.value?.type === 'clickhouse') {
          indexes = await enrichClickHouseIndexes(indexes)
        }
        indexRows.value = indexes
        originIndexes.value = indexes.map((i) => ({
          ...i,
          columns: [...i.columns],
        }))
      } catch {
        indexRows.value = []
        originIndexes.value = []
      }
    }
    try {
      const ddlResult = await ws.request('query', {
        engine: name.value,
        payload: { sql: `SHOW CREATE TABLE ${tableRef()}`, limit: 10 },
      })
      const rawTableSQL = parseShowCreateSQL(ddlResult)
      tableCreateSQL.value =
        engine.value?.type === 'risingwave' ? formatRisingWaveSQL(rawTableSQL) : rawTableSQL
      // TiDB：AUTO_RANDOM 不会出现在 SHOW FULL COLUMNS.Extra，从建表语句回填
      rows = applyTiDBAutoRandomExtra(rows, rawTableSQL)
    } catch {
      tableCreateSQL.value = ''
    }
    schemaRows.value = rows
    originSchema.value = rows.map((r) => ({ ...r }))
  } catch (e: any) {
    error.value = e.message
    tableCreateSQL.value = ''
  } finally {
    running.value = false
  }
}

async function browse(next: Record<string, string>) {
  error.value = ''
  try {
    const data = await ws.request('browse', { engine: name.value, path: next })
    path.value = next
    treeData.value = (data?.nodes || []).map((n: any) => ({
      id: n.id,
      label: `[${n.kind}] ${n.name}`,
      kind: n.kind,
      leaf: n.leaf,
      name: n.name,
    }))
  } catch (e: any) {
    error.value = e.message
  }
}

function browseRoot() {
  browse({})
}

function onNodeClick(n: TreeNode) {
  if (n.leaf) return
  const next = { ...path.value }
  const type = engine.value?.type
  if (n.kind === 'database' || n.kind === 'schema') {
    if (type === 'risingwave') next.schema = n.name || ''
    else next.database = n.name || ''
    delete next.table
  } else if (n.kind === 'table') next.table = n.name || ''
  else if (n.kind === 'index') next.index = n.name || ''
  else if (n.kind === 'topic') next.topic = n.name || ''
  else if (n.kind === 'bucket') next.bucket = n.name || ''
  else if (n.kind === 'collection') next.collection = n.name || ''
  browse(next)
}

function defaultsForType(type?: string) {
  if (!type) return
  if (type.startsWith('redis')) {
    editor.value = 'PING'
    mutateJSON.value = '{\n  "op": "set",\n  "key": "demo",\n  "value": "1"\n}'
  } else if (type.startsWith('mongo')) {
    editor.value = 'db.demo.find({}).limit(100)'
    mutateJSON.value = '{\n  "op": "insertOne",\n  "database": "kgame",\n  "collection": "demo",\n  "document": {"hello": true}\n}'
  } else if (type === 'elasticsearch') {
    editor.value = 'GET /demo/_search\n{\n  "query": {\n    "match_all": {}\n  }\n}'
    mutateJSON.value = '{\n  "op": "index",\n  "index": "demo",\n  "document": {"hello": true}\n}'
  } else if (type === 'kafka') {
    editor.value = '{\n  "topic": "demo",\n  "limit": 20\n}'
    mutateJSON.value = '{\n  "topic": "demo",\n  "body": "hello"\n}'
  } else if (type === 'rabbitmq') {
    editor.value = '{\n  "queue": "demo",\n  "limit": 10\n}'
    mutateJSON.value = '{\n  "queue": "demo",\n  "body": "hello"\n}'
  } else if (type === 's3') {
    editor.value = '{\n  "bucket": "demo",\n  "key": "hello.txt"\n}'
    mutateJSON.value = '{\n  "op": "put",\n  "bucket": "demo",\n  "key": "hello.txt",\n  "body": "hi"\n}'
  } else {
    editor.value = ''
    mutateJSON.value = '{}'
  }
}

async function runQuery() {
  running.value = true
  error.value = ''
  result.value = null
  try {
    let payload: any
    const type = engine.value?.type || ''
    if (type.startsWith('redis')) payload = { command: editor.value }
    else payload = parseJSONLossless(editor.value)
    result.value = await ws.request('query', { engine: name.value, payload })
  } catch (e: any) {
    error.value = e.message
  } finally {
    running.value = false
  }
}

async function runMutate() {
  try {
    await ElMessageBox.confirm('确认执行变更操作？', '提示', { type: 'warning' })
  } catch {
    return
  }
  running.value = true
  error.value = ''
  result.value = null
  try {
    const payload = parseJSONLossless(mutateJSON.value)
    result.value = await ws.request('mutate', { engine: name.value, payload })
  } catch (e: any) {
    error.value = e.message
  } finally {
    running.value = false
  }
}

watch(
  () => [name.value, engine.value?.type],
  async () => {
    error.value = ''
    result.value = null
    panel.value = ''
    currentTable.value = ''
    currentMView.value = ''
    currentSink.value = ''
    currentExchange.value = null
    currentGroup.value = ''
    currentQueryId.value = null
    newTableName.value = ''
    newMViewName.value = ''
    newSinkName.value = ''
    newExchangeName.value = ''
    newGroupId.value = ''
    creatingGroup.value = false
    creatingBind.value = false
    stopRmqExchangeRateTimer()
    stopRmqQueueRateTimer()
    stopRmqExchangeNavTimer()
    stopRmqQueueNavTimer()
    stopKafkaTopicNavTimer()
    mviewForm.value = defaultMViewForm()
    mviewAsSQL.value = ''
    dorisTableForm.value = defaultDorisTableForm()
    chTableForm.value = defaultCHTableForm()
    chMViewForm.value = defaultCHMViewForm()
    rwTableForm.value = defaultRWTableForm()
    rwMViewForm.value = defaultRWMViewForm()
    rwSinkForm.value = defaultRWSinkForm()
    rwSinkAsSQL.value = ''
    createGroupForm.value = { topic: '', offset: 'earliest' }
    rmqQueueForm.value = { durable: true, autoDelete: false, exclusive: false }
    rmqExchangeForm.value = { type: 'direct', durable: true, autoDelete: false, internal: false }
    rmqPublishForm.value = { routingKey: '', contentType: 'text/plain', payload: '' }
    rmqExchangeRateAutoRefresh.value = true
    rmqQueueRateAutoRefresh.value = true
    rmqQueueNavStats.value = {}
    kafkaTopicNavStats.value = {}
    tablesExpanded.value = false
    queriesExpanded.value = false
    mviewsExpanded.value = false
    sinksExpanded.value = false
    exchangesExpanded.value = false
    tableKeyword.value = ''
    queryKeyword.value = ''
    mviewKeyword.value = ''
    sinkKeyword.value = ''
    exchangeKeyword.value = ''
    allMViewNames.value = []
    allSinkNames.value = []
    allExchangeItems.value = []
    mviewInfo.value = {}
    mviewCreateSQL.value = ''
    sinkInfo.value = {}
    sinkCreateSQL.value = ''
    rmqExchangeInfo.value = {}
    rmqQueueInfo.value = {}
    rmqBindingRows.value = []
    rmqDataRows.value = []
    kafkaTopicInfo.value = {}
    kafkaPartitionRows.value = []
    kafkaAllConfigRows.value = []
    kafkaCommonConfigRows.value = []
    kafkaExtraConfigToAdd.value = ''
    topicGroupRows.value = []
    resetKafkaDataState()
    savedQueries.value = []
    sql.value = defaultQueryText()
    result.value = null
    destroyColumnSortable()
    destroyIndexSortables()
    if (isWorkbench.value) {
      await loadSQLTree()
    } else {
      defaultsForType(engine.value?.type)
      browseRoot()
    }
  },
  { immediate: true },
)

watch(
  () => [schemaTab.value, panel.value, currentTable.value, schemaRows.value.length],
  () => {
    const editing =
      canEditSchema.value &&
      ((panel.value === 'table' && !!currentTable.value) || panel.value === 'create')
    if (editing && schemaTab.value === 'columns') {
      initColumnSortable()
    } else {
      destroyColumnSortable()
    }
  },
)

let lastSaveHotkeyAt = 0

function onGlobalSaveHotkey(e: KeyboardEvent) {
  if (!(e.ctrlKey || e.metaKey) || e.code !== 'KeyS' || e.altKey || e.shiftKey) return
  const inSaveable =
    (panel.value === 'query' && !!currentQuery.value) ||
    panel.value === 'table' ||
    panel.value === 'create'
  if (!inSaveable) return
  e.preventDefault()
  e.stopPropagation()
  if (e.repeat) return
  const now = Date.now()
  if (now - lastSaveHotkeyAt < 600) return
  lastSaveHotkeyAt = now
  if (running.value) return

  // SQL 表：字段/索引保存结构；数据页保存查询 SQL
  if (panel.value === 'table' && caps.value.objectKind === 'table' && caps.value.queryLang === 'sql') {
    if (schemaTab.value === 'data') {
      saveTableDataSQL()
      return
    }
    if (showSaveSchemaButton.value) saveSchema({ quiet: true })
    return
  }
  if (panel.value === 'query' && currentQuery.value) {
    void saveCurrentQuery()
    return
  }
  if (showSaveSchemaButton.value) saveSchema({ quiet: true })
}

function onResultTableResize() {
  updateQueryResultTableHeight()
  updateTableDataResultTableHeight()
}

onMounted(() => {
  window.addEventListener('keydown', onGlobalSaveHotkey, true)
  window.addEventListener('resize', onResultTableResize)
  updateQueryResultTableHeight()
  updateTableDataResultTableHeight()
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onGlobalSaveHotkey, true)
  window.removeEventListener('resize', onResultTableResize)
  if (execTimer) clearInterval(execTimer)
  stopRmqExchangeRateTimer()
  stopRmqQueueRateTimer()
  stopRmqExchangeNavTimer()
  stopRmqQueueNavTimer()
  stopKafkaTopicNavTimer()
  destroyColumnSortable()
  destroyIndexSortables()
})
</script>

<style scoped>
.tree-node {
  margin-bottom: 4px;
}
.nav-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}
.nav-header-title {
  font-weight: 600;
}
.tree-node-label {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 4px;
  cursor: pointer;
  border-radius: 4px;
  font-weight: 600;
  user-select: none;
}
.tree-node-label:hover {
  background: #f5f7fa;
}
.tree-caret {
  color: #909399;
  font-size: 14px;
}
.tree-count {
  color: #909399;
  font-weight: 400;
  font-size: 12px;
}
.tree-children {
  padding: 4px 0 4px 22px;
}
.tree-leaf {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 4px;
  cursor: pointer;
  border-radius: 4px;
  font-weight: 600;
}
.tree-leaf:hover {
  background: #f5f7fa;
}
.tree-leaf.active {
  background: #ecf5ff;
  color: #409eff;
}
.tree-leaf-indent {
  width: 14px;
  display: inline-block;
}
.nav-table-list {
  max-height: 420px;
  overflow: auto;
}
.nav-table-item {
  padding: 4px 8px;
  cursor: pointer;
  border-radius: 4px;
  font-size: 13px;
  color: #606266;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}
.nav-table-item:hover {
  background: #ecf5ff;
  color: #409eff;
}
.nav-table-item.active {
  background: #409eff;
  color: #fff;
}
.nav-ex-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.nav-ex-name.is-backlog {
  color: #f56c6c;
  font-weight: 600;
}
.nav-table-item.active .nav-ex-name.is-backlog {
  color: #ffccc7;
}
.nav-ex-rate {
  flex: 0 0 auto;
  font-size: 12px;
  opacity: 0.85;
  font-variant-numeric: tabular-nums;
}
.rmq-rate-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 12px;
  max-width: 780px;
}
.rmq-rate-card {
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 14px 16px;
  background: #fafafa;
}
.rmq-rate-card.primary {
  background: #fdf6ec;
  border-color: #f5dab1;
}
.rmq-rate-label {
  color: #909399;
  font-size: 13px;
  margin-bottom: 6px;
}
.rmq-rate-value {
  font-size: 28px;
  font-weight: 650;
  line-height: 1.2;
  font-variant-numeric: tabular-nums;
}
.rmq-rate-sub {
  margin-top: 6px;
  color: #909399;
  font-size: 12px;
}
.nav-empty {
  padding: 8px;
  color: #909399;
  font-size: 12px;
}
.sql-editor-wrap {
  border: 1px solid #303133;
  border-radius: 6px;
  overflow: hidden;
}
.query-status-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 10px;
  margin-bottom: 8px;
  min-height: 32px;
  flex-shrink: 0;
}
.query-status-left {
  flex: 1;
  min-width: 0;
  font-size: 13px;
  line-height: 1.4;
  word-break: break-all;
}
.engine-page-head,
.query-toolbar {
  flex-shrink: 0;
}
.stmt-results {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 4px;
  flex: 1;
  min-width: 0;
  min-height: 0;
  max-width: 100%;
  overflow: hidden;
}
.stmt-result-item {
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  background: #fff;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  min-height: 0;
  max-width: 100%;
}
.stmt-result-item.is-error {
  border-color: #f56c6c;
}
.stmt-result-head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  background: #f5f7fa;
  font-size: 13px;
  color: #606266;
}
.stmt-result-ms {
  margin-left: auto;
  color: #909399;
}
.stmt-result-sql {
  margin: 0;
  padding: 8px 10px;
  background: #fafafa;
  border-top: 1px solid #ebeef5;
  border-bottom: 1px solid #ebeef5;
  font-size: 12px;
  color: #303133;
  white-space: pre-wrap;
  word-break: break-word;
  max-height: 120px;
  max-width: 100%;
  overflow: auto;
}
.stmt-result-cursor {
  padding: 6px 10px;
  border-bottom: 1px solid #ebeef5;
  background: #fff;
}
.stmt-result-table {
  width: 100%;
  max-width: 100%;
}
/* 列过宽时只在表格体内横向滚动，不撑开页面 */
.stmt-result-table :deep(.el-table__header-wrapper),
.stmt-result-table :deep(.el-table__body-wrapper),
.stmt-result-table :deep(.el-table__footer-wrapper) {
  width: 100% !important;
}
.stmt-result-table :deep(.el-scrollbar__wrap) {
  overflow-x: auto;
}
/* 显示不下省略，不撑开单元格；也不出 tip */
.stmt-result-table :deep(.el-table__cell .cell) {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* 可双击查看详情，悬停用手型 */
.stmt-result-table :deep(.el-table__body .el-table__cell) {
  cursor: pointer;
}
.table-data-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  min-width: 0;
  overflow: hidden;
}
.table-data-result {
  flex: 1;
  min-height: 0;
  min-width: 0;
  overflow: hidden;
}
.table-data-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin: 8px 0;
  flex-shrink: 0;
}
.table-data-editor-wrap {
  flex-shrink: 0;
}
/* 表「数据」等 tabs 占满 work 剩余高度，结果表才能贴底 */
.page-card--fill .engine-work > :deep(.el-tabs) {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.page-card--fill .engine-work > :deep(.el-tabs) > .el-tabs__header {
  flex-shrink: 0;
}
.page-card--fill .engine-work > :deep(.el-tabs) > .el-tabs__content {
  flex: 1;
  min-height: 0;
  overflow: auto;
}
.page-card--fill .engine-work > :deep(.el-tabs) > .el-tabs__content > .el-tab-pane {
  height: 100%;
  overflow: auto;
}
/* SQL 表数据面板自己管高度，不要再套一层滚动 */
.page-card--fill .engine-work > :deep(.el-tabs) > .el-tabs__content > .el-tab-pane:has(.table-data-panel) {
  overflow: hidden;
}
.table-data-hint {
  color: #909399;
  font-size: 12px;
}
.table-data-error {
  margin-bottom: 8px;
  color: #f56c6c;
  font-size: 13px;
  white-space: pre-wrap;
  word-break: break-all;
}
.stmt-result-empty {
  padding: 10px 12px;
  color: #909399;
  font-size: 13px;
}
.stmt-result-meta {
  color: #909399;
  font-size: 12px;
}
.stmt-result-error {
  margin: 0;
  padding: 10px;
  color: #f56c6c;
  font-size: 13px;
  white-space: pre-wrap;
  word-break: break-word;
}
.cell-detail-box {
  margin: 0;
  max-height: 60vh;
  overflow: auto;
  padding: 12px;
  background: #1e1e1e;
  color: #d4d4d4;
  border-radius: 6px;
  font-size: 13px;
  line-height: 1.5;
  white-space: pre-wrap;
  word-break: break-word;
}
.query-editor-wrap,
.table-data-editor-wrap {
  position: relative;
}
.query-editor-wrap {
  min-height: 180px;
  flex-shrink: 0;
}
.table-data-editor-wrap {
  min-height: 100px;
}
.query-editor-wrap::after,
.table-data-editor-wrap::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 6px;
  cursor: ns-resize;
}
.query-editor-wrap :deep(.cm-editor),
.table-data-editor-wrap :deep(.cm-editor) {
  height: 100%;
}
.query-editor-wrap :deep(.cm-scroller),
.table-data-editor-wrap :deep(.cm-scroller) {
  overflow: auto;
}
.sql-editor-wrap :deep(.cm-activeLine),
.sql-editor-wrap :deep(.cm-activeLineGutter) {
  background: transparent !important;
}
.sql-editor-wrap :deep(.cm-selectionLayer),
.sql-editor-wrap :deep(.cm-selectionBackground),
.query-editor-wrap :deep(.cm-selectionLayer),
.query-editor-wrap :deep(.cm-selectionBackground) {
  background: transparent !important;
  opacity: 0 !important;
}
.sql-editor-wrap :deep(.cm-content ::selection),
.query-editor-wrap :deep(.cm-content ::selection) {
  background: rgba(64, 158, 255, 0.55) !important;
}
.sql-editor-wrap :deep(.cm-selectionMatch),
.query-editor-wrap :deep(.cm-selectionMatch) {
  background: rgba(64, 158, 255, 0.22) !important;
}
.index-cols {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 2px 0;
}
.index-cols-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-height: 4px;
}
.index-col-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 28px;
  background: #fff;
}
.index-col-name {
  flex: 1;
  min-width: 0;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.drag-handle {
  cursor: grab;
  color: #909399;
  font-size: 16px;
}
.drag-handle:active {
  cursor: grabbing;
}
:deep(.drag-ghost) {
  opacity: 0.6;
  background: #ecf5ff !important;
}
.mview-pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.45;
  max-height: 280px;
  overflow: auto;
}
.doris-table-props {
  margin-bottom: 12px;
  padding: 10px 12px;
  border: 1px solid #ebeef5;
  border-radius: 6px;
  background: #fafafa;
}
.mview-create-form {
  max-width: 920px;
}
.exec-progress {
  margin-top: 12px;
  padding: 10px 12px;
  border: 1px solid #ebeef5;
  border-radius: 6px;
  background: #fafafa;
}
.exec-progress-head {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
  font-size: 13px;
  color: #303133;
}
.exec-progress-time {
  margin-left: auto;
  color: #909399;
}
.exec-progress-tip {
  margin-top: 6px;
  font-size: 12px;
  color: #e6a23c;
}
.exec-step {
  display: flex;
  align-items: flex-start;
  flex-wrap: wrap;
  gap: 6px;
  margin-top: 6px;
  font-size: 12px;
}
.exec-step-icon {
  flex: none;
  width: 14px;
  margin-top: 2px;
  text-align: center;
}
.exec-step-pending {
  color: #c0c4cc;
}
.exec-step-text {
  flex: 1;
  min-width: 0;
  word-break: break-all;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  color: #606266;
}
.exec-step-ms {
  flex: none;
  color: #909399;
}
.exec-step-error {
  flex-basis: 100%;
  padding-left: 20px;
  color: #f56c6c;
  word-break: break-all;
}
.ch-engine-help {
  margin: -2px 0 6px;
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
}
.mongo-keys {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.mongo-key-row {
  display: flex;
  gap: 8px;
  align-items: center;
}
.mongo-key-row > .el-input {
  flex: 1;
}
.mview-create-form :deep(.el-form-item) {
  margin-bottom: 14px;
}
.mview-props-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 8px;
  width: fit-content;
}
.mview-prop-item {
  display: grid;
  grid-template-columns: 280px 260px;
  align-items: center;
  gap: 12px;
}
.mview-prop-item > span {
  color: #606266;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  white-space: nowrap;
}
.mview-prop-item > :not(span) {
  width: 260px !important;
}
.mview-custom-props {
  margin-top: 0;
  margin-bottom: 8px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  width: fit-content;
}
.mview-custom-add {
  display: flex;
  align-items: center;
  min-height: 24px;
}
.mview-custom-prop-row {
  display: grid;
  grid-template-columns: 280px 260px auto;
  justify-content: start;
  gap: 12px;
  align-items: center;
}
.mview-custom-prop-row > :not(button) {
  width: 100%;
}
.kafka-extra-configs {
  margin-top: 10px;
}
.kafka-data-cell {
  display: block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* 整格可双击：空白处也能点到 */
.kafka-data-table :deep(.is-dblclick-cell) {
  cursor: pointer;
}
.kafka-data-table :deep(.is-dblclick-cell .cell) {
  height: 100%;
}
.kafka-data-cell-pre {
  margin: 0;
  max-height: 70vh;
  overflow: auto;
  padding: 12px;
  border: 1px solid #303133;
  border-radius: 6px;
  background: #1e1e1e;
  color: #d4d4d4;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 13px;
  line-height: 1.5;
}
.kafka-config-option {
  line-height: 1.35;
  padding: 4px 0;
  white-space: normal;
}
.kafka-config-option-name {
  font-size: 13px;
  color: #303133;
}
.kafka-config-option-desc {
  margin-top: 2px;
  font-size: 12px;
  color: #909399;
}
.kafka-config-selected-desc {
  margin-top: 6px;
  max-width: 720px;
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
}
</style>

<style>
.kafka-config-select-dropdown {
  min-width: 420px !important;
  max-width: 560px;
}
.kafka-config-select-dropdown .el-select-dropdown__item {
  height: auto;
  min-height: 34px;
  padding-top: 6px;
  padding-bottom: 6px;
  line-height: 1.35;
}
</style>
