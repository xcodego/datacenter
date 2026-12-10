<template>
  <div class="page-card">
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px;gap:12px;flex-wrap:wrap">
      <div>
        <h3 style="margin:0">SINK 管理</h3>
        <div style="color:#909399;font-size:12px;margin-top:4px">
          Kafka topic → jsonsql 投射到 sink.output.&lt;name&gt; → 多下游消费写入（可中途增删）
        </div>
      </div>
      <div style="display:flex;gap:8px;flex-wrap:wrap;align-items:center">
        <el-input
          v-model="nameQuery"
          clearable
          size="default"
          style="width:220px"
          placeholder="按名称模糊搜索"
        />
        <el-button type="primary" @click="openCreate">创建 SINK</el-button>
        <el-button
          :disabled="!isAdmin || !selectedRows.length"
          :loading="exporting"
          @click="openExport"
        >导出{{ selectedRows.length ? ` (${selectedRows.length})` : '' }}</el-button>
        <el-button :disabled="!isAdmin" @click="openImport">导入</el-button>
        <el-button :loading="loading" @click="load">刷新</el-button>
        <el-button plain @click="helpVisible = true">帮助</el-button>
      </div>
    </div>
    <HelpDrawer v-model="helpVisible" title="SINK 管理帮助" :sections="sinkHelpSections" />

    <el-table
      :data="filteredItems"
      border
      stripe
      size="small"
      v-loading="loading"
      empty-text="暂无 SINK 任务"
      row-key="name"
      @selection-change="onListSelectionChange"
    >
      <el-table-column type="selection" width="42" reserve-selection />
      <el-table-column prop="name" label="Name" min-width="120" show-overflow-tooltip />
      <el-table-column label="Source" min-width="180" show-overflow-tooltip>
        <template #default="{ row }">{{ row.source }}.{{ row.topic }}</template>
      </el-table-column>
      <el-table-column label="Output" min-width="160" show-overflow-tooltip>
        <template #default="{ row }">{{ row.output_topic }}</template>
      </el-table-column>
      <el-table-column label="下游" min-width="220" show-overflow-tooltip>
        <template #default="{ row }">
          <span v-if="!(row.downstreams || []).length" style="color:#909399">无</span>
          <span v-else class="down-names">
            <el-tag
              v-for="d in row.downstreams"
              :key="d.name"
              size="small"
              effect="plain"
              :title="formatDownstream(d)"
            >{{ d.name }}</el-tag>
          </span>
        </template>
      </el-table-column>
      <el-table-column prop="unique_id" label="Unique ID" min-width="100" show-overflow-tooltip />
      <el-table-column prop="offset" label="Offset" width="100" show-overflow-tooltip />
      <el-table-column label="Partitions" width="90">
        <template #default="{ row }">{{ row.topic_partitions || '-' }}</template>
      </el-table-column>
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
      <el-table-column label="操作" width="330" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openView(row)">查看</el-button>
          <el-button
            link
            type="primary"
            :disabled="!isAdmin || acting === row.name"
            @click="openEditSQL(row)"
          >更新 SQL</el-button>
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
      v-model="viewVisible"
      :title="viewRow ? `查看 SINK：${viewRow.name}` : '查看 SINK'"
      width="1100px"
      destroy-on-close
    >
      <template v-if="viewRow">
        <el-descriptions :column="2" border size="small" class="view-desc">
          <el-descriptions-item label="任务名">{{ viewRow.name }}</el-descriptions-item>
          <el-descriptions-item label="Status">
            <el-tag size="small" :type="viewRow.status === 'running' ? 'success' : 'info'">{{ viewRow.status }}</el-tag>
            <el-tag size="small" :type="viewRow.active ? 'success' : 'info'" style="margin-left:6px">
              {{ viewRow.active ? 'active' : 'inactive' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="Source" :span="2">
            {{ viewRow.source }}.{{ viewRow.topic }}
          </el-descriptions-item>
          <el-descriptions-item label="Output Topic" :span="2">{{ viewRow.output_topic }}</el-descriptions-item>
          <el-descriptions-item label="Consumer" :span="2">{{ viewRow.consumer }}</el-descriptions-item>
          <el-descriptions-item label="Offset">{{ viewRow.offset || '-' }}</el-descriptions-item>
          <el-descriptions-item label="Unique ID">{{ viewRow.unique_id || '-' }}</el-descriptions-item>
          <el-descriptions-item label="batch_size">{{ viewRow.batch_size ?? '-' }}（投射+全部下游）</el-descriptions-item>
          <el-descriptions-item label="batch_ms">{{ viewRow.batch_ms ?? '-' }}（投射+全部下游）</el-descriptions-item>
          <el-descriptions-item label="分区数">{{ viewRow.topic_partitions || '-' }}</el-descriptions-item>
          <el-descriptions-item label="副本数">{{ viewRow.topic_replication || '-' }}</el-descriptions-item>
          <el-descriptions-item label="保留时间">{{ viewRow.retention_ms || '-' }}</el-descriptions-item>
          <el-descriptions-item label="保留 Bytes">{{ viewRow.retention_bytes || '-' }}</el-descriptions-item>
        </el-descriptions>

        <div class="view-section-head">
          <div class="view-sql-label" style="margin:0">下游（消费 {{ viewRow.output_topic }}）</div>
          <el-button
            size="small"
            type="primary"
            :disabled="!isAdmin"
            @click="openAddDownstream(viewRow)"
          >新增下游</el-button>
        </div>
        <el-table
          :data="viewRow.downstreams || []"
          border
          stripe
          size="small"
          empty-text="暂无下游"
          style="margin-bottom:14px"
        >
          <el-table-column prop="name" label="Name" min-width="100" show-overflow-tooltip />
          <el-table-column label="Destination" min-width="160" show-overflow-tooltip>
            <template #default="{ row }">{{ formatDownstream(row) }}</template>
          </el-table-column>
          <el-table-column prop="offset" label="Offset" width="90" show-overflow-tooltip />
          <el-table-column prop="key" label="Key" min-width="100" show-overflow-tooltip />
          <el-table-column label="Delete" width="70">
            <template #default="{ row }">
              <el-tag size="small" :type="row.enable_delete ? 'danger' : 'info'">
                {{ row.enable_delete ? 'on' : 'off' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="status" label="Status" width="90">
            <template #default="{ row }">
              <el-tag size="small" :type="row.status === 'running' ? 'success' : 'info'">{{ row.status }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="Active" width="80">
            <template #default="{ row }">
              <el-tag size="small" :type="row.active ? 'success' : 'info'">{{ row.active ? 'yes' : 'no' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="220" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" @click="openViewDownstream(row)">查看</el-button>
              <el-button
                v-if="row.status === 'running'"
                link
                type="warning"
                :disabled="!isAdmin || acting === viewRow!.name"
                @click="pauseDownstream(viewRow!, row)"
              >暂停</el-button>
              <el-button
                v-else
                link
                type="success"
                :disabled="!isAdmin || acting === viewRow!.name"
                @click="resumeDownstream(viewRow!, row)"
              >恢复</el-button>
              <el-button
                link
                type="danger"
                :disabled="!isAdmin || acting === viewRow!.name"
                @click="dropDownstream(viewRow!, row)"
              >删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <div class="view-sql-label">映射 SQL</div>
        <div
          class="sql-editor-wrap sql-editor-resizable"
          :style="{ height: viewSQLEditorHeight + 'px' }"
          @mousedown="onViewSQLEditorMouseDown"
        >
          <Codemirror
            :model-value="viewRow.sql || ''"
            :extensions="sqlViewExtensions"
            :style="{ height: '100%' }"
          />
        </div>
      </template>
      <template #footer>
        <el-button @click="copyViewSQL" :disabled="!viewRow?.sql">复制 SQL</el-button>
        <el-button type="primary" @click="viewVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="viewDownVisible"
      :title="viewDownRow && viewRow ? `查看下游：${viewRow.name} / ${viewDownRow.name}` : '查看下游'"
      width="720px"
      destroy-on-close
      append-to-body
    >
      <template v-if="viewDownRow">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="下游名">{{ viewDownRow.name }}</el-descriptions-item>
          <el-descriptions-item label="Status">
            <el-tag size="small" :type="viewDownRow.status === 'running' ? 'success' : 'info'">{{ viewDownRow.status }}</el-tag>
            <el-tag size="small" :type="viewDownRow.active ? 'success' : 'info'" style="margin-left:6px">
              {{ viewDownRow.active ? 'active' : 'inactive' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item v-if="viewRow" label="消费 Topic" :span="2">{{ viewRow.output_topic }}</el-descriptions-item>
          <el-descriptions-item label="Destination" :span="2">
            {{ viewDownRow.destination }}{{ viewDownRow.table ? '.' + viewDownRow.table : '' }}
          </el-descriptions-item>
          <el-descriptions-item label="类型" :span="2">{{ viewDownDstType || '-' }}</el-descriptions-item>
          <el-descriptions-item label="Consumer" :span="2">{{ viewDownRow.consumer || '-' }}</el-descriptions-item>
          <el-descriptions-item label="Offset">{{ viewDownRow.offset || '-' }}</el-descriptions-item>
          <el-descriptions-item label="Key">{{ viewDownRow.key || '-' }}</el-descriptions-item>
          <el-descriptions-item
            v-if="viewDownDstType === 'redis' || viewDownDstType === 'redis_cluster'"
            label="Key 类型"
          >{{ viewDownRow.key_type || 'string' }}</el-descriptions-item>
          <el-descriptions-item
            v-if="(viewDownDstType === 'redis' || viewDownDstType === 'redis_cluster') && viewDownRow.key_type === 'zset'"
            label="ZSet 模式"
          >{{ viewDownRow.zset_mode === 'nx' ? '不存在才设置 (NX)' : '更新 score' }}</el-descriptions-item>
          <el-descriptions-item
            v-if="(viewDownDstType === 'redis' || viewDownDstType === 'redis_cluster') && viewDownRow.key_type === 'list'"
            label="List 模式"
          >{{ viewDownRow.list_mode === 'lpush' ? 'LPush' : 'RPush' }}</el-descriptions-item>
          <el-descriptions-item label="Enable Delete">
            <el-tag size="small" :type="viewDownRow.enable_delete ? 'danger' : 'info'">
              {{ viewDownRow.enable_delete ? 'on' : 'off' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="批次">
            {{ viewRow ? `${viewRow.batch_size ?? '-'} / ${viewRow.batch_ms ?? '-'} ms` : '-' }}
          </el-descriptions-item>
          <template v-if="viewDownDstType === 'kafka'">
            <el-descriptions-item label="分区数">{{ viewDownRow.topic_partitions || '-' }}</el-descriptions-item>
            <el-descriptions-item label="副本数">{{ viewDownRow.topic_replication || '-' }}</el-descriptions-item>
            <el-descriptions-item label="保留时间">{{ viewDownRow.retention_ms || '-' }}</el-descriptions-item>
            <el-descriptions-item label="保留 Bytes">{{ viewDownRow.retention_bytes || '-' }}</el-descriptions-item>
          </template>
        </el-descriptions>
      </template>
      <template #footer>
        <el-button type="primary" @click="viewDownVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="editSQLVisible"
      :title="editSQLForm.name ? `更新 SQL：${editSQLForm.name}` : '更新 SQL'"
      width="760px"
      destroy-on-close
      :close-on-click-modal="false"
      :close-on-press-escape="false"
    >
      <el-alert
        type="info"
        :closable="false"
        style="margin-bottom:12px"
        title="与下游变更共用管理锁：短暂停投射+下游 worker → 写新 SQL → 恢复原 running 的投射/下游。本已暂停的投射保持暂停。"
      />
      <el-form label-width="120px" size="small">
        <el-form-item label="映射 SQL" required>
          <div
            class="sql-editor-wrap sql-editor-resizable"
            :style="{ height: editSQLEditorHeight + 'px' }"
            @mousedown="onEditSQLEditorMouseDown"
          >
            <Codemirror
              v-model="editSQLForm.sql"
              :extensions="sqlExtensions"
              :style="{ height: '100%' }"
            />
          </div>
        </el-form-item>
        <el-form-item label="Unique ID" required>
          <el-input
            v-model="editSQLForm.unique_id"
            placeholder="业务主键列，用于批内更新去重与删除定位，如 id 或多列 a,b"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editSQLVisible = false">取消</el-button>
        <el-button type="primary" :loading="editSQLSaving" :disabled="!isAdmin" @click="saveEditSQL">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="createVisible"
      title="创建 SINK"
      width="860px"
      destroy-on-close
      :close-on-click-modal="false"
      :close-on-press-escape="false"
    >
      <el-form label-width="120px" size="small">
        <el-form-item label="任务名" required>
          <el-input v-model="form.name" placeholder="orders_sink" />
        </el-form-item>
        <el-form-item label="源 Kafka" required>
          <el-select v-model="form.src_engine" filterable style="width:100%" placeholder="kafka engine" @change="onSrcEngineChange">
            <el-option v-for="e in kafkaEngines" :key="e.name" :label="`${e.name} (${e.type})`" :value="e.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="源 Topic" required>
          <div class="src-topic-row">
            <el-select
              v-model="form.src_topic"
              filterable
              allow-create
              default-first-option
              :disabled="!form.src_engine"
              class="src-topic"
              placeholder="sink 输入 topic"
              @focus="loadTopics(form.src_engine)"
            >
              <el-option v-for="t in topicOptions(form.src_engine)" :key="t" :label="t" :value="t" />
            </el-select>
            <div class="offset-box">
              <span class="offset-label">初始 Offset</span>
              <el-input v-model="form.offset" clearable class="offset-input" placeholder="数字" />
              <el-radio-group :model-value="offsetPreset" size="small" @update:model-value="setOffsetPreset">
                <el-radio-button value="earliest">earliest</el-radio-button>
                <el-radio-button value="latest">latest</el-radio-button>
              </el-radio-group>
            </div>
          </div>
        </el-form-item>
        <el-form-item label="投射 Topic">
          <el-input :model-value="previewOutputTopic" disabled placeholder="sink.output.<name>" />
        </el-form-item>
        <el-form-item label="分区 / 副本" required>
          <div class="topic-params-row">
            <div class="topic-param">
              <span class="topic-param-label">分区数</span>
              <el-input-number v-model="form.topic_partitions" :min="1" :max="1024" controls-position="right" class="topic-param-num" />
            </div>
            <div class="topic-param">
              <span class="topic-param-label">副本数</span>
              <el-input-number v-model="form.topic_replication" :min="1" :max="16" controls-position="right" class="topic-param-num" />
            </div>
          </div>
        </el-form-item>
        <el-form-item label="保留策略">
          <div class="topic-params-row">
            <div class="topic-param">
              <span class="topic-param-label">保留时间</span>
              <el-select
                v-model="form.retention_ms"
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
                v-model="form.retention_bytes"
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
        <el-form-item label="映射 SQL" required>
          <div
            class="sql-editor-wrap sql-editor-resizable"
            :style="{ height: sqlEditorHeight + 'px' }"
            @mousedown="onSqlEditorMouseDown"
          >
            <Codemirror
              v-model="form.sql"
              :extensions="sqlExtensions"
              :style="{ height: '100%' }"
            />
          </div>
        </el-form-item>
        <el-form-item label="Unique ID" required>
          <el-input
            v-model="form.unique_id"
            placeholder="业务主键列，用于批内更新去重与删除定位，如 id 或多列 a,b"
          />
        </el-form-item>
        <el-form-item label="批次">
          <div class="batch-row">
            <div class="batch-item">
              <span class="batch-label">batch_size</span>
              <el-input-number v-model="form.batch_size" :min="1" :max="100000" controls-position="right" class="batch-num" />
            </div>
            <div class="batch-item">
              <span class="batch-label">batch_ms</span>
              <el-input-number v-model="form.batch_ms" :min="1" :max="60000" controls-position="right" class="batch-num" />
            </div>
          </div>
        </el-form-item>

        <div class="view-section-head" style="margin-top:4px">
          <div class="view-sql-label" style="margin:0">下游（可选）</div>
          <el-button size="small" type="primary" :disabled="!isAdmin" @click="openAddCreateDownstream">新增下游</el-button>
        </div>
        <el-table
          :data="createDowns"
          border
          stripe
          size="small"
          empty-text="暂无下游"
          style="margin-bottom:12px"
        >
          <el-table-column prop="name" label="Name" min-width="100" show-overflow-tooltip />
          <el-table-column label="Destination" min-width="180" show-overflow-tooltip>
            <template #default="{ row }">{{ formatDownstream(row) }}</template>
          </el-table-column>
          <el-table-column prop="offset" label="Offset" width="90" show-overflow-tooltip />
          <el-table-column prop="key_template" label="Key" min-width="100" show-overflow-tooltip />
          <el-table-column label="Delete" width="70">
            <template #default="{ row }">
              <el-tag size="small" :type="row.enable_delete ? 'danger' : 'info'">
                {{ row.enable_delete ? 'on' : 'off' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="80" fixed="right">
            <template #default="{ $index }">
              <el-button link type="danger" @click="createDowns.splice($index, 1)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>

        <el-alert
          type="info"
          :closable="false"
          title="创建时投射结果写入 sink.output.<任务名>；可在上方添加初始下游（也可稍后在查看页再加）。batch_size/batch_ms 作用于投射与全部下游。消费组：投射 sink.<任务名>，下游 sink.<任务名>.<下游名>。SQL 首列必须是 _op（c/u/d），禁止 SELECT *。"
        />
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" :disabled="!isAdmin" @click="saveCreate">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="addDownVisible"
      :title="addDownForCreate ? '新增下游（创建中）' : (addDownSink ? `新增下游：${addDownSink}` : '新增下游')"
      width="760px"
      destroy-on-close
      append-to-body
      :close-on-click-modal="false"
      :close-on-press-escape="false"
    >
      <el-form label-width="120px" size="small">
        <el-form-item label="下游名" required>
          <el-input v-model="downForm.name" />
        </el-form-item>
        <el-form-item label="源头 Topic">
          <div class="src-topic-row">
            <el-input :model-value="addDownSourceTopic" disabled class="src-topic" placeholder="sink.output.<任务名>" />
            <div class="offset-box">
              <span class="offset-label">选择位置</span>
              <el-input v-model="downForm.offset" clearable class="offset-input" placeholder="数字" />
              <el-radio-group :model-value="downOffsetPreset" size="small" @update:model-value="setDownOffsetPreset">
                <el-radio-button value="earliest">earliest</el-radio-button>
                <el-radio-button value="latest">latest</el-radio-button>
              </el-radio-group>
            </div>
          </div>
        </el-form-item>
        <el-form-item label="目标引擎" required>
          <el-select v-model="downForm.dst_engine" filterable style="width:100%" placeholder="下游引擎" @change="onDownDstEngineChange">
            <el-option v-for="e in dstEngines" :key="e.name" :label="`${e.name} (${e.type})`" :value="e.name" />
          </el-select>
        </el-form-item>
        <template v-if="downDstType === 'kafka'">
          <el-form-item label="目标 Topic" required>
            <el-input
              v-model="downForm.dst_table"
              :disabled="!downForm.dst_engine"
              placeholder="下游 topic（不存在则按下方参数创建）"
            />
          </el-form-item>
          <el-form-item label="分区 / 副本" required>
            <div class="topic-params-row">
              <div class="topic-param">
                <span class="topic-param-label">分区数</span>
                <el-input-number v-model="downForm.topic_partitions" :min="1" :max="1024" controls-position="right" class="topic-param-num" />
              </div>
              <div class="topic-param">
                <span class="topic-param-label">副本数</span>
                <el-input-number v-model="downForm.topic_replication" :min="1" :max="16" controls-position="right" class="topic-param-num" />
              </div>
            </div>
          </el-form-item>
          <el-form-item label="保留策略">
            <div class="topic-params-row">
              <div class="topic-param">
                <span class="topic-param-label">保留时间</span>
                <el-select
                  v-model="downForm.retention_ms"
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
                  v-model="downForm.retention_bytes"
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
        </template>
        <el-form-item v-else-if="downDstNeedsTable" :label="downDstTableLabel" required>
          <el-select
            v-model="downForm.dst_table"
            filterable
            allow-create
            default-first-option
            :disabled="!downForm.dst_engine"
            style="width:100%"
            :placeholder="downDstTablePlaceholder"
            @focus="loadDownDstObjects"
          >
            <el-option v-for="t in downDstObjectOptions" :key="t" :label="t" :value="t" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="downDstKeyAllowed" label="Key 模板" :required="downDstKeyRequired">
          <div v-if="downDstKeyRequired" style="display:flex;gap:8px;width:100%">
            <el-input v-model="downForm.key_template" :placeholder="downDstKeyPlaceholder" style="flex:1" />
            <el-select v-model="downForm.key_type" style="width:120px" placeholder="Key 类型" @change="onDownKeyTypeChange">
              <el-option label="string" value="string" />
              <el-option label="hash" value="hash" />
              <el-option label="zset" value="zset" />
              <el-option label="list" value="list" />
              <el-option label="set" value="set" />
            </el-select>
          </div>
          <el-input v-else v-model="downForm.key_template" :placeholder="downDstKeyPlaceholder" />
        </el-form-item>
        <el-form-item v-if="downDstKeyRequired && downForm.key_type === 'zset'" label="ZSet 模式">
          <el-select v-model="downForm.zset_mode" style="width:100%">
            <el-option label="更新 score（存在更新，不存在添加）" value="update" />
            <el-option label="不存在才设置（存在则忽略 / NX）" value="nx" />
          </el-select>
          <div style="font-size:12px;color:#909399;line-height:1.4;margin-top:4px">
            输出列必须包含 member、score；写入前会按 Key 合并。
          </div>
        </el-form-item>
        <el-form-item v-if="downDstKeyRequired && downForm.key_type === 'list'" label="List 模式">
          <el-select v-model="downForm.list_mode" style="width:100%">
            <el-option label="RPush（尾部追加）" value="rpush" />
            <el-option label="LPush（头部插入）" value="lpush" />
          </el-select>
        </el-form-item>
        <el-form-item label="Enable Delete">
          <el-switch
            v-model="downForm.enable_delete"
            :disabled="downRedisListNoDelete"
            active-text="on"
            inactive-text="off"
          />
          <span v-if="downRedisListNoDelete" style="font-size:12px;color:#909399;margin-left:8px">
            Redis list 不支持删除模式
          </span>
        </el-form-item>
        <el-alert
          type="info"
          :closable="false"
          :title="downCreateHint"
        />
      </el-form>
      <template #footer>
        <el-button @click="addDownVisible = false">取消</el-button>
        <el-button type="primary" :loading="downSaving" :disabled="!isAdmin" @click="saveAddDownstream">添加</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="exportVisible" title="导出 SINK" width="760px" destroy-on-close>
      <el-alert
        type="info"
        :closable="false"
        style="margin-bottom:12px"
        :title="`已导出 ${exportCount} 条（列表勾选）；仅任务定义（含下游）。`"
      />
      <el-input v-model="exportText" type="textarea" :rows="16" readonly placeholder="导出文本" />
      <template #footer>
        <el-button @click="exportVisible = false">关闭</el-button>
        <el-button @click="copyExportText">复制</el-button>
        <el-button type="primary" @click="downloadExportText">下载到文件</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="importVisible" title="导入 SINK" width="720px" destroy-on-close>
      <div style="display:flex;gap:8px;margin-bottom:12px;flex-wrap:wrap;align-items:center">
        <el-button @click="triggerImportFile">选择文件</el-button>
        <input
          ref="importInput"
          type="file"
          accept="application/json,.json,text/plain"
          style="display:none"
          @change="onImportFile"
        />
        <el-checkbox v-model="importOverwrite">覆盖同名任务</el-checkbox>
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
import { Codemirror } from 'vue-codemirror'
import HelpDrawer from '@/components/HelpDrawer.vue'
import { sinkHelpSections } from './help/pageHelps'

const helpVisible = ref(false)
import { sql as sqlLang, MySQL } from '@codemirror/lang-sql'
import { oneDark } from '@codemirror/theme-one-dark'
import { EditorView, placeholder as cmPlaceholder } from '@codemirror/view'
import { ws } from '@/ws'
import { useEngines } from '@/stores/engines'

const sqlExtensions = [
  sqlLang({ dialect: MySQL }),
  oneDark,
  EditorView.lineWrapping,
  cmPlaceholder('SELECT o AS _op, a.id AS id, a.name AS name'),
]
const sqlViewExtensions = [
  sqlLang({ dialect: MySQL }),
  oneDark,
  EditorView.lineWrapping,
  EditorView.editable.of(false),
]
const sqlEditorHeight = ref(160)
const viewSQLEditorHeight = ref(200)
const editSQLEditorHeight = ref(200)

function bindSQLEditorResize(e: MouseEvent, heightRef: { value: number }) {
  const el = e.currentTarget as HTMLElement
  const rect = el.getBoundingClientRect()
  if (rect.bottom - e.clientY > 6) return
  e.preventDefault()
  const startY = e.clientY
  const startH = heightRef.value
  const onMove = (ev: MouseEvent) => {
    const next = startH + (ev.clientY - startY)
    heightRef.value = Math.min(560, Math.max(120, next))
  }
  const onUp = () => {
    window.removeEventListener('mousemove', onMove)
    window.removeEventListener('mouseup', onUp)
    document.body.style.cursor = ''
    document.body.style.userSelect = ''
  }
  document.body.style.cursor = 'ns-resize'
  document.body.style.userSelect = 'none'
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseup', onUp)
}

function onSqlEditorMouseDown(e: MouseEvent) {
  bindSQLEditorResize(e, sqlEditorHeight)
}

function onViewSQLEditorMouseDown(e: MouseEvent) {
  bindSQLEditorResize(e, viewSQLEditorHeight)
}

function onEditSQLEditorMouseDown(e: MouseEvent) {
  bindSQLEditorResize(e, editSQLEditorHeight)
}

function sqlHeightFromText(sql: string) {
  return Math.max(160, Math.min(420, Math.max(1, (sql || '').split('\n').length) * 22 + 24))
}

type DownstreamItem = {
  name: string
  destination: string
  table: string
  status: string
  active: boolean
  consumer: string
  offset: string
  key: string
  key_type?: string
  zset_mode?: string
  list_mode?: string
  enable_delete: boolean
  topic_partitions?: number
  topic_replication?: number
  retention_ms?: string
  retention_bytes?: string
}

type SinkItem = {
  name: string
  source: string
  topic: string
  output_topic: string
  status: string
  active: boolean
  consumer: string
  offset: string
  batch_size: number
  batch_ms: number
  topic_partitions?: number
  topic_replication?: number
  retention_ms?: string
  retention_bytes?: string
  sql: string
  unique_id: string
  downstreams: DownstreamItem[]
}

const DST_TYPES = new Set([
  'mysql', 'tidb', 'doris', 'clickhouse', 'risingwave',
  'mongo', 'mongo_shared', 'elasticsearch',
  'redis', 'redis_cluster', 'kafka', 'rabbitmq',
])

const retentionMSOptions = ['1h', '12h', '1d', '3d', '7d', '14d', '30d', '90d', '不限']
const retentionBytesOptions = ['不限', '1gb', '5gb', '10gb', '50gb', '100gb', '500gb', '1tb']

const engines = useEngines()
const loading = ref(false)
const saving = ref(false)
const exporting = ref(false)
const importing = ref(false)
const acting = ref('')
const items = ref<SinkItem[]>([])
const nameQuery = ref('')
const filteredItems = computed(() => {
  const q = nameQuery.value.trim().toLowerCase()
  if (!q) return items.value
  return items.value.filter((row) => String(row.name || '').toLowerCase().includes(q))
})
const topicsByEngine = reactive<Record<string, string[]>>({})
const downDstObjects = ref<string[]>([])
const importInput = ref<HTMLInputElement | null>(null)

const exportVisible = ref(false)
const exportText = ref('')
const exportCount = ref(0)
const selectedRows = ref<SinkItem[]>([])
const importVisible = ref(false)
const importText = ref('')
const importOverwrite = ref(false)
const createVisible = ref(false)
const viewVisible = ref(false)
const viewRow = ref<SinkItem | null>(null)
const viewDownVisible = ref(false)
const viewDownRow = ref<DownstreamItem | null>(null)
const viewDownDstType = computed(() => {
  const name = viewDownRow.value?.destination
  if (!name) return ''
  return engines.state.list.find((e) => e.name === name)?.type || ''
})
const editSQLVisible = ref(false)
const editSQLSaving = ref(false)
const editSQLForm = reactive({
  name: '',
  sql: '',
  unique_id: '',
})

const addDownVisible = ref(false)
const addDownSink = ref('')
const addDownForCreate = ref(false)
const downSaving = ref(false)

const form = reactive({
  name: '',
  src_engine: '',
  src_topic: '',
  sql: '',
  unique_id: '',
  offset: 'earliest',
  batch_size: 5000,
  batch_ms: 1000,
  topic_partitions: 1,
  topic_replication: 1,
  retention_ms: '7d',
  retention_bytes: '10gb',
})

type CreateDownDraft = {
  name: string
  dst_engine: string
  dst_table: string
  offset: string
  key_template: string
  key_type?: string
  zset_mode?: string
  list_mode?: string
  enable_delete: boolean
  topic_partitions?: number
  topic_replication?: number
  retention_ms?: string
  retention_bytes?: string
}

const createDowns = ref<CreateDownDraft[]>([])

const downForm = reactive({
  name: '',
  dst_engine: '',
  dst_table: '',
  offset: 'earliest',
  key_template: '',
  key_type: 'string',
  zset_mode: 'update',
  list_mode: 'rpush',
  enable_delete: false,
  topic_partitions: 1,
  topic_replication: 1,
  retention_ms: '7d',
  retention_bytes: '10gb',
})

const isAdmin = computed(() => ws.getAuth()?.role === 'admin')
const kafkaEngines = computed(() => engines.state.list.filter((e) => e.type === 'kafka'))
const dstEngines = computed(() => engines.state.list.filter((e) => DST_TYPES.has(e.type)))
const previewOutputTopic = computed(() => {
  const n = form.name.trim().toLowerCase()
  return n ? `sink.output.${n}` : 'sink.output.<name>'
})

/** 下游消费的源头：SINK 投射 topic。 */
const addDownSourceTopic = computed(() => {
  if (addDownForCreate.value) {
    const n = form.name.trim().toLowerCase()
    return n ? `sink.output.${n}` : ''
  }
  const fromView = String(viewRow.value?.output_topic || '').trim()
  if (fromView) return fromView
  const n = addDownSink.value.trim().toLowerCase()
  return n ? `sink.output.${n}` : ''
})

const downDstType = computed(() => {
  const eng = engines.state.list.find((e) => e.name === downForm.dst_engine)
  return eng?.type || ''
})
const downDstNeedsTable = computed(() => downDstType.value !== 'redis' && downDstType.value !== 'redis_cluster')
const downDstKeyAllowed = computed(() =>
  ['kafka', 'redis', 'redis_cluster', 'rabbitmq'].includes(downDstType.value),
)
const downDstKeyRequired = computed(() =>
  downDstType.value === 'redis' || downDstType.value === 'redis_cluster',
)
// Redis list 不支持删除模式（Enable Delete 禁用）
const downRedisListNoDelete = computed(() => downDstKeyRequired.value && downForm.key_type === 'list')
const downDstKeyPlaceholder = computed(() => {
  switch (downDstType.value) {
    case 'redis':
    case 'redis_cluster':
      return '必填，如 {.id}'
    case 'rabbitmq':
      return '可选，作 routing_key；如 {.id}'
    case 'kafka':
      return '可选，不填则不写 key；如 {.id}'
    default:
      return '可选，如 {.id}'
  }
})
const downDstTableLabel = computed(() => {
  switch (downDstType.value) {
    case 'kafka':
      return '目标 Topic'
    case 'rabbitmq':
      return '目标 Exchange'
    case 'mongo':
    case 'mongo_shared':
      return '目标集合'
    case 'elasticsearch':
      return '目标索引'
    default:
      return '目标表'
  }
})
const downDstTablePlaceholder = computed(() => {
  switch (downDstType.value) {
    case 'kafka':
      return '下游 topic（不存在则按下方参数创建）'
    case 'rabbitmq':
      return 'exchange 名'
    case 'mongo':
    case 'mongo_shared':
      return 'collection 或 db.collection'
    case 'elasticsearch':
      return 'index 名'
    default:
      return '表名，可用 schema.table'
  }
})
const downDstObjectOptions = computed(() => downDstObjects.value)
const downCreateHint = computed(() => {
  if (downDstType.value === 'kafka') {
    return '消费组固定为 sink.<任务名>.<下游名>；批次沿用 SINK 的 batch_size/batch_ms；下游 topic 已存在则跳过创建。'
  }
  if (downDstType.value === 'rabbitmq') {
    return '消费组固定为 sink.<任务名>.<下游名>；批次沿用 SINK 的 batch_size/batch_ms；消息发到目标 Exchange，Key 模板作 routing_key。'
  }
  return '消费组固定为 sink.<任务名>.<下游名>；批次沿用 SINK 的 batch_size/batch_ms；从投射 topic 消费后写入下游。'
})
const offsetPreset = computed(() => {
  const v = String(form.offset || '').trim().toLowerCase()
  if (v === 'earliest' || v === 'latest') return v
  return ''
})
const downOffsetPreset = computed(() => {
  const v = String(downForm.offset || '').trim().toLowerCase()
  if (v === 'earliest' || v === 'latest') return v
  return ''
})

function setOffsetPreset(v: string | number | boolean | undefined) {
  const s = String(v || '').trim().toLowerCase()
  if (s === 'earliest' || s === 'latest') form.offset = s
}

function setDownOffsetPreset(v: string | number | boolean | undefined) {
  const s = String(v || '').trim().toLowerCase()
  if (s === 'earliest' || s === 'latest') downForm.offset = s
}

function formatDownstream(d: { name?: string; destination?: string; table?: string; dst_engine?: string; dst_table?: string }) {
  const dest = d.destination || d.dst_engine || ''
  const table = d.table || d.dst_table || ''
  const target = table ? `${dest}.${table}` : dest
  return d.name ? `${d.name}→${target}` : target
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

function objectKindFor(type: string) {
  switch (type) {
    case 'kafka':
      return 'topic'
    case 'rabbitmq':
      return 'exchange'
    case 'mongo':
    case 'mongo_shared':
      return 'collection'
    case 'elasticsearch':
      return 'index'
    default:
      return 'table'
  }
}

async function load() {
  loading.value = true
  try {
    const data = await ws.request('sink_list')
    items.value = data?.items || []
    if (viewRow.value) {
      const fresh = items.value.find((x) => x.name === viewRow.value?.name)
      if (fresh) {
        viewRow.value = fresh
        if (viewDownRow.value) {
          const fd = (fresh.downstreams || []).find((d) => d.name === viewDownRow.value?.name)
          viewDownRow.value = fd || null
          if (!fd) viewDownVisible.value = false
        }
      }
    }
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

async function loadDownDstObjects() {
  if (!downForm.dst_engine || !downDstNeedsTable.value || downDstType.value === 'kafka') {
    downDstObjects.value = []
    return
  }
  const kind = objectKindFor(downDstType.value)
  try {
    const path = kind === 'exchange' ? { kind: 'exchange' } : {}
    const data = await ws.request('browse', { engine: downForm.dst_engine, path })
    const nodes: any[] = data?.nodes || []
    downDstObjects.value = nodes
      .filter((n) => n.kind === kind)
      .map((n) => String(n.name || ''))
      .filter(Boolean)
      .sort()
  } catch {
    downDstObjects.value = []
  }
}

function onSrcEngineChange() {
  form.src_topic = ''
  if (form.src_engine) void loadTopics(form.src_engine)
}

function onDownKeyTypeChange() {
  if (downForm.key_type === 'list') downForm.enable_delete = false
}

function onDownDstEngineChange() {
  downForm.dst_table = ''
  downForm.key_template = ''
  downForm.key_type = 'string'
  downForm.zset_mode = 'update'
  downForm.list_mode = 'rpush'
  downDstObjects.value = []
  if (downForm.dst_engine && downDstNeedsTable.value && downDstType.value !== 'kafka') void loadDownDstObjects()
}

function resetForm() {
  const kafka = kafkaEngines.value[0]?.name || ''
  Object.assign(form, {
    name: '',
    src_engine: kafka,
    src_topic: '',
    sql: '',
    unique_id: '',
    offset: 'earliest',
    batch_size: 5000,
    batch_ms: 1000,
    topic_partitions: 1,
    topic_replication: 1,
    retention_ms: '7d',
    retention_bytes: '10gb',
  })
  if (kafka) void loadTopics(kafka)
}

function resetDownForm() {
  Object.assign(downForm, {
    name: '',
    dst_engine: '',
    dst_table: '',
    offset: 'earliest',
    key_template: '',
    key_type: 'string',
    zset_mode: 'update',
    list_mode: 'rpush',
    enable_delete: false,
    topic_partitions: 1,
    topic_replication: 1,
    retention_ms: '7d',
    retention_bytes: '10gb',
  })
  downDstObjects.value = []
}

function openCreate() {
  resetForm()
  createDowns.value = []
  createVisible.value = true
}

function openAddCreateDownstream() {
  addDownForCreate.value = true
  addDownSink.value = ''
  resetDownForm()
  addDownVisible.value = true
}

/** 校验当前 downForm，成功返回 payload；失败已弹 warning 并返回 null。 */
function buildDownstreamFromForm(existingNames: string[]): CreateDownDraft | null {
  if (!downForm.name.trim() || !downForm.dst_engine) {
    ElMessage.warning('请填写下游名与目标引擎')
    return null
  }
  const name = downForm.name.trim().toLowerCase()
  if (existingNames.some((n) => n.toLowerCase() === name)) {
    ElMessage.warning(`下游名已存在：${name}`)
    return null
  }
  if (downDstNeedsTable.value && !downForm.dst_table.trim()) {
    ElMessage.warning(`请填写${downDstTableLabel.value}`)
    return null
  }
  const offset = downForm.offset.trim() || 'earliest'
  if (!isValidOffsetSpec(offset)) {
    ElMessage.warning('初始 Offset 须为 earliest / latest 或非负整数')
    return null
  }
  if (downDstKeyRequired.value && !downForm.key_template.trim()) {
    ElMessage.warning('请填写 Key 模板')
    return null
  }
  if (!downDstKeyAllowed.value && downForm.key_template.trim()) {
    ElMessage.warning('当前目标类型不支持 Key 模板')
    return null
  }
  if (downDstType.value === 'kafka') {
    if (!isValidRetentionMS(downForm.retention_ms) || !isValidRetentionBytes(downForm.retention_bytes)) {
      ElMessage.warning('下游保留时间/Bytes 格式无效（如 3d、5gb、不限）')
      return null
    }
  }
  const payload: CreateDownDraft = {
    name,
    dst_engine: downForm.dst_engine,
    dst_table: downDstNeedsTable.value ? downForm.dst_table.trim() : '',
    offset,
    key_template: downForm.key_template.trim(),
    enable_delete: downRedisListNoDelete.value ? false : downForm.enable_delete,
  }
  if (downDstKeyRequired.value) {
    payload.key_type = downForm.key_type || 'string'
    if (payload.key_type === 'zset') {
      payload.zset_mode = downForm.zset_mode || 'update'
    } else if (payload.key_type === 'list') {
      payload.list_mode = downForm.list_mode || 'rpush'
    }
  }
  if (downDstType.value === 'kafka') {
    payload.topic_partitions = downForm.topic_partitions
    payload.topic_replication = downForm.topic_replication
    payload.retention_ms = downForm.retention_ms.trim()
    payload.retention_bytes = downForm.retention_bytes.trim()
  }
  return payload
}


function openView(row: SinkItem) {
  viewRow.value = row
  viewSQLEditorHeight.value = sqlHeightFromText(row.sql || '')
  viewVisible.value = true
}

function openViewDownstream(row: DownstreamItem) {
  viewDownRow.value = row
  viewDownVisible.value = true
}

const editSQLWasPaused = ref(false)

function openEditSQL(row: SinkItem) {
  Object.assign(editSQLForm, {
    name: row.name,
    sql: row.sql || '',
    unique_id: row.unique_id || '',
  })
  editSQLWasPaused.value = row.status !== 'running'
  editSQLEditorHeight.value = sqlHeightFromText(row.sql || '')
  viewVisible.value = false
  editSQLVisible.value = true
}

function openAddDownstream(row: SinkItem) {
  addDownForCreate.value = false
  addDownSink.value = row.name
  resetDownForm()
  addDownVisible.value = true
}

async function saveEditSQL() {
  if (!editSQLForm.name.trim()) {
    ElMessage.warning('任务名缺失')
    return
  }
  if (!editSQLForm.sql.trim() || !editSQLForm.unique_id.trim()) {
    ElMessage.warning('请填写映射 SQL 与 Unique ID')
    return
  }
  editSQLSaving.value = true
  acting.value = editSQLForm.name
  try {
    await ws.request('sink_update_sql', {
      payload: {
        name: editSQLForm.name.trim(),
        sql: editSQLForm.sql.trim(),
        unique_id: editSQLForm.unique_id.trim(),
      },
    })
    ElMessage.success(
      editSQLWasPaused.value
        ? `已更新 SQL：${editSQLForm.name}（保持暂停）`
        : `已更新 SQL：${editSQLForm.name}`,
    )
    editSQLVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    editSQLSaving.value = false
    acting.value = ''
  }
}

async function copyViewSQL() {
  const sql = viewRow.value?.sql?.trim()
  if (!sql) {
    ElMessage.warning('无 SQL 可复制')
    return
  }
  try {
    await navigator.clipboard.writeText(sql)
    ElMessage.success('已复制 SQL')
  } catch {
    ElMessage.error('复制失败')
  }
}

async function saveCreate() {
  if (!form.name.trim() || !form.src_engine || !form.src_topic.trim()) {
    ElMessage.warning('请填写必填项')
    return
  }
  if (!form.sql.trim() || !form.unique_id.trim()) {
    ElMessage.warning('请填写映射 SQL 与 Unique ID')
    return
  }
  const offset = form.offset.trim() || 'earliest'
  if (!isValidOffsetSpec(offset)) {
    ElMessage.warning('初始 Offset 须为 earliest / latest 或非负整数')
    return
  }
  if (!isValidRetentionMS(form.retention_ms) || !isValidRetentionBytes(form.retention_bytes)) {
    ElMessage.warning('保留时间/Bytes 格式无效（如 3d、5gb、不限）')
    return
  }
  saving.value = true
  try {
    await ws.request('sink_create', {
      payload: {
        name: form.name.trim(),
        src_engine: form.src_engine,
        src_topic: form.src_topic.trim(),
        sql: form.sql.trim(),
        unique_id: form.unique_id.trim(),
        offset,
        batch_size: form.batch_size,
        batch_ms: form.batch_ms,
        topic_partitions: form.topic_partitions,
        topic_replication: form.topic_replication,
        retention_ms: form.retention_ms.trim(),
        retention_bytes: form.retention_bytes.trim(),
        downstreams: createDowns.value,
      },
    })
    const n = createDowns.value.length
    ElMessage.success(
      n
        ? `已创建 SINK：${form.name.trim()}（投射 + ${n} 个下游）`
        : `已创建 SINK：${form.name.trim()}（仅投射，可稍后加下游）`,
    )
    createVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    saving.value = false
  }
}

async function saveAddDownstream() {
  if (addDownForCreate.value) {
    const draft = buildDownstreamFromForm(createDowns.value.map((d) => d.name))
    if (!draft) return
    createDowns.value.push(draft)
    addDownVisible.value = false
    addDownForCreate.value = false
    ElMessage.success(`已添加下游：${draft.name}`)
    return
  }
  if (!addDownSink.value) {
    ElMessage.warning('任务名缺失')
    return
  }
  const draft = buildDownstreamFromForm([])
  if (!draft) return
  downSaving.value = true
  acting.value = addDownSink.value
  try {
    await ws.request('sink_add_downstream', {
      payload: {
        sink_name: addDownSink.value,
        ...draft,
      },
    })
    ElMessage.success(`已新增下游：${draft.name}`)
    addDownVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    downSaving.value = false
    acting.value = ''
  }
}

async function pauseDownstream(sink: SinkItem, ds: DownstreamItem) {
  acting.value = sink.name
  try {
    await ws.request('sink_pause_downstream', {
      payload: { sink_name: sink.name, name: ds.name },
    })
    ElMessage.success(`已暂停下游：${ds.name}`)
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    acting.value = ''
  }
}

async function resumeDownstream(sink: SinkItem, ds: DownstreamItem) {
  acting.value = sink.name
  try {
    await ws.request('sink_resume_downstream', {
      payload: { sink_name: sink.name, name: ds.name },
    })
    ElMessage.success(`已恢复下游：${ds.name}`)
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    acting.value = ''
  }
}

async function dropDownstream(sink: SinkItem, ds: DownstreamItem) {
  const group = ds.consumer || `sink.${sink.name}.${ds.name}`
  let deleteGroup = false
  try {
    await ElMessageBox.confirm(
      `删除下游「${ds.name}」？<br/>消费组：${group}<br/>投射任务与其它下游不受影响。`,
      '删除下游确认',
      {
        type: 'warning',
        dangerouslyUseHTMLString: true,
        distinguishCancelAndClose: true,
        customClass: 'sink-confirm-box',
        confirmButtonText: '删除下游并删除消费组',
        cancelButtonText: '仅删除下游，保留消费组',
      },
    )
    deleteGroup = true
  } catch (action) {
    if (action !== 'cancel') return
    deleteGroup = false
  }
  acting.value = sink.name
  try {
    await ws.request('sink_drop_downstream', {
      payload: { sink_name: sink.name, name: ds.name, delete_group: deleteGroup },
    })
    ElMessage.success(`已删除下游：${ds.name}`)
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    acting.value = ''
  }
}

function onListSelectionChange(rows: SinkItem[]) {
  selectedRows.value = rows || []
}

async function openExport() {
  const names = new Set(selectedRows.value.map((r) => r.name))
  if (!names.size) {
    ElMessage.warning('请先在列表勾选要导出的 SINK')
    return
  }
  exporting.value = true
  try {
    const data = await ws.request('sink_export')
    const sinks = (data?.sinks || []).filter((s: any) => names.has(String(s.name || '')))
    if (!sinks.length) {
      ElMessage.warning('勾选项在导出结果中未找到，请刷新后重试')
      return
    }
    exportCount.value = sinks.length
    exportText.value = JSON.stringify({
      version: data?.version || 2,
      sinks,
    }, null, 2)
    exportVisible.value = true
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    exporting.value = false
  }
}

async function copyExportText() {
  if (!exportText.value.trim()) {
    ElMessage.warning('无导出文本')
    return
  }
  try {
    await navigator.clipboard.writeText(exportText.value)
    ElMessage.success('已复制')
  } catch {
    ElMessage.error('复制失败')
  }
}

function downloadExportText() {
  if (!exportText.value.trim()) {
    ElMessage.warning('无导出文本')
    return
  }
  const blob = new Blob([exportText.value], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `sink-export-${new Date().toISOString().slice(0, 10)}.json`
  a.click()
  URL.revokeObjectURL(url)
}

function openImport() {
  importText.value = ''
  importOverwrite.value = false
  importVisible.value = true
}

function triggerImportFile() {
  importInput.value?.click()
}

async function onImportFile(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  try {
    importText.value = await file.text()
  } catch {
    ElMessage.error('读取文件失败')
  }
}

function parseImportBundle(text: string) {
  let parsed: any
  try {
    parsed = JSON.parse(text)
  } catch {
    throw new Error('JSON 格式无效')
  }
  const bundle = parsed?.sinks ? parsed : { version: 2, sinks: Array.isArray(parsed) ? parsed : [] }
  if (!Array.isArray(bundle.sinks) || !bundle.sinks.length) {
    throw new Error('sinks 为空')
  }
  return { version: bundle.version || 2, sinks: bundle.sinks }
}

async function confirmImport() {
  let bundle: { version: number; sinks: any[] }
  try {
    bundle = parseImportBundle(importText.value)
  } catch (e: any) {
    ElMessage.warning(e.message || String(e))
    return
  }
  try {
    await ElMessageBox.confirm(
      `确认导入 ${bundle.sinks.length} 条 SINK？${importOverwrite.value ? '同名将覆盖重建。' : '同名将跳过。'}`,
      '导入确认',
      { type: 'warning' },
    )
  } catch {
    return
  }
  importing.value = true
  try {
    const data = await ws.request('sink_import', {
      payload: {
        version: bundle.version,
        sinks: bundle.sinks,
        overwrite: importOverwrite.value,
      },
    })
    const created = data?.created || 0
    const skipped = data?.skipped || 0
    const failed = data?.failed || 0
    if (failed) {
      const firstErr = (data?.results || []).find((r: any) => !r.ok)?.error
      ElMessage.warning(`导入完成：成功 ${created}，跳过 ${skipped}，失败 ${failed}${firstErr ? `（${firstErr}）` : ''}`)
    } else {
      ElMessage.success(`导入完成：成功 ${created}，跳过 ${skipped}`)
    }
    importVisible.value = false
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    importing.value = false
  }
}

async function pause(row: SinkItem) {
  let scope = 'project'
  try {
    await ElMessageBox.confirm(
      `暂停 SINK「${row.name}」？<br/>下游数：${(row.downstreams || []).length}`,
      '暂停范围',
      {
        type: 'warning',
        dangerouslyUseHTMLString: true,
        distinguishCancelAndClose: true,
        customClass: 'sink-confirm-box',
        confirmButtonText: '暂停投射及全部下游',
        cancelButtonText: '仅暂停投射',
      },
    )
    scope = 'all'
  } catch (action) {
    if (action !== 'cancel') return
    scope = 'project'
  }
  acting.value = row.name
  try {
    await ws.request('sink_pause', { payload: { name: row.name, scope } })
    ElMessage.success(
      scope === 'all'
        ? `已暂停投射及全部下游：${row.name}`
        : `已暂停投射：${row.name}`,
    )
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    acting.value = ''
  }
}

async function resume(row: SinkItem) {
  let scope = 'project'
  try {
    await ElMessageBox.confirm(
      `恢复 SINK「${row.name}」？<br/>下游数：${(row.downstreams || []).length}`,
      '恢复范围',
      {
        type: 'info',
        dangerouslyUseHTMLString: true,
        distinguishCancelAndClose: true,
        customClass: 'sink-confirm-box',
        confirmButtonText: '恢复全部下游',
        cancelButtonText: '仅恢复投射',
      },
    )
    scope = 'downstreams'
  } catch (action) {
    if (action !== 'cancel') return
    scope = 'project'
  }
  acting.value = row.name
  try {
    await ws.request('sink_resume', { payload: { name: row.name, scope } })
    ElMessage.success(
      scope === 'downstreams'
        ? `已恢复全部下游：${row.name}`
        : `已恢复投射：${row.name}`,
    )
    await load()
  } catch (e: any) {
    ElMessage.error(e.message || String(e))
  } finally {
    acting.value = ''
  }
}

async function drop(row: SinkItem) {
  const group = row.consumer || `sink.${row.name}`
  const downN = (row.downstreams || []).length
  let deleteGroup = false
  try {
    await ElMessageBox.confirm(
      `删除 SINK「${row.name}」将全部移除：` +
        `<ul class="sink-confirm-list">` +
        `<li>投射定义与投射 worker</li>` +
        `<li>全部下游（${downN}）定义与 worker</li>` +
        `<li>投射 topic ${row.output_topic || `sink.output.${row.name}`}</li>` +
        `<li>投射消费组 ${group} 及全部下游消费组</li>` +
        `</ul>`,
      '删除确认',
      {
        type: 'warning',
        dangerouslyUseHTMLString: true,
        distinguishCancelAndClose: true,
        customClass: 'sink-confirm-box',
        confirmButtonText: '全部删除（含消费组）',
        cancelButtonText: '删除(保留消费组)',
      },
    )
    deleteGroup = true
  } catch (action) {
    if (action !== 'cancel') return
    deleteGroup = false
  }
  acting.value = row.name
  try {
    await ws.request('sink_drop', {
      payload: { name: row.name, delete_group: deleteGroup },
    })
    ElMessage.success(
      deleteGroup
        ? `已全部删除（投射+下游+topic+消费组）：${row.name}`
        : `已删除投射、下游与 output topic（保留消费组）：${row.name}`,
    )
    viewVisible.value = false
    viewDownVisible.value = false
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
.down-names {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 4px;
  vertical-align: middle;
}
.src-topic-row {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  flex-wrap: wrap;
}
.src-topic {
  flex: 1 1 220px;
  min-width: 180px;
}
.offset-box {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 0 0 auto;
}
.offset-label {
  color: var(--el-text-color-regular);
  font-size: 13px;
  white-space: nowrap;
}
.offset-input {
  width: 110px;
}
.batch-row {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}
.batch-item {
  display: flex;
  align-items: center;
  gap: 6px;
}
.batch-label {
  color: var(--el-text-color-regular);
  font-size: 13px;
  white-space: nowrap;
}
.batch-num {
  width: 130px;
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
.sql-editor-wrap {
  width: 100%;
  border: 1px solid #303133;
  border-radius: 6px;
  overflow: hidden;
}
.sql-editor-resizable {
  position: relative;
  min-height: 120px;
}
.sql-editor-resizable::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 6px;
  cursor: ns-resize;
}
.sql-editor-resizable :deep(.cm-editor) {
  height: 100%;
}
.sql-editor-resizable :deep(.cm-scroller) {
  overflow: auto;
}
.view-desc {
  margin-bottom: 14px;
}
.view-section-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}
.view-sql-label {
  color: var(--el-text-color-regular);
  font-size: 13px;
  margin-bottom: 8px;
}
</style>
