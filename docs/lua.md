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
- **持续消费且按回调决定是否 ACK**（含断线自动重连、缺 queue/exchange 自动创建）：请用 `engine.consume` / `engine.consume_batch`，见下文 RabbitMQ 专节。

### 6. Kafka

- 必填：`topic`。单次最多等待 `8` 秒，读够 `limit` 条或超时即返回。
- **未传 `group_id`**：按 `partition`（默认 `0`）只读不提交位点。`offset = 0` 从最早开始，`< 0` 从最新开始，`> 0` 从指定绝对 offset 开始。
- **传入 `group_id`**：以消费组方式拉取并**自动提交位点**（消费掉消息）。`offset < 0` 从最新开始，否则从最早开始。
- **持续消费且按回调决定是否提交**：请用 `engine.consume`（逐条）或 `engine.consume_batch`（攒批），不要用 `query` + `loop`。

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
- **Kafka**：`""` / `produce`（发消息，见下方）、`create_topic`、`delete_topic`、`alter_topic_config`、`create_partitions`、`delete_consumer_group`、`set_offsets` / `create_consumer_group`。
- **RabbitMQ**：`""` / `publish`（发消息，见下方）、`create_queue`、`delete_queue`、`purge_queue`、`create_exchange`、`delete_exchange`、`bind`、`unbind`。
- **S3**：`put` / `insert` / `update`（`bucket` + `key` + `body` + 可选 `content_type`）、`delete`（`bucket` + `key`）。

### Kafka `produce` 说明

- 引擎级 **长寿命 Writer**（不绑死 Topic，按 `Message.Topic` 写出），进程/引擎关闭时 `Close` 会 flush。
- 默认攒批：`batch_size=5000`、`batch_ms=1000`、`batch_bytes=10MiB`（同步 ACK，适合偶发/管理端）。
- **断线重连**：写出失败 invalidate 后固定等 **1s** 再试（无退避），直到成功或请求 `ctx` 取消。
- 单条：`topic` + `body` + 可选 `key`。
- 批量：`document` 为数组 `{{ topic?, key?, body|value }, ...}`（项内无 `topic` 时用顶层 `topic`）；一次写出。高吞吐循环请用下方 `engine.kafka_writer`。

```lua
-- 单条
engine.mutate("kafka", { op = "produce", topic = "order_events", key = "k1", body = "hello" })

-- 批量（可跨 topic）
engine.mutate("kafka", {
  op = "produce",
  document = {
    { topic = "t1", body = "a" },
    { topic = "t2", key = "k", body = "b" },
  },
})
```

## 返回值结构

| 字段 | 类型 | 说明 |
|---|---|---|
| `affected` | number | 受影响的行数/文档数/消息数 |
| `message` | string | 结果说明或附加信息 |
| `raw` | any | 引擎原始返回（若有） |

---

# `engine.kafka_writer(name [, opts])` 参考

为 Kafka 引擎创建 **脚本级异步 Writer**（生命周期跟当前 Lua 任务）。连续 `write` 按攒批合批；脚本结束 / 点停止退出前自动 **flush + close**（未显式 `close` 也会刷出）。

## 签名

```lua
local w = engine.kafka_writer("kafka", {
  batch_size = 5000,              -- 可选，默认 5000
  batch_ms = 1000,                -- 可选，默认 1000
  batch_bytes = 10 * 1024 * 1024, -- 可选，默认 10MiB
  reconnect_ms = 1000,            -- 可选，写出/flush 失败后固定间隔重连
})
```

## 方法

| 方法 | 说明 |
|---|---|
| `w:write(msg)` / `w:write({msg, ...})` | 写入一条或多条；每条需有 `topic`，可选 `key`、`body`/`value`。失败固定等 `reconnect_ms` 重建再试。返回写入条数。 |
| `w:flush()` | 强制刷出 pending（底层 Close 后重建）；只试一次。 |
| `w:close()` | 尽量 flush **一次**；发不出也退出（不重试）；之后再 `write` 报错。 |

```lua
local w = engine.kafka_writer("kafka")
w:write({ topic = "order_events", key = "k1", body = json.encode({ ok = true }) })
w:write({
  { topic = "t1", body = "a" },
  { topic = "t2", body = "b" },
})
w:flush()
-- w:close() 可选；脚本结束也会自动 close
```

---

# RabbitMQ `publish` 与 `engine.rabbit_writer`

### mutate `publish` 说明

- 引擎级 **长寿命 AMQP + Confirm**（按 vhost 缓存），不再走 management HTTP 发消息；引擎 `Close` 时关闭连接。
- **断线重连**：写出失败会 reset 连接，固定等 **1s** 再试（无退避），直到成功或请求 `ctx` 取消（broker 重启后可继续写进）。
- 单条：`exchange`/`topic` + `key`/`queue`（routing_key）+ `body` + 可选 `content_type`；仅 `queue` 时经 default exchange 投递。
- 批量：`document` 为数组 `{{ exchange?, routing_key|key?, queue?, body|payload, content_type? }, ...}`。高吞吐循环请用 `engine.rabbit_writer`。

```lua
engine.mutate("rabbitmq", {
  op = "publish",
  exchange = "events_ex",
  key = "order.paid",
  body = json.encode({ order_id = 1001 }),
  content_type = "application/json",
})

engine.mutate("rabbitmq", {
  op = "publish",
  document = {
    { exchange = "ex", key = "a", body = "1" },
    { queue = "demo_queue", body = "2" },
  },
})
```

# `engine.rabbit_writer(name [, opts])` 参考

脚本级 RabbitMQ Writer（本地攒批 + AMQP Confirm）。生命周期跟当前 Lua 任务；脚本结束 / 停止前自动 **flush + close**。

```lua
local w = engine.rabbit_writer("rabbitmq", {
  batch_size = 5000,   -- 可选，默认 5000
  batch_ms = 1000,     -- 可选，默认 1000
  reconnect_ms = 1000, -- 可选，写出失败后重连间隔；默认 1000
  vhost = "/",         -- 可选，默认引擎 vhost
})
w:write({ exchange = "events_ex", key = "order.paid", body = "..." })
w:write({
  { exchange = "ex", key = "a", body = "1" },
  { queue = "demo_queue", body = "2" },
})
w:flush()
-- w:close() 可选
```

| 方法 | 说明 |
|---|---|
| `w:write(msg)` / `w:write({msg, ...})` | 入本地缓冲；满 `batch_size` 或距首条满 `batch_ms` 刷出并等 Confirm；失败按 `reconnect_ms` 重试，未成功则放回缓冲。 |
| `w:flush()` | 强制刷出 pending（同样带重连重试）。 |
| `w:close()` | 尽量 flush **一次**；发不出则丢弃未发缓冲并退出（不重试）；之后再 `write` 报错。 |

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

---

# `engine.consume(name, opts, fn)` 参考

支持 **Kafka** 与 **RabbitMQ**。自带常驻循环，写在顶层即可，**不要**再定义 `function loop()`。

## 调用签名

```lua
local committed = engine.consume(name, opts, fn)
```

| 位置 | 参数 | 类型 | 说明 |
|---|---|---|---|
| 1 | `name` | string | 已注册的 **kafka** 或 **rabbitmq** 引擎名 |
| 2 | `opts` | table | 按引擎类型使用不同字段（见下） |
| 3 | `fn` | function | 逐条回调 `function(msg, idx) ... end`，必须放在最后 |

### 引擎选择

- `type: kafka`：消费组 + 位点提交（见下方 Kafka opts）
- `type: rabbitmq`：队列 + ACK；断线 **固定 `reconnect_ms`（默认 1s）重连**；缺 exchange/queue 时按固定默认自动创建并 Bind

## Kafka 专用 `opts`

| 字段 | 类型 | 必填 | 默认值 | 含义 |
|---|---|---|---|---|
| `topic` | string | **是** | 无 | 要消费的 Topic 名称；空字符串会报错。 |
| `group_id` | string | **是** | 无 | Kafka Consumer Group ID；用该组协调分区分配并持久化提交位点。空字符串会报错。同一 `group_id` 多实例会分担分区。 |
| `offset` | number | 否 | 从最早（未传或 `>= 0`） | **初始消费起点，仅当该消费组在对应分区尚无已提交位点时生效**。未传或 `>= 0`：从最早开始；`< 0`（如 `-1`）：从最新开始。已有 committed offset 时**忽略**本字段。此处**不是**绝对位移；重置请用 `op = "set_offsets"`。 |
| `retry_ms` | number | 否 | `1000` | 回调返回 `false` 后，重试同一条之前的等待毫秒数。`<= 0` 回落到默认 `1000`。 |
| `idle_ms` | number | 否 | `500` | 暂无消息（Fetch 超时）时的空闲等待毫秒数。`<= 0` 回落到默认 `500`。 |
| `min_bytes` | number | 否 | `1` | 传给 Kafka Fetch 的 `MinBytes`：broker 至少攒够这么多字节才返回（或等到 `max_wait_ms`）。`1` 表示即使 1 字节消息也会尽快返回。`<= 0` 回落默认。 |
| `max_bytes` | number | 否 | `10000000`（约 10MB） | 传给 Kafka Fetch 的 `MaxBytes`：单次拉取响应体上限。`<= 0` 回落默认。 |
| `max_wait_ms` | number | 否 | `500` | 传给 Kafka Fetch 的 `MaxWait`：为凑齐 `min_bytes` 最多等待的毫秒数。`<= 0` 回落默认。 |
| `commit_batch_size` | number | 否 | `1` | 位点合批：**回调返回 `true` 的消息**攒够该条数后，一次性 `CommitMessages`。`1` = 每条立即提交。`<= 0` 回落 `1`。每个 Reader 各自合批。 |
| `commit_interval_ms` | number | 否 | `0` | 位点合批时间窗：存在尚未刷出的 pending 时，距**首条** pending 超过该毫秒则刷出。`0` = 不按时间合批（只按 `commit_batch_size`）。`< 0` 按 `0` 处理。与 `commit_batch_size` **任一条件满足即刷出**。 |
| `readers` | number | 否 | `1` | 同消费组内并行 **Reader** 数量（最大 `64`）。Kafka 会在组内再均衡分区；多 Reader 并行 Fetch，Lua 回调加锁**串行**调用（单 VM 非并发安全）。`<= 0` 回落 `1`，`> 64` 截断为 `64`。 |

未列出的键会被忽略。停止 / 报错 / 正常返回前会 **flush** 已 `true` 但尚未提交的 pending。

### 位点合批说明

- 只有回调返回 `true` 的消息进入 pending；`false` 重试的消息不会进入合批。
- `commit_batch_size = 1` 且 `commit_interval_ms = 0`：与「每条立刻提交」等价。
- 例如 `commit_batch_size = 50`、`commit_interval_ms = 1000`：满 50 条或距首条 pending 满 1 秒，先到先刷。
- 返回值统计的是**实际已 Commit 成功**的条数（合批刷出后才计入）。

## 回调 `fn(msg, idx)`

| 参数 / 返回 | 类型 | 含义 |
|---|---|---|
| `msg.partition` | number | 消息所在分区号 |
| `msg.offset` | number | 消息在分区内的绝对 offset |
| `msg.key` | string | 消息 Key（无 Key 时为空字符串） |
| `msg.value` | string | 消息 Value（正文）；1 字节乃至空串都会回调 |
| `msg.time` | string | 消息时间戳，RFC3339 字符串 |
| `idx` | number | 从 `1` 起；每拿到一条**新消息**加 1；同一条因 `false` 重试时**不增加** |
| 返回 `true`（或非 `false` / 不写 return） | — | 纳入位点合批（或立即提交），然后拉下一条 |
| 返回 `false` | — | **不**纳入合批；持有同一条，等待 `retry_ms` 后再次调用 `fn` |

回调内抛错（或 `error(...)`）：当前条不纳入合批；会尽量 flush 此前 pending，然后以 Lua 错误结束。

## 停止行为

- 点「停止」：不打断正在执行的回调；回调一返回（无论 `true`/`false`）立刻退出——`true` 先把本条纳入 pending 再 **flush 全部 pending** 后退出，`false` 不纳入本条但仍 flush 旧 pending，且不再重试。
- 空闲等待（`idle_ms`）/ 重试等待（`retry_ms`）中可立即响应停止。
- 超时强停（`lua_stop_timeout_sec`，默认 10 秒）后抛「已取消」（会尽量 flush）。

## 返回值

返回已成功提交到 broker 的消息条数（`number`）。优雅停止时返回停止前已提交（含最后一次 flush）的数量（不抛错）。

## 示例

```lua
-- 顶层直接写；不要再定义 function loop()
local n = engine.consume("kafka", {
  topic = "order_events",           -- 必填
  group_id = "lua_worker",          -- 必填
  offset = -1,                      -- 可选：仅该组无位点时从最新开始
  retry_ms = 1000,                  -- 可选：false 后重试间隔
  idle_ms = 500,                    -- 可选：无消息空闲等待
  min_bytes = 1,                    -- 可选：Fetch MinBytes
  max_bytes = 10000000,             -- 可选：Fetch MaxBytes
  max_wait_ms = 500,                -- 可选：Fetch MaxWait
  commit_batch_size = 50,           -- 可选：满 50 条 true 再提交位点
  commit_interval_ms = 1000,        -- 可选：pending 满 1s 也提交
  readers = 4,                      -- 可选：同组并行 4 个 Reader
}, function(msg, idx)
  print(idx, msg.partition, msg.offset, msg.key, msg.value, msg.time)
  local ok = pcall(function()
    -- 业务处理
  end)
  return ok -- true 纳入合批；false 则 retry_ms 后重试本条
end)
print("committed:", n)
```

---

# `engine.consume_batch(name, opts, fn)` 参考

与 `engine.consume` 相同支持 **Kafka / RabbitMQ**，区别是：**先按条数/时间攒一批，再整批回调、整批提交/ACK**。写在顶层即可，不要再定义 `function loop()`。多 `readers` 时**各攒各的**。

## 调用签名

```lua
local committed = engine.consume_batch(name, opts, fn)
```

| 位置 | 参数 | 类型 | 说明 |
|---|---|---|---|
| 1 | `name` | string | kafka 或 rabbitmq 引擎名 |
| 2 | `opts` | table | 见各引擎字段；另加 `batch_max` / `batch_ms` |
| 3 | `fn` | function | `function(msgs, batch_idx) ... end` |

## 批量专用字段

| 字段 | 类型 | 必填 | 默认值 | 含义 |
|---|---|---|---|---|
| `batch_max` | number | 否 | `100` | 一批最多攒几条；`<=0` 回落 100；上限 `10000` |
| `batch_ms` | number | 否 | `1000` | 从本批**首条**起最多再等多少毫秒；超时则有多少交多少（至少 1 条才回调）；`<=0` 回落 1000 |

攒批结束（先到先交付）：`#msgs >= batch_max` **或** 距首条已满 `batch_ms`。

## 与 `consume` 共用的字段（按引擎）

- **Kafka**：`topic`、`group_id`（必填）、`offset`、`retry_ms`、`idle_ms`、`min_bytes`、`max_bytes`、`max_wait_ms`、`readers`；**忽略** `commit_batch_size` / `commit_interval_ms`
- **RabbitMQ**：`queue`、`exchange`（必填）、`routing_key`、`vhost`/`database`、`prefetch`、`reconnect_ms`、`retry_ms`、`idle_ms`、`readers`（见下方 RabbitMQ 专节）

### `readers`：各攒各的

每个 Reader **独立**维护自己的攒批缓冲与计时，**不会**跨 Reader 拼成一个大 batch。Kafka 分区由同 `group_id` 再均衡；RabbitMQ 各连独立 channel；Lua 回调加锁串行。

## 回调 `fn(msgs, batch_idx)`

| 参数 / 返回 | 含义 |
|---|---|
| `msgs` | 数组；字段同对应引擎的单条 `msg` |
| `batch_idx` | 从 1 起；每交付一批新数据 +1；同一批因 `false` 重试不增加 |
| 返回 `true` | **整批** Commit / ACK 后继续攒下一批 |
| 返回 `false` | **整批不确认**；`retry_ms` 后用同一批再调 `fn` |

## 停止行为

- 攒批中点停止：已 Fetch 但未交付回调的消息 **不回调、不提交**（RabbitMQ 对已 Fetch 未 ACK 的尽力 `Nack(requeue=true)`）。
- 回调中不打断；返回后可停——`true` 先整批确认再退，`false` 不确认不重试。

## 返回值

已成功提交/ACK 的**消息条数**（不是批次数）。

## 示例（Kafka）

```lua
local n = engine.consume_batch("kafka", {
  topic = "order_events",
  group_id = "lua_batch_worker",
  batch_max = 200,   -- 最多攒 200 条
  batch_ms = 2000,   -- 最多攒 2s
  readers = 2,       -- 两个 Reader 各攒各的
}, function(msgs, batch_idx)
  print("batch", batch_idx, "size", #msgs)
  local ok = pcall(handle_batch, msgs)
  return ok
end)
print("committed:", n)
```

---

# RabbitMQ：`consume` / `consume_batch` 专用说明

持续消费请优先用 `engine.consume` / `engine.consume_batch`（勿再手写 `query` + `loop`）。broker 重启或闪断后，任务**无需人工重启**即可按固定间隔重连继续消费。

## RabbitMQ 专用 opts

| 字段 | 类型 | 必填 | 默认值 | 含义 |
|---|---|---|---|---|
| `queue` | string | **是** | 无 | 队列名；空则报错 |
| `exchange` | string | **是** | 无 | 绑定的交换机名；不存在则自动创建，并 `QueueBind` 到 `queue` |
| `routing_key` | string | 否 | `""` | 绑定路由键 |
| `vhost` | string | 否 | 见下 | vhost；优先于 `database` |
| `database` | string | 否 | 数据源 `database`，再否则 `/` | 与 query 一致，表示 vhost |
| `prefetch` | number | 否 | `consume`→`10`；`consume_batch`→`batch_max` | channel QoS prefetch；`<=0` 回落默认 |
| `reconnect_ms` | number | 否 | `1000` | 断线重连固定间隔（毫秒），**不退避** |

共用：`retry_ms`（默认 1000）、`idle_ms`（默认 500）、`readers`（默认 1，最大 64）；batch 另加 `batch_max`、`batch_ms`。

Kafka 专用字段（`topic` / `group_id` / `offset` / Fetch / commit_*）在 RabbitMQ 下**忽略**。

### 自动建资源（固定参数，不可配置）

每次建连 / 重连、`Consume` 前都会 ensure：

1. Exchange：不存在则创建 — `type=topic`, `durable=true`, `autoDelete=false`, `internal=false`
2. Queue：不存在则创建 — `durable=true`, `autoDelete=false`, `exclusive=false`
3. `QueueBind(queue, exchange, routing_key)`（幂等）

不存在 `queue_durable` 等可选开关。

## 回调消息字段（与 Kafka 对照）

| 字段 | RabbitMQ | Kafka 对照 |
|---|---|---|
| `exchange` | 来源交换机 | — |
| `routing_key` | 路由键 | — |
| `key` | 同 `routing_key` | 消息 Key |
| `value` | 消息体字符串 | 消息 Value |
| `body` | 同 `value` | — |
| `content_type` | Content-Type | — |
| `redelivered` | 是否重投递 | — |
| `time` | RFC3339；无则空串 | 时间戳 RFC3339 |

## ACK / 重试 / 停止 / 重连 / at-least-once

| 行为 | 说明 |
|---|---|
| 回调 `true` | ACK 本条；batch 为**整批 ACK** |
| 回调 `false` | 不 ACK，持有同一条/同一批，`retry_ms` 后重试 |
| 用户停止 | 不打断回调；返回后退出。连接仍可用时对未 ACK 做 `Nack(requeue=true)` |
| 攒批中停止 | 未交付批次不回调；已 Fetch 未 ACK 的全部 requeue |
| 断线 | 清空本 reader 内存未确认态；broker 对未 ACK 自动 requeue；固定 `reconnect_ms`（默认 1s）后重连，重新 ensure + Consume |
| 回调中断线 | 等回调返回后再重连；`true` 但连接已死则无法 Ack——依赖 broker requeue（**at-least-once**） |
| `readers` | 每个 Reader 独立 channel / consumer tag，**各拉各的 / 各攒各的**；某 reader 断线只重连自己 |

## 示例

```lua
-- 逐条（broker 重启后自动重连继续消费）
engine.consume("rabbitmq", {
  queue = "orders",
  exchange = "orders_ex",     -- 必填；不存在则自动建 topic/durable 并 Bind
  routing_key = "order.*",    -- 可选，默认 ""
  prefetch = 20,
  readers = 2,
  reconnect_ms = 1000,
}, function(msg, idx)
  print(msg.routing_key, msg.value)
  return true -- ACK；false 则不 ACK，retry_ms 后重试
end)

-- 攒批（每个 reader 各攒各的）
engine.consume_batch("rabbitmq", {
  queue = "orders",
  exchange = "orders_ex",
  routing_key = "order.*",
  batch_max = 100,
  batch_ms = 1000,
  readers = 2,
}, function(msgs, batch_idx)
  return pcall(handle_batch, msgs) -- true 整批 ACK
end)
```
