import type { HelpSection } from '@/components/HelpDrawer.vue'

export const cdcHelpSections: HelpSection[] = [
  {
    id: 'overview',
    title: '页面概述',
    desc: 'CDC 管理用于将数据库实时变更（Change Data Capture）统一采集为标准短字段 JSON 消息并写入 Kafka，供下游 SINK 或业务系统消费。',
    blocks: [
      { kind: 'h4', text: '支持的数据源类型' },
      {
        kind: 'table',
        headers: ['类型 (Kind)', '采集机制', '适用场景'],
        rows: [
          ['mysql', '直连 MySQL 拉取 ROW 格式 binlog，自动记录 binlog 文件与位点', 'MySQL 单库/主从实时增量同步'],
          ['tidb', '消费 TiCDC 写入原始 Kafka Topic 的 Canal-JSON，转换为统一短字段格式并转发到目标 Topic', 'TiDB 集群高吞吐变更汇聚与标准化'],
        ],
      },
      { kind: 'h4', text: '标准输出消息格式（o/t/s/b/a）' },
      {
        kind: 'code',
        code: `{
  "o": "u",           // 操作类型：c=插入, u=更新, d=删除
  "t": "users",       // 表名
  "s": 1733731200000, // 事件时间戳（毫秒）
  "b": { "id": 1, "name": "old" }, // 变更前数据（before，仅 u/d 有）
  "a": { "id": 1, "name": "new" }  // 变更后数据（after，仅 c/u 有）
}`,
      },
    ],
  },
  {
    id: 'usage',
    title: '操作指南',
    desc: '按以下步骤创建并管理 CDC 任务。',
    blocks: [
      { kind: 'h4', text: '1. 创建 CDC 任务' },
      {
        kind: 'ul',
        items: [
          '点击右上角「创建 CDC」，选择类型（MySQL 或 TiDB）。',
          '填写唯一任务名称、选择源引擎与目标 Kafka 引擎及目标 Topic。',
          '可配置目标 Topic 的分区数（Partitions）、副本因子（RF）以及保留策略（Retention 时间/大小）。',
          'MySQL 模式需确保源库已开启 binlog_format=ROW，并具备 REPLICATION SLAVE / REPLICATION CLIENT 权限。',
          'TiDB 模式需填写原始 Canal-JSON Topic、消费组（Group）以及 Key 模板（如 {table} 或 {id}）。',
        ],
      },
      { kind: 'h4', text: '2. 暂停、恢复与删除' },
      {
        kind: 'ul',
        items: [
          '暂停（Pause）：优雅停止采集协程并保存当前位点；恢复（Resume）时从上次位点继续，不丢不重。',
          '删除（Drop）：停止任务并移除配置，不会删除已写入 Kafka 的历史消息。',
          '导出 / 导入（仅管理员）：支持将 CDC 配置批量导出为 JSON 备份或跨环境迁移。',
        ],
      },
    ],
  },
]

export const sinkHelpSections: HelpSection[] = [
  {
    id: 'overview',
    title: '页面概述',
    desc: 'SINK 管理用于消费 Kafka 中的 CDC 消息，通过内置 jsonsql 引擎进行过滤与字段投射，并分发写入到一个或多个下游存储引擎。',
    blocks: [
      { kind: 'h4', text: '数据流架构' },
      {
        kind: 'code',
        code: `源 Kafka Topic (CDC 短字段消息)
        │
        ▼  [jsonsql 过滤 / 转换 / 投射]
中间 Topic: sink.output.<name>
        │
        ├──▶ 下游 1（如 TiDB / MySQL / Doris / ClickHouse）
        ├──▶ 下游 2（如 Redis / MongoDB / Elasticsearch）
        └──▶ 下游 3（如 Kafka / RabbitMQ）`,
      },
      { kind: 'h4', text: '核心特性' },
      {
        kind: 'ul',
        items: [
          '一源多写：同一份 jsonsql 转换结果可同时分发到多个异构下游，支持运行中动态增删下游。',
          '批量写入：按批次大小与刷新间隔攒批写入，显著提升数据库与搜索引擎吞吐。',
          '状态独立：每个下游独立维护消费组与位点，单个下游故障不影响其他下游。',
        ],
      },
    ],
  },
  {
    id: 'usage',
    title: '操作指南',
    desc: '创建、调试与维护 SINK 任务的完整流程。',
    blocks: [
      { kind: 'h4', text: '1. 创建 SINK' },
      {
        kind: 'ul',
        items: [
          '点击「创建 SINK」，填写任务名称并选择源 Kafka 引擎与源 Topic。',
          '编写 jsonsql 查询语句对 CDC 消息（o/t/s/b/a）进行过滤和字段提取。',
          '添加一个或多个下游目标（指定目标引擎、目标表/集合/索引/Key 模板及写入模式）。',
        ],
      },
      { kind: 'h4', text: '2. 常用 jsonsql 示例' },
      {
        kind: 'code',
        code: `-- 过滤指定表的增改事件并提取字段
SELECT
  a.id AS id,
  a.name AS name,
  a.amount AS amount,
  o AS op
FROM input
WHERE t = 'orders' AND o IN ('c', 'u')`,
      },
      { kind: 'h4', text: '3. 运维操作' },
      {
        kind: 'ul',
        items: [
          '支持按名称模糊搜索 SINK；勾选多条后可批量导出配置，管理员可导入配置。',
          '在操作列可随时暂停、恢复、查看/编辑下游或删除 SINK。',
        ],
      },
    ],
  },
]

export const taskHelpSections: HelpSection[] = [
  {
    id: 'overview',
    title: '页面概述',
    desc: 'TASK 管理用于一次性全量/范围历史数据重放：从 MySQL / TiDB 表按索引与游标列分批扫描，转换为标准 CDC 格式（o="c"）写入 Kafka，供下游 SINK 消费。',
    blocks: [
      { kind: 'h4', text: '为什么使用游标分批（Keyset 分页）' },
      {
        kind: 'ul',
        items: [
          '每批执行 WHERE (条件) AND 游标 > 上次值 ORDER BY 游标 LIMIT batch，避免深分页 OFFSET 性能雪崩。',
          '每批写完 Kafka 后持久化断点游标，支持暂停、服务重启后从断点继续，不丢数据。',
          '内置读库与写 Kafka 流水线并发，支持动态限速（rows/s）保护源库负载。',
        ],
      },
    ],
  },
  {
    id: 'usage',
    title: '操作指南',
    desc: '创建与监控重放任务的关键配置说明。',
    blocks: [
      { kind: 'h4', text: '1. 关键参数说明' },
      {
        kind: 'table',
        headers: ['参数', '说明', '示例'],
        rows: [
          ['源引擎 / 源表', '选择 MySQL 或 TiDB 引擎及要重放的表', 'tidb / orders'],
          ['游标列', '唯一且有索引的排序列；支持升序/降序及联合游标', 'id、id desc、tenant_id,id'],
          ['WHERE 条件', '可选的范围过滤条件（无需写 WHERE 关键字）', "status = 'paid' AND id >= 10000"],
          ['目标 Kafka / Topic', '重放消息写入的 Kafka 引擎与 Topic', 'kafka / tidb_cdc'],
          ['Key 模板', 'Kafka 分区 Key 模板，支持 {列名} 占位', '{id} 或 {table}'],
          ['限速 (rate_limit)', '每秒最大写入行数，0 表示不限速', '5000'],
        ],
      },
      { kind: 'h4', text: '2. 索引安全检查' },
      {
        kind: 'p',
        text: '创建任务时系统会自动校验游标列与 WHERE 条件是否命中索引，避免对线上大表触发全表扫描（TableFullScan）。',
      },
      { kind: 'h4', text: '3. 进度监控与控制' },
      {
        kind: 'ul',
        items: [
          '表格实时展示已写入行数 / 总行数、进度条、当前速率与断点游标。',
          '运行中支持暂停、恢复与删除；任务完成后状态变为已完成。',
        ],
      },
    ],
  },
]
