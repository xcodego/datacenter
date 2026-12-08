# jsonsql JSON 转换性能测试报告

- 生成时间: 2026-12-08 15:17:35
- 范围: **仅 JSON 行级转换**（CDC/嵌套投影），不含聚合 JOIN
- 环境: `go test -bench` / `testing.Benchmark`

## 场景说明

| 场景 | 行数 | SQL 特征 |
|---|---:|---|
| CDC_Complex_* | 1k/10k | coalesce/json_extract/json_set/sprintf/md5/case/upper/cast + WHERE op |
| Nested_Heavy_* | 1k/10k | 深路径/数组下标/`->`/`->>`/json_set/sprintf + WHERE |
| CDC_Light_10k | 10k | 轻量投影（对照） |
| SingleObject_Complex | 1 | 单事件 object 路径 |

## 指标说明

| 指标 | 含义 |
|---|---|
| **rows/s** | 每秒处理多少行 JSON。按「单次 `Run` 的输入行数 ÷ 单次耗时」估算，越高越好。 |
| **ns/op** | 每次 `Run`（处理整批输入）平均耗时，单位纳秒（1s = 1e9 ns）。越低越好。 |
| **B/op** | 每次 `Run` 平均新分配多少字节内存。越高说明 GC 压力越大。 |
| **allocs/op** | 每次 `Run` 平均发生多少次内存分配。次数多通常伴随更多 GC。 |
| **吞吐 MB/s** | 每秒处理多少兆字节输入 JSON（按输入 `[]byte` 长度计）。越高越好。 |

关系简记：`rows/s ≈ 输入行数 / (ns/op / 1e9)`；同一场景下行数放大时，若 rows/s 接近，说明近似线性扩展。

## 结果（优化后）

| 场景 | 输入行数 | rows/s | ns/op | B/op | allocs/op | 吞吐 MB/s |
|---|---:|---:|---:|---:|---:|---:|
| CDC_Complex_1k | 1000 | 281900 | 3547360 | 15158884 | 103164 | 80.03 |
| CDC_Complex_10k | 10000 | 323014 | 30958424 | 158331400 | 1033802 | 92.99 |
| Nested_Heavy_1k | 1000 | 485389 | 2060202 | 6787537 | 40154 | 90.55 |
| Nested_Heavy_10k | 10000 | 548642 | 18226835 | 71455647 | 400641 | 103.40 |
| CDC_Light_10k | 10000 | 631760 | 15828808 | 45035900 | 196147 | 181.87 |
| SingleObject_Complex | 1 | 149566 | 6686 | 14330 | 103 | 34.52 |

## 优化前后对比

优化内容：手写 JSON 扫描器（字符串零拷贝）+ 按 `keepKeys` 跳过未引用顶层字段 + arena + 手写 encode（去掉 `json.Marshal`）。

| 场景 | 优化前 rows/s | 优化后 rows/s | 倍率 | 优化前 allocs/op | 优化后 allocs/op | allocs 倍率 |
|---|---:|---:|---:|---:|---:|---:|
| CDC_Complex_1k | 110635 | 281900 | 2.55x | 306955 | 103164 | 0.34x |
| CDC_Complex_10k | 118983 | 323014 | 2.71x | 3072879 | 1033802 | 0.34x |
| Nested_Heavy_1k | 182948 | 485389 | 2.65x | 174064 | 40154 | 0.23x |
| Nested_Heavy_10k | 195341 | 548642 | 2.81x | 1739424 | 400641 | 0.23x |
| CDC_Light_10k | 227539 | 631760 | 2.78x | 1475682 | 196147 | 0.13x |
| SingleObject_Complex | 73217 | 149566 | 2.04x | 305 | 103 | 0.34x |

## 复杂 CDC SQL（摘要）

```sql
SELECT
  coalesce(after.id, before.id) AS id,
  coalesce(after.user, before.user) AS user_name,
  upper(coalesce(after.status, before.status)) AS status,
  cast(coalesce(after.amt, before.amt) AS decimal) AS amount,
  ifnull(json_extract(coalesce(after.ext, before.ext), '$.city'), '') AS city,
  json_extract(coalesce(after.ext, before.ext), '$.nested.b.c') AS nest_c,
  coalesce(after.tags, before.tags) AS tags,
  if(op='d', 'DELETE', if(op='c', 'INSERT', 'UPDATE')) AS dml,
  sprintf('%v:%v:%v', source.db, source.table, coalesce(after.id, before.id)) AS route_key,
  md5(concat(coalesce(after.user, before.user), '-', cast(coalesce(after.id, before.id) AS char))) AS user_hash,
  json_set(coalesce(after.ext, before.ext), '$.flag', if(coalesce(after.amt, before.amt) > 20, 'H', 'L')) AS ext2,
  case op when 'c' then 1 when 'u' then 2 when 'd' then 3 else 0 end AS op_ord
WHERE op IN ('c','u','d')
```

## 嵌套投影 SQL（摘要）

```sql
SELECT
  id,
  payload.user.name AS name,
  payload.user.age AS age,
  payload.user.addr.city AS city,
  tags[0] AS t0,
  tags[3] AS t3,
  payload->'$.user.name' AS arrow_name,
  payload->>'$.items[0].sku' AS sku0,
  json_length(payload.items) AS item_cnt,
  sprintf('%v<%v>', lower(payload.user.name), payload.user.age) AS label,
  json_set(payload, '$.user.age', payload.user.age + 1) AS aged,
  if(payload.user.age >= 18 AND tags[0] = 'a', 'ok', 'no') AS gate
WHERE payload.user.age BETWEEN 18 AND 50 AND id % 2 = 0
```

## 解读

- 纯 Go 压榨：扫描器 + keepKeys skip + 手写 encode，对比上表「优化前后」
- 复杂 CDC 含多次 JSON 路径、`json_set`、`md5`、`sprintf`，仍重于 Light 对照
- 单 object 场景看的是「单条 CDC 事件」延迟（`ns/op`），不是批吞吐
