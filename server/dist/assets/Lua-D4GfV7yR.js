import{B as e,D as t,E as n,H as r,I as i,N as a,O as o,P as s,T as c,_ as l,b as u,c as d,f,g as p,h as m,k as h,l as ee,m as g,o as _,s as v,t as y,v as b,w as te,x,y as S,z as ne}from"./index-DI4ypo42.js";import{F as C,M as w,d as re,n as ie,t as ae}from"./dist-C6SuF65O.js";function T(e){return RegExp(`^(?:`+e.join(`|`)+`)`,`i`)}function E(e){return RegExp(`^(?:`+e.join(`|`)+`)$`,`i`)}var D=E(`_G,_VERSION,assert,collectgarbage,dofile,error,getfenv,getmetatable,ipairs,load,loadfile,loadstring,module,next,pairs,pcall,print,rawequal,rawget,rawset,require,select,setfenv,setmetatable,tonumber,tostring,type,unpack,xpcall,coroutine.create,coroutine.resume,coroutine.running,coroutine.status,coroutine.wrap,coroutine.yield,debug.debug,debug.getfenv,debug.gethook,debug.getinfo,debug.getlocal,debug.getmetatable,debug.getregistry,debug.getupvalue,debug.setfenv,debug.sethook,debug.setlocal,debug.setmetatable,debug.setupvalue,debug.traceback,close,flush,lines,read,seek,setvbuf,write,io.close,io.flush,io.input,io.lines,io.open,io.output,io.popen,io.read,io.stderr,io.stdin,io.stdout,io.tmpfile,io.type,io.write,math.abs,math.acos,math.asin,math.atan,math.atan2,math.ceil,math.cos,math.cosh,math.deg,math.exp,math.floor,math.fmod,math.frexp,math.huge,math.ldexp,math.log,math.log10,math.max,math.min,math.modf,math.pi,math.pow,math.rad,math.random,math.randomseed,math.sin,math.sinh,math.sqrt,math.tan,math.tanh,os.clock,os.date,os.difftime,os.execute,os.exit,os.getenv,os.remove,os.rename,os.setlocale,os.time,os.tmpname,package.cpath,package.loaded,package.loaders,package.loadlib,package.path,package.preload,package.seeall,string.byte,string.char,string.dump,string.find,string.format,string.gmatch,string.gsub,string.len,string.lower,string.match,string.rep,string.reverse,string.sub,string.upper,table.concat,table.insert,table.maxn,table.remove,table.sort`.split(`,`)),O=E([`and`,`break`,`elseif`,`false`,`nil`,`not`,`or`,`return`,`true`,`function`,`end`,`if`,`then`,`else`,`do`,`while`,`repeat`,`until`,`for`,`in`,`local`]),k=E([`function`,`if`,`repeat`,`do`,`\\(`,`{`]),A=E([`end`,`until`,`\\)`,`}`]),j=T([`end`,`until`,`\\)`,`}`,`else`,`elseif`]);function M(e){for(var t=0;e.eat(`=`);)++t;return e.eat(`[`),t}function N(e,t){var n=e.next();return n==`-`&&e.eat(`-`)?e.eat(`[`)&&/[\[=]/.test(e.peek())?(t.cur=P(M(e),`comment`))(e,t):(e.skipToEnd(),`comment`):n==`"`||n==`'`?(t.cur=F(n))(e,t):n==`[`&&/[\[=]/.test(e.peek())?(t.cur=P(M(e),`string`))(e,t):/\d/.test(n)?(e.eatWhile(/[\w.%]/),`number`):/[\w_]/.test(n)?(e.eatWhile(/[\w\\\-_.]/),`variable`):null}function P(e,t){return function(n,r){for(var i=null,a;(a=n.next())!=null;)if(i==null)a==`]`&&(i=0);else if(a==`=`)++i;else if(a==`]`&&i==e){r.cur=N;break}else i=null;return t}}function F(e){return function(t,n){for(var r=!1,i;(i=t.next())!=null&&(i!=e||r);)r=!r&&i==`\\`;return r||(n.cur=N),`string`}}var oe={name:`lua`,startState:function(){return{basecol:0,indentDepth:0,cur:N}},token:function(e,t){if(e.eatSpace())return null;var n=t.cur(e,t),r=e.current();return n==`variable`&&(O.test(r)?n=`keyword`:D.test(r)&&(n=`builtin`)),n!=`comment`&&n!=`string`&&(k.test(r)?++t.indentDepth:A.test(r)&&--t.indentDepth),n},indent:function(e,t,n){var r=j.test(t);return e.basecol+n.unit*(e.indentDepth-+!!r)},languageData:{indentOnInput:/^\s*(?:end|until|else|\)|\})$/,commentTokens:{line:`--`,block:{open:`--[[`,close:`]]--`}}}},I={class:`help-layout`},L={class:`help-nav`},R=[`onClick`],z={class:`help-body`},B={key:0,class:`help-section`},V={key:1,class:`help-section`},H={key:2,class:`help-section`},U={key:3,class:`help-section`},W={key:4,class:`help-section`},G={key:5,class:`help-section`},K={key:6,class:`help-section`},q={key:7,class:`help-section`},J={key:8,class:`help-section`},Y={key:9,class:`help-section`},se=_(x({__name:`LuaHelpDrawer`,props:{modelValue:{type:Boolean}},emits:[`update:modelValue`],setup(n,{emit:s}){let c=s,u=i(`io`),d=[{id:`io`,title:`输出与流程控制`},{id:`json`,title:`高效 JSON 模块`},{id:`engine_api`,title:`Engine 通用 API`},{id:`sql`,title:`SQL 引擎 CRUD`},{id:`redis`,title:`Redis CRUD`},{id:`mongo`,title:`MongoDB CRUD`},{id:`es`,title:`Elasticsearch CRUD`},{id:`kafka`,title:`Kafka 读写与管理`},{id:`rabbitmq`,title:`RabbitMQ 读写与管理`},{id:`s3`,title:`S3 对象存储 CRUD`}];return(i,s)=>{let ee=h(`el-drawer`);return t(),p(ee,{"model-value":n.modelValue,title:`LUA 脚本帮助文档`,size:`960px`,"onUpdate:modelValue":s[0]||=e=>c(`update:modelValue`,e)},{default:a(()=>[m(`div`,I,[m(`aside`,L,[(t(),b(f,null,o(d,t=>m(`div`,{key:t.id,class:e([`help-nav-item`,{active:u.value===t.id}]),onClick:e=>u.value=t.id},r(t.title),11,R)),64))]),m(`div`,z,[u.value===`io`?(t(),b(`div`,B,[...s[1]||=[m(`h3`,null,`输出与流程控制`,-1),m(`p`,{class:`help-desc`},[S(` 脚本运行在独立的 `),m(`strong`,null,`Lua 5.1`),S(`（`),m(`code`,null,`gopher-lua`),S(`）沙箱中，每次执行拥有全新状态，互不干扰。 `)],-1),m(`h4`,null,`可用标准库与沙箱限制`,-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`类别`),m(`th`,null,`内容`),m(`th`,null,`说明`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,`已开放`),m(`td`,null,[m(`code`,null,`base`),S(`、`),m(`code`,null,`table`),S(`、`),m(`code`,null,`string`),S(`、`),m(`code`,null,`math`),S(`、`),m(`code`,null,`coroutine`)]),m(`td`,null,[S(`完整 Lua 5.1 标准库（已移除 `),m(`code`,null,`dofile`),S(` / `),m(`code`,null,`loadfile`),S(`）`)])]),m(`tr`,null,[m(`td`,null,`安全 os`),m(`td`,null,[m(`code`,null,`os.time`),S(`、`),m(`code`,null,`os.clock`),S(`、`),m(`code`,null,`os.date`),S(`、`),m(`code`,null,`os.difftime`)]),m(`td`,null,[S(`仅保留时间函数，禁止 `),m(`code`,null,`os.execute`),S(` / `),m(`code`,null,`os.remove`),S(` / `),m(`code`,null,`os.getenv`)])]),m(`tr`,null,[m(`td`,null,`已禁用`),m(`td`,null,[m(`code`,null,`io`),S(`、`),m(`code`,null,`package`),S(`、`),m(`code`,null,`debug`)]),m(`td`,null,`禁止读写本地文件、加载外部模块与调试注入`)]),m(`tr`,null,[m(`td`,null,`取消机制`),m(`td`,null,[S(`字节码级 `),m(`code`,null,`ctx`),S(` 检查`)]),m(`td`,null,[S(`点击「取消执行」会立即中断循环、`),m(`code`,null,`sleep`),S(` 与正在进行的引擎读写`)])])])],-1),m(`h4`,null,`print(...)`,-1),m(`p`,null,[S(`标准输出。将所有参数通过 `),m(`code`,null,`tostring`),S(` 转换后用制表符 `),m(`code`,null,`\\t`),S(` 拼接为一行，`),m(`strong`,null,`实时流式追加`),S(`到下方`),m(`strong`,null,`左侧`),S(`日志面板。`)],-1),m(`pre`,{class:`help-code`},`print("任务开始", os.date("%Y-%m-%d %H:%M:%S"))
print("count =", 42, "ok =", true, "empty =", nil)
-- 调试 table 可结合 json.encode
print("payload:", json.encode({ a = 1, b = { 2, 3 } }))`,-1),m(`h4`,null,`report(val)`,-1),m(`p`,null,[S(`结构化结果输出。实时推送到下方`),m(`strong`,null,`右侧`),S(`面板，`),m(`strong`,null,`多次调用会覆盖`),S(`上一次内容。`)],-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`传入数据类型`),m(`th`,null,`右侧渲染方式`),m(`th`,null,`说明`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,[m(`code`,null,`{ columns = {...}, rows = { {...} } }`)]),m(`td`,null,[m(`code`,null,`el-table`),S(` 表格（可切 JSON）`)]),m(`td`,null,[S(`直接兼容 SQL 引擎 `),m(`code`,null,`engine.query`),S(` 返回值`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`{ docs = { {...}, ... } }`)]),m(`td`,null,[m(`code`,null,`el-table`),S(` 表格（可切 JSON）`)]),m(`td`,null,[S(`直接兼容 MongoDB / ES `),m(`code`,null,`engine.query`),S(` 返回值`)])]),m(`tr`,null,[m(`td`,null,[S(`对象数组 `),m(`code`,null,`{ {k=v}, {k=v} }`)]),m(`td`,null,[m(`code`,null,`el-table`),S(` 表格（可切 JSON）`)]),m(`td`,null,`自动汇总所有对象键作为表头列`)]),m(`tr`,null,[m(`td`,null,`普通 table / 嵌套数组`),m(`td`,null,`格式化 JSON`),m(`td`,null,`缩进 2 空格高亮展示`)]),m(`tr`,null,[m(`td`,null,[S(`字符串 / 数字 / 布尔 / `),m(`code`,null,`nil`)]),m(`td`,null,`标量文本`),m(`td`,null,`直接展示值本身`)])])],-1),m(`pre`,{class:`help-code`},`-- 进度覆盖更新
report({ stage = "fetching", progress = "50%" })
sleep(500)
-- 最终输出结构化表格
report({
  { id = 1, name = "Alice", score = 98, active = true },
  { id = 2, name = "Bob",   score = 87, active = false },
})`,-1),m(`h4`,null,`sleep(ms) 与错误捕获（pcall）`,-1),m(`p`,null,[m(`code`,null,`sleep(ms)`),S(` 休眠指定毫秒数并响应取消；引擎调用或 JSON 解析失败时会抛出 Lua 错误，可用 `),m(`code`,null,`pcall`),S(` 捕获避免中断整个脚本。`)],-1),m(`pre`,{class:`help-code`},`for i = 1, 5 do
  local ok, res = pcall(engine.query, "mysql", "SELECT NOW() AS ts")
  if ok then
    print("第", i, "次成功:", res.rows[1][1])
    report(res)
  else
    print("第", i, "次失败:", res)
  end
  sleep(1000)
end`,-1)]])):u.value===`json`?(t(),b(`div`,V,[...s[2]||=[m(`h3`,null,`高效 JSON 模块（json）`,-1),m(`p`,{class:`help-desc`},[S(`底层使用 Go 高性能库 `),m(`code`,null,`github.com/goccy/go-json`),S(`，直接与 Lua 值互转。`)],-1),m(`h4`,null,`类型映射规则`,-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`Lua 类型`),m(`th`,null,`JSON 类型`),m(`th`,null,`注意事项`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,[m(`code`,null,`nil`)]),m(`td`,null,[m(`code`,null,`null`)]),m(`td`,null,[S(`table 中值为 `),m(`code`,null,`nil`),S(` 的键在 Lua 中等同不存在，不会输出`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`boolean`)]),m(`td`,null,[m(`code`,null,`true`),S(` / `),m(`code`,null,`false`)]),m(`td`,null,`一对一映射`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`number`)]),m(`td`,null,`整数 / 浮点数`),m(`td`,null,[S(`整数值自动输出为整数（无多余 `),m(`code`,null,`.0`),S(`）`)])]),m(`tr`,null,[m(`td`,null,[S(`连续 `),m(`code`,null,`1..n`),S(` 整数键 table`)]),m(`td`,null,[S(`JSON 数组 `),m(`code`,null,`[...]`)]),m(`td`,null,`若混有字符串键或索引不连续，会转为 JSON 对象`)]),m(`tr`,null,[m(`td`,null,[S(`空 table `),m(`code`,null,`{}`)]),m(`td`,null,[S(`JSON 对象 `),m(`code`,null,`{}`)]),m(`td`,null,[S(`Lua 无法区分空数组与空对象，默认编码为 `),m(`code`,null,`{}`)])])])],-1),m(`h4`,null,`json.encode(val)`,-1),m(`pre`,{class:`help-code`},`local raw = json.encode({
  user = "alice",
  age = 28,
  roles = { "admin", "ops" },
  meta = { region = "cn-east" },
})
print(raw)`,-1),m(`h4`,null,`json.decode(str)`,-1),m(`pre`,{class:`help-code`},`local ok, data = pcall(json.decode, '{"code":0,"items":[{"id":1},{"id":2}]}')
if not ok then
  print("JSON 格式错误:", data)
  return
end
print("item count:", #data.items)
report(data.items)`,-1)]])):u.value===`engine_api`?(t(),b(`div`,H,[...s[3]||=[m(`h3`,null,`Engine 通用 API（engine）`,-1),m(`p`,{class:`help-desc`},[S(` 全局 `),m(`code`,null,`engine`),S(` 模块直接复用后端 `),m(`code`,null,`engine.Registry`),S(`，支持读写本系统 `),m(`code`,null,`config.yaml`),S(` 中配置的所有数据源。 调用失败时抛出 Lua 错误，可用 `),m(`code`,null,`pcall`),S(` 捕获。 `)],-1),m(`h4`,null,`函数签名`,-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`函数`),m(`th`,null,`参数`),m(`th`,null,`返回值`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.list()`)]),m(`td`,null,`无`),m(`td`,null,[m(`code`,null,`{ { name=..., type=... }, ... }`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.browse(name, path)`)]),m(`td`,null,[m(`code`,null,`name`),S(`: 引擎名；`),m(`code`,null,`path`),S(`: `),m(`code`,null,`BrowsePath`),S(` table（可省）`)]),m(`td`,null,[m(`code`,null,`{ nodes = { { id, name, kind, leaf, meta }, ... } }`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.query(name, req)`)]),m(`td`,null,[m(`code`,null,`name`),S(`: 引擎名；`),m(`code`,null,`req`),S(`: SQL 字符串或 `),m(`code`,null,`QueryRequest`),S(` table`)]),m(`td`,null,[m(`code`,null,`{ columns, rows, docs, raw, limit, offset, has_more, message }`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.mutate(name, req)`)]),m(`td`,null,[m(`code`,null,`name`),S(`: 引擎名；`),m(`code`,null,`req`),S(`: SQL 字符串或 `),m(`code`,null,`MutateRequest`),S(` table`)]),m(`td`,null,[m(`code`,null,`{ affected, message, raw }`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.stream(name, sql, opts, fn)`)]),m(`td`,null,[m(`code`,null,`name`),S(`: SQL 引擎名；`),m(`code`,null,`sql`),S(`: SELECT 语句；`),m(`code`,null,`opts`),S(`: `),m(`code`,null,`{ cursor = "id", batch = 2000 }`),S(`（`),m(`code`,null,`cursor`),S(` 必填）；`),m(`code`,null,`fn(row, idx)`),S(`: 逐行回调，放在最后`)]),m(`td`,null,[S(`已读取总行数（`),m(`code`,null,`number`),S(`），回调返回 `),m(`code`,null,`false`),S(` 可提前停止`)])])])],-1),m(`h4`,null,`常用请求字段速查`,-1),m(`ul`,null,[m(`li`,null,[m(`code`,null,`BrowsePath`),S(`：`),m(`code`,null,`database`),S(`、`),m(`code`,null,`schema`),S(`、`),m(`code`,null,`table`),S(`、`),m(`code`,null,`collection`),S(`、`),m(`code`,null,`index`),S(`、`),m(`code`,null,`prefix`),S(`、`),m(`code`,null,`bucket`),S(`、`),m(`code`,null,`topic`),S(`、`),m(`code`,null,`queue`),S(`、`),m(`code`,null,`exchange`),S(`、`),m(`code`,null,`vhost`),S(`、`),m(`code`,null,`key`),S(`、`),m(`code`,null,`group_id`),S(`、`),m(`code`,null,`kind`)]),m(`li`,null,[m(`code`,null,`QueryRequest`),S(`：`),m(`code`,null,`sql`),S(`、`),m(`code`,null,`command`),S(`、`),m(`code`,null,`args`),S(`、`),m(`code`,null,`filter`),S(`、`),m(`code`,null,`pipeline`),S(`、`),m(`code`,null,`projection`),S(`、`),m(`code`,null,`sort`),S(`、`),m(`code`,null,`dsl`),S(`、`),m(`code`,null,`limit`),S(`、`),m(`code`,null,`offset`),S(`、`),m(`code`,null,`partition`),S(`、`),m(`code`,null,`database`),S(`、`),m(`code`,null,`table`),S(`、`),m(`code`,null,`collection`),S(`、`),m(`code`,null,`index`),S(`、`),m(`code`,null,`topic`),S(`、`),m(`code`,null,`queue`),S(`、`),m(`code`,null,`bucket`),S(`、`),m(`code`,null,`key`),S(`、`),m(`code`,null,`group_id`)]),m(`li`,null,[m(`code`,null,`MutateRequest`),S(`：`),m(`code`,null,`op`),S(`、`),m(`code`,null,`sql`),S(`、`),m(`code`,null,`key`),S(`、`),m(`code`,null,`value`),S(`、`),m(`code`,null,`database`),S(`、`),m(`code`,null,`table`),S(`、`),m(`code`,null,`collection`),S(`、`),m(`code`,null,`index`),S(`、`),m(`code`,null,`doc_id`),S(`、`),m(`code`,null,`document`),S(`、`),m(`code`,null,`filter`),S(`、`),m(`code`,null,`topic`),S(`、`),m(`code`,null,`queue`),S(`、`),m(`code`,null,`exchange`),S(`、`),m(`code`,null,`bucket`),S(`、`),m(`code`,null,`body`),S(`、`),m(`code`,null,`content_type`),S(`、`),m(`code`,null,`group_id`),S(`、`),m(`code`,null,`partition`)])],-1),m(`h4`,null,`基础示例`,-1),m(`pre`,{class:`help-code`},`-- 1. 查看所有可用引擎
local list = engine.list()
for _, eng in ipairs(list) do
  print(eng.name, "(" .. eng.type .. ")")
end

-- 2. 浏览引擎顶层元数据（表 / 集合 / 索引 / Topic 等）
local meta = engine.browse("mysql", {})
report(meta.nodes)`,-1)]])):u.value===`sql`?(t(),b(`div`,U,[...s[4]||=[m(`h3`,null,`SQL 引擎 CRUD（MySQL / TiDB / Doris / ClickHouse / RisingWave）`,-1),m(`p`,{class:`help-desc`},[S(` 所有 SQL 引擎均支持 `),m(`code`,null,`engine.query(name, sqlStr)`),S(` 与 `),m(`code`,null,`engine.mutate(name, sqlStr)`),S(` 简写，也支持传入 table 指定 `),m(`code`,null,`limit`),S(` / `),m(`code`,null,`offset`),S(`。 `)],-1),m(`h4`,null,`Browse（浏览库表与表结构）`,-1),m(`pre`,{class:`help-code`},`-- 列出所有表
local tables = engine.browse("mysql", {})
print("表数量:", #(tables.nodes or {}))

-- 查看某张表的列信息
local cols = engine.browse("mysql", { table = "users" })
report(cols.nodes)`,-1),m(`h4`,null,`Create（新增单条 / 批量写入）`,-1),m(`pre`,{class:`help-code`},`local r = engine.mutate("mysql", [[
  INSERT INTO users (name, age, status)
  VALUES
    ('Alice', 28, 'active'),
    ('Bob',   32, 'active')
]])
print("插入行数:", r.affected)`,-1),m(`h4`,null,`Read（查询并遍历结果集）`,-1),m(`pre`,{class:`help-code`},`local res = engine.query("mysql", {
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
report(res)`,-1),m(`h4`,null,`Stream（按游标分批流式读取大表，与 TASK 一致）`,-1),m(`p`,null,[S(` 与 TASK 相同的 keyset 分页：每批执行一条 `),m(`code`,null,`WHERE 游标 > 上次值 ORDER BY 游标 LIMIT batch`),S(`，读完立即释放连接，逐行回调 `),m(`code`,null,`fn(row, idx)`),S(`，不会把整表装入内存。 `)],-1),m(`ul`,null,[m(`li`,null,[m(`code`,null,`opts.cursor`),S(`（`),m(`strong`,null,`必填`),S(`）：游标列，如 `),m(`code`,null,`"id"`),S(`；降序 `),m(`code`,null,`"id desc"`),S(`；多列 `),m(`code`,null,`"a,b"`),S(`。游标列需要唯一且非 NULL（通常是主键或自增 id），并且必须出现在 SELECT 结果中。`)]),m(`li`,null,[m(`code`,null,`opts.batch`),S(`：每批行数，默认 `),m(`code`,null,`2000`),S(`，上限 `),m(`code`,null,`20000`),S(`。`)]),m(`li`,null,[S(`回调返回 `),m(`code`,null,`false`),S(` 会立即停止，后续批次不再查询；点击「取消执行」会立即中断。`)]),m(`li`,null,`返回值为已读取的总行数。`),m(`li`,null,`支持引擎：MySQL、TiDB、Doris（已用真实数据源验证）；ClickHouse、RisingWave 已实现但未实测。`)],-1),m(`pre`,{class:`help-code`},`local total = 0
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
report({ scanned = count, total_amount = total })`,-1),m(`h4`,null,`Stream（降序读取与多列游标）`,-1),m(`pre`,{class:`help-code`},`-- 从最大 id 往回读
engine.stream("mysql", "SELECT id, name FROM users", { cursor = "id desc", batch = 1000 }, function(row, idx)
  print(idx, row.id, row.name)
  return idx < 100 -- 只读前 100 行
end)

-- 多列游标：(tenant_id, id) 组合为唯一键时使用
engine.stream("tidb", "SELECT tenant_id, id, payload FROM events", { cursor = "tenant_id,id", batch = 5000 }, function(row, idx)
  -- 处理 row.tenant_id / row.id / row.payload
end)`,-1),m(`h4`,null,`Update（更新）`,-1),m(`pre`,{class:`help-code`},`local r = engine.mutate("mysql", [[
  UPDATE users SET age = age + 1 WHERE name = 'Alice'
]])
print("影响行数:", r.affected)`,-1),m(`h4`,null,`Delete（删除）`,-1),m(`pre`,{class:`help-code`},`local r = engine.mutate("mysql", "DELETE FROM users WHERE name = 'Bob'")
print("删除行数:", r.affected)`,-1)]])):u.value===`redis`?(t(),b(`div`,W,[...s[5]||=[m(`h3`,null,`Redis / Redis Cluster CRUD`,-1),m(`p`,{class:`help-desc`},[m(`code`,null,`engine.query`),S(` 支持执行任意 Redis 命令（`),m(`code`,null,`{ command = "CMD", args = {...} }`),S(`）； `),m(`code`,null,`engine.mutate`),S(` 提供便捷的 `),m(`code`,null,`set`),S(` 与 `),m(`code`,null,`del`),S(` 操作。 `)],-1),m(`h4`,null,`Browse（扫描 Key）`,-1),m(`pre`,{class:`help-code`},`local res = engine.browse("redis", { prefix = "user:" })
report(res.nodes)`,-1),m(`h4`,null,`Create / Update（String / Hash / ZSet / List）`,-1),m(`pre`,{class:`help-code`},`-- String 写入（mutate set）
engine.mutate("redis", { op = "set", key = "user:1001", value = "Alice" })

-- String 写入并设置过期时间（query 执行 SET EX）
engine.query("redis", { command = "SET", args = { "session:abc", "token_val", "EX", 3600 } })

-- Hash 写入
engine.query("redis", { command = "HSET", args = { "profile:1001", "name", "Alice", "age", "28" } })

-- Sorted Set 写入
engine.query("redis", { command = "ZADD", args = { "rank:score", 98.5, "Alice", 87.0, "Bob" } })`,-1),m(`h4`,null,`Read（读取各类数据结构）`,-1),m(`pre`,{class:`help-code`},`-- String 读取
local s = engine.query("redis", { command = "GET", args = { "user:1001" } })
print("GET:", s.raw)

-- Hash 读取（返回表格结构）
local h = engine.query("redis", { command = "HGETALL", args = { "profile:1001" } })
report(h)

-- ZSet 倒序 Top 10
local top = engine.query("redis", { command = "ZREVRANGE", args = { "rank:score", 0, 9, "WITHSCORES" } })
print("Top:", json.encode(top.rows or top.raw))`,-1),m(`h4`,null,`Delete（删除 Key / Field）`,-1),m(`pre`,{class:`help-code`},`-- 删除整个 key
local r = engine.mutate("redis", { op = "del", key = "user:1001" })
print("deleted:", r.affected)

-- 删除 Hash 中单个字段
engine.query("redis", { command = "HDEL", args = { "profile:1001", "age" } })`,-1)]])):u.value===`mongo`?(t(),b(`div`,G,[...s[6]||=[m(`h3`,null,`MongoDB CRUD`,-1),m(`p`,{class:`help-desc`},[m(`code`,null,`filter`),S(`、`),m(`code`,null,`document`),S(`、`),m(`code`,null,`sort`),S(`、`),m(`code`,null,`projection`),S(`、`),m(`code`,null,`pipeline`),S(` 均可直接传 Lua table（自动序列化为 JSON）。 `),m(`code`,null,`engine.query`),S(` 返回的 `),m(`code`,null,`res.docs`),S(` 可直接通过 `),m(`code`,null,`report(res)`),S(` 渲染为表格。 `)],-1),m(`h4`,null,`Browse（列出集合）`,-1),m(`pre`,{class:`help-code`},`local cols = engine.browse("mongo", {})
report(cols.nodes)`,-1),m(`h4`,null,`Create（单条 / 批量插入）`,-1),m(`pre`,{class:`help-code`},`-- insertOne（op 也支持 "insert"）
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
})`,-1),m(`h4`,null,`Read（条件查询 / 投影排序 / 聚合 Pipeline）`,-1),m(`pre`,{class:`help-code`},`-- 条件查询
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
report(agg)`,-1),m(`h4`,null,`Update（更新 / 替换文档）`,-1),m(`pre`,{class:`help-code`},`-- updateOne / updateMany / replaceOne
local r = engine.mutate("mongo", {
  op = "updateOne",
  collection = "orders",
  filter = { order_no = "O-1002" },
  document = { ["$set"] = { status = "paid", paid_at = os.time() } },
})
print("修改文档数:", r.affected)`,-1),m(`h4`,null,`Delete（删除文档）与索引管理`,-1),m(`pre`,{class:`help-code`},`-- deleteOne / deleteMany
local r = engine.mutate("mongo", {
  op = "deleteMany",
  collection = "orders",
  filter = { status = "cancelled" },
})
print("删除文档数:", r.affected)

-- 创建 / 删除索引
engine.mutate("mongo", { op = "createIndex", collection = "orders", document = { keys = { order_no = 1 }, unique = true } })
engine.mutate("mongo", { op = "dropIndex",   collection = "orders", key = "order_no_1" })`,-1)]])):u.value===`es`?(t(),b(`div`,K,[...s[7]||=[m(`h3`,null,`Elasticsearch CRUD`,-1),m(`p`,{class:`help-desc`},`支持索引管理、文档写入/更新/删除，以及完整 Search DSL（查询与聚合）。`,-1),m(`h4`,null,`Browse（列出索引）`,-1),m(`pre`,{class:`help-code`},`local idxs = engine.browse("es", {})
report(idxs.nodes)`,-1),m(`h4`,null,`Create（创建索引 / 写入文档）`,-1),m(`pre`,{class:`help-code`},`-- 创建索引（可选 settings / mappings）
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
print(r.message)`,-1),m(`h4`,null,`Read（DSL 条件查询）`,-1),m(`pre`,{class:`help-code`},`local res = engine.query("es", {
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
report(res)`,-1),m(`h4`,null,`Update（局部更新文档 / 更新 Mapping）`,-1),m(`pre`,{class:`help-code`},`-- 局部更新文档（doc 合并）
engine.mutate("es", {
  op = "update",
  index = "app_logs",
  doc_id = "log-1001",
  document = { level = "WARN", msg = "updated warning" },
})`,-1),m(`h4`,null,`Delete（删除文档 / 删除索引）`,-1),m(`pre`,{class:`help-code`},`-- 删除单条文档
engine.mutate("es", { op = "delete", index = "app_logs", doc_id = "log-1001" })

-- 删除整个索引（谨慎操作）
-- engine.mutate("es", { op = "delete_index", index = "app_logs" })`,-1)]])):u.value===`kafka`?(t(),b(`div`,q,[...s[8]||=[m(`h3`,null,`Kafka 读写与管理`,-1),m(`h4`,null,`Browse（列出 Topic / 消费组）`,-1),m(`pre`,{class:`help-code`},`local topics = engine.browse("kafka", {})
report(topics.nodes)`,-1),m(`h4`,null,`Create / Produce（发送消息）`,-1),m(`pre`,{class:`help-code`},`local r = engine.mutate("kafka", {
  op = "produce",
  topic = "order_events",
  key = "order-1001",
  body = json.encode({ event = "paid", order_id = 1001, ts = os.time() }),
})
print("发送结果:", r.affected, r.message)`,-1),m(`h4`,null,`Read（方式 1：按分区与 offset 读取，不提交位点）`,-1),m(`p`,null,[m(`code`,null,`offset = 0`),S(` 从最早开始，`),m(`code`,null,`offset < 0`),S(` 从最新开始，`),m(`code`,null,`offset > 0`),S(` 从指定绝对 offset 开始。`)],-1),m(`pre`,{class:`help-code`},`local res = engine.query("kafka", {
  topic = "order_events",
  partition = 0,
  offset = 0,
  limit = 20,
})
report(res)`,-1),m(`h4`,null,`Consume（方式 2：按消费组 group_id 消费并自动提交 offset）`,-1),m(`p`,null,[S(`传入 `),m(`code`,null,`group_id`),S(` 后按 Kafka Consumer Group 消费全部分区并自动提交位点，可配合循环与 `),m(`code`,null,`sleep`),S(` 持续消费（点击「取消执行」立即停止）。`)],-1),m(`pre`,{class:`help-code`},`local total = 0
while true do
  local res = engine.query("kafka", {
    topic = "order_events",
    group_id = "lua_worker_group",
    limit = 50,
  })
  local rows = res.rows or {}
  if #rows > 0 then
    total = total + #rows
    for _, r in ipairs(rows) do
      -- 列顺序: [1]=partition, [2]=offset, [3]=key, [4]=value, [5]=time
      print(string.format("p=%s off=%s key=%s val=%s", r[1], r[2], r[3], r[4]))
    end
    report({ consumed_total = total, last_batch = #rows, time = os.date("%H:%M:%S") })
  else
    sleep(500)
  end
end`,-1),m(`h4`,null,`Update / Delete（Topic 与消费组管理）`,-1),m(`pre`,{class:`help-code`},`-- 创建 Topic
engine.mutate("kafka", { op = "create_topic", topic = "demo_topic" })

-- 扩容分区
engine.mutate("kafka", { op = "create_partitions", topic = "demo_topic", partition = 6 })

-- 删除 Topic
engine.mutate("kafka", { op = "delete_topic", topic = "demo_topic" })

-- 删除消费组
engine.mutate("kafka", { op = "delete_consumer_group", group_id = "old_group" })`,-1)]])):u.value===`rabbitmq`?(t(),b(`div`,J,[...s[9]||=[m(`h3`,null,`RabbitMQ 读写与管理`,-1),m(`h4`,null,`Browse（列出队列 / 交换机）`,-1),m(`pre`,{class:`help-code`},`local queues = engine.browse("rabbitmq", {})
report(queues.nodes)`,-1),m(`h4`,null,`Create / Publish（发布消息）`,-1),m(`pre`,{class:`help-code`},`-- 直接发送到指定队列（默认交换机 exchange=""）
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
})`,-1),m(`h4`,null,`Read（方式 1：预览队列消息，不消费 / 自动 requeue）`,-1),m(`pre`,{class:`help-code`},`local res = engine.query("rabbitmq", {
  queue = "demo_queue",
  limit = 10,
})
-- 列顺序: [1]=exchange, [2]=routing_key, [3]=body, [4]=content_type, [5]=message_count, [6]=redelivered
report(res)`,-1),m(`h4`,null,`Consume（方式 2：消费并 ACK，传入 command = "consume" 或 "ack"）`,-1),m(`p`,null,[S(`拉取消息并执行 ACK（从队列中移除）；可结合循环与 `),m(`code`,null,`sleep`),S(` 持续消费，点击「取消执行」会立即停止。`)],-1),m(`pre`,{class:`help-code`},`local total = 0
while true do
  local res = engine.query("rabbitmq", {
    queue = "demo_queue",
    command = "consume", -- 也支持 "ack"
    limit = 50,          -- 每次最多消费条数
  })
  local rows = res.rows or {}
  if #rows > 0 then
    total = total + #rows
    for _, r in ipairs(rows) do
      print(string.format("rk=%s body=%s", r[2], r[3]))
    end
    report({ consumed_total = total, last_batch = #rows, time = os.date("%H:%M:%S") })
  else
    sleep(500)
  end
end`,-1),m(`h4`,null,`Update / Delete（队列、交换机与绑定管理）`,-1),m(`pre`,{class:`help-code`},`-- 创建队列 / 交换机
engine.mutate("rabbitmq", { op = "create_queue", queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "create_exchange", exchange = "events_ex", value = "topic" })

-- 绑定 / 解绑（key 为 routing_key）
engine.mutate("rabbitmq", { op = "bind",   exchange = "events_ex", queue = "demo_queue", key = "order.*" })
engine.mutate("rabbitmq", { op = "unbind", exchange = "events_ex", queue = "demo_queue", key = "order.*" })

-- 清空队列 / 删除队列 / 删除交换机
engine.mutate("rabbitmq", { op = "purge_queue",     queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "delete_queue",    queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "delete_exchange", exchange = "events_ex" })`,-1)]])):u.value===`s3`?(t(),b(`div`,Y,[...s[10]||=[m(`h3`,null,`S3 对象存储 CRUD`,-1),m(`h4`,null,`Browse（列出 Bucket 或对象目录）`,-1),m(`pre`,{class:`help-code`},`-- 列出所有 Bucket
local buckets = engine.browse("s3", {})
print("Buckets:", #(buckets.nodes or {}))

-- 列出指定 Bucket 下某前缀的对象
local objs = engine.browse("s3", { bucket = "my-bucket", prefix = "reports/2026/" })
report(objs.nodes)`,-1),m(`h4`,null,`Create / Update（上传或覆盖对象）`,-1),m(`pre`,{class:`help-code`},`-- op 支持 "put" / "insert" / "update"
local r = engine.mutate("s3", {
  op = "put",
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
  body = json.encode({ date = os.date("%Y-%m-%d"), total = 1234 }),
  content_type = "application/json",
})
print("uploaded:", r.affected, r.message)`,-1),m(`h4`,null,`Read（读取对象内容）`,-1),m(`pre`,{class:`help-code`},`local obj = engine.query("s3", {
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
})
-- 若内容为 JSON 字符串，可解码后结构化展示
if type(obj.raw) == "string" then
  local ok, parsed = pcall(json.decode, obj.raw)
  report(ok and parsed or obj.raw)
else
  report(obj)
end`,-1),m(`h4`,null,`Delete（删除对象）`,-1),m(`pre`,{class:`help-code`},`local r = engine.mutate("s3", {
  op = "delete",
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
})
print("deleted:", r.affected)`,-1)]])):l(``,!0)])])]),_:1},8,[`model-value`])}}}),[[`__scopeId`,`data-v-7119ebda`]]),ce={class:`page-card lua-page`},le={class:`lua-layout`},ue={class:`lua-nav`},de={class:`nav-header`},fe={style:{display:`flex`,"align-items":`center`,gap:`6px`}},pe={class:`tree-node`},me={class:`tree-count`},he={class:`tree-children`},ge={style:{display:`flex`,gap:`6px`,"margin-bottom":`8px`}},_e={class:`nav-list`},ve=[`onClick`],ye=[`title`],be={key:0,class:`nav-empty`},xe={class:`lua-main`},Se={class:`lua-toolbar`},Ce=[`title`],we={class:`lua-output-split`},Te={class:`output-pane`},Ee={class:`output-header`},De={class:`output-title`},Oe={class:`output-sub`},ke={key:0,class:`exec-error-bar`},Ae={key:0,class:`output-empty`},je={key:1,class:`print-pre`},Me={class:`output-pane`},Ne={class:`output-header`},Pe={class:`output-actions`},Fe={class:`report-body`},Ie={key:0,class:`output-empty`},Le={key:2,class:`report-scalar`},Re={key:3,class:`report-json`},X=`__lua__`,ze=_(x({__name:`Lua`,setup(_){let x=i([]),T=i(!1),E=i(!0),D=i(``),O=i(null),k=i(``),A=i(`-- 示例：print 输出到左侧，report 覆盖输出到右侧
local list = engine.list()
print("已配置引擎数:", #list)
report(list)
`),j=i(!1),M=i(!1),N=i(!1),P=i(``),F=i(`info`),I=i(``),L=i([]),R=i(null),z=i(!1),B=i(null),V=i(`table`),H=i(!1),U=null,W=!1,G=null,K=g(()=>{let e=D.value.trim().toLowerCase();return e?x.value.filter(t=>t.name.toLowerCase().includes(e)):x.value}),q=[re.define(oe),ae,C.highest(w.of([{key:`Mod-Enter`,run:()=>(qe(),!0)}]))],J=g(()=>{if(!z.value||B.value==null)return null;let e=B.value;if(typeof e==`object`&&!Array.isArray(e)&&Array.isArray(e.columns)&&e.columns.length>0&&Array.isArray(e.rows)){let t=e.columns.map(e=>String(e));return{columns:t,rows:e.rows.map(e=>{let n={};return Array.isArray(e)&&t.forEach((t,r)=>{n[t]=e[r]}),n})}}return typeof e==`object`&&!Array.isArray(e)&&Array.isArray(e.docs)&&e.docs.length>0&&e.docs.every(e=>e&&typeof e==`object`&&!Array.isArray(e))?Y(e.docs):Array.isArray(e)&&e.length>0&&e.every(e=>e&&typeof e==`object`&&!Array.isArray(e))?Y(e):null});function Y(e){let t=new Set;for(let n of e)for(let e of Object.keys(n))t.add(e);let n=Array.from(t);return n.length?{columns:n,rows:e}:null}let ze=g(()=>{if(!z.value)return!1;let e=B.value;return typeof e!=`object`||!e}),Be=g(()=>{try{return JSON.stringify(B.value,null,2)}catch{return String(B.value)}});function Ve(e){if(e==null)return``;if(typeof e==`object`)try{return JSON.stringify(e)}catch{return String(e)}return String(e)}function He(e){return e===null?`null`:e===void 0?`nil`:String(e)}function Z(){L.value=[],I.value=``}function Q(){z.value=!1,B.value=null}async function $(){T.value=!0;try{let e=await y.request(`saved_query_list`,{engine:X});x.value=Array.isArray(e?.queries)?e.queries:[],O.value!==null&&(x.value.find(e=>e.id===O.value)||(O.value=null,k.value=``,A.value=``))}catch(e){d.error(e?.message||`加载 Lua 脚本列表失败`)}finally{T.value=!1}}async function Ue(){let e=``;try{let{value:t}=await v.prompt(`请输入新 Lua 脚本名称（创建后不可修改）`,`新增 query`,{confirmButtonText:`确认新建`,cancelButtonText:`取消`,inputPlaceholder:`例如：check_orders`,inputValidator:e=>!e||!e.trim()?`请输入脚本名称`:!0});e=t.trim()}catch{return}let t=`-- ${e}
local list = engine.list()
print("已配置引擎数:", #list)
report(list)
`;try{let n=(await y.request(`saved_query_create`,{engine:X,payload:{name:e,sql:t}}))?.query;await $(),n&&We(n),d.success(`已新建`)}catch(e){d.error(e?.message||`新建失败`)}}function We(e){O.value=e.id,k.value=e.name,A.value=e.sql,I.value=``,P.value=``}async function Ge(){if(O.value===null)d.warning(`请先新建或选择一个脚本`);else{j.value=!0;try{await y.request(`saved_query_update`,{engine:X,payload:{id:O.value,name:k.value,sql:A.value}}),await $(),d.success(`已保存`)}catch(e){d.error(e?.message||`保存失败`)}finally{j.value=!1}}}async function Ke(){if(O.value!==null){try{await v.confirm(`确认删除脚本「${k.value}」吗？`,`删除确认`,{type:`warning`})}catch{return}M.value=!0;try{await y.request(`saved_query_delete`,{engine:X,payload:{id:O.value}}),d.success(`已删除`),O.value=null,k.value=``,A.value=``,Z(),Q(),P.value=``,await $()}catch(e){d.error(e?.message||`删除失败`)}finally{M.value=!1}}}async function qe(){if(!(N.value||O.value===null)){try{await y.request(`saved_query_update`,{engine:X,payload:{id:O.value,name:k.value,sql:A.value}});let e=x.value.find(e=>e.id===O.value);e&&(e.sql=A.value)}catch(e){d.error(e?.message||`自动保存失败`)}if(!A.value.trim())d.warning(`请先编写 Lua 脚本`);else{Z(),Q(),N.value=!0,W=!0,P.value=`运行中…`,F.value=`info`,U=new AbortController;try{let e=(await y.request(`lua_exec`,{payload:{code:A.value}},{signal:U.signal}))?.elapsed_ms??0;P.value=`已完成 (${e} ms)`,F.value=`success`}catch(e){let t=e?.message||`执行失败`;t===`已取消`||t.includes(`已取消`)?(P.value=`已取消`,F.value=`warning`):(P.value=`执行失败`,F.value=`danger`,I.value=t)}finally{N.value=!1,W=!1,U=null}}}}function Je(){U&&U.abort()}function Ye(e){if(W){if(e.event===`lua_print`){let t=e.data?.text??``;L.value.push(String(t)),te(()=>{let e=R.value;e&&(e.scrollTop=e.scrollHeight)})}else e.event===`lua_report`&&(z.value=!0,B.value=e.data?.value??null)}}return n(()=>{G=y.onEvent(Ye),$()}),c(()=>{U&&U.abort(),G&&G()}),(n,i)=>{let c=h(`el-button`),d=h(`Plus`),g=h(`Minus`),_=h(`el-icon`),v=h(`el-input`),y=h(`el-divider`),te=h(`el-tag`),C=h(`QuestionFilled`),w=h(`el-radio-button`),re=h(`el-radio-group`),ae=h(`el-table-column`),oe=h(`el-table`);return t(),b(`div`,ce,[m(`div`,le,[m(`div`,ue,[m(`div`,de,[i[9]||=m(`span`,{class:`nav-header-title`},`导航`,-1),m(`div`,fe,[u(c,{link:``,type:`info`,onClick:i[0]||=e=>H.value=!0},{default:a(()=>[...i[7]||=[S(`帮助`,-1)]]),_:1}),u(c,{link:``,type:`primary`,loading:T.value,onClick:$},{default:a(()=>[...i[8]||=[S(`刷新`,-1)]]),_:1},8,[`loading`])])]),m(`div`,pe,[m(`div`,{class:`tree-node-label`,onClick:i[1]||=e=>E.value=!E.value},[u(_,{class:`tree-caret`},{default:a(()=>[E.value?(t(),p(g,{key:1})):(t(),p(d,{key:0}))]),_:1}),i[10]||=m(`span`,null,`queries`,-1),m(`span`,me,`(`+r(x.value.length)+`)`,1)]),s(m(`div`,he,[u(v,{modelValue:D.value,"onUpdate:modelValue":i[2]||=e=>D.value=e,clearable:``,size:`small`,placeholder:`搜索 query`,style:{"margin-bottom":`8px`}},null,8,[`modelValue`]),m(`div`,ge,[u(c,{type:`primary`,size:`small`,style:{flex:`1`},onClick:Ue},{default:a(()=>[...i[11]||=[S(` 新增 query `,-1)]]),_:1})]),m(`div`,_e,[(t(!0),b(f,null,o(K.value,n=>(t(),b(`div`,{key:n.id,class:e([`nav-item`,{active:O.value===n.id}]),onClick:e=>We(n)},[m(`span`,{class:`nav-item-name`,title:n.name},r(n.name),9,ye)],10,ve))),128)),K.value.length?l(``,!0):(t(),b(`div`,be,r(D.value.trim()?`无匹配 query`:`暂无 query，请点击「新增 query」`),1))])],512),[[ee,E.value]])])]),m(`div`,xe,[O.value===null?l(``,!0):(t(),b(f,{key:0},[m(`div`,Se,[m(`span`,{class:`current-query-name`,title:k.value},r(k.value),9,Ce),u(c,{size:`small`,type:`primary`,plain:``,disabled:N.value,loading:j.value,onClick:Ge},{default:a(()=>[...i[12]||=[S(` 保存 `,-1)]]),_:1},8,[`disabled`,`loading`]),u(c,{size:`small`,type:`danger`,plain:``,disabled:N.value,loading:M.value,onClick:Ke},{default:a(()=>[...i[13]||=[S(` 删除 `,-1)]]),_:1},8,[`disabled`,`loading`]),u(y,{direction:`vertical`}),N.value?(t(),p(c,{key:1,size:`small`,type:`danger`,onClick:Je},{default:a(()=>[...i[15]||=[S(` 取消执行 `,-1)]]),_:1})):(t(),p(c,{key:0,size:`small`,type:`success`,onClick:qe},{default:a(()=>[...i[14]||=[S(` 执行 (⌘/Ctrl+Enter) `,-1)]]),_:1})),P.value?(t(),p(te,{key:2,type:F.value,size:`small`},{default:a(()=>[S(r(P.value),1)]),_:1},8,[`type`])):l(``,!0),i[17]||=m(`div`,{style:{flex:`1`}},null,-1),u(c,{size:`small`,plain:``,onClick:i[3]||=e=>H.value=!0},{default:a(()=>[u(_,{style:{"margin-right":`4px`}},{default:a(()=>[u(C)]),_:1}),i[16]||=S(` 帮助 `,-1)]),_:1})]),m(`div`,{class:e([`lua-editor-wrap`,{"is-disabled":N.value}])},[u(ne(ie),{modelValue:A.value,"onUpdate:modelValue":i[4]||=e=>A.value=e,placeholder:`-- 在此编写 Lua 脚本，使用 print(...) 输出日志，使用 report(val) 输出结构化结果`,style:{height:`100%`,width:`100%`},autofocus:!1,disabled:N.value,"indent-with-tab":!0,"tab-size":2,extensions:q},null,8,[`modelValue`,`disabled`])],2),m(`div`,we,[m(`div`,Te,[m(`div`,Ee,[m(`span`,De,[i[18]||=S(` print 输出 `,-1),m(`span`,Oe,`(`+r(L.value.length)+` 行)`,1)]),u(c,{link:``,size:`small`,onClick:Z},{default:a(()=>[...i[19]||=[S(`清空`,-1)]]),_:1})]),I.value?(t(),b(`div`,ke,r(I.value),1)):l(``,!0),m(`div`,{ref_key:`printScrollRef`,ref:R,class:`print-body`},[!L.value.length&&!I.value?(t(),b(`div`,Ae,` 暂无 print 输出 `)):(t(),b(`pre`,je,r(L.value.join(`
`)),1))],512)]),m(`div`,Me,[m(`div`,Ne,[i[23]||=m(`span`,{class:`output-title`},`report 输出`,-1),m(`div`,Pe,[J.value?(t(),p(re,{key:0,modelValue:V.value,"onUpdate:modelValue":i[5]||=e=>V.value=e,size:`small`,style:{"margin-right":`8px`}},{default:a(()=>[u(w,{value:`table`},{default:a(()=>[...i[20]||=[S(`表格`,-1)]]),_:1}),u(w,{value:`json`},{default:a(()=>[...i[21]||=[S(`JSON`,-1)]]),_:1})]),_:1},8,[`modelValue`])):l(``,!0),u(c,{link:``,size:`small`,onClick:Q},{default:a(()=>[...i[22]||=[S(`清空`,-1)]]),_:1})])]),m(`div`,Fe,[z.value?J.value&&V.value===`table`?(t(),p(oe,{key:1,data:J.value.rows,border:``,stripe:``,size:`small`,height:`100%`,style:{width:`100%`}},{default:a(()=>[(t(!0),b(f,null,o(J.value.columns,e=>(t(),p(ae,{key:e,prop:e,label:e,"min-width":`120`,"show-overflow-tooltip":``},{default:a(({row:t})=>[m(`span`,null,r(Ve(t[e])),1)]),_:2},1032,[`prop`,`label`]))),128))]),_:1},8,[`data`])):ze.value?(t(),b(`div`,Le,r(He(B.value)),1)):(t(),b(`pre`,Re,r(Be.value),1)):(t(),b(`div`,Ie,` 暂无 report 输出（调用 report(val) 将覆盖展示在此处） `))])])])],64))])]),u(se,{modelValue:H.value,"onUpdate:modelValue":i[6]||=e=>H.value=e},null,8,[`modelValue`])])}}}),[[`__scopeId`,`data-v-fc3e5d52`]]);export{ze as default};