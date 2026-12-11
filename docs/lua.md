# Lua 长期运行任务与 `engine.query(name, req)` 参考文档

## 任务运行机制与生命周期

- **顶层初始化 + 可选 `function loop()`**：
  - **顶层代码**：启动时只执行一次，适合初始化变量、配置和辅助函数。
  - **长期运行（定义 `function loop()`）**：若脚本定义了全局 `function loop()`，引擎会在内部自动循环调用 `loop()`，直到点击「停止」或 `loop()` 显式 `return false` 主动结束。
  - **一次性脚本（不定义 `loop()`）**：若未定义全局 `loop`，顶层代码执行完毕后任务自动正常退出（状态变为 `stopped`）。
  - 注意：若定义了全局 `loop` 但不是函数，启动会直接报错。
- **运行中只读保护**：任务处于 `running` 或 `stopping` 状态时，前端编辑器只读，且后端拒绝任何修改该 Lua 脚本代码的请求；需先停止任务后再编辑保存。
- **优雅停止与超时强停**：
  - 点击「停止」后，引擎会标记停止并立即唤醒正在阻塞的 `sleep(ms)`（正常返回，不抛错）；当前这一轮 `loop()` 执行完毕后，引擎自动退出循环。
  - 若脚本超过 `config.yaml` 中 `lua_stop_timeout_sec`（默认 `10` 秒）仍未退出，服务端自动强制中止 VM。
- **定时器模块 `timer`**：
  - `timer.after(ms, fn)`：延迟 `ms` 毫秒执行一次 `fn()`；等待期间点停止则取消并返回 `false`。
  - `timer.every(ms, fn [, immediate])`：每隔 `ms` 毫秒执行 `fn(tick)`，`immediate=true` 时先立即执行一次；回调返回 `false` 或点停止时优雅退出。
  - `timer.cron(expr, fn)`：支持 5 位（`分 时 日 月 周`）或 6 位（`秒 分 时 日 月 周`）cron 表达式，按本地时间定时触发 `fn(tick)`。
  - 使用 `timer.every` / `timer.cron` 时直接写在顶层即可，无需再定义 `loop()`。
- **输出持久化与按需订阅**：
  - `print(...)` 持久化保存在服务端，最多保留最新 `10000` 行（超出自动删除最早行）；面板默认收起，展开时拉取历史并实时推送，支持手动清空。
  - `report(val)` 覆盖保存在服务端；面板默认收起，展开时显示最新结果，支持手动清空。

```lua
-- 顶层初始化（只执行一次）
local round = 0

-- 引擎自动循环调用 loop()，直到点击「停止」或 return false
function loop()
  round = round + 1
  print("第", round, "轮", os.date("%Y-%m-%d %H:%M:%S"))
  report({ round = round, updated_at = os.date("%H:%M:%S") })
  sleep(5000) -- 点击「停止」时会立刻唤醒，本轮结束后引擎退出循环
end
```

---

## `engine.query(name, req)` 参考文档

`engine.query(name, req)` 用于向已注册的数据引擎发起查询。

## 调用方式

1. **SQL 简写**（适用于 SQL 类引擎）：
   ```lua
   local res = engine.query("tidb", "SELECT * FROM task_test_orders LIMIT 10")
   ```
   等价于传入 `{ sql = "SELECT * FROM task_test_orders LIMIT 10" }`。

2. **标准 table 参数**：
   ```lua
   local res = engine.query(name, { ... })
   ```
   各引擎只读取自己关心的字段，其余字段会被忽略。

---

## `req` 字段说明

### 通用分页字段

| 字段 | 类型 | 含义 |
|---|---|---|
| `limit` | number | 最多返回的行数或文档数。未传或 `<= 0` 时默认 `100`，最大 `1000`（超出截断为 `1000`）。 |
| `offset` | number | 跳过的行数/文档数或起始位点，具体语义见下方各引擎说明。 |

### 按引擎分类的字段

| 字段 | 类型 | 含义 | 适用引擎 |
|---|---|---|---|
| `sql` | string | SQL 查询语句 | MySQL / TiDB / Doris / ClickHouse / RisingWave |
| `command` | string | 操作命令或子操作类型（见下方说明） | Redis / MongoDB / RabbitMQ |
| `key` | string | Redis 的 Key（不传 `command` 时默认 `GET key`）；S3 的对象 Key | Redis / S3 |
| `bucket` | string | S3 桶名（必填） | S3 |
| `database` | string | MongoDB 库名（默认数据源配置库）；RabbitMQ 的 vhost（默认数据源配置或 `/`） | MongoDB / RabbitMQ |
| `collection` | string | MongoDB 集合名（必填） | MongoDB |
| `filter` | table | MongoDB 查询条件（自动序列化为 JSON） | MongoDB |
| `projection` | table | MongoDB 返回字段投影 | MongoDB |
| `sort` | table | MongoDB 排序规则 | MongoDB |
| `pipeline` | table | MongoDB 聚合管道数组；设置后走 `aggregate` | MongoDB |
| `field` | string | MongoDB `distinct` 的目标字段名 | MongoDB |
| `index` | string | Elasticsearch 索引名（必填） | Elasticsearch |
| `dsl` | table | Elasticsearch 原始 Search DSL body；未传时自动生成 `match_all` | Elasticsearch |
| `queue` | string | RabbitMQ 队列名（必填） | RabbitMQ |
| `topic` | string | Kafka Topic 名（必填） | Kafka |
| `partition` | number | Kafka 分区号（默认 `0`，仅未传 `group_id` 时生效） | Kafka |
| `group_id` | string | Kafka 消费组 ID | Kafka |

> 注意：`args` 和 `table` 两个结构体字段目前**没有任何引擎读取**（例如 SQL 的 `?` 参数绑定或 Redis 的 `args` 数组都不会生效）。

---

## 各引擎行为细节

### 1. SQL 类（MySQL / TiDB / Doris / ClickHouse / RisingWave）

- 必填：`sql`。
- `limit` / `offset` **不会改写 SQL**，而是在读取结果集时跳过前 `offset` 行、最多取 `limit` 行。大数据量分页请在 SQL 中自行写 `LIMIT`，大表遍历请使用 `engine.stream`。

```lua
local res = engine.query("tidb", {
  sql = "SELECT id, tenant_id FROM task_test_orders ORDER BY id LIMIT 20",
  limit = 20,
})
for _, row in ipairs(res.rows or {}) do
  print(row[1], row[2])
end
```

### 2. Redis / Redis Cluster

- `command` 传**完整命令字符串**（空格分隔，支持引号），例如 `"GET user:1001"`、`"HGETALL profile:1001"`、`"ZREVRANGE rank:score 0 9 WITHSCORES"`。部分高危命令会被禁止。
- 不传 `command` 而只传 `key` 时，等价于执行 `GET <key>`。

```lua
local s = engine.query("redis", { key = "user:1001" })
local h = engine.query("redis", { command = "HGETALL profile:1001" })
```

### 3. MongoDB

- 必填：`collection`（`database` 可选，默认使用数据源配置的库）。
- `command` 支持：
  - `"count"` / `"countdocuments"`：按 `filter` 统计文档数，结果在 `res.rows[1][1]` 与 `res.message`。
  - `"distinct"`：必填 `field`，可选 `filter`，返回 `res.docs`（每项为 `{ value = ... }`）。
  - `"aggregate"` 或传入非空 `pipeline`：执行聚合管道。
  - 其余或留空：执行 `find`，支持 `filter`、`projection`、`sort`、`limit`、`offset`。

### 4. Elasticsearch

- 必填：`index`。
- 传入 `dsl` 时直接作为请求体发给 `_search`；不传 `dsl` 时自动构造 `{ query = { match_all = {} }, size = limit, from = offset }`。

### 5. RabbitMQ

- 必填：`queue`；可选 `database`（表示 vhost，默认 `/`）。
- `command` 留空：以 `ack_requeue_true` **预览**消息，不消费、不影响队列。
- `command = "ack"` 或 `"consume"`：**破坏性消费并 ACK** 消息，此时 `limit` 为目标消费条数（默认 `50`）。

### 6. Kafka

- 必填：`topic`。单次最多等待 `8` 秒，读够 `limit` 条或超时即返回。
- **未传 `group_id`**：按 `partition`（默认 `0`）只读不提交位点。`offset = 0` 从最早开始，`< 0` 从最新开始，`> 0` 从指定绝对 offset 开始。
- **传入 `group_id`**：以消费组方式拉取并**自动提交位点**（消费掉消息）。`offset < 0` 从最新开始，否则从最早开始。

### 7. S3

- 必填：`bucket`、`key`。读取单个对象，返回单行 `{ bucket, key, content_type, body }`。

---

## 返回值结构

`engine.query` 返回一个 table：

| 字段 | 类型 | 说明 |
|---|---|---|
| `columns` | string[] | 列名数组（SQL / Redis / Kafka / RabbitMQ / S3 / Mongo count） |
| `rows` | any[][] | 二维数组，`rows[i][j]` 与 `columns[j]` 对齐（Lua 下标从 1 开始）；无结果时可能为 `nil`，建议写 `res.rows or {}` |
| `docs` | table[] | 文档数组（MongoDB / Elasticsearch） |
| `raw` | any | 原始响应（Elasticsearch 原始 JSON、部分 Redis 命令返回值等） |
| `limit` | number | 本次生效的 `limit` |
| `offset` | number | 本次生效的 `offset` |
| `has_more` | boolean | 是否还有更多数据 |
| `message` | string | 附加提示信息 |

---

# `engine.mutate(name, req)` 参考

用于向已注册的数据引擎执行写入、更新、删除或管理操作。

## 调用方式

1. **SQL 简写**（适用于 SQL 类引擎）：
   ```lua
   local r = engine.mutate("tidb", "UPDATE users SET status = 'active' WHERE id = 1")
   ```
   等价于传入 `{ op = "sql", sql = "UPDATE ..." }`。

2. **标准 table 参数**：
   ```lua
   local r = engine.mutate(name, { op = "...", ... })
   ```

## `req` 字段说明

| 字段 | 类型 | 含义 | 适用引擎 |
|---|---|---|---|
| `op` | string | 操作类型（大小写不敏感，见下方各引擎列表） | 所有非 SQL 引擎 |
| `sql` | string | 写入/DDL SQL 语句 | MySQL / TiDB / Doris / ClickHouse / RisingWave |
| `key` | string | Redis 的 key；Kafka 消息 key；RabbitMQ routing_key；S3 对象 key | Redis / Kafka / RabbitMQ / S3 |
| `value` | any | Redis `set` 的值 | Redis |
| `database` | string | MongoDB 库名（默认数据源配置）；RabbitMQ vhost（默认 `/`） | MongoDB / RabbitMQ |
| `collection` | string | MongoDB 集合名（必填） | MongoDB |
| `index` | string | Elasticsearch 索引名（必填）；MongoDB `dropIndex` 的索引名 | Elasticsearch / MongoDB |
| `doc_id` | string | Elasticsearch 文档 ID（`index`/`insert` 可选，`update`/`delete` 必填） | Elasticsearch |
| `document` | table | JSON 文档或操作参数（Lua 直接传 table，自动序列化） | MongoDB / Elasticsearch / Kafka / RabbitMQ |
| `filter` | table | MongoDB 更新/删除过滤条件（Lua 直接传 table） | MongoDB |
| `topic` | string | Kafka Topic 名；RabbitMQ 部分操作中可作为 exchange 别名 | Kafka / RabbitMQ |
| `queue` | string | RabbitMQ 队列名 | RabbitMQ |
| `exchange` | string | RabbitMQ 交换机名 | RabbitMQ |
| `bucket` | string | S3 桶名（必填） | S3 |
| `body` | string | 消息内容或文件内容 | Kafka / RabbitMQ / S3 |
| `content_type` | string | 内容类型（S3 默认 `application/octet-stream`） | S3 / RabbitMQ |
| `group_id` | string | Kafka 消费组 ID（管理消费组/重置位点时使用） | Kafka |
| `partition` | number | Kafka 分区号 | Kafka |

> 注：`table` 字段目前没有引擎读取。

## 各引擎支持的 `op`

- **SQL 类**：直接执行 `sql`，忽略 `op`。
- **Redis**：`set`（`key` + `value`）、`del` / `delete`（`key`）。
- **MongoDB**：`insert` / `insertOne`、`insertMany`、`update` / `updateMany`、`updateOne`、`replaceOne`、`delete` / `deleteMany`、`deleteOne`、`createIndex`、`dropIndex`（需 `index`）。
- **Elasticsearch**：`create_index`、`put_mapping`、`delete_index`、`index` / `insert`、`update`、`delete`。
- **Kafka**：`""` / `produce`（发消息：`topic` + `body` + 可选 `key`）、`create_topic`、`delete_topic`、`alter_topic_config`、`create_partitions`、`delete_consumer_group`、`set_offsets` / `create_consumer_group`。
- **RabbitMQ**：`""` / `publish`（发消息）、`create_queue`、`delete_queue`、`purge_queue`、`create_exchange`、`delete_exchange`、`bind`、`unbind`。
- **S3**：`put` / `insert` / `update`（`bucket` + `key` + `body` + 可选 `content_type`）、`delete`（`bucket` + `key`）。

## 返回值结构

| 字段 | 类型 | 说明 |
|---|---|---|
| `affected` | number | 受影响的行数/文档数/消息数 |
| `message` | string | 结果说明或附加信息 |
| `raw` | any | 引擎原始返回（若有） |

---

# `engine.stream(name, sql, opts, fn)` 参考

用于对 SQL 引擎（`mysql`、`tidb`、`doris`、`clickhouse`、`risingwave`）按游标分批流式读取大表，避免一次性加载全量结果集。

## 参数说明

1. `name`（string）：已注册的 SQL 引擎名。
2. `sql`（string）：`SELECT` 查询语句（末尾分号会自动去掉）。
3. `opts`（table）：分批与游标配置。
4. `fn(row, idx)`（function）：逐行回调函数。
   - `row`：当前行数据，以列名为 key 的 table（例如 `row.id`、`row.tenant_id`）。
   - `idx`：从 `1` 开始递增的行序号。
   - 回调返回 `false` 时立即提前终止读取；返回其他值或不返回则继续。

## `opts` 字段说明

| 字段 | 类型 | 必填 | 默认值 | 含义 |
|---|---|---|---|---|
| `cursor` | string | **是** | 无 | 游标列规格，支持：<br>- 单列升序：`"id"` 或 `"id asc"`<br>- 单列降序：`"id desc"`<br>- 多列复合游标：`"tenant_id,id"` 或 `"tenant_id,id desc"`<br>要求：游标列必须在 `sql` 的查询结果中，且值不能为 `NULL`（遇到 `NULL` 会报错）。 |
| `batch` | number | 否 | `2000` | 每批查询的行数上限，最大 `20000`（`<= 0` 使用默认 `2000`，超过 `20000` 自动截断为 `20000`）。 |

## 返回值

返回已读取的总行数（`number`）。

## 示例

```lua
local count = engine.stream(
  "tidb",
  "SELECT id, tenant_id, payload FROM task_test_orders",
  { cursor = "id", batch = 5000 },
  function(row, idx)
    print(idx, row)
    if idx >= 100 then
      return false -- 提前停止
    end
  end
)
print("total:", count)
```
