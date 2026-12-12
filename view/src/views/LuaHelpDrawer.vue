<template>
  <el-drawer
    :model-value="modelValue"
    title="LUA 脚本帮助文档"
    size="960px"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <div class="help-layout">
      <aside class="help-nav">
        <div
          v-for="sec in helpSections"
          :key="sec.id"
          class="help-nav-item"
          :class="{ active: activeId === sec.id }"
          @click="activeId = sec.id"
        >
          {{ sec.title }}
        </div>
      </aside>

      <div class="help-body">
        <!-- 1. 输出与流程控制 -->
        <div v-if="activeId === 'io'" class="help-section">
          <h3>输出与流程控制</h3>
          <p class="help-desc">
            脚本运行在独立的 <strong>Lua 5.1</strong>（<code>gopher-lua</code>）沙箱中，每次执行拥有全新状态，互不干扰。
          </p>

          <h4>可用标准库与沙箱限制</h4>
          <table class="help-table">
            <thead>
              <tr><th>类别</th><th>内容</th><th>说明</th></tr>
            </thead>
            <tbody>
              <tr><td>已开放</td><td><code>base</code>、<code>table</code>、<code>string</code>、<code>math</code>、<code>coroutine</code></td><td>完整 Lua 5.1 标准库（已移除 <code>dofile</code> / <code>loadfile</code>）</td></tr>
              <tr><td>安全 os</td><td><code>os.time</code>、<code>os.clock</code>、<code>os.date</code>、<code>os.difftime</code></td><td>仅保留时间函数，禁止 <code>os.execute</code> / <code>os.remove</code> / <code>os.getenv</code></td></tr>
              <tr><td>已禁用</td><td><code>io</code>、<code>package</code>、<code>debug</code></td><td>禁止读写本地文件、加载外部模块与调试注入</td></tr>
              <tr><td>循环与停止</td><td>可选 <code>function loop()</code> + <code>sleep(ms)</code></td><td>定义全局 <code>function loop()</code> 后由引擎自动循环调用；点击「停止」立即唤醒 <code>sleep</code>，本轮 <code>loop()</code> 结束后优雅退出；超过 <code>lua_stop_timeout_sec</code>（默认 10 秒）未退出则强制中断</td></tr>
            </tbody>
          </table>

          <h4>长期运行与编辑限制</h4>
          <p>每个 Lua script 都是服务端长期运行的后台任务，关闭或刷新页面不会中断任务，服务重启后也会自动恢复之前运行中的任务。</p>
          <ul>
            <li><strong>运行中只读</strong>：任务处于 <code>running</code> 或 <code>stopping</code> 状态时，编辑器只读且后端禁止修改脚本代码；需先点击「停止」，停止后方可编辑保存（支持 <code>⌘/Ctrl+S</code>）。</li>
            <li><strong>print / report 折叠面板</strong>：默认收起，输出均持久化保存在服务端（<code>print</code> 最多保留最新 <strong>10,000 行</strong>，超出自动删除最早记录）。仅在展开面板时拉取历史并实时推送，均支持手动清空。</li>
          </ul>

          <h4>执行模型：顶层初始化 + 可选 function loop()</h4>
          <p>引擎内置了任务主循环，脚本无需手写 <code>while</code> 循环，支持两种写法：</p>
          <ul>
            <li><strong>一次性脚本（不定义 <code>loop</code>）</strong>：直接编写顶层代码，启动后顺序执行一次，执行完毕任务自动变为 <code>stopped</code>。</li>
            <li><strong>长期运行任务（定义全局 <code>function loop()</code>）</strong>：顶层代码在启动时只执行一次（适合初始化变量、配置和工具函数）；随后引擎会持续循环调用 <code>loop()</code>，直到点击「停止」或 <code>loop()</code> 显式 <code>return false</code> 主动结束任务。</li>
            <li><strong><code>sleep(ms)</code> 与优雅停止</strong>：在 <code>loop()</code> 中调用 <code>sleep(ms)</code> 控制轮询间隔；点击「停止」时正在等待的 <code>sleep(ms)</code> 会立刻正常返回（不抛错），当前这一轮 <code>loop()</code> 结束后引擎自动退出循环。若超过停止超时时间（默认 10 秒）仍未退出，服务端将强制中止 VM。</li>
            <li><strong>与 <code>timer</code> 的区别</strong>：简单轮询/消息消费推荐用 <code>function loop()</code> + <code>sleep(ms)</code>；固定间隔或 Cron 定时任务可直接把 <code>timer.every</code> / <code>timer.cron</code> 写在顶层，无需再定义 <code>loop()</code>。</li>
          </ul>
          <pre class="help-code">-- 顶层初始化（启动时只执行一次）
local round = 0

-- 引擎自动循环调用 loop()，直到点击「停止」或 return false
function loop()
  round = round + 1
  local ok, res = pcall(engine.query, "mysql", "SELECT NOW() AS ts")
  if ok then
    print("第", round, "轮成功:", res.rows[1][1])
    report({ round = round, db_time = res.rows[1][1], updated_at = os.date("%H:%M:%S") })
  else
    print("第", round, "轮失败:", res)
  end
  -- 返回 false 可主动正常结束任务，例如：if round >= 100 then return false end
  sleep(5000) -- 点击「停止」时会立刻唤醒，本轮结束后引擎退出循环
end</pre>

          <h4>timer 定时器模块</h4>
          <p>内置 <code>timer</code> 模块支持延迟执行、固定间隔循环以及 Cron 定时任务，所有定时器都会自动响应点击「停止」并优雅退出，回调返回 <code>false</code> 也可主动结束。</p>
          <table class="help-table">
            <thead>
              <tr><th>函数</th><th>参数</th><th>说明</th></tr>
            </thead>
            <tbody>
              <tr><td><code>timer.after(ms, fn)</code></td><td>毫秒数、回调函数</td><td>延迟 <code>ms</code> 毫秒后执行一次 <code>fn()</code>；若等待期间任务停止则取消执行并返回 <code>false</code></td></tr>
              <tr><td><code>timer.every(ms, fn [, immediate])</code></td><td>间隔毫秒、回调、是否立即执行</td><td>每隔 <code>ms</code> 毫秒执行一次 <code>fn(tick)</code>（<code>tick</code> 从 1 递增）；<code>immediate=true</code> 时先立刻执行一次；回调返回 <code>false</code> 或停止任务时退出</td></tr>
              <tr><td><code>timer.cron(expr, fn)</code></td><td>5 位或 6 位 Cron 表达式、回调</td><td>按本地时间定时触发 <code>fn(tick)</code>：5 位为 <code>分 时 日 月 周</code>，6 位为 <code>秒 分 时 日 月 周</code>，支持 <code>*</code>、<code>*/n</code>、<code>a-b</code>、<code>a,b</code></td></tr>
            </tbody>
          </table>
          <pre class="help-code">-- 1. 延迟 3 秒执行一次
timer.after(3000, function()
  print("3 秒后执行")
end)

-- 2. 每 5 秒执行一次（第 3 个参数 true 表示启动后先立即执行一次）
timer.every(5000, function(tick)
  print("第", tick, "次", os.date("%H:%M:%S"))
  -- 返回 false 可主动停止定时器
end, true)

-- 3. Cron 定时：每分钟第 0 秒执行（5 位）或每 10 秒执行（6 位）
timer.cron("*/10 * * * * *", function(tick)
  print("cron 触发", tick, os.date("%Y-%m-%d %H:%M:%S"))
end)</pre>

          <h4>print(...)</h4>
          <p>标准输出。将所有参数用制表符 <code>\t</code> 拼接为一行，保存在服务端（最多保留最新 10,000 行），展开 <code>print 输出</code> 面板时实时追加显示。其中 <strong>table 会自动转为单行 JSON</strong>（不输出内存地址），循环引用与函数分别显示为 <code>"&lt;循环引用&gt;"</code>、<code>"&lt;function&gt;"</code>。</p>
          <pre class="help-code">print("任务开始", os.date("%Y-%m-%d %H:%M:%S"))
print("count =", 42, "ok =", true, "empty =", nil)
-- table 直接打印即为 JSON
print("row:", { a = 1, b = { 2, 3 } })   -- row:	{"a":1,"b":[2,3]}</pre>

          <h4>report(val)</h4>
          <p>结构化结果输出。实时推送到下方<strong>右侧</strong>面板，<strong>多次调用会覆盖</strong>上一次内容。</p>
          <table class="help-table">
            <thead>
              <tr><th>传入数据类型</th><th>右侧渲染方式</th><th>说明</th></tr>
            </thead>
            <tbody>
              <tr><td><code>{ columns = {...}, rows = { {...} } }</code></td><td><code>el-table</code> 表格（可切 JSON）</td><td>直接兼容 SQL 引擎 <code>engine.query</code> 返回值</td></tr>
              <tr><td><code>{ docs = { {...}, ... } }</code></td><td><code>el-table</code> 表格（可切 JSON）</td><td>直接兼容 MongoDB / ES <code>engine.query</code> 返回值</td></tr>
              <tr><td>对象数组 <code>{ {k=v}, {k=v} }</code></td><td><code>el-table</code> 表格（可切 JSON）</td><td>自动汇总所有对象键作为表头列</td></tr>
              <tr><td>普通 table / 嵌套数组</td><td>格式化 JSON</td><td>缩进 2 空格高亮展示</td></tr>
              <tr><td>字符串 / 数字 / 布尔 / <code>nil</code></td><td>标量文本</td><td>直接展示值本身</td></tr>
            </tbody>
          </table>
          <pre class="help-code">-- 进度覆盖更新
report({ stage = "fetching", progress = "50%" })
sleep(500)
-- 最终输出结构化表格
report({
  { id = 1, name = "Alice", score = 98, active = true },
  { id = 2, name = "Bob",   score = 87, active = false },
})</pre>

          <h4>sleep(ms) 与错误捕获（pcall）</h4>
          <p><code>sleep(ms)</code> 休眠指定毫秒数并响应取消；引擎调用或 JSON 解析失败时会抛出 Lua 错误，可用 <code>pcall</code> 捕获避免中断整个脚本。</p>
          <pre class="help-code">for i = 1, 5 do
  local ok, res = pcall(engine.query, "mysql", "SELECT NOW() AS ts")
  if ok then
    print("第", i, "次成功:", res.rows[1][1])
    report(res)
  else
    print("第", i, "次失败:", res)
  end
  sleep(1000)
end</pre>
        </div>

        <!-- 2. 定时器模块 -->
        <div v-else-if="activeId === 'timer'" class="help-section">
          <h3>定时器模块（timer）</h3>
          <p class="help-desc">
            内置 <code>timer</code> 模块用于编写周期巡检、延迟触发和 Cron 定时任务。所有定时器都会自动响应点击「停止」并优雅退出，直接写在顶层即可，无需定义 <code>function loop()</code>。
          </p>

          <h4>API 速查</h4>
          <table class="help-table">
            <thead>
              <tr><th>函数</th><th>参数</th><th>返回值与退出条件</th></tr>
            </thead>
            <tbody>
              <tr>
                <td><code>timer.after(ms, fn)</code></td>
                <td><code>ms</code>: 延迟毫秒数；<code>fn()</code>: 回调函数</td>
                <td>等待 <code>ms</code> 后执行一次并返回 <code>true</code>；等待期间点击「停止」则取消执行并返回 <code>false</code></td>
              </tr>
              <tr>
                <td><code>timer.every(ms, fn [, immediate])</code></td>
                <td><code>ms</code>: 间隔毫秒（&gt; 0）；<code>fn(tick)</code>: 回调；<code>immediate</code>: 是否先立即执行（默认 <code>false</code>）</td>
                <td>每轮传入递增序号 <code>tick</code>（从 1 开始）；回调返回 <code>false</code> 或点击「停止」时退出并返回总执行次数</td>
              </tr>
              <tr>
                <td><code>timer.cron(expr, fn)</code></td>
                <td><code>expr</code>: 5 位或 6 位 Cron 表达式；<code>fn(tick)</code>: 回调</td>
                <td>按服务器本地时间定时触发；回调返回 <code>false</code> 或点击「停止」时退出并返回总执行次数</td>
              </tr>
            </tbody>
          </table>

          <h4>Cron 表达式格式</h4>
          <p>支持 <strong>5 位</strong>（<code>分 时 日 月 周</code>，默认第 0 秒触发）与 <strong>6 位</strong>（<code>秒 分 时 日 月 周</code>），字段支持 <code>*</code>、<code>*/n</code>、<code>a-b</code>、<code>a-b/n</code>、<code>a,b,c</code>（周 <code>0</code> 和 <code>7</code> 均代表周日）。</p>
          <table class="help-table">
            <thead>
              <tr><th>表达式</th><th>位数</th><th>触发时机</th></tr>
            </thead>
            <tbody>
              <tr><td><code>*/10 * * * * *</code></td><td>6 位</td><td>每 10 秒触发一次（0, 10, 20, 30, 40, 50 秒）</td></tr>
              <tr><td><code>0 */5 * * * *</code></td><td>6 位</td><td>每 5 分钟的第 0 秒触发</td></tr>
              <tr><td><code>* * * * *</code></td><td>5 位</td><td>每分钟第 0 秒触发</td></tr>
              <tr><td><code>*/5 * * * *</code></td><td>5 位</td><td>每 5 分钟触发一次</td></tr>
              <tr><td><code>0 9 * * 1-5</code></td><td>5 位</td><td>每周一至周五 09:00 触发</td></tr>
              <tr><td><code>30 2 1 * *</code></td><td>5 位</td><td>每月 1 日 02:30 触发</td></tr>
            </tbody>
          </table>

          <h4>完整示例：延迟 + 周期巡检</h4>
          <pre class="help-code">-- 启动后先延迟 2 秒再进入周期巡检
local ok = timer.after(2000, function()
  print("预热完成，开始巡检")
end)
if not ok then
  print("预热阶段已停止")
  return
end

-- 每 5 秒查一次数据库，启动立即执行第 1 次
local total = timer.every(5000, function(tick)
  local qok, res = pcall(engine.query, "mysql", "SELECT NOW() AS ts")
  if qok then
    print("第", tick, "次:", res.rows[1][1])
    report({ tick = tick, db_time = res.rows[1][1], updated_at = os.date("%H:%M:%S") })
  else
    print("第", tick, "次失败:", res)
  end
  -- 如需跑满 100 次自动停止：if tick >= 100 then return false end
end, true)

print("巡检结束，共执行", total, "次")</pre>

          <h4>完整示例：Cron 定时汇总</h4>
          <pre class="help-code">-- 每分钟第 0 秒统计一次订单量
timer.cron("* * * * *", function(tick)
  local ok, res = pcall(engine.query, "mysql", "SELECT COUNT(*) AS cnt FROM orders")
  if ok then
    local cnt = res.rows[1][1]
    print(os.date("%Y-%m-%d %H:%M:%S"), "订单总数:", cnt)
    report({ tick = tick, orders = cnt, time = os.date("%H:%M:%S") })
  else
    print("查询失败:", res)
  end
end)</pre>

          <h4>注意事项</h4>
          <ul>
            <li><code>timer.every</code> 和 <code>timer.cron</code> 会阻塞当前脚本直到退出，因此不要在同一脚本里并发调用两个无限循环定时器；建议每个定时任务单独建一个 script。</li>
            <li>如果回调函数内部抛出未捕获异常，会中止定时器并将任务状态置为 <code>error</code>；建议用 <code>pcall</code> 包裹外部引擎调用。</li>
          </ul>
        </div>

        <!-- 3. 高效 JSON -->
        <div v-else-if="activeId === 'json'" class="help-section">
          <h3>高效 JSON 模块（json）</h3>
          <p class="help-desc">底层使用 Go 高性能库 <code>github.com/goccy/go-json</code>，直接与 Lua 值互转。</p>

          <h4>类型映射规则</h4>
          <table class="help-table">
            <thead>
              <tr><th>Lua 类型</th><th>JSON 类型</th><th>注意事项</th></tr>
            </thead>
            <tbody>
              <tr><td><code>nil</code></td><td><code>null</code></td><td>table 中值为 <code>nil</code> 的键在 Lua 中等同不存在，不会输出</td></tr>
              <tr><td><code>boolean</code></td><td><code>true</code> / <code>false</code></td><td>一对一映射</td></tr>
              <tr><td><code>number</code></td><td>整数 / 浮点数</td><td>整数值自动输出为整数（无多余 <code>.0</code>）</td></tr>
              <tr><td>连续 <code>1..n</code> 整数键 table</td><td>JSON 数组 <code>[...]</code></td><td>若混有字符串键或索引不连续，会转为 JSON 对象</td></tr>
              <tr><td>空 table <code>{}</code></td><td>JSON 对象 <code>{}</code></td><td>Lua 无法区分空数组与空对象，默认编码为 <code>{}</code></td></tr>
            </tbody>
          </table>

          <h4>json.encode(val)</h4>
          <pre class="help-code">local raw = json.encode({
  user = "alice",
  age = 28,
  roles = { "admin", "ops" },
  meta = { region = "cn-east" },
})
print(raw)</pre>

          <h4>json.decode(str)</h4>
          <pre class="help-code">local ok, data = pcall(json.decode, '{"code":0,"items":[{"id":1},{"id":2}]}')
if not ok then
  print("JSON 格式错误:", data)
  return
end
print("item count:", #data.items)
report(data.items)</pre>
        </div>

        <!-- 3. Engine 通用 API -->
        <div v-else-if="activeId === 'engine_api'" class="help-section">
          <h3>Engine 通用 API（engine）</h3>
          <p class="help-desc">
            全局 <code>engine</code> 模块直接复用后端 <code>engine.Registry</code>，支持读写本系统 <code>config.yaml</code> 中配置的所有数据源。
            调用失败时抛出 Lua 错误，可用 <code>pcall</code> 捕获。
          </p>

          <h4>函数签名</h4>
          <table class="help-table">
            <thead>
              <tr><th>函数</th><th>参数</th><th>返回值</th></tr>
            </thead>
            <tbody>
              <tr><td><code>engine.list()</code></td><td>无</td><td><code>{ { name=..., type=... }, ... }</code></td></tr>
              <tr><td><code>engine.browse(name, path)</code></td><td><code>name</code>: 引擎名；<code>path</code>: <code>BrowsePath</code> table（可省）</td><td><code>{ nodes = { { id, name, kind, leaf, meta }, ... } }</code></td></tr>
              <tr><td><code>engine.query(name, req)</code></td><td><code>name</code>: 引擎名；<code>req</code>: SQL 字符串或 <code>QueryRequest</code> table</td><td><code>{ columns, rows, docs, raw, limit, offset, has_more, message }</code></td></tr>
              <tr><td><code>engine.mutate(name, req)</code></td><td><code>name</code>: 引擎名；<code>req</code>: SQL 字符串或 <code>MutateRequest</code> table</td><td><code>{ affected, message, raw }</code></td></tr>
              <tr><td><code>engine.kafka_writer(name [, opts])</code></td><td><code>name</code>: kafka 引擎名；<code>opts</code> 可选 <code>batch_size</code>/<code>batch_ms</code>/<code>batch_bytes</code>/<code>reconnect_ms</code>（默认 5000 / 1000 / 10MiB / 1000）</td><td>脚本级 Writer；失败固定间隔重连；<code>close</code> 只 flush 一次</td></tr>
              <tr><td><code>engine.rabbit_writer(name [, opts])</code></td><td><code>name</code>: rabbitmq 引擎名；<code>opts</code> 可选 <code>batch_size</code>/<code>batch_ms</code>/<code>reconnect_ms</code>/<code>vhost</code>（默认 5000 / 1000 / 1000 / 引擎 vhost）</td><td>脚本级 Writer；本地攒批 + Confirm + 断线重连；脚本结束自动 flush</td></tr>
              <tr><td><code>engine.stream(name, sql, opts, fn)</code></td><td><code>name</code>: SQL 引擎名；<code>sql</code>: SELECT 语句；<code>opts</code>: <code>{ cursor = "id", batch = 2000 }</code>（<code>cursor</code> 必填）；<code>fn(row, idx)</code>: 逐行回调，放在最后</td><td>已读取总行数（<code>number</code>），回调返回 <code>false</code> 可提前停止</td></tr>
              <tr><td><code>engine.consume(name, opts, fn)</code></td><td><code>name</code>: <strong>kafka</strong> 或 <strong>rabbitmq</strong> 引擎名；<code>opts</code> 按引擎分表（见下方）；<code>fn(msg, idx)</code>: 逐条回调（自带常驻循环，勿再写 <code>loop</code>）</td><td>已 Commit/ACK 成功条数；回调 <code>true</code> 确认，<code>false</code> 则 <code>retry_ms</code> 后重试本条</td></tr>
              <tr><td><code>engine.consume_batch(name, opts, fn)</code></td><td><code>name</code>: kafka / rabbitmq；<code>opts</code> 含 <code>batch_max</code>/<code>batch_ms</code> 等（见下方）；<code>fn(msgs, batch_idx)</code>: 整批回调</td><td>已确认<strong>消息</strong>条数；<code>true</code> 整批提交/ACK，<code>false</code> 整批重试；多 <code>readers</code> 各攒各的</td></tr>
            </tbody>
          </table>

          <h4>QueryRequest 字段速查（engine.query）</h4>
          <p>支持简写 <code>engine.query(name, sqlStr)</code>，等价于 <code>{ sql = sqlStr }</code>；各引擎只读取自己关心的字段，其余忽略。</p>
          <table class="help-table">
            <thead>
              <tr><th>字段</th><th>适用引擎</th><th>含义</th></tr>
            </thead>
            <tbody>
              <tr><td><code>limit</code></td><td>通用</td><td>最多返回行数/文档数，默认 100，最大 1000</td></tr>
              <tr><td><code>offset</code></td><td>通用</td><td>跳过行数/文档数或起始 offset（SQL 只截取结果集，不改写 SQL）</td></tr>
              <tr><td><code>sql</code></td><td>SQL 类</td><td>SQL 查询语句（MySQL / TiDB / Doris / ClickHouse / RisingWave）</td></tr>
              <tr><td><code>command</code></td><td>Redis / Mongo / RabbitMQ</td><td>Redis 完整命令字符串（如 <code>"HGETALL k"</code>）；Mongo 支持 <code>count</code> / <code>distinct</code> / <code>aggregate</code>；RabbitMQ 留空为预览，<code>ack</code>/<code>consume</code> 为消费</td></tr>
              <tr><td><code>key</code></td><td>Redis / S3</td><td>Redis 未传 <code>command</code> 时默认执行 <code>GET key</code>；S3 对象 key</td></tr>
              <tr><td><code>bucket</code></td><td>S3</td><td>S3 桶名</td></tr>
              <tr><td><code>database</code></td><td>Mongo / RabbitMQ</td><td>Mongo 库名；RabbitMQ vhost（默认 <code>/</code>）</td></tr>
              <tr><td><code>collection</code></td><td>Mongo</td><td>集合名（必填）</td></tr>
              <tr><td><code>filter</code> / <code>projection</code> / <code>sort</code></td><td>Mongo</td><td>find 条件、投影与排序（直接传 Lua table）</td></tr>
              <tr><td><code>pipeline</code> / <code>field</code></td><td>Mongo</td><td>聚合管道数组 / <code>distinct</code> 字段名</td></tr>
              <tr><td><code>index</code> / <code>dsl</code></td><td>Elasticsearch</td><td>索引名（必填）与 Search DSL（不传时默认 <code>match_all</code>）</td></tr>
              <tr><td><code>queue</code></td><td>RabbitMQ</td><td>队列名（必填）</td></tr>
              <tr><td><code>topic</code> / <code>partition</code> / <code>group_id</code></td><td>Kafka</td><td>Topic（必填）、分区号（默认 0）、消费组（传入后会提交位点）</td></tr>
            </tbody>
          </table>

          <h4>MutateRequest 字段速查（engine.mutate）</h4>
          <p>支持简写 <code>engine.mutate(name, sqlStr)</code>，等价于 <code>{ op = "sql", sql = sqlStr }</code>；返回 <code>{ affected, message, raw }</code>。</p>
          <table class="help-table">
            <thead>
              <tr><th>字段</th><th>适用引擎</th><th>含义</th></tr>
            </thead>
            <tbody>
              <tr><td><code>op</code></td><td>非 SQL 引擎</td><td>操作类型：Redis(<code>set</code>/<code>del</code>)、Mongo(<code>insertOne</code>/<code>insertMany</code>/<code>updateOne</code>/<code>updateMany</code>/<code>replaceOne</code>/<code>deleteOne</code>/<code>deleteMany</code>/<code>createIndex</code>/<code>dropIndex</code>)、ES(<code>create_index</code>/<code>put_mapping</code>/<code>delete_index</code>/<code>index</code>/<code>update</code>/<code>delete</code>)、Kafka(<code>produce</code>/<code>create_topic</code>/<code>delete_topic</code>/<code>set_offsets</code> 等)、RabbitMQ(<code>publish</code>/<code>create_queue</code>/<code>purge_queue</code>/<code>bind</code> 等)、S3(<code>put</code>/<code>delete</code>)</td></tr>
              <tr><td><code>sql</code></td><td>SQL 类</td><td>写入 / DDL SQL 语句</td></tr>
              <tr><td><code>key</code> / <code>value</code></td><td>Redis / Kafka / RabbitMQ / S3</td><td>Redis 键与值；Kafka 消息 key；RabbitMQ routing_key；S3 对象 key</td></tr>
              <tr><td><code>database</code> / <code>collection</code></td><td>Mongo / RabbitMQ</td><td>Mongo 库名与集合名；RabbitMQ vhost（<code>database</code>）</td></tr>
              <tr><td><code>index</code> / <code>doc_id</code></td><td>Elasticsearch / Mongo</td><td>ES 索引名与文档 ID；Mongo <code>dropIndex</code> 的索引名（<code>index</code>）</td></tr>
              <tr><td><code>document</code> / <code>filter</code></td><td>Mongo / ES / Kafka / RabbitMQ</td><td>写入文档/配置体与更新删除过滤条件（直接传 Lua table）</td></tr>
              <tr><td><code>topic</code> / <code>partition</code> / <code>group_id</code></td><td>Kafka</td><td>Topic、分区号、消费组（管理消费组/位点）</td></tr>
              <tr><td><code>queue</code> / <code>exchange</code></td><td>RabbitMQ</td><td>队列名与交换机名</td></tr>
              <tr><td><code>bucket</code> / <code>body</code> / <code>content_type</code></td><td>S3 / Kafka / RabbitMQ</td><td>S3 桶名、消息体或文件内容、内容类型</td></tr>
            </tbody>
          </table>

          <h4>engine.stream opts 字段速查</h4>
          <table class="help-table">
            <thead>
              <tr><th>字段</th><th>必填</th><th>默认值</th><th>含义</th></tr>
            </thead>
            <tbody>
              <tr><td><code>cursor</code></td><td>是</td><td>无</td><td>游标列规格：<code>"id"</code>、<code>"id desc"</code>、<code>"a,b"</code>、<code>"a,b desc"</code>；列必须在查询结果中且不能为 <code>NULL</code></td></tr>
              <tr><td><code>batch</code></td><td>否</td><td><code>2000</code></td><td>每批拉取行数，最大 <code>20000</code></td></tr>
            </tbody>
          </table>

          <h4>engine.consume / consume_batch 共用语义</h4>
          <p>签名：<code>engine.consume(name, opts, fn)</code> / <code>engine.consume_batch(name, opts, fn)</code>。支持 <strong>Kafka</strong> 与 <strong>RabbitMQ</strong>。自带常驻循环，勿再写 <code>function loop()</code>。回调 <code>true</code>=确认，<code>false</code>=不确认并 <code>retry_ms</code> 后重试。多 <code>readers</code> 各拉各的 / 各攒各的；Lua 回调加锁串行。</p>

          <h4>Kafka：consume opts</h4>
          <p>未列出的键忽略；数值类 <code>&lt;= 0</code> 回落默认（<code>commit_interval_ms</code> 的 <code>0</code> 表示关闭按时间合批）。</p>
          <table class="help-table">
            <thead>
              <tr><th>字段</th><th>类型</th><th>必填</th><th>默认值</th><th>含义</th></tr>
            </thead>
            <tbody>
              <tr><td><code>topic</code></td><td>string</td><td>是</td><td>无</td><td>要消费的 Topic 名称；空则报错</td></tr>
              <tr><td><code>group_id</code></td><td>string</td><td>是</td><td>无</td><td>消费组 ID；分区分配与位点持久化；同组多实例分担分区</td></tr>
              <tr><td><code>offset</code></td><td>number</td><td>否</td><td>最早</td><td>仅该组对应分区<strong>无已提交位点</strong>时生效：未传/<code>&gt;=0</code>=最早，<code>&lt;0</code>=最新；已有位点则忽略。不是绝对位移</td></tr>
              <tr><td><code>retry_ms</code></td><td>number</td><td>否</td><td><code>1000</code></td><td>回调返回 <code>false</code> 后重试同一条前的等待毫秒</td></tr>
              <tr><td><code>idle_ms</code></td><td>number</td><td>否</td><td><code>500</code></td><td>暂无消息时的空闲等待毫秒</td></tr>
              <tr><td><code>min_bytes</code></td><td>number</td><td>否</td><td><code>1</code></td><td>Fetch <code>MinBytes</code>；<code>1</code> 表示 1 字节消息也会尽快返回</td></tr>
              <tr><td><code>max_bytes</code></td><td>number</td><td>否</td><td><code>10000000</code></td><td>Fetch <code>MaxBytes</code>（约 10MB）</td></tr>
              <tr><td><code>max_wait_ms</code></td><td>number</td><td>否</td><td><code>500</code></td><td>Fetch <code>MaxWait</code>：为凑齐 <code>min_bytes</code> 最多等待的毫秒</td></tr>
              <tr><td><code>commit_batch_size</code></td><td>number</td><td>否</td><td><code>1</code></td><td>位点合批：回调 <code>true</code> 攒够该条数后一次性提交；<code>1</code>=每条立即提交；每个 Reader 各自合批</td></tr>
              <tr><td><code>commit_interval_ms</code></td><td>number</td><td>否</td><td><code>0</code></td><td>位点合批时间窗：有 pending 时距首条超过该毫秒则刷出；<code>0</code>=不按时间合批。与 <code>commit_batch_size</code> 先到先刷</td></tr>
              <tr><td><code>readers</code></td><td>number</td><td>否</td><td><code>1</code></td><td>同消费组并行 Reader 数（最大 <code>64</code>）。多 Reader 并行 Fetch，分区由组再均衡；Lua 回调加锁串行</td></tr>
            </tbody>
          </table>
          <p>回调 <code>fn(msg, idx)</code>：<code>msg</code> 含 <code>partition</code> / <code>offset</code> / <code>key</code> / <code>value</code> / <code>time</code>；返回 <code>true</code> 纳入合批；停止前 flush pending。</p>

          <h4>RabbitMQ：consume opts</h4>
          <p>断线按固定 <code>reconnect_ms</code>（默认 1s，不退避）重连；缺 exchange/queue 时按固定默认自动创建并 Bind（建队参数不可配置）。语义为 <strong>at-least-once</strong>。</p>
          <table class="help-table">
            <thead>
              <tr><th>字段</th><th>类型</th><th>必填</th><th>默认值</th><th>含义</th></tr>
            </thead>
            <tbody>
              <tr><td><code>queue</code></td><td>string</td><td>是</td><td>无</td><td>队列名；空则报错</td></tr>
              <tr><td><code>exchange</code></td><td>string</td><td>是</td><td>无</td><td>交换机名；不存在则自动建（topic/durable）并 Bind</td></tr>
              <tr><td><code>routing_key</code></td><td>string</td><td>否</td><td><code>""</code></td><td>绑定路由键</td></tr>
              <tr><td><code>vhost</code> / <code>database</code></td><td>string</td><td>否</td><td>数据源或 <code>/</code></td><td>vhost（<code>vhost</code> 优先）</td></tr>
              <tr><td><code>prefetch</code></td><td>number</td><td>否</td><td><code>10</code>（batch 默认 <code>batch_max</code>）</td><td>channel QoS prefetch</td></tr>
              <tr><td><code>reconnect_ms</code></td><td>number</td><td>否</td><td><code>1000</code></td><td>断线重连固定间隔（毫秒），不退避</td></tr>
              <tr><td><code>retry_ms</code></td><td>number</td><td>否</td><td><code>1000</code></td><td>回调 <code>false</code> 后重试间隔</td></tr>
              <tr><td><code>idle_ms</code></td><td>number</td><td>否</td><td><code>500</code></td><td>暂无消息时空闲等待</td></tr>
              <tr><td><code>readers</code></td><td>number</td><td>否</td><td><code>1</code></td><td>并行 consumer（最大 64）；各独立 channel，各拉各的</td></tr>
            </tbody>
          </table>
          <p>自动建资源固定参数：Queue <code>durable=true</code> / 非 autoDelete / 非 exclusive；Exchange <code>type=topic</code> / durable。每次建连/重连都会 ensure + Bind。</p>
          <p>回调 <code>fn(msg, idx)</code>：<code>msg</code> 含 <code>exchange</code>、<code>routing_key</code>/<code>key</code>、<code>value</code>/<code>body</code>、<code>content_type</code>、<code>redelivered</code>、<code>time</code>。返回 <code>true</code> ACK；停止时未 ACK 会 <code>Nack(requeue=true)</code>（连接仍可用时）。</p>

          <h4>engine.consume_batch 额外字段（Kafka / RabbitMQ）</h4>
          <p>先攒批再整批回调/确认。Kafka 复用上方 Kafka opts（忽略 commit_*）；RabbitMQ 复用上方 Rabbit opts。多 <code>readers</code> <strong>各攒各的</strong>。</p>
          <table class="help-table">
            <thead>
              <tr><th>字段</th><th>类型</th><th>必填</th><th>默认值</th><th>含义</th></tr>
            </thead>
            <tbody>
              <tr><td><code>batch_max</code></td><td>number</td><td>否</td><td><code>100</code></td><td>一批最多攒几条（上限 10000）</td></tr>
              <tr><td><code>batch_ms</code></td><td>number</td><td>否</td><td><code>1000</code></td><td>距本批首条最多等待毫秒；超时有多少交多少</td></tr>
              <tr><td><code>readers</code></td><td>number</td><td>否</td><td><code>1</code></td><td>并行 Reader；<strong>各攒各的</strong>，不跨 Reader 拼批</td></tr>
            </tbody>
          </table>
          <p>回调 <code>fn(msgs, batch_idx)</code>：返回 <code>true</code> 整批 Commit/ACK，<code>false</code> 整批 <code>retry_ms</code> 后重试。攒批中停止：未交付批次不回调；RabbitMQ 对已 Fetch 未 ACK 的 requeue。</p>

          <h4>BrowsePath 字段速查</h4>
          <ul>
            <li><code>BrowsePath</code>：<code>database</code>、<code>schema</code>、<code>table</code>、<code>collection</code>、<code>index</code>、<code>prefix</code>、<code>bucket</code>、<code>topic</code>、<code>queue</code>、<code>exchange</code>、<code>vhost</code>、<code>key</code>、<code>group_id</code>、<code>kind</code></li>
          </ul>

          <h4>基础示例</h4>
          <pre class="help-code">-- 1. 查看所有可用引擎
local list = engine.list()
for _, eng in ipairs(list) do
  print(eng.name, "(" .. eng.type .. ")")
end

-- 2. 浏览引擎顶层元数据（表 / 集合 / 索引 / Topic 等）
local meta = engine.browse("mysql", {})
report(meta.nodes)</pre>
        </div>

        <!-- 4. SQL 引擎 CRUD -->
        <div v-else-if="activeId === 'sql'" class="help-section">
          <h3>SQL 引擎 CRUD（MySQL / TiDB / Doris / ClickHouse / RisingWave）</h3>
          <p class="help-desc">
            所有 SQL 引擎均支持 <code>engine.query(name, sqlStr)</code> 与 <code>engine.mutate(name, sqlStr)</code> 简写，也支持传入 table 指定 <code>limit</code> / <code>offset</code>。
          </p>

          <h4>Browse（浏览库表与表结构）</h4>
          <pre class="help-code">-- 列出所有表
local tables = engine.browse("mysql", {})
print("表数量:", #(tables.nodes or {}))

-- 查看某张表的列信息
local cols = engine.browse("mysql", { table = "users" })
report(cols.nodes)</pre>

          <h4>Create（新增单条 / 批量写入）</h4>
          <pre class="help-code">local r = engine.mutate("mysql", [[
  INSERT INTO users (name, age, status)
  VALUES
    ('Alice', 28, 'active'),
    ('Bob',   32, 'active')
]])
print("插入行数:", r.affected)</pre>

          <h4>Read（查询并遍历结果集）</h4>
          <pre class="help-code">local res = engine.query("mysql", {
  sql = "SELECT id, name, age, status FROM users WHERE status = 'active' ORDER BY id DESC",
  limit = 50,
})
print("列:", table.concat(res.columns or {}, ", "))
print("行数:", #(res.rows or {}))

-- 在 Lua 中逐行处理数据
for i, row in ipairs(res.rows or {}) do
  print(i, "id=" .. tostring(row[1]), "name=" .. tostring(row[2]))
end

-- 直接交给 report(res) 在右侧渲染为表格
report(res)</pre>

          <h4>Stream（按游标分批流式读取大表，与 TASK 一致）</h4>
          <p>
            与 TASK 相同的 keyset 分页：每批执行一条 <code>WHERE 游标 &gt; 上次值 ORDER BY 游标 LIMIT batch</code>，读完立即释放连接，逐行回调 <code>fn(row, idx)</code>，不会把整表装入内存。
          </p>
          <ul>
            <li><code>opts.cursor</code>（<strong>必填</strong>）：游标列，如 <code>"id"</code>；降序 <code>"id desc"</code>；多列 <code>"a,b"</code>。游标列需要唯一且非 NULL（通常是主键或自增 id），并且必须出现在 SELECT 结果中。</li>
            <li><code>opts.batch</code>：每批行数，默认 <code>2000</code>，上限 <code>20000</code>。</li>
            <li>回调返回 <code>false</code> 会立即停止，后续批次不再查询；点击「取消执行」会立即中断。</li>
            <li>返回值为已读取的总行数。</li>
            <li>支持引擎：MySQL、TiDB、Doris（已用真实数据源验证）；ClickHouse、RisingWave 已实现但未实测。</li>
          </ul>
          <pre class="help-code">local total = 0
local count = engine.stream("mysql", "SELECT id, name, amount FROM orders WHERE status = 'paid'", { cursor = "id", batch = 2000 }, function(row, idx)
  total = total + (tonumber(row.amount) or 0)
  if idx % 2000 == 0 then
    print("已处理行数:", idx, "当前累计:", total)
    report({ scanned = idx, total_amount = total, last_id = row.id })
  end
  -- 只需要前 10000 行时，返回 false 即可提前停止：
  -- if idx >= 10000 then return false end
end)
print("流式读取完成，总行数:", count)
report({ scanned = count, total_amount = total })</pre>

          <h4>Stream（降序读取与多列游标）</h4>
          <pre class="help-code">-- 从最大 id 往回读
engine.stream("mysql", "SELECT id, name FROM users", { cursor = "id desc", batch = 1000 }, function(row, idx)
  print(idx, row.id, row.name)
  return idx < 100 -- 只读前 100 行
end)

-- 多列游标：(tenant_id, id) 组合为唯一键时使用
engine.stream("tidb", "SELECT tenant_id, id, payload FROM events", { cursor = "tenant_id,id", batch = 5000 }, function(row, idx)
  -- 处理 row.tenant_id / row.id / row.payload
end)</pre>

          <h4>Update（更新）</h4>
          <pre class="help-code">local r = engine.mutate("mysql", [[
  UPDATE users SET age = age + 1 WHERE name = 'Alice'
]])
print("影响行数:", r.affected)</pre>

          <h4>Delete（删除）</h4>
          <pre class="help-code">local r = engine.mutate("mysql", "DELETE FROM users WHERE name = 'Bob'")
print("删除行数:", r.affected)</pre>
        </div>

        <!-- 5. Redis CRUD -->
        <div v-else-if="activeId === 'redis'" class="help-section">
          <h3>Redis / Redis Cluster CRUD</h3>
          <p class="help-desc">
            <code>engine.query</code> 支持执行完整 Redis 命令字符串（<code>{ command = "GET user:1001" }</code>）或直接按 key 读取（<code>{ key = "user:1001" }</code>）；
            <code>engine.mutate</code> 提供便捷的 <code>set</code> 与 <code>del</code> 操作。
          </p>

          <h4>Browse（扫描 Key）</h4>
          <pre class="help-code">local res = engine.browse("redis", { prefix = "user:" })
report(res.nodes)</pre>

          <h4>Create / Update（String / Hash / ZSet / List）</h4>
          <pre class="help-code">-- String 写入（mutate set）
engine.mutate("redis", { op = "set", key = "user:1001", value = "Alice" })

-- String 写入并设置过期时间（query 执行 SET EX）
engine.query("redis", { command = "SET session:abc token_val EX 3600" })

-- Hash 写入
engine.query("redis", { command = "HSET profile:1001 name Alice age 28" })

-- Sorted Set 写入
engine.query("redis", { command = "ZADD rank:score 98.5 Alice 87.0 Bob" })</pre>

          <h4>Read（读取各类数据结构）</h4>
          <pre class="help-code">-- String 读取（支持 key 简写或完整 command）
local s = engine.query("redis", { key = "user:1001" })
print("GET:", s.rows)

-- Hash 读取（返回表格结构）
local h = engine.query("redis", { command = "HGETALL profile:1001" })
report(h)

-- ZSet 倒序 Top 10
local top = engine.query("redis", { command = "ZREVRANGE rank:score 0 9 WITHSCORES" })
print("Top:", top.rows or top.raw)</pre>

          <h4>Delete（删除 Key / Field）</h4>
          <pre class="help-code">-- 删除整个 key
local r = engine.mutate("redis", { op = "del", key = "user:1001" })
print("deleted:", r.affected)

-- 删除 Hash 中单个字段
engine.query("redis", { command = "HDEL profile:1001 age" })</pre>
        </div>

        <!-- 6. MongoDB CRUD -->
        <div v-else-if="activeId === 'mongo'" class="help-section">
          <h3>MongoDB CRUD</h3>
          <p class="help-desc">
            <code>filter</code>、<code>document</code>、<code>sort</code>、<code>projection</code>、<code>pipeline</code> 均可直接传 Lua table（自动序列化为 JSON）。
            <code>engine.query</code> 返回的 <code>res.docs</code> 可直接通过 <code>report(res)</code> 渲染为表格。
          </p>

          <h4>Browse（列出集合）</h4>
          <pre class="help-code">local cols = engine.browse("mongo", {})
report(cols.nodes)</pre>

          <h4>Create（单条 / 批量插入）</h4>
          <pre class="help-code">-- insertOne（op 也支持 "insert"）
engine.mutate("mongo", {
  op = "insertOne",
  collection = "orders",
  document = { order_no = "O-1001", user = "Alice", amount = 199, status = "paid" },
})

-- insertMany
engine.mutate("mongo", {
  op = "insertMany",
  collection = "orders",
  document = {
    { order_no = "O-1002", user = "Bob",   amount = 88,  status = "pending" },
    { order_no = "O-1003", user = "Carol", amount = 320, status = "paid" },
  },
})</pre>

          <h4>Read（条件查询 / 投影排序 / 聚合 Pipeline）</h4>
          <pre class="help-code">-- 条件查询
local res = engine.query("mongo", {
  collection = "orders",
  filter = { status = "paid", amount = { ["$gte"] = 100 } },
  projection = { order_no = 1, user = 1, amount = 1 },
  sort = { amount = -1 },
  limit = 20,
  offset = 0,
})
print("命中文档数:", #(res.docs or {}))
report(res)

-- 聚合查询（pipeline）
local agg = engine.query("mongo", {
  collection = "orders",
  pipeline = {
    { ["$match"] = { status = "paid" } },
    { ["$group"] = { _id = "$user", total = { ["$sum"] = "$amount" }, cnt = { ["$sum"] = 1 } } },
    { ["$sort"]  = { total = -1 } },
  },
})
report(agg)</pre>

          <h4>Update（更新 / 替换文档）</h4>
          <pre class="help-code">-- updateOne / updateMany / replaceOne
local r = engine.mutate("mongo", {
  op = "updateOne",
  collection = "orders",
  filter = { order_no = "O-1002" },
  document = { ["$set"] = { status = "paid", paid_at = os.time() } },
})
print("修改文档数:", r.affected)</pre>

          <h4>Delete（删除文档）与索引管理</h4>
          <pre class="help-code">-- deleteOne / deleteMany
local r = engine.mutate("mongo", {
  op = "deleteMany",
  collection = "orders",
  filter = { status = "cancelled" },
})
print("删除文档数:", r.affected)

-- 创建 / 删除索引
engine.mutate("mongo", { op = "createIndex", collection = "orders", document = { keys = { order_no = 1 }, unique = true } })
engine.mutate("mongo", { op = "dropIndex",   collection = "orders", key = "order_no_1" })</pre>
        </div>

        <!-- 7. Elasticsearch CRUD -->
        <div v-else-if="activeId === 'es'" class="help-section">
          <h3>Elasticsearch CRUD</h3>
          <p class="help-desc">支持索引管理、文档写入/更新/删除，以及完整 Search DSL（查询与聚合）。</p>

          <h4>Browse（列出索引）</h4>
          <pre class="help-code">local idxs = engine.browse("es", {})
report(idxs.nodes)</pre>

          <h4>Create（创建索引 / 写入文档）</h4>
          <pre class="help-code">-- 创建索引（可选 settings / mappings）
engine.mutate("es", {
  op = "create_index",
  index = "app_logs",
  document = {
    mappings = {
      properties = {
        level = { type = "keyword" },
        msg   = { type = "text" },
        ts    = { type = "long" },
      },
    },
  },
})

-- 写入文档（op 支持 "index" / "insert"，doc_id 可选）
local r = engine.mutate("es", {
  op = "index",
  index = "app_logs",
  doc_id = "log-1001",
  document = { level = "INFO", msg = "service started", ts = os.time() },
})
print(r.message)</pre>

          <h4>Read（DSL 条件查询）</h4>
          <pre class="help-code">local res = engine.query("es", {
  index = "app_logs",
  dsl = {
    query = {
      bool = {
        must = {
          { term = { level = "INFO" } },
        },
      },
    },
    sort = { { ts = { order = "desc" } } },
    from = 0,
    size = 20,
  },
})
print("命中数:", #(res.docs or {}))
report(res)</pre>

          <h4>Update（局部更新文档 / 更新 Mapping）</h4>
          <pre class="help-code">-- 局部更新文档（doc 合并）
engine.mutate("es", {
  op = "update",
  index = "app_logs",
  doc_id = "log-1001",
  document = { level = "WARN", msg = "updated warning" },
})</pre>

          <h4>Delete（删除文档 / 删除索引）</h4>
          <pre class="help-code">-- 删除单条文档
engine.mutate("es", { op = "delete", index = "app_logs", doc_id = "log-1001" })

-- 删除整个索引（谨慎操作）
-- engine.mutate("es", { op = "delete_index", index = "app_logs" })</pre>
        </div>

        <!-- 8. Kafka CRUD -->
        <div v-else-if="activeId === 'kafka'" class="help-section">
          <h3>Kafka 读写与管理</h3>

          <h4>Browse（列出 Topic / 消费组）</h4>
          <pre class="help-code">local topics = engine.browse("kafka", {})
report(topics.nodes)</pre>

          <h4>Create / Produce（发送消息）</h4>
          <p>mutate produce 复用引擎级 Writer（默认攒批 5000 / 1000ms / 10MiB，同步 ACK）。高吞吐请用下方 <code>kafka_writer</code>。</p>
          <pre class="help-code">local r = engine.mutate("kafka", {
  op = "produce",
  topic = "order_events",
  key = "order-1001",
  body = json.encode({ event = "paid", order_id = 1001, ts = os.time() }),
})
print("发送结果:", r.affected, r.message)

-- 批量（document 数组，可跨 topic）
engine.mutate("kafka", {
  op = "produce",
  document = {
    { topic = "t1", body = "a" },
    { topic = "t2", key = "k", body = "b" },
  },
})</pre>

          <h4>高效写出：engine.kafka_writer（脚本级异步 Writer）</h4>
          <p>生命周期跟脚本；连续 <code>write</code> 按攒批合批；失败固定 <code>reconnect_ms</code> 重连。关闭时只 flush 一次，发不出也退出。</p>
          <pre class="help-code">local w = engine.kafka_writer("kafka", {
  batch_size = 5000,
  batch_ms = 1000,
  batch_bytes = 10 * 1024 * 1024,
  reconnect_ms = 1000,
})
w:write({ topic = "order_events", key = "k1", body = json.encode({ ok = true }) })
w:write({
  { topic = "t1", body = "a" },
  { topic = "t2", body = "b" },
})
w:flush() -- 可选；强制刷出后仍可继续 write
-- w:close() 可选；脚本结束也会自动 close（只试一次 flush）</pre>

          <h4>Read（方式 1：按分区与 offset 读取，不提交位点）</h4>
          <p><code>offset = 0</code> 从最早开始，<code>offset &lt; 0</code> 从最新开始，<code>offset &gt; 0</code> 从指定绝对 offset 开始。</p>
          <pre class="help-code">local res = engine.query("kafka", {
  topic = "order_events",
  partition = 0,
  offset = 0,
  limit = 20,
})
report(res)</pre>

          <h4>Consume（方式 2：engine.query + group_id，拉一批并自动提交）</h4>
          <p>传入 <code>group_id</code> 后按消费组拉取并<strong>立即自动提交</strong>位点（单次最多约 8 秒）。持续消费且需按处理结果决定是否提交时，请用下方方式 3。</p>
          <pre class="help-code">local res = engine.query("kafka", {
  topic = "order_events",
  group_id = "lua_worker_group",
  limit = 50,
})
report(res)</pre>

          <h4>Consume（方式 3：engine.consume，持续消费 + 回调决定提交）</h4>
          <p>自带常驻循环，写在顶层即可，<strong>不要</strong>再定义 <code>function loop()</code>。完整字段说明见「Engine 通用 API」→ Kafka consume opts。</p>
          <pre class="help-code">local n = engine.consume("kafka", {
  topic = "order_events",        -- 必填
  group_id = "lua_worker_group", -- 必填
  offset = -1,                   -- 可选：仅无位点时从最新开始
  retry_ms = 1000,               -- 可选：false 后重试间隔
  idle_ms = 500,                 -- 可选：无消息空闲等待
  min_bytes = 1,                 -- 可选：Fetch MinBytes
  max_bytes = 10000000,          -- 可选：Fetch MaxBytes
  max_wait_ms = 500,             -- 可选：Fetch MaxWait
  commit_batch_size = 50,        -- 可选：满 N 条 true 再提交位点
  commit_interval_ms = 1000,     -- 可选：pending 满该毫秒也提交
  readers = 4,                   -- 可选：同组并行 Reader 数
}, function(msg, idx)
  -- msg: partition / offset / key / value / time(RFC3339)
  print(string.format("#%d p=%s off=%s key=%s val=%s", idx, msg.partition, msg.offset, msg.key, msg.value))
  local ok = pcall(function()
    -- 业务处理
  end)
  report({ idx = idx, ok = ok, time = os.date("%H:%M:%S") })
  return ok -- true 纳入合批；false 则 retry_ms 后重试本条
end)
print("committed:", n)</pre>

          <h4>Consume（方式 4：engine.consume_batch，攒批处理 + 整批提交）</h4>
          <p>按 <code>batch_max</code> / <code>batch_ms</code> 先攒一批再回调。多 <code>readers</code> 时<strong>各攒各的</strong>。完整字段见「Engine 通用 API」→ consume_batch 额外字段。</p>
          <pre class="help-code">local n = engine.consume_batch("kafka", {
  topic = "order_events",
  group_id = "lua_batch_worker",
  batch_max = 200,   -- 最多攒 200 条
  batch_ms = 2000,   -- 最多攒 2s
  readers = 2,       -- 两个 Reader 各攒各的
}, function(msgs, batch_idx)
  print("batch", batch_idx, "size", #msgs)
  local ok = pcall(function()
    -- 整批业务处理
  end)
  return ok -- true 整批提交；false 整批 retry_ms 后重试
end)
print("committed:", n)</pre>

          <h4>Update / Delete（Topic 与消费组管理）</h4>
          <pre class="help-code">-- 创建 Topic
engine.mutate("kafka", { op = "create_topic", topic = "demo_topic" })

-- 扩容分区
engine.mutate("kafka", { op = "create_partitions", topic = "demo_topic", partition = 6 })

-- 删除 Topic
engine.mutate("kafka", { op = "delete_topic", topic = "demo_topic" })

-- 删除消费组
engine.mutate("kafka", { op = "delete_consumer_group", group_id = "old_group" })</pre>
        </div>

        <!-- 9. RabbitMQ CRUD -->
        <div v-else-if="activeId === 'rabbitmq'" class="help-section">
          <h3>RabbitMQ 读写与管理</h3>

          <h4>Browse（列出队列 / 交换机）</h4>
          <pre class="help-code">local queues = engine.browse("rabbitmq", {})
report(queues.nodes)</pre>

          <h4>Create / Publish（发布消息）</h4>
          <p>mutate publish 走引擎级长寿命 AMQP + Confirm（按 vhost 复用）。高吞吐请用下方 <code>rabbit_writer</code>。</p>
          <pre class="help-code">-- 直接发送到指定队列（默认交换机 exchange=""）
engine.mutate("rabbitmq", {
  op = "publish",
  exchange = "",
  queue = "demo_queue",
  body = json.encode({ task = "sync", id = 1001 }),
  content_type = "application/json",
})

-- 发送到自定义交换机（使用 key 作为 routing_key）
engine.mutate("rabbitmq", {
  op = "publish",
  exchange = "events_ex",
  key = "order.paid",
  body = json.encode({ order_id = 1001 }),
  content_type = "application/json",
})

-- 批量 document
engine.mutate("rabbitmq", {
  op = "publish",
  document = {
    { exchange = "ex", key = "a", body = "1" },
    { queue = "demo_queue", body = "2" },
  },
})</pre>

          <h4>高效写出：engine.rabbit_writer（脚本级攒批 Writer）</h4>
          <p>本地按 <code>batch_size</code>/<code>batch_ms</code> 攒批后 AMQP Confirm；写出失败按 <code>reconnect_ms</code> 重连重试（broker 重启后可继续写）；脚本结束 / 停止前自动 flush+close。</p>
          <pre class="help-code">local w = engine.rabbit_writer("rabbitmq", {
  batch_size = 5000,
  batch_ms = 1000,
  reconnect_ms = 1000,
})
w:write({ exchange = "events_ex", key = "order.paid", body = json.encode({ ok = true }) })
w:write({
  { exchange = "ex", key = "a", body = "1" },
  { queue = "demo_queue", body = "2" },
})
w:flush()
-- w:close() 可选；脚本结束也会自动 close</pre>

          <h4>Read（方式 1：预览队列消息，不消费 / 自动 requeue）</h4>
          <pre class="help-code">local res = engine.query("rabbitmq", {
  queue = "demo_queue",
  limit = 10,
})
-- 列顺序: [1]=exchange, [2]=routing_key, [3]=body, [4]=content_type, [5]=message_count, [6]=redelivered
report(res)</pre>

          <h4>Consume（方式 2：query 拉一批并 ACK，command = "consume" / "ack"）</h4>
          <p>单次拉取并 ACK。持续消费且需按回调决定是否确认、断线自动重连时，请用下方方式 3 / 4。</p>
          <pre class="help-code">local res = engine.query("rabbitmq", {
  queue = "demo_queue",
  command = "consume", -- 也支持 "ack"
  limit = 50,
})
report(res)</pre>

          <h4>Consume（方式 3：engine.consume，持续消费 + 回调 ACK + 自动重连）</h4>
          <p>自带常驻循环，写在顶层即可，<strong>不要</strong>再定义 <code>function loop()</code>。<code>queue</code>/<code>exchange</code> 必填；缺则按固定默认自动创建并 Bind。断线固定 1s 重连（可改 <code>reconnect_ms</code>）。完整字段见「Engine 通用 API」→ RabbitMQ consume opts。</p>
          <pre class="help-code">local n = engine.consume("rabbitmq", {
  queue = "orders",
  exchange = "orders_ex",     -- 必填；不存在则自动建 topic/durable 并 Bind
  routing_key = "order.*",    -- 可选
  prefetch = 20,
  readers = 2,
  reconnect_ms = 1000,
}, function(msg, idx)
  -- msg: exchange / routing_key / key / value / body / content_type / redelivered / time
  print(msg.routing_key, msg.value)
  local ok = pcall(function()
    -- 业务处理
  end)
  report({ idx = idx, ok = ok, time = os.date("%H:%M:%S") })
  return ok -- true ACK；false 则 retry_ms 后重试本条
end)
print("acked:", n)</pre>

          <h4>Consume（方式 4：engine.consume_batch，攒批处理 + 整批 ACK）</h4>
          <p>按 <code>batch_max</code> / <code>batch_ms</code> 先攒一批再回调。多 <code>readers</code> 时<strong>各攒各的</strong>。broker 重启后自动重连继续消费。</p>
          <pre class="help-code">local n = engine.consume_batch("rabbitmq", {
  queue = "orders",
  exchange = "orders_ex",
  routing_key = "order.*",
  batch_max = 100,
  batch_ms = 1000,
  readers = 2,
}, function(msgs, batch_idx)
  print("batch", batch_idx, "size", #msgs)
  local ok = pcall(function()
    -- 整批业务处理
  end)
  return ok -- true 整批 ACK；false 整批 retry_ms 后重试
end)
print("acked:", n)</pre>

          <h4>Update / Delete（队列、交换机与绑定管理）</h4>
          <pre class="help-code">-- 创建队列 / 交换机
engine.mutate("rabbitmq", { op = "create_queue", queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "create_exchange", exchange = "events_ex", value = "topic" })

-- 绑定 / 解绑（key 为 routing_key）
engine.mutate("rabbitmq", { op = "bind",   exchange = "events_ex", queue = "demo_queue", key = "order.*" })
engine.mutate("rabbitmq", { op = "unbind", exchange = "events_ex", queue = "demo_queue", key = "order.*" })

-- 清空队列 / 删除队列 / 删除交换机
engine.mutate("rabbitmq", { op = "purge_queue",     queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "delete_queue",    queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "delete_exchange", exchange = "events_ex" })</pre>
        </div>

        <!-- 10. S3 CRUD -->
        <div v-else-if="activeId === 's3'" class="help-section">
          <h3>S3 对象存储 CRUD</h3>

          <h4>Browse（列出 Bucket 或对象目录）</h4>
          <pre class="help-code">-- 列出所有 Bucket
local buckets = engine.browse("s3", {})
print("Buckets:", #(buckets.nodes or {}))

-- 列出指定 Bucket 下某前缀的对象
local objs = engine.browse("s3", { bucket = "my-bucket", prefix = "reports/2026/" })
report(objs.nodes)</pre>

          <h4>Create / Update（上传或覆盖对象）</h4>
          <pre class="help-code">-- op 支持 "put" / "insert" / "update"
local r = engine.mutate("s3", {
  op = "put",
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
  body = json.encode({ date = os.date("%Y-%m-%d"), total = 1234 }),
  content_type = "application/json",
})
print("uploaded:", r.affected, r.message)</pre>

          <h4>Read（读取对象内容）</h4>
          <pre class="help-code">local obj = engine.query("s3", {
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
})
-- 若内容为 JSON 字符串，可解码后结构化展示
if type(obj.raw) == "string" then
  local ok, parsed = pcall(json.decode, obj.raw)
  report(ok and parsed or obj.raw)
else
  report(obj)
end</pre>

          <h4>Delete（删除对象）</h4>
          <pre class="help-code">local r = engine.mutate("s3", {
  op = "delete",
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
})
print("deleted:", r.affected)</pre>
        </div>
      </div>
    </div>
  </el-drawer>
</template>

<script setup lang="ts">
import { ref } from 'vue'

defineProps<{ modelValue: boolean }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: boolean): void }>()

const activeId = ref('io')
const helpSections = [
  { id: 'io', title: '输出与流程控制' },
  { id: 'timer', title: '定时器 (timer)' },
  { id: 'json', title: '高效 JSON 模块' },
  { id: 'engine_api', title: 'Engine 通用 API' },
  { id: 'sql', title: 'SQL 引擎 CRUD' },
  { id: 'redis', title: 'Redis CRUD' },
  { id: 'mongo', title: 'MongoDB CRUD' },
  { id: 'es', title: 'Elasticsearch CRUD' },
  { id: 'kafka', title: 'Kafka 读写与管理' },
  { id: 'rabbitmq', title: 'RabbitMQ 读写与管理' },
  { id: 's3', title: 'S3 对象存储 CRUD' },
]
</script>

<style scoped>
.help-layout {
  display: flex;
  height: 100%;
  gap: 16px;
  min-height: 0;
}

.help-nav {
  width: 190px;
  flex-shrink: 0;
  border-right: 1px solid #ebeef5;
  padding-right: 10px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.help-nav-item {
  padding: 8px 10px;
  border-radius: 5px;
  font-size: 13px;
  color: #606266;
  cursor: pointer;
  user-select: none;
}

.help-nav-item:hover {
  background: #f5f7fa;
  color: #303133;
}

.help-nav-item.active {
  background: #ecf5ff;
  color: #409eff;
  font-weight: 600;
}

.help-body {
  flex: 1;
  min-width: 0;
  overflow-y: auto;
  padding-right: 8px;
  font-size: 13px;
  line-height: 1.65;
  color: #303133;
}

.help-section h3 {
  margin: 0 0 10px 0;
  font-size: 16px;
  color: #303133;
}

.help-section h4 {
  margin: 16px 0 6px 0;
  font-size: 14px;
  color: #303133;
}

.help-section p {
  margin: 0 0 8px 0;
}

.help-section ul {
  margin: 0 0 8px 0;
  padding-left: 18px;
}

.help-section li {
  margin-bottom: 4px;
}

.help-section code {
  background: #f4f4f5;
  padding: 1px 5px;
  border-radius: 3px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
}

.help-desc {
  margin: 0 0 10px 0;
  color: #606266;
}

.help-table {
  width: 100%;
  border-collapse: collapse;
  margin: 6px 0 12px 0;
  font-size: 12px;
}

.help-table th,
.help-table td {
  border: 1px solid #ebeef5;
  padding: 6px 8px;
  text-align: left;
  vertical-align: top;
}

.help-table th {
  background: #f5f7fa;
  font-weight: 600;
  color: #303133;
}

.help-code {
  margin: 4px 0 12px 0;
  padding: 10px 12px;
  border-radius: 6px;
  background: #1e1e1e;
  color: #d4d4d4;
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 12px;
  line-height: 1.55;
  overflow-x: auto;
}
</style>
