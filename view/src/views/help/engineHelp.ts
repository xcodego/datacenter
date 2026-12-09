import type { HelpSection } from '@/components/HelpDrawer.vue'

function workbenchUsageSection(engineType: string): HelpSection {
  return {
    id: 'workbench',
    title: '工作台使用说明',
    desc: `当前为 ${engineType || '数据引擎'} 管理工作台，用于浏览元数据对象、执行查询/命令、管理常用 queries 以及维护数据。`,
    blocks: [
      { kind: 'h4', text: '页面布局' },
      {
        kind: 'ul',
        items: [
          '顶部状态栏：展示当前引擎名称、类型以及实时健康状态（健康 / 异常）。',
          '左侧导航树：按引擎能力展示对象列表（tables / collections / indices / topics / queues / exchanges / mviews / sinks）与已保存的 queries，支持关键词搜索与刷新。',
          '右侧主工作区：点击对象可查看结构、数据预览或执行新增/修改/删除；点击 queries 可在编辑器中编写并执行查询/命令。',
        ],
      },
      { kind: 'h4', text: '查询与取消' },
      {
        kind: 'ul',
        items: [
          '支持快捷键 ⌘/Ctrl + Enter 快速执行当前编辑器内容；长耗时查询支持执行期间点击「取消」立即中止。',
          '常用查询可保存到左侧 queries 列表，方便团队复用与归档。',
        ],
      },
    ],
  }
}

const mysqlSections: HelpSection[] = [
  {
    id: 'sql_select',
    title: '基础查询与过滤',
    desc: '常用 SELECT、条件过滤、空值处理、条件分支与高性能游标分页。',
    blocks: [
      { kind: 'h4', text: '条件过滤与排序' },
      {
        kind: 'code',
        code: `-- 基础过滤：范围、集合、模糊匹配
SELECT id, user_id, status, amount, created_at
FROM orders
WHERE status IN ('paid', 'shipped')
  AND amount BETWEEN 100 AND 5000
  AND created_at >= '2026-01-01 00:00:00'
  AND note LIKE '%vip%'
ORDER BY id DESC
LIMIT 50;

-- 空值处理与默认值
SELECT id, COALESCE(nickname, username, '匿名') AS display_name
FROM users
WHERE deleted_at IS NULL;

-- 条件分支（CASE WHEN）
SELECT
  id,
  amount,
  CASE
    WHEN amount >= 1000 THEN '大额'
    WHEN amount >= 100  THEN '中额'
    ELSE '小额'
  END AS level
FROM orders
LIMIT 50;`,
      },
      { kind: 'h4', text: '游标分页（推荐，避免深分页 OFFSET 慢查询）' },
      {
        kind: 'code',
        code: `-- 首页
SELECT id, user_id, amount FROM orders ORDER BY id DESC LIMIT 50;

-- 下一页（假设上一页最后一条 id = 98500）
SELECT id, user_id, amount FROM orders WHERE id < 98500 ORDER BY id DESC LIMIT 50;`,
      },
    ],
  },
  {
    id: 'sql_agg',
    title: '聚合与分组分析',
    desc: '统计计数、条件聚合、去重计数、字符串拼接与小计汇总。',
    blocks: [
      { kind: 'h4', text: '分组统计与条件聚合' },
      {
        kind: 'code',
        code: `-- 按状态分组统计
SELECT
  status,
  COUNT(*) AS order_cnt,
  COUNT(DISTINCT user_id) AS buyer_cnt,
  SUM(amount) AS total_amount,
  ROUND(AVG(amount), 2) AS avg_amount,
  MAX(amount) AS max_amount
FROM orders
WHERE created_at >= DATE_SUB(NOW(), INTERVAL 7 DAY)
GROUP BY status
HAVING order_cnt >= 10
ORDER BY total_amount DESC;

-- 单次扫描实现多指标条件聚合（行转列）
SELECT
  DATE(created_at) AS dt,
  COUNT(*) AS total_cnt,
  SUM(CASE WHEN status = 'paid' THEN 1 ELSE 0 END) AS paid_cnt,
  SUM(CASE WHEN status = 'paid' THEN amount ELSE 0 END) AS paid_gmv,
  SUM(CASE WHEN status = 'refunded' THEN amount ELSE 0 END) AS refund_gmv
FROM orders
GROUP BY DATE(created_at)
ORDER BY dt DESC
LIMIT 30;`,
      },
      { kind: 'h4', text: '分组拼接与汇总小计' },
      {
        kind: 'code',
        code: `-- GROUP_CONCAT 拼接同一用户的标签/角色
SELECT user_id, GROUP_CONCAT(DISTINCT role ORDER BY role SEPARATOR ',') AS roles
FROM user_roles
GROUP BY user_id
LIMIT 50;

-- WITH ROLLUP 自动生成总计行
SELECT COALESCE(status, '合计') AS status, COUNT(*) AS cnt, SUM(amount) AS total
FROM orders
GROUP BY status WITH ROLLUP;`,
      },
    ],
  },
  {
    id: 'sql_join_cte',
    title: '多表关联与 CTE',
    desc: 'JOIN 关联、EXISTS 存在性判断、UNION ALL 合并与 WITH 公共表表达式。',
    blocks: [
      { kind: 'h4', text: 'JOIN 与 EXISTS' },
      {
        kind: 'code',
        code: `-- LEFT JOIN 查订单及用户信息
SELECT o.id, o.amount, u.name AS user_name
FROM orders o
LEFT JOIN users u ON o.user_id = u.id
WHERE o.status = 'paid'
ORDER BY o.id DESC
LIMIT 50;

-- 查找有下过单的用户（EXISTS 通常优于 IN 大子查询）
SELECT u.id, u.name
FROM users u
WHERE EXISTS (
  SELECT 1 FROM orders o WHERE o.user_id = u.id AND o.status = 'paid'
)
LIMIT 50;

-- 查找从未下单的用户（Anti-Join）
SELECT u.id, u.name
FROM users u
LEFT JOIN orders o ON o.user_id = u.id
WHERE o.id IS NULL
LIMIT 50;`,
      },
      { kind: 'h4', text: 'CTE（WITH 公共表表达式）' },
      {
        kind: 'code',
        code: `WITH paid_orders AS (
  SELECT user_id, COUNT(*) AS cnt, SUM(amount) AS gmv
  FROM orders
  WHERE status = 'paid' AND created_at >= '2026-01-01'
  GROUP BY user_id
)
SELECT u.id, u.name, p.cnt, p.gmv
FROM paid_orders p
JOIN users u ON u.id = p.user_id
ORDER BY p.gmv DESC
LIMIT 20;`,
      },
    ],
  },
  {
    id: 'sql_window',
    title: '窗口函数',
    desc: '每组取 TopN / 最新一条、排名、累计求和、移动平均与环比计算。',
    blocks: [
      { kind: 'h4', text: '每组取最新一条 / TopN（ROW_NUMBER）' },
      {
        kind: 'code',
        code: `-- 取每个用户最近 1 笔订单
WITH ranked AS (
  SELECT
    id, user_id, amount, created_at,
    ROW_NUMBER() OVER (PARTITION BY user_id ORDER BY created_at DESC, id DESC) AS rn
  FROM orders
)
SELECT id, user_id, amount, created_at
FROM ranked
WHERE rn = 1
LIMIT 50;`,
      },
      { kind: 'h4', text: '累计求和与环比（SUM OVER / LAG）' },
      {
        kind: 'code',
        code: `WITH daily AS (
  SELECT DATE(created_at) AS dt, SUM(amount) AS gmv
  FROM orders
  WHERE status = 'paid'
  GROUP BY DATE(created_at)
)
SELECT
  dt,
  gmv,
  SUM(gmv) OVER (ORDER BY dt) AS cumulative_gmv,
  LAG(gmv, 1) OVER (ORDER BY dt) AS prev_day_gmv,
  ROUND((gmv - LAG(gmv, 1) OVER (ORDER BY dt)) / NULLIF(LAG(gmv, 1) OVER (ORDER BY dt), 0) * 100, 2) AS growth_pct
FROM daily
ORDER BY dt DESC
LIMIT 30;`,
      },
    ],
  },
  {
    id: 'sql_date_json',
    title: '日期时间与 JSON',
    desc: '时间格式化、区间计算、时间戳转换，以及 JSON 字段提取与过滤。',
    blocks: [
      { kind: 'h4', text: '常用日期时间函数' },
      {
        kind: 'code',
        code: `SELECT
  NOW() AS now_dt,
  UNIX_TIMESTAMP() AS now_ts,
  FROM_UNIXTIME(1733731200, '%Y-%m-%d %H:%i:%s') AS ts_to_dt,
  DATE_FORMAT(NOW(), '%Y-%m-01') AS month_start,
  DATE_SUB(CURDATE(), INTERVAL 7 DAY) AS seven_days_ago,
  TIMESTAMPDIFF(MINUTE, '2026-01-01 10:00:00', '2026-01-01 12:30:00') AS diff_min;`,
      },
      { kind: 'h4', text: 'JSON 字段读写' },
      {
        kind: 'code',
        code: `-- 提取 JSON 字段（->> 自动去掉双引号）
SELECT
  id,
  payload->>'$.event' AS event_name,
  CAST(payload->>'$.amount' AS DECIMAL(10,2)) AS amount
FROM event_logs
WHERE payload->>'$.event' = 'purchase'
LIMIT 50;

-- JSON 数组包含判断与局部更新
SELECT id FROM users WHERE JSON_CONTAINS(tags, '"vip"');
UPDATE users SET extra = JSON_SET(COALESCE(extra, '{}'), '$.level', 3) WHERE id = 1001;`,
      },
    ],
  },
  {
    id: 'sql_dml',
    title: '写入、更新与删除',
    desc: '批量插入、UPSERT、关联更新与安全分批删除。',
    blocks: [
      { kind: 'h4', text: 'INSERT / UPSERT / INSERT SELECT' },
      {
        kind: 'code',
        code: `-- 批量插入
INSERT INTO users (name, age, status)
VALUES ('Alice', 28, 'active'), ('Bob', 32, 'active');

-- 忽略主键冲突
INSERT IGNORE INTO users (id, name) VALUES (1, 'Alice');

-- 主键/唯一键冲突时更新（UPSERT）
INSERT INTO users (id, name, age)
VALUES (1, 'Alice', 29)
ON DUPLICATE KEY UPDATE name = VALUES(name), age = VALUES(age);

-- 从查询结果归档写入另一张表
INSERT INTO orders_archive (id, user_id, amount, created_at)
SELECT id, user_id, amount, created_at
FROM orders
WHERE created_at < '2025-01-01'
LIMIT 5000;`,
      },
      { kind: 'h4', text: 'UPDATE 与安全 DELETE' },
      {
        kind: 'code',
        code: `-- 关联更新（JOIN UPDATE）
UPDATE orders o
JOIN users u ON o.user_id = u.id
SET o.vip_flag = 1
WHERE u.level >= 5 AND o.vip_flag = 0;

-- 大表删除务必带 WHERE 与 LIMIT 分批执行，避免长事务锁表
DELETE FROM event_logs
WHERE created_at < DATE_SUB(NOW(), INTERVAL 90 DAY)
LIMIT 5000;`,
      },
    ],
  },
  {
    id: 'sql_ddl_diag',
    title: 'DDL 与运维诊断',
    desc: '表结构、索引管理、执行计划、表体积统计与连接排查。',
    blocks: [
      { kind: 'h4', text: '库表结构与 DDL' },
      {
        kind: 'code',
        code: `SHOW DATABASES;
SHOW TABLES;
SHOW CREATE TABLE orders;
DESC orders;
SHOW INDEX FROM orders;

CREATE TABLE demo_events (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'ok',
  payload JSON,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_user_time (user_id, created_at)
);

ALTER TABLE demo_events ADD COLUMN remark VARCHAR(255) DEFAULT '';
ALTER TABLE demo_events ADD INDEX idx_status (status);
ALTER TABLE demo_events DROP INDEX idx_status;`,
      },
      { kind: 'h4', text: '执行计划、表体积与连接诊断' },
      {
        kind: 'code',
        code: `-- 查看是否命中索引
EXPLAIN SELECT * FROM orders WHERE user_id = 1001 ORDER BY id DESC LIMIT 20;
EXPLAIN ANALYZE SELECT COUNT(*) FROM orders WHERE status = 'paid';

-- 查看当前库各表体积与预估行数
SELECT
  table_name,
  table_rows,
  ROUND(data_length / 1024 / 1024, 2) AS data_mb,
  ROUND(index_length / 1024 / 1024, 2) AS index_mb
FROM information_schema.tables
WHERE table_schema = DATABASE()
ORDER BY data_length DESC
LIMIT 30;

-- 查看当前活跃连接与超时配置
SHOW PROCESSLIST;
SHOW VARIABLES LIKE '%timeout%';`,
      },
    ],
  },
]

const clickhouseSections: HelpSection[] = [
  {
    id: 'ch_query',
    title: '聚合分析与时间窗口',
    desc: 'ClickHouse 高性能聚合、条件统计、分位数与最新状态提取。',
    blocks: [
      { kind: 'h4', text: '时间窗口与条件聚合（-If 组合器）' },
      {
        kind: 'code',
        code: `-- 按小时统计 PV / UV / 支付转化 / GMV
SELECT
  toStartOfHour(created_at) AS hour,
  count() AS total_cnt,
  uniqExact(user_id) AS uv,
  countIf(status = 'paid') AS paid_cnt,
  sumIf(amount, status = 'paid') AS paid_gmv,
  quantile(0.95)(latency_ms) AS p95_ms
FROM orders
WHERE created_at >= now() - INTERVAL 1 DAY
GROUP BY hour
ORDER BY hour DESC;

-- argMax 取每个用户最新一条状态（替代子查询/窗口函数）
SELECT
  user_id,
  argMax(status, updated_at) AS latest_status,
  max(updated_at) AS last_time
FROM user_events
GROUP BY user_id
LIMIT 50;`,
      },
    ],
  },
  {
    id: 'ch_array_json',
    title: '数组、JSON 与漏斗分析',
    desc: '常用数组展开、JSON 解析与用户行为漏斗函数。',
    blocks: [
      { kind: 'h4', text: 'JSON 提取与数组操作' },
      {
        kind: 'code',
        code: `-- 提取 JSON 字段
SELECT
  JSONExtractString(payload, 'event') AS event_name,
  JSONExtractInt(payload, 'amount') AS amount
FROM raw_logs
WHERE JSONExtractString(payload, 'level') = 'ERROR'
LIMIT 50;

-- 数组展开（ARRAY JOIN）与聚合收集（groupArray）
SELECT tag, count() AS cnt
FROM articles
ARRAY JOIN tags AS tag
GROUP BY tag
ORDER BY cnt DESC
LIMIT 20;`,
      },
      { kind: 'h4', text: '行为漏斗（windowFunnel）' },
      {
        kind: 'code',
        code: `SELECT
  level,
  count() AS users
FROM (
  SELECT
    user_id,
    windowFunnel(3600)(event_time, event = 'view', event = 'cart', event = 'pay') AS level
  FROM user_events
  WHERE event_time >= today()
  GROUP BY user_id
)
GROUP BY level
ORDER BY level;`,
      },
    ],
  },
  {
    id: 'ch_ddl_dml',
    title: '建表、写入与 Mutation',
    desc: 'MergeTree 建表、写入以及异步 UPDATE / DELETE。',
    blocks: [
      { kind: 'h4', text: 'MergeTree 建表与写入' },
      {
        kind: 'code',
        code: `CREATE TABLE demo_logs (
  ts DateTime,
  level LowCardinality(String),
  user_id UInt64,
  msg String
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(ts)
ORDER BY (level, ts)
TTL ts + INTERVAL 30 DAY;

INSERT INTO demo_logs (ts, level, user_id, msg)
VALUES (now(), 'INFO', 1001, 'hello clickhouse');`,
      },
      { kind: 'h4', text: '异步变更与分区管理' },
      {
        kind: 'code',
        code: `-- 异步 Mutation（适合低频批量订正）
ALTER TABLE demo_logs UPDATE level = 'WARN' WHERE msg = 'hello clickhouse';
ALTER TABLE demo_logs DELETE WHERE ts < now() - INTERVAL 30 DAY;

-- 快速删除历史分区（瞬时完成，推荐）
ALTER TABLE demo_logs DROP PARTITION '202501';`,
      },
    ],
  },
  {
    id: 'ch_sys',
    title: '系统表与运维诊断',
    desc: '排查表体积、慢查询、活跃查询与后台 Mutation 进度。',
    blocks: [
      {
        kind: 'code',
        code: `-- 各表磁盘占用与行数
SELECT
  database, table,
  formatReadableSize(sum(bytes)) AS disk_size,
  sum(rows) AS total_rows,
  count() AS part_cnt
FROM system.parts
WHERE active
GROUP BY database, table
ORDER BY sum(bytes) DESC
LIMIT 30;

-- 正在执行的查询
SELECT query_id, user, elapsed, formatReadableSize(memory_usage) AS mem, query
FROM system.processes;

-- 最近慢查询 Top 20
SELECT event_time, query_duration_ms, read_rows, query
FROM system.query_log
WHERE type = 'QueryFinish' AND query_duration_ms > 1000
ORDER BY event_time DESC
LIMIT 20;

-- 查看未完成的 Mutation
SELECT database, table, mutation_id, command, is_done, latest_fail_reason
FROM system.mutations
WHERE is_done = 0;`,
      },
    ],
  },
]

const risingwaveSections: HelpSection[] = [
  {
    id: 'rw_source',
    title: 'Source 与流表定义',
    desc: '创建 Kafka / CDC Source 与定义 Watermark。',
    blocks: [
      {
        kind: 'code',
        code: `SHOW SOURCES;
SHOW TABLES;

-- 创建 Kafka JSON Source
CREATE SOURCE src_orders (
  id BIGINT,
  user_id BIGINT,
  amount DECIMAL,
  status VARCHAR,
  created_at TIMESTAMPTZ,
  WATERMARK FOR created_at AS created_at - INTERVAL '5 SECONDS'
) WITH (
  connector = 'kafka',
  topic = 'orders_topic',
  properties.bootstrap.server = '127.0.0.1:9092',
  scan.startup.mode = 'earliest'
) FORMAT PLAIN ENCODE JSON;`,
      },
    ],
  },
  {
    id: 'rw_ddl',
    title: '表、索引与 DDL',
    desc: 'RisingWave 建表（普通表 / 带 Connector 流表）、加删列、索引与对象变更/删除 DDL。',
    blocks: [
      { kind: 'h4', text: '建表（普通表 & 接入 Kafka 的持久化流表）' },
      {
        kind: 'code',
        code: `-- 普通表（支持 INSERT / UPDATE / DELETE）
CREATE TABLE users (
  id BIGINT PRIMARY KEY,
  name VARCHAR NOT NULL,
  level INT DEFAULT 1,
  extra JSONB,
  updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- 持久化流表（边消费 Kafka 边落盘存储，支持主键 UPSERT）
CREATE TABLE orders_stream (
  id BIGINT PRIMARY KEY,
  user_id BIGINT,
  amount DECIMAL,
  status VARCHAR,
  created_at TIMESTAMPTZ
) WITH (
  connector = 'kafka',
  topic = 'orders_cdc',
  properties.bootstrap.server = '127.0.0.1:9092',
  scan.startup.mode = 'earliest'
) FORMAT UPSERT ENCODE JSON;`,
      },
      { kind: 'h4', text: '改表与索引（ALTER / INDEX）' },
      {
        kind: 'code',
        code: `-- 新增列 / 删除列
ALTER TABLE users ADD COLUMN email VARCHAR;
ALTER TABLE users DROP COLUMN email;

-- 创建二级索引（加速点查与关联）
CREATE INDEX idx_orders_user ON orders_stream (user_id);
CREATE INDEX idx_orders_user_status ON orders_stream (user_id, status) INCLUDE (amount);
SHOW INDEXES FROM orders_stream;
DROP INDEX IF EXISTS idx_orders_user;

-- 调整并发度（并行度调优）
ALTER MATERIALIZED VIEW mv_order_hourly SET PARALLELISM = 4;
ALTER TABLE orders_stream SET PARALLELISM = 4;`,
      },
      { kind: 'h4', text: '删除对象与查看定义' },
      {
        kind: 'code',
        code: `SHOW CREATE TABLE orders_stream;
SHOW CREATE MATERIALIZED VIEW mv_order_hourly;
SHOW CREATE SINK sink_to_kafka;

DROP SINK IF EXISTS sink_to_kafka;
DROP MATERIALIZED VIEW IF EXISTS mv_order_hourly;
DROP SOURCE IF EXISTS src_orders;
DROP TABLE IF EXISTS users CASCADE;`,
      },
    ],
  },
  {
    id: 'rw_dql',
    title: 'DQL：查询、关联与 CTE',
    desc: 'PostgreSQL 兼容查询语法：类型转换（::）、ILIKE、多表关联、CTE 与集合运算。',
    blocks: [
      {
        kind: 'code',
        code: `-- 基础过滤、类型转换（::）与大小写不敏感匹配（ILIKE）
SELECT
  id,
  user_id,
  amount::NUMERIC(12,2) AS amount,
  COALESCE(status, 'unknown') AS status,
  created_at
FROM orders_stream
WHERE status IN ('paid', 'shipped')
  AND note ILIKE '%vip%'
ORDER BY created_at DESC
LIMIT 50;

-- CTE + 多表关联（流表关联维表）
WITH recent_orders AS (
  SELECT id, user_id, amount, created_at
  FROM orders_stream
  WHERE created_at >= NOW() - INTERVAL '1 DAY'
)
SELECT o.id, u.name AS user_name, o.amount, o.created_at
FROM recent_orders o
LEFT JOIN users u ON o.user_id = u.id
ORDER BY o.amount DESC
LIMIT 50;`,
      },
    ],
  },
  {
    id: 'rw_window_topn',
    title: '窗口函数与实时 TopN',
    desc: '在物化视图中使用 ROW_NUMBER 实现流式去重、每组取最新与实时 TopN 榜单。',
    blocks: [
      {
        kind: 'code',
        code: `-- 实时 TopN 榜单：每个类目销售额前 10 商品
CREATE MATERIALIZED VIEW mv_top10_by_category AS
SELECT category, product_id, total_sales, rn
FROM (
  SELECT
    category,
    product_id,
    SUM(amount) AS total_sales,
    ROW_NUMBER() OVER (PARTITION BY category ORDER BY SUM(amount) DESC) AS rn
  FROM orders_stream
  WHERE status = 'paid'
  GROUP BY category, product_id
) t
WHERE rn <= 10;

-- 流式去重：按主键/业务键只保留最新一条事件
CREATE MATERIALIZED VIEW mv_latest_user_state AS
SELECT user_id, status, updated_at
FROM (
  SELECT
    user_id, status, updated_at,
    ROW_NUMBER() OVER (PARTITION BY user_id ORDER BY updated_at DESC) AS rn
  FROM user_events
) t
WHERE rn = 1;`,
      },
    ],
  },
  {
    id: 'rw_mv',
    title: '流式时间窗口（TUMBLE / HOP）',
    desc: '滚动窗口（TUMBLE）、滑动窗口（HOP）与基于 Watermark 的增量窗口聚合。',
    blocks: [
      {
        kind: 'code',
        code: `-- 1 小时滚动窗口实时聚合
CREATE MATERIALIZED VIEW mv_order_hourly AS
SELECT
  window_start,
  window_end,
  COUNT(*) AS order_cnt,
  COUNT(DISTINCT user_id) AS uv,
  SUM(amount) AS total_amount
FROM TUMBLE(src_orders, created_at, INTERVAL '1 HOUR')
WHERE status = 'paid'
GROUP BY window_start, window_end;

-- 5 分钟滑动窗口（每 1 分钟输出一次）
CREATE MATERIALIZED VIEW mv_order_5m AS
SELECT window_start, window_end, COUNT(*) AS cnt
FROM HOP(src_orders, created_at, INTERVAL '1 MINUTE', INTERVAL '5 MINUTES')
GROUP BY window_start, window_end;

SELECT * FROM mv_order_hourly ORDER BY window_start DESC LIMIT 50;`,
      },
    ],
  },
  {
    id: 'rw_func',
    title: '函数：JSONB / 数组 / 时间',
    desc: 'JSONB 提取与数组展开、聚合字符串以及时间截断函数。',
    blocks: [
      {
        kind: 'code',
        code: `-- JSONB 字段提取（->> 返回文本，-> 返回 JSONB）
SELECT
  id,
  extra->>'region' AS region,
  (extra->>'score')::INT AS score
FROM users
WHERE extra->>'vip' = 'true'
LIMIT 50;

-- JSONB 数组展开（jsonb_array_elements）
SELECT u.id, elem->>'tag' AS tag
FROM users u, jsonb_array_elements(u.extra->'tags') AS elem
LIMIT 50;

-- 数组聚合与时间截断
SELECT
  date_trunc('hour', created_at) AS hr,
  string_agg(DISTINCT status, ',') AS statuses,
  array_agg(id) AS order_ids
FROM orders_stream
GROUP BY hr
ORDER BY hr DESC
LIMIT 24;`,
      },
    ],
  },
  {
    id: 'rw_dml',
    title: 'DML：写入、更新与删除',
    desc: '对 RisingWave 普通表执行 INSERT / UPSERT / UPDATE / DELETE 与 FLUSH。',
    blocks: [
      {
        kind: 'code',
        code: `-- 写入普通表
INSERT INTO users (id, name, level, extra)
VALUES
  (1001, 'Alice', 3, '{"vip":"true","region":"cn"}'::JSONB),
  (1002, 'Bob',   1, '{"vip":"false"}'::JSONB);

-- 主键冲突时更新（PostgreSQL 风格 UPSERT）
INSERT INTO users (id, name, level)
VALUES (1001, 'Alice', 4)
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, level = EXCLUDED.level;

-- 更新与删除
UPDATE users SET level = level + 1 WHERE id = 1001;
DELETE FROM users WHERE id = 1002;

-- 立即刷新待提交变更（确保下游立即可见）
FLUSH;`,
      },
    ],
  },
  {
    id: 'rw_sink_diag',
    title: 'Sink 与集群运维诊断',
    desc: '将物化视图输出到下游（Kafka / JDBC / ClickHouse）以及查看流计算作业与系统目录。',
    blocks: [
      {
        kind: 'code',
        code: `-- 输出到 Kafka
CREATE SINK sink_to_kafka FROM mv_order_hourly
WITH (
  connector = 'kafka',
  properties.bootstrap.server = '127.0.0.1:9092',
  topic = 'order_hourly'
) FORMAT PLAIN ENCODE JSON;

-- 查看对象、执行计划与后台流计算作业
SHOW MATERIALIZED VIEWS;
SHOW SINKS;
DESCRIBE mv_order_hourly;
EXPLAIN SELECT * FROM mv_order_hourly LIMIT 10;
SHOW JOBS;
-- 取消卡住的建 MV 作业：CANCEL JOBS <job_id>;

-- 查询系统目录表（集群节点、物化视图与 Fragment 状态）
SELECT * FROM rw_catalog.rw_worker_nodes;
SELECT id, name, definition FROM rw_catalog.rw_materialized_views;`,
      },
    ],
  },
]

const redisSections: HelpSection[] = [
  {
    id: 'redis_key',
    title: 'Key 通用管理',
    desc: 'Key 扫描、过期时间、删除与内存占用排查（生产环境请用 SCAN 替代 KEYS）。',
    blocks: [
      {
        kind: 'code',
        code: `-- 渐进式扫描（推荐，避免阻塞）
SCAN 0 MATCH user:* COUNT 100

-- 类型与存在性
TYPE user:1001
EXISTS user:1001 user:1002

-- 过期时间管理
TTL user:1001                 -- 剩余秒数（-1 永不过期，-2 不存在）
PTTL user:1001                -- 剩余毫秒数
EXPIRE user:1001 3600         -- 设置 1 小时后过期
PEXPIRE user:1001 60000       -- 设置 60000 毫秒后过期
EXPIREAT user:1001 1800000000 -- 指定 Unix 秒级时间戳过期
PERSIST user:1001             -- 移除过期时间

-- 删除与重命名（大 Key 推荐 UNLINK 异步释放）
DEL user:1001
UNLINK big_hash_key
RENAME old_key new_key
RENAMENX old_key new_key

-- 内存与编码诊断
MEMORY USAGE user:1001
OBJECT ENCODING user:1001
OBJECT IDLETIME user:1001`,
      },
    ],
  },
  {
    id: 'redis_string',
    title: 'String 字符串',
    desc: '缓存读写、分布式锁、原子计数与批量读写。',
    blocks: [
      {
        kind: 'code',
        code: `-- 基础读写
GET user:1001
SET user:1001 "Alice"
SET user:1001 "Alice" EX 3600          -- 带秒级过期
SET lock:order:1 "uuid" NX PX 10000    -- 分布式锁（不存在时写入，10秒过期）
SET user:1001 "Alice2" XX KEEPTTL      -- 仅存在时更新并保留原 TTL

-- 读取并删除 / 续期
GETDEL verify:code:1001
GETEX session:abc EX 1800

-- 批量读写（Cluster 模式下需同 slot 或带相同 {tag}）
MGET user:1001 user:1002
MSET k1 v1 k2 v2

-- 原子计数
INCR counter:pv
INCRBY counter:pv 10
DECR counter:stock
DECRBY counter:stock 5
INCRBYFLOAT balance:1001 12.50

-- 字符串局部操作
STRLEN user:1001
APPEND user:1001 "_vip"
GETRANGE user:1001 0 4`,
      },
    ],
  },
  {
    id: 'redis_hash',
    title: 'Hash 哈希表',
    desc: '适合存储对象属性，支持单字段读写、原子自增与渐进式扫描。',
    blocks: [
      {
        kind: 'code',
        code: `HSET profile:1001 name Alice age 28 city Shanghai
HSETNX profile:1001 role member
HGET profile:1001 name
HMGET profile:1001 name age city
HGETALL profile:1001
HKEYS profile:1001
HVALS profile:1001
HLEN profile:1001
HEXISTS profile:1001 email
HINCRBY profile:1001 age 1
HINCRBYFLOAT profile:1001 score 2.5
HRANDFIELD profile:1001 2 WITHVALUES
HSCAN profile:1001 0 MATCH n* COUNT 100
HDEL profile:1001 city`,
      },
    ],
  },
  {
    id: 'redis_list',
    title: 'List 列表',
    desc: '双端队列、最新动态列表、固定长度日志窗口。',
    blocks: [
      {
        kind: 'code',
        code: `LPUSH queue:task "job1" "job2"
RPUSH queue:task "job3"
LPOP queue:task
RPOP queue:task 2
LRANGE queue:task 0 20          -- 查看前 21 条（0 -1 为全部）
LINDEX queue:task 0
LLEN queue:task
LSET queue:task 0 "job_updated"
LREM queue:task 1 "job2"        -- 删除 1 个值为 job2 的元素
LTRIM queue:task 0 99           -- 仅保留最新 100 条
LPOS queue:task "job3"
LMOVE queue:src queue:dst RIGHT LEFT`,
      },
    ],
  },
  {
    id: 'redis_set',
    title: 'Set 集合',
    desc: '去重集合、标签系统、共同好友（交/并/差集）。',
    blocks: [
      {
        kind: 'code',
        code: `SADD tags:1001 vip active beta
SREM tags:1001 beta
SMEMBERS tags:1001
SISMEMBER tags:1001 vip
SMISMEMBER tags:1001 vip admin active
SCARD tags:1001
SRANDMEMBER tags:1001 2
SPOP tags:1001 1
SSCAN tags:1001 0 MATCH v* COUNT 100

-- 集合运算（Cluster 模式下多个 key 需带相同 {hash_tag}）
SINTER {g}:a {g}:b              -- 交集
SUNION {g}:a {g}:b              -- 并集
SDIFF  {g}:a {g}:b              -- 差集`,
      },
    ],
  },
  {
    id: 'redis_zset',
    title: 'Sorted Set 有序集合',
    desc: '排行榜、延迟队列、按时间/分数范围检索。',
    blocks: [
      {
        kind: 'code',
        code: `ZADD rank:score 98.5 Alice 87.0 Bob 92.0 Carol
ZADD rank:score GT 95.0 Carol   -- 仅当新分数更高时更新（支持 NX/XX/GT/LT）
ZSCORE rank:score Alice
ZMSCORE rank:score Alice Bob
ZINCRBY rank:score 5.5 Bob
ZCARD rank:score
ZCOUNT rank:score 80 100

-- 排名（0 开始）
ZRANK rank:score Alice          -- 升序排名
ZREVRANK rank:score Alice       -- 降序排名（第 1 名为 0）

-- 范围查询
ZRANGE rank:score 0 9 WITHSCORES
ZREVRANGE rank:score 0 9 WITHSCORES
ZRANGEBYSCORE rank:score 85 100 WITHSCORES LIMIT 0 20
ZREVRANGEBYSCORE rank:score 100 85 WITHSCORES LIMIT 0 20

-- 弹出与删除
ZPOPMAX rank:score 1
ZPOPMIN rank:score 1
ZREM rank:score Bob
ZREMRANGEBYSCORE rank:score -inf 60
ZSCAN rank:score 0 MATCH A* COUNT 100`,
      },
    ],
  },
  {
    id: 'redis_stream',
    title: 'Stream 消息流',
    desc: '支持持久化的日志流与消费组（Consumer Group）。',
    blocks: [
      {
        kind: 'code',
        code: `-- 写入消息（* 自动生成时间戳 ID，MAXLEN ~ 限制大致长度）
XADD events MAXLEN ~ 10000 * type order_paid order_id 1001 amount 99

-- 查询长度与范围
XLEN events
XRANGE events - + COUNT 20
XREVRANGE events + - COUNT 20

-- 消费组管理与消费
XGROUP CREATE events mygroup 0 MKSTREAM
XREADGROUP GROUP mygroup worker1 COUNT 10 STREAMS events >
XACK events mygroup 1733731200000-0
XPENDING events mygroup

-- 查看流与消费组元信息
XINFO STREAM events
XINFO GROUPS events
XTRIM events MAXLEN ~ 5000`,
      },
    ],
  },
  {
    id: 'redis_advanced',
    title: 'Bitmap / HyperLogLog / Geo',
    desc: '签到打卡位图、亿级 UV 基数统计与地理位置检索。',
    blocks: [
      { kind: 'h4', text: 'Bitmap（签到 / 活跃统计）' },
      {
        kind: 'code',
        code: `SETBIT sign:202612:1001 9 1
GETBIT sign:202612:1001 9
BITCOUNT sign:202612:1001`,
      },
      { kind: 'h4', text: 'HyperLogLog（超低内存 UV 统计）' },
      {
        kind: 'code',
        code: `PFADD uv:20261209 user1 user2 user3
PFCOUNT uv:20261209
PFMERGE uv:week uv:20261208 uv:20261209`,
      },
      { kind: 'h4', text: 'Geo（附近的人 / 门店距离）' },
      {
        kind: 'code',
        code: `GEOADD shops 121.4737 31.2304 shanghai_store 116.4074 39.9042 beijing_store
GEOPOS shops shanghai_store
GEODIST shops shanghai_store beijing_store km
GEOSEARCH shops FROMLONLAT 121.47 31.23 BYRADIUS 5 km ASC WITHDIST`,
      },
    ],
  },
  {
    id: 'redis_cluster_ops',
    title: 'Cluster 与运维诊断',
    desc: 'Redis Cluster 分片路由、Hash Tag 规范以及性能/内存诊断命令。',
    blocks: [
      { kind: 'h4', text: 'Redis Cluster 常用命令与 Hash Tag' },
      {
        kind: 'code',
        code: `CLUSTER INFO
CLUSTER NODES
CLUSTER SLOTS
CLUSTER KEYSLOT user:1001

-- 多 Key 命令（MGET / SINTER / RENAME）在 Cluster 下必须落在同一 Slot：
-- 使用 {hash_tag} 保证同 Slot，避免 CROSSSLOT 错误：
MSET {user:1001}:name Alice {user:1001}:age 28
MGET {user:1001}:name {user:1001}:age`,
      },
      { kind: 'h4', text: '服务端信息与慢查询诊断' },
      {
        kind: 'code',
        code: `INFO server
INFO memory
INFO stats
INFO clients
INFO replication
DBSIZE
CLIENT LIST
SLOWLOG GET 20
SLOWLOG LEN
MEMORY STATS
MEMORY DOCTOR
CONFIG GET maxmemory*`,
      },
    ],
  },
]

const mongoSections: HelpSection[] = [
  {
    id: 'mongo_crud',
    title: 'MongoDB 常用查询与 CRUD',
    desc: '支持标准 Mongo Shell 风格语法与 JSON Filter / Pipeline 聚合查询。',
    blocks: [
      { kind: 'h4', text: '查询（find / count / distinct）' },
      {
        kind: 'code',
        code: `// 条件查询 + 排序 + 分页
db.orders.find({ status: "paid", amount: { $gte: 100 } })
  .sort({ created_at: -1 })
  .limit(20)

// 投影（仅返回指定字段）
db.users.find({ active: true }, { name: 1, email: 1, _id: 0 }).limit(50)

// 常用操作符：$in / $regex / $exists / $or
db.orders.find({
  $or: [
    { status: { $in: ["paid", "shipped"] } },
    { note: { $regex: "vip", $options: "i" } }
  ]
})`,
      },
      { kind: 'h4', text: '聚合管道（aggregate）' },
      {
        kind: 'code',
        code: `db.orders.aggregate([
  { $match: { status: "paid" } },
  { $group: { _id: "$user_id", total: { $sum: "$amount" }, cnt: { $sum: 1 } } },
  { $sort: { total: -1 } },
  { $limit: 20 }
])`,
      },
      { kind: 'h4', text: '写入、更新与删除' },
      {
        kind: 'code',
        code: `db.users.insertOne({ name: "Alice", age: 28, active: true })
db.users.updateOne({ name: "Alice" }, { $set: { age: 29 }, $inc: { visits: 1 } })
db.users.updateMany({ active: false }, { $set: { archived: true } })
db.users.deleteOne({ name: "Bob" })`,
      },
    ],
  },
]

const esSections: HelpSection[] = [
  {
    id: 'es_term',
    title: '精确匹配（Term 级）',
    desc: '针对 keyword、数值、日期、布尔等不分词字段的精确检索与范围过滤。',
    blocks: [
      { kind: 'h4', text: 'term / terms / ids / exists' },
      {
        kind: 'code',
        code: `// 单个精确值匹配（keyword 字段）
{ "query": { "term": { "level": "ERROR" } }, "size": 20 }

// 多值精确匹配（相当于 SQL IN）
{ "query": { "terms": { "status": ["paid", "shipped"] } } }

// 按文档 _id 批量查询
{ "query": { "ids": { "values": ["doc-1", "doc-2", "doc-3"] } } }

// 字段非空（exists）
{ "query": { "exists": { "field": "error_stack" } } }`,
      },
      { kind: 'h4', text: 'range / prefix / wildcard / regexp' },
      {
        kind: 'code',
        code: `// 数值或时间范围查询
{
  "query": {
    "range": {
      "created_at": { "gte": "now-1h", "lte": "now" }
    }
  }
}

// 前缀匹配（性能优于 wildcard）
{ "query": { "prefix": { "order_no": "ORD2026" } } }

// 通配符匹配（* 匹配任意字符，? 匹配单字符）
{ "query": { "wildcard": { "path": { "value": "/api/v1/orders/*" } } } }

// 正则匹配
{ "query": { "regexp": { "code": "ERR_[0-9]{4}" } } }`,
      },
    ],
  },
  {
    id: 'es_fulltext',
    title: '全文检索（Full-Text）',
    desc: '针对 text 分词字段的关键词检索、短语匹配与多字段联合搜索。',
    blocks: [
      {
        kind: 'code',
        code: `// 单字段全文检索（operator 可选 "or" / "and"）
{
  "query": {
    "match": {
      "message": { "query": "connection timeout", "operator": "and" }
    }
  }
}

// 短语精确顺序匹配（slop 允许词间最大间隔）
{
  "query": {
    "match_phrase": {
      "message": { "query": "connection refused", "slop": 1 }
    }
  }
}

// 多字段联合检索（^2 表示权重加倍）
{
  "query": {
    "multi_match": {
      "query": "支付超时",
      "fields": ["title^2", "message", "detail"],
      "type": "best_fields"
    }
  }
}

// 简洁查询语法（支持 +必须 -排除 |或）
{
  "query": {
    "simple_query_string": {
      "query": "+timeout +(mysql | redis) -healthcheck",
      "fields": ["message", "service"]
    }
  }
}`,
      },
    ],
  },
  {
    id: 'es_compound',
    title: '复合查询（Bool / Score）',
    desc: '组合多条件过滤与打分：filter 不参与算分且自动缓存，推荐将精确条件放在 filter 中。',
    blocks: [
      {
        kind: 'code',
        code: `{
  "query": {
    "bool": {
      "must": [
        { "match": { "message": "timeout" } }
      ],
      "filter": [
        { "term": { "level": "ERROR" } },
        { "range": { "ts": { "gte": "now-6h" } } }
      ],
      "should": [
        { "term": { "service": "order-api" } },
        { "term": { "service": "pay-api" } }
      ],
      "minimum_should_match": 1,
      "must_not": [
        { "term": { "env": "dev" } }
      ]
    }
  },
  "sort": [{ "ts": { "order": "desc" } }],
  "size": 20
}`,
      },
    ],
  },
  {
    id: 'es_nested',
    title: '嵌套对象查询（Nested）',
    desc: '查询 mapping 类型为 nested 的对象数组，避免跨元素误匹配。',
    blocks: [
      {
        kind: 'code',
        code: `{
  "query": {
    "nested": {
      "path": "items",
      "query": {
        "bool": {
          "must": [
            { "term": { "items.sku": "SKU-1001" } },
            { "range": { "items.qty": { "gte": 2 } } }
          ]
        }
      },
      "inner_hits": { "size": 5 }
    }
  }
}`,
      },
    ],
  },
  {
    id: 'es_sort_page',
    title: '排序、分页、字段与高亮',
    desc: '控制返回字段（_source）、高亮命中片段、字段折叠去重与深度分页（search_after）。',
    blocks: [
      {
        kind: 'code',
        code: `{
  "_source": {
    "includes": ["id", "service", "level", "message", "ts"],
    "excludes": ["raw_body"]
  },
  "query": { "match": { "message": "timeout" } },
  "sort": [
    { "ts": { "order": "desc" } },
    { "_id": { "order": "asc" } }
  ],
  "from": 0,
  "size": 20,
  "track_total_hits": true,
  "highlight": {
    "fields": { "message": {} }
  }
}

// 深度分页：用上一页最后一条的 sort 值替代大 from
// "search_after": [1733731200000, "doc-998"]

// 字段折叠去重（每个 user_id 只返回最新 1 条）
{
  "query": { "match_all": {} },
  "collapse": { "field": "user_id" },
  "sort": [{ "ts": "desc" }],
  "size": 20
}`,
      },
    ],
  },
  {
    id: 'es_bucket_aggs',
    title: '桶聚合（Bucket Aggs）',
    desc: '按分类、时间直方图、数值区间分组统计（size: 0 表示只返回聚合结果，不返回明细文档）。',
    blocks: [
      {
        kind: 'code',
        code: `{
  "size": 0,
  "query": { "range": { "ts": { "gte": "now-24h" } } },
  "aggs": {
    "by_service": {
      "terms": { "field": "service", "size": 20 }
    },
    "per_hour": {
      "date_histogram": {
        "field": "ts",
        "fixed_interval": "1h",
        "time_zone": "+08:00"
      }
    },
    "amount_ranges": {
      "range": {
        "field": "amount",
        "ranges": [
          { "key": "small",  "to": 100 },
          { "key": "medium", "from": 100, "to": 1000 },
          { "key": "large",  "from": 1000 }
        ]
      }
    }
  }
}`,
      },
    ],
  },
  {
    id: 'es_metric_aggs',
    title: '指标与嵌套聚合（Metric）',
    desc: '求和、均值、去重 UV（cardinality）、分位数（percentiles）以及每组取 TopN（top_hits）。',
    blocks: [
      {
        kind: 'code',
        code: `{
  "size": 0,
  "query": { "range": { "ts": { "gte": "now-24h" } } },
  "aggs": {
    "uv": { "cardinality": { "field": "user_id" } },
    "latency_pct": {
      "percentiles": { "field": "latency_ms", "percents": [50, 95, 99] }
    },
    "by_service": {
      "terms": { "field": "service", "size": 10 },
      "aggs": {
        "amount_stats": { "stats": { "field": "amount" } },
        "latest_doc": {
          "top_hits": {
            "size": 1,
            "sort": [{ "ts": { "order": "desc" } }],
            "_source": ["id", "level", "message", "ts"]
          }
        }
      }
    }
  }
}`,
      },
    ],
  },
]

const kafkaSections: HelpSection[] = [
  {
    id: 'kafka_ops',
    title: 'Kafka 常用操作说明',
    desc: '在左侧导航可查看 Topic 列表及实时写入速率，右侧支持消息读取、生产测试、分区与消费组管理。',
    blocks: [
      { kind: 'h4', text: '核心功能' },
      {
        kind: 'ul',
        items: [
          '查看 Topic 详情：分区数、各分区 Earliest/Latest Offset、消息积压情况及 Topic 配置参数。',
          '读取消息：支持按分区与起始 Offset（earliest / latest / 指定偏移量）拉取样本消息。',
          '发送测试消息：指定 Key 与消息体（Body）直接向 Topic 生产消息。',
          'Topic 与消费组管理：支持新建/删除 Topic、扩容分区、修改保留策略（retention.ms / retention.bytes）、查看消费组 Lag 与重置位点。',
        ],
      },
    ],
  },
]

const rabbitSections: HelpSection[] = [
  {
    id: 'rmq_ops',
    title: 'RabbitMQ 常用操作说明',
    desc: '左侧导航同时展示 exchanges 与 queues（含实时速率与积压高亮），右侧支持发布、预览、消费与绑定管理。',
    blocks: [
      { kind: 'h4', text: '核心功能' },
      {
        kind: 'ul',
        items: [
          'Exchanges：查看交换机类型（direct / topic / fanout / headers）、创建/删除交换机、管理与队列的 Binding 路由键。',
          'Queues：查看队列消息积压、发布测试消息、预览消息（requeue 不消费）、拉取并 ACK 消费、清空队列（Purge）与删除队列。',
          '积压告警：当队列消息数超过 10,000 时，左侧队列名自动高亮提示。',
        ],
      },
    ],
  },
]

const s3Sections: HelpSection[] = [
  {
    id: 's3_ops',
    title: 'S3 对象存储常用操作',
    desc: '浏览 Bucket 与目录前缀，预览文本/JSON 对象内容，以及上传或删除对象。',
    blocks: [
      { kind: 'h4', text: '核心功能' },
      {
        kind: 'ul',
        items: [
          '目录浏览：按 Bucket 与 Prefix 前缀层级浏览对象列表、文件大小与最后修改时间。',
          '对象读写：点击对象可直接预览内容，支持通过操作面板上传/覆盖对象及删除对象。',
        ],
      },
    ],
  },
]

const tidbExtraSections: HelpSection[] = [
  {
    id: 'tidb_set_recursive',
    title: 'DQL：集合运算与递归 CTE',
    desc: 'UNION / INTERSECT / EXCEPT 集合运算，以及递归 CTE（层级树、序列生成）。',
    blocks: [
      { kind: 'h4', text: '集合运算（UNION / INTERSECT / EXCEPT）' },
      {
        kind: 'code',
        code: `-- 合并去重（UNION）与不去重（UNION ALL，性能更好）
SELECT user_id FROM orders_2025
UNION ALL
SELECT user_id FROM orders_2026;

-- 交集（两年都下过单的用户）
SELECT user_id FROM orders_2025
INTERSECT
SELECT user_id FROM orders_2026;

-- 差集（2025 下过单但 2026 未下单的用户）
SELECT user_id FROM orders_2025
EXCEPT
SELECT user_id FROM orders_2026;`,
      },
      { kind: 'h4', text: '递归 CTE（WITH RECURSIVE）' },
      {
        kind: 'code',
        code: `-- 生成连续日期或数字序列（注意 TiDB 默认 cte_max_recursion_depth=1000）
WITH RECURSIVE seq(n) AS (
  SELECT 1
  UNION ALL
  SELECT n + 1 FROM seq WHERE n < 30
)
SELECT DATE_SUB(CURDATE(), INTERVAL n DAY) AS dt FROM seq;

-- 查询组织架构/分类树
WITH RECURSIVE tree AS (
  SELECT id, parent_id, name, 1 AS depth FROM categories WHERE parent_id = 0
  UNION ALL
  SELECT c.id, c.parent_id, c.name, t.depth + 1
  FROM categories c JOIN tree t ON c.parent_id = t.id
)
SELECT * FROM tree ORDER BY depth, id;`,
      },
    ],
  },
  {
    id: 'tidb_batch_dml',
    title: 'DML：TiDB 非事务批量 DML',
    desc: '针对百万级大表订正/清理，使用 BATCH ON 自动拆分为多个小事务，避免单事务 OOM 与锁冲突。',
    blocks: [
      {
        kind: 'code',
        code: `-- 按主键 id 每 5000 行一批删除历史数据（TiDB 专属）
BATCH ON id LIMIT 5000
DELETE FROM event_logs
WHERE created_at < DATE_SUB(NOW(), INTERVAL 90 DAY);

-- 按主键 id 每 5000 行一批更新
BATCH ON id LIMIT 5000
UPDATE orders SET archived = 1
WHERE status = 'closed' AND archived = 0;

-- 预览拆分后的分片边界（不实际执行）
BATCH ON id LIMIT 5000 DRY RUN QUERY
DELETE FROM event_logs WHERE created_at < '2025-01-01';`,
      },
    ],
  },
  {
    id: 'tidb_ddl_full',
    title: 'DDL：AUTO_RANDOM / 分区 / TTL',
    desc: 'TiDB 分布式建表最佳实践：打散写入热点、分区表、生成列、视图与自动 TTL 过期清理。',
    blocks: [
      { kind: 'h4', text: '打散写入热点（AUTO_RANDOM / SHARD_ROW_ID_BITS）' },
      {
        kind: 'code',
        code: `-- 推荐：BIGINT 主键使用 AUTO_RANDOM 避免 TiKV 写入热点
CREATE TABLE orders_dist (
  id BIGINT PRIMARY KEY AUTO_RANDOM,
  user_id BIGINT NOT NULL,
  amount DECIMAL(12,2) NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_user_time (user_id, created_at)
);

-- 非整数主键表使用 SHARD_ROW_ID_BITS 打散隐式 _tidb_rowid
CREATE TABLE kv_store (
  k VARCHAR(64) PRIMARY KEY NONCLUSTERED,
  v TEXT
) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 4;`,
      },
      { kind: 'h4', text: 'Range 分区表与 TTL 自动过期' },
      {
        kind: 'code',
        code: `-- 按月 Range 分区（历史数据可直接 DROP PARTITION 秒级清理）
CREATE TABLE logs_part (
  id BIGINT AUTO_RANDOM,
  created_at DATE NOT NULL,
  msg VARCHAR(255),
  PRIMARY KEY (id, created_at)
) PARTITION BY RANGE COLUMNS (created_at) (
  PARTITION p202601 VALUES LESS THAN ('2026-02-01'),
  PARTITION p202602 VALUES LESS THAN ('2026-03-01'),
  PARTITION pmax    VALUES LESS THAN (MAXVALUE)
);

-- 给表配置 TTL（自动后台清理超过 30 天的数据）
ALTER TABLE event_logs
  TTL = created_at + INTERVAL 30 DAY
  TTL_ENABLE = 'ON';

-- 创建视图
CREATE OR REPLACE VIEW v_paid_orders AS
SELECT id, user_id, amount, created_at FROM orders WHERE status = 'paid';`,
      },
    ],
  },
  {
    id: 'tidb_tcl_dcl',
    title: 'TCL 事务与 DCL 权限',
    desc: '乐观/悲观事务控制、行锁、保存点，以及用户与权限管理语句。',
    blocks: [
      { kind: 'h4', text: 'TCL：事务控制' },
      {
        kind: 'code',
        code: `-- 显式悲观事务（默认）与行锁
BEGIN PESSIMISTIC;
SELECT balance FROM accounts WHERE id = 1 FOR UPDATE;
UPDATE accounts SET balance = balance - 100 WHERE id = 1;
UPDATE accounts SET balance = balance + 100 WHERE id = 2;
COMMIT;

-- 乐观事务与回滚点
BEGIN OPTIMISTIC;
UPDATE users SET level = 2 WHERE id = 1001;
SAVEPOINT sp1;
UPDATE users SET level = 3 WHERE id = 1002;
ROLLBACK TO sp1;
COMMIT;`,
      },
      { kind: 'h4', text: 'DCL：用户与权限管理' },
      {
        kind: 'code',
        code: `CREATE USER 'readonly'@'%' IDENTIFIED BY 'StrongPass123!';
GRANT SELECT ON mydb.* TO 'readonly'@'%';
SHOW GRANTS FOR 'readonly'@'%';
REVOKE DELETE ON mydb.* FROM 'readonly'@'%';
ALTER USER 'readonly'@'%' IDENTIFIED BY 'NewPass456!';
DROP USER IF EXISTS 'readonly'@'%';`,
      },
    ],
  },
  {
    id: 'tidb_special',
    title: 'TiDB 专属：TiFlash / Hint / 闪回',
    desc: 'HTAP 列存分析（TiFlash）、优化器 Hint、历史时间点读取（Stale Read）与误删表闪回。',
    blocks: [
      { kind: 'h4', text: 'TiFlash 列存副本与优化器 Hint' },
      {
        kind: 'code',
        code: `-- 为大表开启 TiFlash 列存副本（加速 OLAP 聚合）
ALTER TABLE orders SET TIFLASH REPLICA 1;
SELECT * FROM information_schema.tiflash_replica WHERE TABLE_NAME = 'orders';

-- 强制指定读 TiFlash / TiKV、指定索引或 Join 算法
SELECT /*+ READ_FROM_STORAGE(TIFLASH[orders]) */
  DATE(created_at) AS dt, SUM(amount)
FROM orders GROUP BY dt;

SELECT /*+ USE_INDEX(orders, idx_user_time) */ * FROM orders WHERE user_id = 1001;
SELECT /*+ HASH_JOIN(o, u) */ o.id, u.name FROM orders o JOIN users u ON o.user_id = u.id;`,
      },
      { kind: 'h4', text: '历史版本读取（Stale Read）与闪回（Flashback）' },
      {
        kind: 'code',
        code: `-- 读取 5 分钟前的历史快照数据（在 GC 保留期内有效）
SELECT * FROM orders AS OF TIMESTAMP NOW() - INTERVAL 5 MINUTE WHERE id = 1001;

-- 误删表 / 误清空表后在 GC 时间内闪回恢复
FLASHBACK TABLE orders;
FLASHBACK TABLE orders TO orders_recovered;`,
      },
    ],
  },
  {
    id: 'tidb_ops',
    title: 'TiDB 集群运维与诊断',
    desc: '统计信息、DDL 进度、Region 分布、慢查询与集群节点状态排查。',
    blocks: [
      {
        kind: 'code',
        code: `-- 刷新表统计信息 & 查看统计健康度
ANALYZE TABLE orders;
SHOW STATS_HEALTHY WHERE Table_name = 'orders';

-- 查看正在执行/最近的 DDL 任务进度
ADMIN SHOW DDL JOBS 10;

-- 查看集群节点（TiDB / TiKV / PD / TiFlash）状态
SELECT TYPE, INSTANCE, STATUS_ADDRESS, VERSION, START_TIME
FROM information_schema.cluster_info;

-- 查看当前活跃查询并终止慢查询
SHOW PROCESSLIST;
-- KILL TIDB <connection_id>;

-- 查询最近慢 SQL（超过 1 秒）
SELECT Time, Query_time, Mem_max, Query
FROM information_schema.cluster_slow_query
WHERE Time >= NOW() - INTERVAL 1 HOUR AND Query_time > 1
ORDER BY Query_time DESC
LIMIT 20;

-- 查看表的 Region 分布与热点
SHOW TABLE orders REGIONS;`,
      },
    ],
  },
]

const mysqlExtraSections: HelpSection[] = [
  {
    id: 'mysql_set_recursive',
    title: 'DQL：集合运算与递归 CTE',
    desc: 'UNION 合并查询与 MySQL 8.0+ 递归 CTE（序列生成、树形目录查询）。',
    blocks: [
      { kind: 'h4', text: '集合运算（UNION / INTERSECT / EXCEPT）' },
      {
        kind: 'code',
        code: `-- 合并结果（UNION ALL 不去重，性能更优）
SELECT user_id FROM orders_2025
UNION ALL
SELECT user_id FROM orders_2026;

-- MySQL 8.0.31+ 支持 INTERSECT（交集）与 EXCEPT（差集）
SELECT user_id FROM orders_2025
INTERSECT
SELECT user_id FROM orders_2026;

SELECT user_id FROM orders_2025
EXCEPT
SELECT user_id FROM orders_2026;`,
      },
      { kind: 'h4', text: '递归 CTE（WITH RECURSIVE）' },
      {
        kind: 'code',
        code: `-- 生成最近 30 天连续日期表
WITH RECURSIVE seq(n) AS (
  SELECT 1
  UNION ALL
  SELECT n + 1 FROM seq WHERE n < 30
)
SELECT DATE_SUB(CURDATE(), INTERVAL n DAY) AS dt FROM seq;

-- 查询多级分类/组织架构树
WITH RECURSIVE tree AS (
  SELECT id, parent_id, name, 1 AS depth FROM categories WHERE parent_id = 0
  UNION ALL
  SELECT c.id, c.parent_id, c.name, t.depth + 1
  FROM categories c JOIN tree t ON c.parent_id = t.id
)
SELECT * FROM tree ORDER BY depth, id;`,
      },
    ],
  },
  {
    id: 'mysql_ddl_adv',
    title: 'DDL：分区表 / 生成列 / 视图 / 在线改表',
    desc: 'Range 分区表、生成列、全文索引、视图以及 Online DDL 写法。',
    blocks: [
      { kind: 'h4', text: '分区表与生成列' },
      {
        kind: 'code',
        code: `-- 按月 Range 分区表（可直接 DROP PARTITION 秒级清理历史数据）
CREATE TABLE logs_part (
  id BIGINT NOT NULL AUTO_INCREMENT,
  created_at DATE NOT NULL,
  msg VARCHAR(255),
  PRIMARY KEY (id, created_at)
) ENGINE=InnoDB
PARTITION BY RANGE COLUMNS (created_at) (
  PARTITION p202601 VALUES LESS THAN ('2026-02-01'),
  PARTITION p202602 VALUES LESS THAN ('2026-03-01'),
  PARTITION pmax    VALUES LESS THAN (MAXVALUE)
);

-- JSON 提取生成列 + 二级索引（加速 JSON 字段查询）
ALTER TABLE event_logs
  ADD COLUMN event_type VARCHAR(32) GENERATED ALWAYS AS (payload->>'$.event') VIRTUAL,
  ADD INDEX idx_event_type (event_type);`,
      },
      { kind: 'h4', text: 'Online DDL、视图与存储过程' },
      {
        kind: 'code',
        code: `-- Online DDL（不阻塞读写，支持时立即生效）
ALTER TABLE orders
  ADD INDEX idx_status_time (status, created_at),
  ALGORITHM=INPLACE, LOCK=NONE;

-- 创建/替换视图
CREATE OR REPLACE VIEW v_paid_orders AS
SELECT id, user_id, amount, created_at FROM orders WHERE status = 'paid';

DROP VIEW IF EXISTS v_paid_orders;`,
      },
    ],
  },
  {
    id: 'mysql_tcl_dcl',
    title: 'TCL 事务锁与 DCL 权限',
    desc: '事务控制、隔离级别、行锁（SKIP LOCKED / NOWAIT）以及用户权限管理。',
    blocks: [
      { kind: 'h4', text: 'TCL：事务、隔离级别与行锁' },
      {
        kind: 'code',
        code: `-- 显式事务与保存点
START TRANSACTION;
SELECT balance FROM accounts WHERE id = 1 FOR UPDATE;
UPDATE accounts SET balance = balance - 100 WHERE id = 1;
SAVEPOINT sp1;
UPDATE accounts SET balance = balance + 100 WHERE id = 2;
-- 出错时可局部回滚：ROLLBACK TO sp1;
COMMIT;

-- MySQL 8.0 任务队列抢占（跳过已加锁行，避免阻塞）
SELECT id, payload FROM job_queue
WHERE status = 'pending'
ORDER BY id
LIMIT 10
FOR UPDATE SKIP LOCKED;

-- 查看/设置当前会话隔离级别
SELECT @@transaction_isolation;
SET SESSION TRANSACTION ISOLATION LEVEL READ COMMITTED;`,
      },
      { kind: 'h4', text: 'DCL：用户与权限管理' },
      {
        kind: 'code',
        code: `CREATE USER 'readonly'@'%' IDENTIFIED BY 'StrongPass123!';
GRANT SELECT ON mydb.* TO 'readonly'@'%';
SHOW GRANTS FOR 'readonly'@'%';
REVOKE DELETE ON mydb.* FROM 'readonly'@'%';
ALTER USER 'readonly'@'%' IDENTIFIED BY 'NewPass456!';
DROP USER IF EXISTS 'readonly'@'%';`,
      },
    ],
  },
  {
    id: 'mysql_ops',
    title: 'MySQL 锁、Binlog 与运维诊断',
    desc: '排查 InnoDB 死锁/锁等待、Binlog 位点、主从复制状态与表统计维护。',
    blocks: [
      {
        kind: 'code',
        code: `-- 查看完整活跃连接与当前执行 SQL
SHOW FULL PROCESSLIST;
-- 终止指定连接：KILL <id>;

-- MySQL 8.0 查看当前正在发生的锁等待（定位阻塞源头）
SELECT
  r.trx_id AS waiting_trx,
  r.trx_mysql_thread_id AS waiting_pid,
  r.trx_query AS waiting_query,
  b.trx_id AS blocking_trx,
  b.trx_mysql_thread_id AS blocking_pid,
  b.trx_query AS blocking_query
FROM performance_schema.data_lock_waits w
JOIN information_schema.innodb_trx b ON b.trx_id = w.BLOCKING_ENGINE_TRANSACTION_ID
JOIN information_schema.innodb_trx r ON r.trx_id = w.REQUESTING_ENGINE_TRANSACTION_ID;

-- 查看 InnoDB 引擎状态（含最近一次死锁日志）
SHOW ENGINE INNODB STATUS;

-- 查看 Binlog 状态与主从复制状态
SHOW BINARY LOG STATUS;      -- MySQL 8.4+（旧版用 SHOW MASTER STATUS）
SHOW BINARY LOGS;
SHOW REPLICA STATUS;         -- MySQL 8.0.22+（旧版用 SHOW SLAVE STATUS）

-- 刷新统计信息（优化执行计划）
ANALYZE TABLE orders;`,
      },
    ],
  },
]

export function getEngineHelpSections(engineType?: string, engineName?: string): HelpSection[] {
  const t = (engineType || '').toLowerCase()
  const n = (engineName || '').toLowerCase()
  const base = [workbenchUsageSection(engineType || '')]
  if (t === 'tidb' || n.includes('tidb')) return [...base, ...mysqlSections, ...tidbExtraSections]
  if (t === 'mysql') return [...base, ...mysqlSections, ...mysqlExtraSections]
  if (t === 'doris') return [...base, ...mysqlSections]
  if (t === 'clickhouse') return [...base, ...clickhouseSections]
  if (t === 'risingwave') return [...base, ...risingwaveSections]
  if (t === 'redis' || t === 'redis_cluster') return [...base, ...redisSections]
  if (t === 'mongo' || t === 'mongo_shared') return [...base, ...mongoSections]
  if (t === 'elasticsearch') return [...base, ...esSections]
  if (t === 'kafka') return [...base, ...kafkaSections]
  if (t === 'rabbitmq') return [...base, ...rabbitSections]
  if (t === 's3') return [...base, ...s3Sections]
  return base
}
