import{B as e,D as t,E as n,H as r,I as i,N as a,O as o,P as s,T as c,_ as l,b as u,c as d,f,g as p,h as m,k as h,l as ee,m as g,o as _,s as v,t as y,v as b,w as te,x,y as S,z as ne}from"./index-CcW6KNgl.js";import{F as re,M as ie,d as ae,n as oe,t as se}from"./dist-eYGMHAIr.js";function C(e){return RegExp(`^(?:`+e.join(`|`)+`)`,`i`)}function w(e){return RegExp(`^(?:`+e.join(`|`)+`)$`,`i`)}var T=w(`_G,_VERSION,assert,collectgarbage,dofile,error,getfenv,getmetatable,ipairs,load,loadfile,loadstring,module,next,pairs,pcall,print,rawequal,rawget,rawset,require,select,setfenv,setmetatable,tonumber,tostring,type,unpack,xpcall,coroutine.create,coroutine.resume,coroutine.running,coroutine.status,coroutine.wrap,coroutine.yield,debug.debug,debug.getfenv,debug.gethook,debug.getinfo,debug.getlocal,debug.getmetatable,debug.getregistry,debug.getupvalue,debug.setfenv,debug.sethook,debug.setlocal,debug.setmetatable,debug.setupvalue,debug.traceback,close,flush,lines,read,seek,setvbuf,write,io.close,io.flush,io.input,io.lines,io.open,io.output,io.popen,io.read,io.stderr,io.stdin,io.stdout,io.tmpfile,io.type,io.write,math.abs,math.acos,math.asin,math.atan,math.atan2,math.ceil,math.cos,math.cosh,math.deg,math.exp,math.floor,math.fmod,math.frexp,math.huge,math.ldexp,math.log,math.log10,math.max,math.min,math.modf,math.pi,math.pow,math.rad,math.random,math.randomseed,math.sin,math.sinh,math.sqrt,math.tan,math.tanh,os.clock,os.date,os.difftime,os.execute,os.exit,os.getenv,os.remove,os.rename,os.setlocale,os.time,os.tmpname,package.cpath,package.loaded,package.loaders,package.loadlib,package.path,package.preload,package.seeall,string.byte,string.char,string.dump,string.find,string.format,string.gmatch,string.gsub,string.len,string.lower,string.match,string.rep,string.reverse,string.sub,string.upper,table.concat,table.insert,table.maxn,table.remove,table.sort`.split(`,`)),E=w([`and`,`break`,`elseif`,`false`,`nil`,`not`,`or`,`return`,`true`,`function`,`end`,`if`,`then`,`else`,`do`,`while`,`repeat`,`until`,`for`,`in`,`local`]),D=w([`function`,`if`,`repeat`,`do`,`\\(`,`{`]),O=w([`end`,`until`,`\\)`,`}`]),k=C([`end`,`until`,`\\)`,`}`,`else`,`elseif`]);function A(e){for(var t=0;e.eat(`=`);)++t;return e.eat(`[`),t}function j(e,t){var n=e.next();return n==`-`&&e.eat(`-`)?e.eat(`[`)&&/[\[=]/.test(e.peek())?(t.cur=M(A(e),`comment`))(e,t):(e.skipToEnd(),`comment`):n==`"`||n==`'`?(t.cur=N(n))(e,t):n==`[`&&/[\[=]/.test(e.peek())?(t.cur=M(A(e),`string`))(e,t):/\d/.test(n)?(e.eatWhile(/[\w.%]/),`number`):/[\w_]/.test(n)?(e.eatWhile(/[\w\\\-_.]/),`variable`):null}function M(e,t){return function(n,r){for(var i=null,a;(a=n.next())!=null;)if(i==null)a==`]`&&(i=0);else if(a==`=`)++i;else if(a==`]`&&i==e){r.cur=j;break}else i=null;return t}}function N(e){return function(t,n){for(var r=!1,i;(i=t.next())!=null&&(i!=e||r);)r=!r&&i==`\\`;return r||(n.cur=j),`string`}}var ce={name:`lua`,startState:function(){return{basecol:0,indentDepth:0,cur:j}},token:function(e,t){if(e.eatSpace())return null;var n=t.cur(e,t),r=e.current();return n==`variable`&&(E.test(r)?n=`keyword`:T.test(r)&&(n=`builtin`)),n!=`comment`&&n!=`string`&&(D.test(r)?++t.indentDepth:O.test(r)&&--t.indentDepth),n},indent:function(e,t,n){var r=k.test(t);return e.basecol+n.unit*(e.indentDepth-+!!r)},languageData:{indentOnInput:/^\s*(?:end|until|else|\)|\})$/,commentTokens:{line:`--`,block:{open:`--[[`,close:`]]--`}}}},P={class:`help-layout`},F={class:`help-nav`},I=[`onClick`],L={class:`help-body`},R={key:0,class:`help-section`},z={key:1,class:`help-section`},B={key:2,class:`help-section`},V={key:3,class:`help-section`},H={key:4,class:`help-section`},U={key:5,class:`help-section`},W={key:6,class:`help-section`},G={key:7,class:`help-section`},K={key:8,class:`help-section`},q={key:9,class:`help-section`},le=_(x({__name:`LuaHelpDrawer`,props:{modelValue:{type:Boolean}},emits:[`update:modelValue`],setup(n,{emit:s}){let c=s,u=i(`io`),d=[{id:`io`,title:`输出与流程控制`},{id:`json`,title:`高效 JSON 模块`},{id:`engine_api`,title:`Engine 通用 API`},{id:`sql`,title:`SQL 引擎 CRUD`},{id:`redis`,title:`Redis CRUD`},{id:`mongo`,title:`MongoDB CRUD`},{id:`es`,title:`Elasticsearch CRUD`},{id:`kafka`,title:`Kafka 读写与管理`},{id:`rabbitmq`,title:`RabbitMQ 读写与管理`},{id:`s3`,title:`S3 对象存储 CRUD`}];return(i,s)=>{let ee=h(`el-drawer`);return t(),p(ee,{"model-value":n.modelValue,title:`LUA 脚本帮助文档`,size:`960px`,"onUpdate:modelValue":s[0]||=e=>c(`update:modelValue`,e)},{default:a(()=>[m(`div`,P,[m(`aside`,F,[(t(),b(f,null,o(d,t=>m(`div`,{key:t.id,class:e([`help-nav-item`,{active:u.value===t.id}]),onClick:e=>u.value=t.id},r(t.title),11,I)),64))]),m(`div`,L,[u.value===`io`?(t(),b(`div`,R,[...s[1]||=[m(`h3`,null,`输出与流程控制`,-1),m(`p`,{class:`help-desc`},[S(` 脚本运行在独立的 `),m(`strong`,null,`Lua 5.1`),S(`（`),m(`code`,null,`gopher-lua`),S(`）沙箱中，每次执行拥有全新状态，互不干扰。 `)],-1),m(`h4`,null,`可用标准库与沙箱限制`,-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`类别`),m(`th`,null,`内容`),m(`th`,null,`说明`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,`已开放`),m(`td`,null,[m(`code`,null,`base`),S(`、`),m(`code`,null,`table`),S(`、`),m(`code`,null,`string`),S(`、`),m(`code`,null,`math`),S(`、`),m(`code`,null,`coroutine`)]),m(`td`,null,[S(`完整 Lua 5.1 标准库（已移除 `),m(`code`,null,`dofile`),S(` / `),m(`code`,null,`loadfile`),S(`）`)])]),m(`tr`,null,[m(`td`,null,`安全 os`),m(`td`,null,[m(`code`,null,`os.time`),S(`、`),m(`code`,null,`os.clock`),S(`、`),m(`code`,null,`os.date`),S(`、`),m(`code`,null,`os.difftime`)]),m(`td`,null,[S(`仅保留时间函数，禁止 `),m(`code`,null,`os.execute`),S(` / `),m(`code`,null,`os.remove`),S(` / `),m(`code`,null,`os.getenv`)])]),m(`tr`,null,[m(`td`,null,`已禁用`),m(`td`,null,[m(`code`,null,`io`),S(`、`),m(`code`,null,`package`),S(`、`),m(`code`,null,`debug`)]),m(`td`,null,`禁止读写本地文件、加载外部模块与调试注入`)]),m(`tr`,null,[m(`td`,null,`取消机制`),m(`td`,null,[S(`字节码级 `),m(`code`,null,`ctx`),S(` 检查`)]),m(`td`,null,[S(`点击「取消执行」会立即中断循环、`),m(`code`,null,`sleep`),S(` 与正在进行的引擎读写`)])])])],-1),m(`h4`,null,`print(...)`,-1),m(`p`,null,[S(`标准输出。将所有参数用制表符 `),m(`code`,null,`\\t`),S(` 拼接为一行，`),m(`strong`,null,`实时流式追加`),S(`到下方`),m(`strong`,null,`左侧`),S(`日志面板。其中 `),m(`strong`,null,`table 会自动转为单行 JSON`),S(`（不输出内存地址），循环引用与函数分别显示为 `),m(`code`,null,`"<循环引用>"`),S(`、`),m(`code`,null,`"<function>"`),S(`。`)],-1),m(`pre`,{class:`help-code`},`print("任务开始", os.date("%Y-%m-%d %H:%M:%S"))
print("count =", 42, "ok =", true, "empty =", nil)
-- table 直接打印即为 JSON
print("row:", { a = 1, b = { 2, 3 } })   -- row:	{"a":1,"b":[2,3]}`,-1),m(`h4`,null,`report(val)`,-1),m(`p`,null,[S(`结构化结果输出。实时推送到下方`),m(`strong`,null,`右侧`),S(`面板，`),m(`strong`,null,`多次调用会覆盖`),S(`上一次内容。`)],-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`传入数据类型`),m(`th`,null,`右侧渲染方式`),m(`th`,null,`说明`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,[m(`code`,null,`{ columns = {...}, rows = { {...} } }`)]),m(`td`,null,[m(`code`,null,`el-table`),S(` 表格（可切 JSON）`)]),m(`td`,null,[S(`直接兼容 SQL 引擎 `),m(`code`,null,`engine.query`),S(` 返回值`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`{ docs = { {...}, ... } }`)]),m(`td`,null,[m(`code`,null,`el-table`),S(` 表格（可切 JSON）`)]),m(`td`,null,[S(`直接兼容 MongoDB / ES `),m(`code`,null,`engine.query`),S(` 返回值`)])]),m(`tr`,null,[m(`td`,null,[S(`对象数组 `),m(`code`,null,`{ {k=v}, {k=v} }`)]),m(`td`,null,[m(`code`,null,`el-table`),S(` 表格（可切 JSON）`)]),m(`td`,null,`自动汇总所有对象键作为表头列`)]),m(`tr`,null,[m(`td`,null,`普通 table / 嵌套数组`),m(`td`,null,`格式化 JSON`),m(`td`,null,`缩进 2 空格高亮展示`)]),m(`tr`,null,[m(`td`,null,[S(`字符串 / 数字 / 布尔 / `),m(`code`,null,`nil`)]),m(`td`,null,`标量文本`),m(`td`,null,`直接展示值本身`)])])],-1),m(`pre`,{class:`help-code`},`-- 进度覆盖更新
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
end`,-1)]])):u.value===`json`?(t(),b(`div`,z,[...s[2]||=[m(`h3`,null,`高效 JSON 模块（json）`,-1),m(`p`,{class:`help-desc`},[S(`底层使用 Go 高性能库 `),m(`code`,null,`github.com/goccy/go-json`),S(`，直接与 Lua 值互转。`)],-1),m(`h4`,null,`类型映射规则`,-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`Lua 类型`),m(`th`,null,`JSON 类型`),m(`th`,null,`注意事项`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,[m(`code`,null,`nil`)]),m(`td`,null,[m(`code`,null,`null`)]),m(`td`,null,[S(`table 中值为 `),m(`code`,null,`nil`),S(` 的键在 Lua 中等同不存在，不会输出`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`boolean`)]),m(`td`,null,[m(`code`,null,`true`),S(` / `),m(`code`,null,`false`)]),m(`td`,null,`一对一映射`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`number`)]),m(`td`,null,`整数 / 浮点数`),m(`td`,null,[S(`整数值自动输出为整数（无多余 `),m(`code`,null,`.0`),S(`）`)])]),m(`tr`,null,[m(`td`,null,[S(`连续 `),m(`code`,null,`1..n`),S(` 整数键 table`)]),m(`td`,null,[S(`JSON 数组 `),m(`code`,null,`[...]`)]),m(`td`,null,`若混有字符串键或索引不连续，会转为 JSON 对象`)]),m(`tr`,null,[m(`td`,null,[S(`空 table `),m(`code`,null,`{}`)]),m(`td`,null,[S(`JSON 对象 `),m(`code`,null,`{}`)]),m(`td`,null,[S(`Lua 无法区分空数组与空对象，默认编码为 `),m(`code`,null,`{}`)])])])],-1),m(`h4`,null,`json.encode(val)`,-1),m(`pre`,{class:`help-code`},`local raw = json.encode({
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
report(data.items)`,-1)]])):u.value===`engine_api`?(t(),b(`div`,B,[...s[3]||=[m(`h3`,null,`Engine 通用 API（engine）`,-1),m(`p`,{class:`help-desc`},[S(` 全局 `),m(`code`,null,`engine`),S(` 模块直接复用后端 `),m(`code`,null,`engine.Registry`),S(`，支持读写本系统 `),m(`code`,null,`config.yaml`),S(` 中配置的所有数据源。 调用失败时抛出 Lua 错误，可用 `),m(`code`,null,`pcall`),S(` 捕获。 `)],-1),m(`h4`,null,`函数签名`,-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`函数`),m(`th`,null,`参数`),m(`th`,null,`返回值`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.list()`)]),m(`td`,null,`无`),m(`td`,null,[m(`code`,null,`{ { name=..., type=... }, ... }`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.browse(name, path)`)]),m(`td`,null,[m(`code`,null,`name`),S(`: 引擎名；`),m(`code`,null,`path`),S(`: `),m(`code`,null,`BrowsePath`),S(` table（可省）`)]),m(`td`,null,[m(`code`,null,`{ nodes = { { id, name, kind, leaf, meta }, ... } }`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.query(name, req)`)]),m(`td`,null,[m(`code`,null,`name`),S(`: 引擎名；`),m(`code`,null,`req`),S(`: SQL 字符串或 `),m(`code`,null,`QueryRequest`),S(` table`)]),m(`td`,null,[m(`code`,null,`{ columns, rows, docs, raw, limit, offset, has_more, message }`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.mutate(name, req)`)]),m(`td`,null,[m(`code`,null,`name`),S(`: 引擎名；`),m(`code`,null,`req`),S(`: SQL 字符串或 `),m(`code`,null,`MutateRequest`),S(` table`)]),m(`td`,null,[m(`code`,null,`{ affected, message, raw }`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`engine.stream(name, sql, opts, fn)`)]),m(`td`,null,[m(`code`,null,`name`),S(`: SQL 引擎名；`),m(`code`,null,`sql`),S(`: SELECT 语句；`),m(`code`,null,`opts`),S(`: `),m(`code`,null,`{ cursor = "id", batch = 2000 }`),S(`（`),m(`code`,null,`cursor`),S(` 必填）；`),m(`code`,null,`fn(row, idx)`),S(`: 逐行回调，放在最后`)]),m(`td`,null,[S(`已读取总行数（`),m(`code`,null,`number`),S(`），回调返回 `),m(`code`,null,`false`),S(` 可提前停止`)])])])],-1),m(`h4`,null,`QueryRequest 字段速查（engine.query）`,-1),m(`p`,null,[S(`支持简写 `),m(`code`,null,`engine.query(name, sqlStr)`),S(`，等价于 `),m(`code`,null,`{ sql = sqlStr }`),S(`；各引擎只读取自己关心的字段，其余忽略。`)],-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`字段`),m(`th`,null,`适用引擎`),m(`th`,null,`含义`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,[m(`code`,null,`limit`)]),m(`td`,null,`通用`),m(`td`,null,`最多返回行数/文档数，默认 100，最大 1000`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`offset`)]),m(`td`,null,`通用`),m(`td`,null,`跳过行数/文档数或起始 offset（SQL 只截取结果集，不改写 SQL）`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`sql`)]),m(`td`,null,`SQL 类`),m(`td`,null,`SQL 查询语句（MySQL / TiDB / Doris / ClickHouse / RisingWave）`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`command`)]),m(`td`,null,`Redis / Mongo / RabbitMQ`),m(`td`,null,[S(`Redis 完整命令字符串（如 `),m(`code`,null,`"HGETALL k"`),S(`）；Mongo 支持 `),m(`code`,null,`count`),S(` / `),m(`code`,null,`distinct`),S(` / `),m(`code`,null,`aggregate`),S(`；RabbitMQ 留空为预览，`),m(`code`,null,`ack`),S(`/`),m(`code`,null,`consume`),S(` 为消费`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`key`)]),m(`td`,null,`Redis / S3`),m(`td`,null,[S(`Redis 未传 `),m(`code`,null,`command`),S(` 时默认执行 `),m(`code`,null,`GET key`),S(`；S3 对象 key`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`bucket`)]),m(`td`,null,`S3`),m(`td`,null,`S3 桶名`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`database`)]),m(`td`,null,`Mongo / RabbitMQ`),m(`td`,null,[S(`Mongo 库名；RabbitMQ vhost（默认 `),m(`code`,null,`/`),S(`）`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`collection`)]),m(`td`,null,`Mongo`),m(`td`,null,`集合名（必填）`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`filter`),S(` / `),m(`code`,null,`projection`),S(` / `),m(`code`,null,`sort`)]),m(`td`,null,`Mongo`),m(`td`,null,`find 条件、投影与排序（直接传 Lua table）`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`pipeline`),S(` / `),m(`code`,null,`field`)]),m(`td`,null,`Mongo`),m(`td`,null,[S(`聚合管道数组 / `),m(`code`,null,`distinct`),S(` 字段名`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`index`),S(` / `),m(`code`,null,`dsl`)]),m(`td`,null,`Elasticsearch`),m(`td`,null,[S(`索引名（必填）与 Search DSL（不传时默认 `),m(`code`,null,`match_all`),S(`）`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`queue`)]),m(`td`,null,`RabbitMQ`),m(`td`,null,`队列名（必填）`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`topic`),S(` / `),m(`code`,null,`partition`),S(` / `),m(`code`,null,`group_id`)]),m(`td`,null,`Kafka`),m(`td`,null,`Topic（必填）、分区号（默认 0）、消费组（传入后会提交位点）`)])])],-1),m(`h4`,null,`MutateRequest 字段速查（engine.mutate）`,-1),m(`p`,null,[S(`支持简写 `),m(`code`,null,`engine.mutate(name, sqlStr)`),S(`，等价于 `),m(`code`,null,`{ op = "sql", sql = sqlStr }`),S(`；返回 `),m(`code`,null,`{ affected, message, raw }`),S(`。`)],-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`字段`),m(`th`,null,`适用引擎`),m(`th`,null,`含义`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,[m(`code`,null,`op`)]),m(`td`,null,`非 SQL 引擎`),m(`td`,null,[S(`操作类型：Redis(`),m(`code`,null,`set`),S(`/`),m(`code`,null,`del`),S(`)、Mongo(`),m(`code`,null,`insertOne`),S(`/`),m(`code`,null,`insertMany`),S(`/`),m(`code`,null,`updateOne`),S(`/`),m(`code`,null,`updateMany`),S(`/`),m(`code`,null,`replaceOne`),S(`/`),m(`code`,null,`deleteOne`),S(`/`),m(`code`,null,`deleteMany`),S(`/`),m(`code`,null,`createIndex`),S(`/`),m(`code`,null,`dropIndex`),S(`)、ES(`),m(`code`,null,`create_index`),S(`/`),m(`code`,null,`put_mapping`),S(`/`),m(`code`,null,`delete_index`),S(`/`),m(`code`,null,`index`),S(`/`),m(`code`,null,`update`),S(`/`),m(`code`,null,`delete`),S(`)、Kafka(`),m(`code`,null,`produce`),S(`/`),m(`code`,null,`create_topic`),S(`/`),m(`code`,null,`delete_topic`),S(`/`),m(`code`,null,`set_offsets`),S(` 等)、RabbitMQ(`),m(`code`,null,`publish`),S(`/`),m(`code`,null,`create_queue`),S(`/`),m(`code`,null,`purge_queue`),S(`/`),m(`code`,null,`bind`),S(` 等)、S3(`),m(`code`,null,`put`),S(`/`),m(`code`,null,`delete`),S(`)`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`sql`)]),m(`td`,null,`SQL 类`),m(`td`,null,`写入 / DDL SQL 语句`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`key`),S(` / `),m(`code`,null,`value`)]),m(`td`,null,`Redis / Kafka / RabbitMQ / S3`),m(`td`,null,`Redis 键与值；Kafka 消息 key；RabbitMQ routing_key；S3 对象 key`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`database`),S(` / `),m(`code`,null,`collection`)]),m(`td`,null,`Mongo / RabbitMQ`),m(`td`,null,[S(`Mongo 库名与集合名；RabbitMQ vhost（`),m(`code`,null,`database`),S(`）`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`index`),S(` / `),m(`code`,null,`doc_id`)]),m(`td`,null,`Elasticsearch / Mongo`),m(`td`,null,[S(`ES 索引名与文档 ID；Mongo `),m(`code`,null,`dropIndex`),S(` 的索引名（`),m(`code`,null,`index`),S(`）`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`document`),S(` / `),m(`code`,null,`filter`)]),m(`td`,null,`Mongo / ES / Kafka / RabbitMQ`),m(`td`,null,`写入文档/配置体与更新删除过滤条件（直接传 Lua table）`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`topic`),S(` / `),m(`code`,null,`partition`),S(` / `),m(`code`,null,`group_id`)]),m(`td`,null,`Kafka`),m(`td`,null,`Topic、分区号、消费组（管理消费组/位点）`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`queue`),S(` / `),m(`code`,null,`exchange`)]),m(`td`,null,`RabbitMQ`),m(`td`,null,`队列名与交换机名`)]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`bucket`),S(` / `),m(`code`,null,`body`),S(` / `),m(`code`,null,`content_type`)]),m(`td`,null,`S3 / Kafka / RabbitMQ`),m(`td`,null,`S3 桶名、消息体或文件内容、内容类型`)])])],-1),m(`h4`,null,`engine.stream opts 字段速查`,-1),m(`table`,{class:`help-table`},[m(`thead`,null,[m(`tr`,null,[m(`th`,null,`字段`),m(`th`,null,`必填`),m(`th`,null,`默认值`),m(`th`,null,`含义`)])]),m(`tbody`,null,[m(`tr`,null,[m(`td`,null,[m(`code`,null,`cursor`)]),m(`td`,null,`是`),m(`td`,null,`无`),m(`td`,null,[S(`游标列规格：`),m(`code`,null,`"id"`),S(`、`),m(`code`,null,`"id desc"`),S(`、`),m(`code`,null,`"a,b"`),S(`、`),m(`code`,null,`"a,b desc"`),S(`；列必须在查询结果中且不能为 `),m(`code`,null,`NULL`)])]),m(`tr`,null,[m(`td`,null,[m(`code`,null,`batch`)]),m(`td`,null,`否`),m(`td`,null,[m(`code`,null,`2000`)]),m(`td`,null,[S(`每批拉取行数，最大 `),m(`code`,null,`20000`)])])])],-1),m(`h4`,null,`BrowsePath 字段速查`,-1),m(`ul`,null,[m(`li`,null,[m(`code`,null,`BrowsePath`),S(`：`),m(`code`,null,`database`),S(`、`),m(`code`,null,`schema`),S(`、`),m(`code`,null,`table`),S(`、`),m(`code`,null,`collection`),S(`、`),m(`code`,null,`index`),S(`、`),m(`code`,null,`prefix`),S(`、`),m(`code`,null,`bucket`),S(`、`),m(`code`,null,`topic`),S(`、`),m(`code`,null,`queue`),S(`、`),m(`code`,null,`exchange`),S(`、`),m(`code`,null,`vhost`),S(`、`),m(`code`,null,`key`),S(`、`),m(`code`,null,`group_id`),S(`、`),m(`code`,null,`kind`)])],-1),m(`h4`,null,`基础示例`,-1),m(`pre`,{class:`help-code`},`-- 1. 查看所有可用引擎
local list = engine.list()
for _, eng in ipairs(list) do
  print(eng.name, "(" .. eng.type .. ")")
end

-- 2. 浏览引擎顶层元数据（表 / 集合 / 索引 / Topic 等）
local meta = engine.browse("mysql", {})
report(meta.nodes)`,-1)]])):u.value===`sql`?(t(),b(`div`,V,[...s[4]||=[m(`h3`,null,`SQL 引擎 CRUD（MySQL / TiDB / Doris / ClickHouse / RisingWave）`,-1),m(`p`,{class:`help-desc`},[S(` 所有 SQL 引擎均支持 `),m(`code`,null,`engine.query(name, sqlStr)`),S(` 与 `),m(`code`,null,`engine.mutate(name, sqlStr)`),S(` 简写，也支持传入 table 指定 `),m(`code`,null,`limit`),S(` / `),m(`code`,null,`offset`),S(`。 `)],-1),m(`h4`,null,`Browse（浏览库表与表结构）`,-1),m(`pre`,{class:`help-code`},`-- 列出所有表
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
print("删除行数:", r.affected)`,-1)]])):u.value===`redis`?(t(),b(`div`,H,[...s[5]||=[m(`h3`,null,`Redis / Redis Cluster CRUD`,-1),m(`p`,{class:`help-desc`},[m(`code`,null,`engine.query`),S(` 支持执行完整 Redis 命令字符串（`),m(`code`,null,`{ command = "GET user:1001" }`),S(`）或直接按 key 读取（`),m(`code`,null,`{ key = "user:1001" }`),S(`）； `),m(`code`,null,`engine.mutate`),S(` 提供便捷的 `),m(`code`,null,`set`),S(` 与 `),m(`code`,null,`del`),S(` 操作。 `)],-1),m(`h4`,null,`Browse（扫描 Key）`,-1),m(`pre`,{class:`help-code`},`local res = engine.browse("redis", { prefix = "user:" })
report(res.nodes)`,-1),m(`h4`,null,`Create / Update（String / Hash / ZSet / List）`,-1),m(`pre`,{class:`help-code`},`-- String 写入（mutate set）
engine.mutate("redis", { op = "set", key = "user:1001", value = "Alice" })

-- String 写入并设置过期时间（query 执行 SET EX）
engine.query("redis", { command = "SET session:abc token_val EX 3600" })

-- Hash 写入
engine.query("redis", { command = "HSET profile:1001 name Alice age 28" })

-- Sorted Set 写入
engine.query("redis", { command = "ZADD rank:score 98.5 Alice 87.0 Bob" })`,-1),m(`h4`,null,`Read（读取各类数据结构）`,-1),m(`pre`,{class:`help-code`},`-- String 读取（支持 key 简写或完整 command）
local s = engine.query("redis", { key = "user:1001" })
print("GET:", s.rows)

-- Hash 读取（返回表格结构）
local h = engine.query("redis", { command = "HGETALL profile:1001" })
report(h)

-- ZSet 倒序 Top 10
local top = engine.query("redis", { command = "ZREVRANGE rank:score 0 9 WITHSCORES" })
print("Top:", top.rows or top.raw)`,-1),m(`h4`,null,`Delete（删除 Key / Field）`,-1),m(`pre`,{class:`help-code`},`-- 删除整个 key
local r = engine.mutate("redis", { op = "del", key = "user:1001" })
print("deleted:", r.affected)

-- 删除 Hash 中单个字段
engine.query("redis", { command = "HDEL profile:1001 age" })`,-1)]])):u.value===`mongo`?(t(),b(`div`,U,[...s[6]||=[m(`h3`,null,`MongoDB CRUD`,-1),m(`p`,{class:`help-desc`},[m(`code`,null,`filter`),S(`、`),m(`code`,null,`document`),S(`、`),m(`code`,null,`sort`),S(`、`),m(`code`,null,`projection`),S(`、`),m(`code`,null,`pipeline`),S(` 均可直接传 Lua table（自动序列化为 JSON）。 `),m(`code`,null,`engine.query`),S(` 返回的 `),m(`code`,null,`res.docs`),S(` 可直接通过 `),m(`code`,null,`report(res)`),S(` 渲染为表格。 `)],-1),m(`h4`,null,`Browse（列出集合）`,-1),m(`pre`,{class:`help-code`},`local cols = engine.browse("mongo", {})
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
engine.mutate("mongo", { op = "dropIndex",   collection = "orders", key = "order_no_1" })`,-1)]])):u.value===`es`?(t(),b(`div`,W,[...s[7]||=[m(`h3`,null,`Elasticsearch CRUD`,-1),m(`p`,{class:`help-desc`},`支持索引管理、文档写入/更新/删除，以及完整 Search DSL（查询与聚合）。`,-1),m(`h4`,null,`Browse（列出索引）`,-1),m(`pre`,{class:`help-code`},`local idxs = engine.browse("es", {})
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
-- engine.mutate("es", { op = "delete_index", index = "app_logs" })`,-1)]])):u.value===`kafka`?(t(),b(`div`,G,[...s[8]||=[m(`h3`,null,`Kafka 读写与管理`,-1),m(`h4`,null,`Browse（列出 Topic / 消费组）`,-1),m(`pre`,{class:`help-code`},`local topics = engine.browse("kafka", {})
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
engine.mutate("kafka", { op = "delete_consumer_group", group_id = "old_group" })`,-1)]])):u.value===`rabbitmq`?(t(),b(`div`,K,[...s[9]||=[m(`h3`,null,`RabbitMQ 读写与管理`,-1),m(`h4`,null,`Browse（列出队列 / 交换机）`,-1),m(`pre`,{class:`help-code`},`local queues = engine.browse("rabbitmq", {})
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
engine.mutate("rabbitmq", { op = "delete_exchange", exchange = "events_ex" })`,-1)]])):u.value===`s3`?(t(),b(`div`,q,[...s[10]||=[m(`h3`,null,`S3 对象存储 CRUD`,-1),m(`h4`,null,`Browse（列出 Bucket 或对象目录）`,-1),m(`pre`,{class:`help-code`},`-- 列出所有 Bucket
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
print("deleted:", r.affected)`,-1)]])):l(``,!0)])])]),_:1},8,[`model-value`])}}}),[[`__scopeId`,`data-v-2104ff26`]]),ue={class:`page-card lua-page`},de={class:`lua-layout`},fe={class:`lua-nav`},pe={class:`nav-header`},me={style:{display:`flex`,"align-items":`center`,gap:`6px`}},he={class:`tree-node`},ge={class:`tree-count`},_e={class:`tree-children`},ve={style:{display:`flex`,gap:`6px`,"margin-bottom":`8px`}},ye={class:`nav-list`},be=[`onClick`],xe=[`title`],Se={key:0,class:`nav-empty`},Ce={class:`lua-main`},we={class:`lua-toolbar`},Te=[`title`],Ee={class:`lua-output-split`},De={class:`output-pane`},Oe={class:`output-header`},ke={class:`output-title`},Ae={class:`output-sub`},je={key:0,class:`exec-error-bar`},Me={key:0,class:`output-empty`},Ne={key:1,class:`print-pre`},Pe={class:`output-pane`},Fe={class:`output-header`},Ie={class:`output-actions`},Le={class:`report-body`},Re={key:0,class:`output-empty`},ze={key:2,class:`report-scalar`},Be={key:3,class:`report-json`},J=`__lua__`,Y=5e3,Ve=_(x({__name:`Lua`,setup(_){let x=i([]),C=i(!1),w=i(!0),T=i(``),E=i(null),D=i(``),O=i(`-- 示例：print 输出到左侧，report 覆盖输出到右侧
local list = engine.list()
print("已配置引擎数:", #list)
report(list)
`),k=i(!1),A=i(!1),j=i(!1),M=i(``),N=i(`info`),P=i(``),F=i([]),I=i(!1),L=i(null),R=[],z=null,B=i(!1),V=i(null),H=i(`table`),U=i(!1),W=null,G=!1,K=null,q=g(()=>{let e=T.value.trim().toLowerCase();return e?x.value.filter(t=>t.name.toLowerCase().includes(e)):x.value}),Ve=[ae.define(ce),se,re.highest(ie.of([{key:`Mod-Enter`,run:()=>(Ze(),!0)}]))],X=g(()=>{if(!B.value||V.value==null)return null;let e=V.value;if(typeof e==`object`&&!Array.isArray(e)&&Array.isArray(e.columns)&&e.columns.length>0&&Array.isArray(e.rows)){let t=e.columns.map(e=>String(e));return{columns:t,rows:e.rows.map(e=>{let n={};return Array.isArray(e)&&t.forEach((t,r)=>{n[t]=e[r]}),n})}}return typeof e==`object`&&!Array.isArray(e)&&Array.isArray(e.docs)&&e.docs.length>0&&e.docs.every(e=>e&&typeof e==`object`&&!Array.isArray(e))?He(e.docs):Array.isArray(e)&&e.length>0&&e.every(e=>e&&typeof e==`object`&&!Array.isArray(e))?He(e):null});function He(e){let t=new Set;for(let n of e)for(let e of Object.keys(n))t.add(e);let n=Array.from(t);return n.length?{columns:n,rows:e}:null}let Ue=g(()=>{if(!B.value)return!1;let e=V.value;return typeof e!=`object`||!e}),We=g(()=>{try{return JSON.stringify(V.value,null,2)}catch{return String(V.value)}});function Ge(e){if(e==null)return``;if(typeof e==`object`)try{return JSON.stringify(e)}catch{return String(e)}return String(e)}function Ke(e){return e===null?`null`:e===void 0?`nil`:String(e)}function Z(){R=[],z!==null&&(cancelAnimationFrame(z),z=null),F.value=[],I.value=!1,P.value=``}function Q(){B.value=!1,V.value=null}async function $(){C.value=!0;try{let e=await y.request(`saved_query_list`,{engine:J});x.value=Array.isArray(e?.queries)?e.queries:[],E.value!==null&&(x.value.find(e=>e.id===E.value)||(E.value=null,D.value=``,O.value=``))}catch(e){d.error(e?.message||`加载 Lua 脚本列表失败`)}finally{C.value=!1}}async function qe(){let e=``;try{let{value:t}=await v.prompt(`请输入新 Lua 脚本名称（创建后不可修改）`,`新增 query`,{confirmButtonText:`确认新建`,cancelButtonText:`取消`,inputPlaceholder:`例如：check_orders`,inputValidator:e=>!e||!e.trim()?`请输入脚本名称`:!0});e=t.trim()}catch{return}let t=`-- ${e}
local list = engine.list()
print("已配置引擎数:", #list)
report(list)
`;try{let n=(await y.request(`saved_query_create`,{engine:J,payload:{name:e,sql:t}}))?.query;await $(),n&&Je(n),d.success(`已新建`)}catch(e){d.error(e?.message||`新建失败`)}}function Je(e){E.value=e.id,D.value=e.name,O.value=e.sql,P.value=``,M.value=``}async function Ye(){if(E.value===null)d.warning(`请先新建或选择一个脚本`);else{k.value=!0;try{await y.request(`saved_query_update`,{engine:J,payload:{id:E.value,name:D.value,sql:O.value}}),await $(),d.success(`已保存`)}catch(e){d.error(e?.message||`保存失败`)}finally{k.value=!1}}}async function Xe(){if(E.value!==null){try{await v.confirm(`确认删除脚本「${D.value}」吗？`,`删除确认`,{type:`warning`})}catch{return}A.value=!0;try{await y.request(`saved_query_delete`,{engine:J,payload:{id:E.value}}),d.success(`已删除`),E.value=null,D.value=``,O.value=``,Z(),Q(),M.value=``,await $()}catch(e){d.error(e?.message||`删除失败`)}finally{A.value=!1}}}async function Ze(){if(!(j.value||E.value===null)){try{await y.request(`saved_query_update`,{engine:J,payload:{id:E.value,name:D.value,sql:O.value}});let e=x.value.find(e=>e.id===E.value);e&&(e.sql=O.value)}catch(e){d.error(e?.message||`自动保存失败`)}if(!O.value.trim())d.warning(`请先编写 Lua 脚本`);else{Z(),Q(),j.value=!0,G=!0,M.value=`运行中…`,N.value=`info`,W=new AbortController;try{let e=(await y.request(`lua_exec`,{payload:{code:O.value}},{signal:W.signal}))?.elapsed_ms??0;M.value=`已完成 (${e} ms)`,N.value=`success`}catch(e){let t=e?.message||`执行失败`;t===`已取消`||t.includes(`已取消`)?(M.value=`已取消`,N.value=`warning`):(M.value=`执行失败`,N.value=`danger`,P.value=t)}finally{j.value=!1,G=!1,W=null}}}}function Qe(){G=!1,R=[],z!==null&&(cancelAnimationFrame(z),z=null),M.value=`正在取消…`,N.value=`warning`,W&&W.abort()}function $e(){if(z=null,!R.length)return;let e=F.value.concat(R);R=[],e.length>Y?(F.value=e.slice(e.length-Y),I.value=!0):F.value=e,te(()=>{let e=L.value;e&&(e.scrollTop=e.scrollHeight)})}function et(e){if(G){if(e.event===`lua_print`){let t=String(e.data?.text??``).split(`
`);R.push(...t),R.length>Y&&(R=R.slice(R.length-Y),I.value=!0),z===null&&(z=requestAnimationFrame($e))}else e.event===`lua_report`&&(B.value=!0,V.value=e.data?.value??null)}}return n(()=>{K=y.onEvent(et),$()}),c(()=>{z!==null&&(cancelAnimationFrame(z),z=null),W&&W.abort(),K&&K()}),(n,i)=>{let c=h(`el-button`),d=h(`Plus`),g=h(`Minus`),_=h(`el-icon`),v=h(`el-input`),y=h(`el-divider`),te=h(`el-tag`),re=h(`QuestionFilled`),ie=h(`el-radio-button`),ae=h(`el-radio-group`),se=h(`el-table-column`),ce=h(`el-table`);return t(),b(`div`,ue,[m(`div`,de,[m(`div`,fe,[m(`div`,pe,[i[9]||=m(`span`,{class:`nav-header-title`},`导航`,-1),m(`div`,me,[u(c,{link:``,type:`info`,onClick:i[0]||=e=>U.value=!0},{default:a(()=>[...i[7]||=[S(`帮助`,-1)]]),_:1}),u(c,{link:``,type:`primary`,loading:C.value,onClick:$},{default:a(()=>[...i[8]||=[S(`刷新`,-1)]]),_:1},8,[`loading`])])]),m(`div`,he,[m(`div`,{class:`tree-node-label`,onClick:i[1]||=e=>w.value=!w.value},[u(_,{class:`tree-caret`},{default:a(()=>[w.value?(t(),p(g,{key:1})):(t(),p(d,{key:0}))]),_:1}),i[10]||=m(`span`,null,`queries`,-1),m(`span`,ge,`(`+r(x.value.length)+`)`,1)]),s(m(`div`,_e,[u(v,{modelValue:T.value,"onUpdate:modelValue":i[2]||=e=>T.value=e,clearable:``,size:`small`,placeholder:`搜索 query`,style:{"margin-bottom":`8px`}},null,8,[`modelValue`]),m(`div`,ve,[u(c,{type:`primary`,size:`small`,style:{flex:`1`},onClick:qe},{default:a(()=>[...i[11]||=[S(` 新增 query `,-1)]]),_:1})]),m(`div`,ye,[(t(!0),b(f,null,o(q.value,n=>(t(),b(`div`,{key:n.id,class:e([`nav-item`,{active:E.value===n.id}]),onClick:e=>Je(n)},[m(`span`,{class:`nav-item-name`,title:n.name},r(n.name),9,xe)],10,be))),128)),q.value.length?l(``,!0):(t(),b(`div`,Se,r(T.value.trim()?`无匹配 query`:`暂无 query，请点击「新增 query」`),1))])],512),[[ee,w.value]])])]),m(`div`,Ce,[E.value===null?l(``,!0):(t(),b(f,{key:0},[m(`div`,we,[m(`span`,{class:`current-query-name`,title:D.value},r(D.value),9,Te),u(c,{size:`small`,type:`primary`,plain:``,disabled:j.value,loading:k.value,onClick:Ye},{default:a(()=>[...i[12]||=[S(` 保存 `,-1)]]),_:1},8,[`disabled`,`loading`]),u(c,{size:`small`,type:`danger`,plain:``,disabled:j.value,loading:A.value,onClick:Xe},{default:a(()=>[...i[13]||=[S(` 删除 `,-1)]]),_:1},8,[`disabled`,`loading`]),u(y,{direction:`vertical`}),j.value?(t(),p(c,{key:1,size:`small`,type:`danger`,onClick:Qe},{default:a(()=>[...i[15]||=[S(` 取消执行 `,-1)]]),_:1})):(t(),p(c,{key:0,size:`small`,type:`success`,onClick:Ze},{default:a(()=>[...i[14]||=[S(` 执行 (⌘/Ctrl+Enter) `,-1)]]),_:1})),M.value?(t(),p(te,{key:2,type:N.value,size:`small`},{default:a(()=>[S(r(M.value),1)]),_:1},8,[`type`])):l(``,!0),i[17]||=m(`div`,{style:{flex:`1`}},null,-1),u(c,{size:`small`,plain:``,onClick:i[3]||=e=>U.value=!0},{default:a(()=>[u(_,{style:{"margin-right":`4px`}},{default:a(()=>[u(re)]),_:1}),i[16]||=S(` 帮助 `,-1)]),_:1})]),m(`div`,{class:e([`lua-editor-wrap`,{"is-disabled":j.value}])},[u(ne(oe),{modelValue:O.value,"onUpdate:modelValue":i[4]||=e=>O.value=e,placeholder:`-- 在此编写 Lua 脚本，使用 print(...) 输出日志，使用 report(val) 输出结构化结果`,style:{height:`100%`,width:`100%`},autofocus:!1,disabled:j.value,"indent-with-tab":!0,"tab-size":2,extensions:Ve},null,8,[`modelValue`,`disabled`])],2),m(`div`,Ee,[m(`div`,De,[m(`div`,Oe,[m(`span`,ke,[i[18]||=S(` print 输出 `,-1),m(`span`,Ae,` (`+r(F.value.length)+` 行`+r(I.value?`，仅保留最新 ${Y} 行`:``)+`) `,1)]),u(c,{link:``,size:`small`,onClick:Z},{default:a(()=>[...i[19]||=[S(`清空`,-1)]]),_:1})]),P.value?(t(),b(`div`,je,r(P.value),1)):l(``,!0),m(`div`,{ref_key:`printScrollRef`,ref:L,class:`print-body`},[!F.value.length&&!P.value?(t(),b(`div`,Me,` 暂无 print 输出 `)):(t(),b(`pre`,Ne,r(F.value.join(`
`)),1))],512)]),m(`div`,Pe,[m(`div`,Fe,[i[23]||=m(`span`,{class:`output-title`},`report 输出`,-1),m(`div`,Ie,[X.value?(t(),p(ae,{key:0,modelValue:H.value,"onUpdate:modelValue":i[5]||=e=>H.value=e,size:`small`,style:{"margin-right":`8px`}},{default:a(()=>[u(ie,{value:`table`},{default:a(()=>[...i[20]||=[S(`表格`,-1)]]),_:1}),u(ie,{value:`json`},{default:a(()=>[...i[21]||=[S(`JSON`,-1)]]),_:1})]),_:1},8,[`modelValue`])):l(``,!0),u(c,{link:``,size:`small`,onClick:Q},{default:a(()=>[...i[22]||=[S(`清空`,-1)]]),_:1})])]),m(`div`,Le,[B.value?X.value&&H.value===`table`?(t(),p(ce,{key:1,data:X.value.rows,border:``,stripe:``,size:`small`,height:`100%`,style:{width:`100%`}},{default:a(()=>[(t(!0),b(f,null,o(X.value.columns,e=>(t(),p(se,{key:e,prop:e,label:e,"min-width":`120`,"show-overflow-tooltip":``},{default:a(({row:t})=>[m(`span`,null,r(Ge(t[e])),1)]),_:2},1032,[`prop`,`label`]))),128))]),_:1},8,[`data`])):Ue.value?(t(),b(`div`,ze,r(Ke(V.value)),1)):(t(),b(`pre`,Be,r(We.value),1)):(t(),b(`div`,Re,` 暂无 report 输出（调用 report(val) 将覆盖展示在此处） `))])])])],64))])]),u(le,{modelValue:U.value,"onUpdate:modelValue":i[6]||=e=>U.value=e},null,8,[`modelValue`])])}}}),[[`__scopeId`,`data-v-1d47351c`]]);export{Ve as default};