import{B as e,D as t,E as n,H as r,I as i,N as a,O as o,P as s,T as c,_ as l,b as u,c as d,d as f,f as p,g as m,h,k as g,l as ee,m as _,o as v,s as y,t as b,v as x,w as S,x as C,y as w,z as te}from"./index-Dj7h9Sjm.js";import{F as ne,M as T,d as E,n as re,t as D}from"./dist-CaOXc9a8.js";function O(e){return RegExp(`^(?:`+e.join(`|`)+`)`,`i`)}function k(e){return RegExp(`^(?:`+e.join(`|`)+`)$`,`i`)}var A=k(`_G,_VERSION,assert,collectgarbage,dofile,error,getfenv,getmetatable,ipairs,load,loadfile,loadstring,module,next,pairs,pcall,print,rawequal,rawget,rawset,require,select,setfenv,setmetatable,tonumber,tostring,type,unpack,xpcall,coroutine.create,coroutine.resume,coroutine.running,coroutine.status,coroutine.wrap,coroutine.yield,debug.debug,debug.getfenv,debug.gethook,debug.getinfo,debug.getlocal,debug.getmetatable,debug.getregistry,debug.getupvalue,debug.setfenv,debug.sethook,debug.setlocal,debug.setmetatable,debug.setupvalue,debug.traceback,close,flush,lines,read,seek,setvbuf,write,io.close,io.flush,io.input,io.lines,io.open,io.output,io.popen,io.read,io.stderr,io.stdin,io.stdout,io.tmpfile,io.type,io.write,math.abs,math.acos,math.asin,math.atan,math.atan2,math.ceil,math.cos,math.cosh,math.deg,math.exp,math.floor,math.fmod,math.frexp,math.huge,math.ldexp,math.log,math.log10,math.max,math.min,math.modf,math.pi,math.pow,math.rad,math.random,math.randomseed,math.sin,math.sinh,math.sqrt,math.tan,math.tanh,os.clock,os.date,os.difftime,os.execute,os.exit,os.getenv,os.remove,os.rename,os.setlocale,os.time,os.tmpname,package.cpath,package.loaded,package.loaders,package.loadlib,package.path,package.preload,package.seeall,string.byte,string.char,string.dump,string.find,string.format,string.gmatch,string.gsub,string.len,string.lower,string.match,string.rep,string.reverse,string.sub,string.upper,table.concat,table.insert,table.maxn,table.remove,table.sort`.split(`,`)),j=k([`and`,`break`,`elseif`,`false`,`nil`,`not`,`or`,`return`,`true`,`function`,`end`,`if`,`then`,`else`,`do`,`while`,`repeat`,`until`,`for`,`in`,`local`]),M=k([`function`,`if`,`repeat`,`do`,`\\(`,`{`]),N=k([`end`,`until`,`\\)`,`}`]),P=O([`end`,`until`,`\\)`,`}`,`else`,`elseif`]);function F(e){for(var t=0;e.eat(`=`);)++t;return e.eat(`[`),t}function I(e,t){var n=e.next();return n==`-`&&e.eat(`-`)?e.eat(`[`)&&/[\[=]/.test(e.peek())?(t.cur=L(F(e),`comment`))(e,t):(e.skipToEnd(),`comment`):n==`"`||n==`'`?(t.cur=R(n))(e,t):n==`[`&&/[\[=]/.test(e.peek())?(t.cur=L(F(e),`string`))(e,t):/\d/.test(n)?(e.eatWhile(/[\w.%]/),`number`):/[\w_]/.test(n)?(e.eatWhile(/[\w\\\-_.]/),`variable`):null}function L(e,t){return function(n,r){for(var i=null,a;(a=n.next())!=null;)if(i==null)a==`]`&&(i=0);else if(a==`=`)++i;else if(a==`]`&&i==e){r.cur=I;break}else i=null;return t}}function R(e){return function(t,n){for(var r=!1,i;(i=t.next())!=null&&(i!=e||r);)r=!r&&i==`\\`;return r||(n.cur=I),`string`}}var ie={name:`lua`,startState:function(){return{basecol:0,indentDepth:0,cur:I}},token:function(e,t){if(e.eatSpace())return null;var n=t.cur(e,t),r=e.current();return n==`variable`&&(j.test(r)?n=`keyword`:A.test(r)&&(n=`builtin`)),n!=`comment`&&n!=`string`&&(M.test(r)?++t.indentDepth:N.test(r)&&--t.indentDepth),n},indent:function(e,t,n){var r=P.test(t);return e.basecol+n.unit*(e.indentDepth-+!!r)},languageData:{indentOnInput:/^\s*(?:end|until|else|\)|\})$/,commentTokens:{line:`--`,block:{open:`--[[`,close:`]]--`}}}};function z(e,t){if(e[t]!==`[`)return-1;let n=t+1;for(;n<e.length&&e[n]===`=`;)n++;return n<e.length&&e[n]===`[`?n-t-1:-1}function B(e,t,n){if(e[t]!==`]`)return!1;for(let r=0;r<n;r++)if(e[t+1+r]!==`=`)return!1;return e[t+1+n]===`]`}function ae(e,t=`  `){let n=e.replace(/\r\n?/g,`
`).split(`
`),r=[],i=0,a=-1,o=!1;for(let e=0;e<n.length;e++){let s=n[e];if(a>=0){r.push(s.replace(/[ \t]+$/,``)),o=!1;for(let e=0;e<s.length;e++)if(B(s,e,a)){e+=a+1,a=-1;break}continue}let c=s.trim();if(c===``){!o&&r.length>0&&(r.push(``),o=!0);continue}o=!1;let l=[],u=0;for(;u<c.length;){let e=c[u];if(e===`-`&&c[u+1]===`-`){let e=z(c,u+2);if(e>=0){u+=4+e;let t=!1;for(;u<c.length;){if(B(c,u,e)){u+=e+2,t=!0;break}u++}if(!t){a=e;break}continue}break}if(e===`[`){let e=z(c,u);if(e>=0){u+=2+e;let t=!1;for(;u<c.length;){if(B(c,u,e)){u+=e+2,t=!0;break}u++}if(!t){a=e;break}continue}}if(e===`"`||e===`'`){let t=e;for(u++;u<c.length;)if(c[u]===`\\`)u+=2;else{if(c[u]===t){u++;break}u++}}else if(/[A-Za-z_]/.test(e)){let e=u+1;for(;e<c.length&&/[A-Za-z0-9_]/.test(c[e]);)e++;let t=u>0?c[u-1]:``;t!==`.`&&t!==`:`&&l.push({kind:`word`,value:c.slice(u,e)}),u=e}else(e===`{`||e===`}`||e===`(`||e===`)`)&&l.push({kind:`punct`,value:e}),u++}let d=0;for(let e of l)if(e.kind===`word`&&(e.value===`end`||e.value===`until`||e.value===`else`||e.value===`elseif`)||e.kind===`punct`&&(e.value===`}`||e.value===`)`))d++;else break;let f=Math.max(0,i-d);r.push(t.repeat(f)+V(c));let p=0;for(let e=0;e<l.length;e++){let t=l[e];t.kind===`word`?t.value===`function`||t.value===`then`||t.value===`do`||t.value===`repeat`?p++:(t.value===`end`||t.value===`until`||t.value===`elseif`)&&p--:t.value===`{`||t.value===`(`?p++:(t.value===`}`||t.value===`)`)&&p--}i=Math.max(0,i+p)}for(;r.length>0&&r[r.length-1]===``;)r.pop();return r.join(`
`)}function V(e){let t=``,n=0,r=!1,i=()=>{t&&!t.endsWith(` `)&&!t.endsWith(`(`)&&!t.endsWith(`[`)&&(t+=` `)};for(;n<e.length;){let a=e[n];if(a===` `||a===`	`)r=!0,n++;else{if(a===`-`&&e[n+1]===`-`){r&&i(),r=!1;let a=z(e,n+2);if(a>=0){let r=n+4+a;for(;r<e.length;){if(B(e,r,a)){r+=a+2;break}r++}t+=e.slice(n,r),n=r;continue}t+=e.slice(n).replace(/[ \t]+$/,``);break}if(a===`[`){let a=z(e,n);if(a>=0){r&&i(),r=!1;let o=n+2+a;for(;o<e.length;){if(B(e,o,a)){o+=a+2;break}o++}t+=e.slice(n,o),n=o;continue}}if(a===`"`||a===`'`){r&&i(),r=!1;let o=a,s=n+1;for(;s<e.length;)if(e[s]===`\\`)s+=2;else{if(e[s]===o){s++;break}s++}t+=e.slice(n,s),n=s}else a===`,`||a===`;`?(t=t.replace(/[ \t]+$/,``)+a,r=!0,n++):a===`)`||a===`]`?(t=t.replace(/[ \t]+$/,``)+a,r=!1,n++):a===`(`||a===`[`?(r&&i(),r=!1,t+=a,n++):(r&&=(i(),!1),t+=a,n++)}}return t.replace(/[ \t]+$/,``)}var H={class:`help-layout`},U={class:`help-nav`},W=[`onClick`],G={class:`help-body`},K={key:0,class:`help-section`},q={key:1,class:`help-section`},J={key:2,class:`help-section`},oe={key:3,class:`help-section`},se={key:4,class:`help-section`},ce={key:5,class:`help-section`},le={key:6,class:`help-section`},Y={key:7,class:`help-section`},X={key:8,class:`help-section`},Z={key:9,class:`help-section`},ue={key:10,class:`help-section`},de=v(C({__name:`LuaHelpDrawer`,props:{modelValue:{type:Boolean}},emits:[`update:modelValue`],setup(n,{emit:s}){let c=s,u=i(`io`),d=[{id:`io`,title:`输出与流程控制`},{id:`timer`,title:`定时器 (timer)`},{id:`json`,title:`高效 JSON 模块`},{id:`engine_api`,title:`Engine 通用 API`},{id:`sql`,title:`SQL 引擎 CRUD`},{id:`redis`,title:`Redis CRUD`},{id:`mongo`,title:`MongoDB CRUD`},{id:`es`,title:`Elasticsearch CRUD`},{id:`kafka`,title:`Kafka 读写与管理`},{id:`rabbitmq`,title:`RabbitMQ 读写与管理`},{id:`s3`,title:`S3 对象存储 CRUD`}];return(i,s)=>{let f=g(`el-drawer`);return t(),m(f,{"model-value":n.modelValue,title:`LUA 脚本帮助文档`,size:`960px`,"onUpdate:modelValue":s[0]||=e=>c(`update:modelValue`,e)},{default:a(()=>[h(`div`,H,[h(`aside`,U,[(t(),x(p,null,o(d,t=>h(`div`,{key:t.id,class:e([`help-nav-item`,{active:u.value===t.id}]),onClick:e=>u.value=t.id},r(t.title),11,W)),64))]),h(`div`,G,[u.value===`io`?(t(),x(`div`,K,[...s[1]||=[h(`h3`,null,`输出与流程控制`,-1),h(`p`,{class:`help-desc`},[w(` 脚本运行在独立的 `),h(`strong`,null,`Lua 5.1`),w(`（`),h(`code`,null,`gopher-lua`),w(`）沙箱中，每次执行拥有全新状态，互不干扰。 `)],-1),h(`h4`,null,`可用标准库与沙箱限制`,-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`类别`),h(`th`,null,`内容`),h(`th`,null,`说明`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,`已开放`),h(`td`,null,[h(`code`,null,`base`),w(`、`),h(`code`,null,`table`),w(`、`),h(`code`,null,`string`),w(`、`),h(`code`,null,`math`),w(`、`),h(`code`,null,`coroutine`)]),h(`td`,null,[w(`完整 Lua 5.1 标准库（已移除 `),h(`code`,null,`dofile`),w(` / `),h(`code`,null,`loadfile`),w(`）`)])]),h(`tr`,null,[h(`td`,null,`安全 os`),h(`td`,null,[h(`code`,null,`os.time`),w(`、`),h(`code`,null,`os.clock`),w(`、`),h(`code`,null,`os.date`),w(`、`),h(`code`,null,`os.difftime`)]),h(`td`,null,[w(`仅保留时间函数，禁止 `),h(`code`,null,`os.execute`),w(` / `),h(`code`,null,`os.remove`),w(` / `),h(`code`,null,`os.getenv`)])]),h(`tr`,null,[h(`td`,null,`已禁用`),h(`td`,null,[h(`code`,null,`io`),w(`、`),h(`code`,null,`package`),w(`、`),h(`code`,null,`debug`)]),h(`td`,null,`禁止读写本地文件、加载外部模块与调试注入`)]),h(`tr`,null,[h(`td`,null,`优雅停止`),h(`td`,null,[h(`code`,null,`running()`),w(` + 可配置超时强停`)]),h(`td`,null,[w(`点击「停止」先将 `),h(`code`,null,`running()`),w(` 置为 `),h(`code`,null,`false`),w(` 并唤醒 `),h(`code`,null,`sleep`),w(`；超过 `),h(`code`,null,`lua_stop_timeout_sec`),w(`（默认 10 秒）未退出则强制中断`)])])])],-1),h(`h4`,null,`长期运行与编辑限制`,-1),h(`p`,null,`每个 Lua script 都是服务端长期运行的后台任务，关闭或刷新页面不会中断任务，服务重启后也会自动恢复之前运行中的任务。`,-1),h(`ul`,null,[h(`li`,null,[h(`strong`,null,`运行中只读`),w(`：任务处于 `),h(`code`,null,`running`),w(` 或 `),h(`code`,null,`stopping`),w(` 状态时，编辑器只读且后端禁止修改脚本代码；需先点击「停止」，停止后方可编辑保存（支持 `),h(`code`,null,`⌘/Ctrl+S`),w(`）。`)]),h(`li`,null,[h(`strong`,null,`print / report 折叠面板`),w(`：默认收起，输出均持久化保存在服务端（`),h(`code`,null,`print`),w(` 最多保留最新 `),h(`strong`,null,`10,000 行`),w(`，超出自动删除最早记录）。仅在展开面板时拉取历史并实时推送，均支持手动清空。`)])],-1),h(`h4`,null,`running() 与 sleep(ms)`,-1),h(`p`,null,[w(`推荐在循环条件中使用 `),h(`code`,null,`while running() do ... end`),w(`：任务正常运行时 `),h(`code`,null,`running()`),w(` 返回 `),h(`code`,null,`true`),w(`；点击「停止」后立即变为 `),h(`code`,null,`false`),w(`，且正在等待的 `),h(`code`,null,`sleep(ms)`),w(` 会立即正常返回（不抛错），方便脚本做完收尾后优雅退出。若超过配置的停止超时时间（默认 10 秒）仍未退出，服务端会自动强制中止 VM。`)],-1),h(`pre`,{class:`help-code`},`local round = 0
while running() do
  round = round + 1
  local ok, res = pcall(engine.query, "mysql", "SELECT NOW() AS ts")
  if ok then
    print("第", round, "轮成功:", res.rows[1][1])
    report({ round = round, db_time = res.rows[1][1], updated_at = os.date("%H:%M:%S") })
  else
    print("第", round, "轮失败:", res)
  end
  sleep(5000) -- 点击「停止」时会立刻醒来，下一轮判断 running() == false 后退出
end
print("任务已优雅退出")`,-1),h(`h4`,null,`timer 定时器模块`,-1),h(`p`,null,[w(`内置 `),h(`code`,null,`timer`),w(` 模块支持延迟执行、固定间隔循环以及 Cron 定时任务，所有定时器都会自动响应点击「停止」并优雅退出，回调返回 `),h(`code`,null,`false`),w(` 也可主动结束。`)],-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`函数`),h(`th`,null,`参数`),h(`th`,null,`说明`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,[h(`code`,null,`timer.after(ms, fn)`)]),h(`td`,null,`毫秒数、回调函数`),h(`td`,null,[w(`延迟 `),h(`code`,null,`ms`),w(` 毫秒后执行一次 `),h(`code`,null,`fn()`),w(`；若等待期间任务停止则取消执行并返回 `),h(`code`,null,`false`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`timer.every(ms, fn [, immediate])`)]),h(`td`,null,`间隔毫秒、回调、是否立即执行`),h(`td`,null,[w(`每隔 `),h(`code`,null,`ms`),w(` 毫秒执行一次 `),h(`code`,null,`fn(tick)`),w(`（`),h(`code`,null,`tick`),w(` 从 1 递增）；`),h(`code`,null,`immediate=true`),w(` 时先立刻执行一次；回调返回 `),h(`code`,null,`false`),w(` 或停止任务时退出`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`timer.cron(expr, fn)`)]),h(`td`,null,`5 位或 6 位 Cron 表达式、回调`),h(`td`,null,[w(`按本地时间定时触发 `),h(`code`,null,`fn(tick)`),w(`：5 位为 `),h(`code`,null,`分 时 日 月 周`),w(`，6 位为 `),h(`code`,null,`秒 分 时 日 月 周`),w(`，支持 `),h(`code`,null,`*`),w(`、`),h(`code`,null,`*/n`),w(`、`),h(`code`,null,`a-b`),w(`、`),h(`code`,null,`a,b`)])])])],-1),h(`pre`,{class:`help-code`},`-- 1. 延迟 3 秒执行一次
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
end)`,-1),h(`h4`,null,`print(...)`,-1),h(`p`,null,[w(`标准输出。将所有参数用制表符 `),h(`code`,null,`\\t`),w(` 拼接为一行，保存在服务端（最多保留最新 10,000 行），展开 `),h(`code`,null,`print 输出`),w(` 面板时实时追加显示。其中 `),h(`strong`,null,`table 会自动转为单行 JSON`),w(`（不输出内存地址），循环引用与函数分别显示为 `),h(`code`,null,`"<循环引用>"`),w(`、`),h(`code`,null,`"<function>"`),w(`。`)],-1),h(`pre`,{class:`help-code`},`print("任务开始", os.date("%Y-%m-%d %H:%M:%S"))
print("count =", 42, "ok =", true, "empty =", nil)
-- table 直接打印即为 JSON
print("row:", { a = 1, b = { 2, 3 } })   -- row:	{"a":1,"b":[2,3]}`,-1),h(`h4`,null,`report(val)`,-1),h(`p`,null,[w(`结构化结果输出。实时推送到下方`),h(`strong`,null,`右侧`),w(`面板，`),h(`strong`,null,`多次调用会覆盖`),w(`上一次内容。`)],-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`传入数据类型`),h(`th`,null,`右侧渲染方式`),h(`th`,null,`说明`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,[h(`code`,null,`{ columns = {...}, rows = { {...} } }`)]),h(`td`,null,[h(`code`,null,`el-table`),w(` 表格（可切 JSON）`)]),h(`td`,null,[w(`直接兼容 SQL 引擎 `),h(`code`,null,`engine.query`),w(` 返回值`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`{ docs = { {...}, ... } }`)]),h(`td`,null,[h(`code`,null,`el-table`),w(` 表格（可切 JSON）`)]),h(`td`,null,[w(`直接兼容 MongoDB / ES `),h(`code`,null,`engine.query`),w(` 返回值`)])]),h(`tr`,null,[h(`td`,null,[w(`对象数组 `),h(`code`,null,`{ {k=v}, {k=v} }`)]),h(`td`,null,[h(`code`,null,`el-table`),w(` 表格（可切 JSON）`)]),h(`td`,null,`自动汇总所有对象键作为表头列`)]),h(`tr`,null,[h(`td`,null,`普通 table / 嵌套数组`),h(`td`,null,`格式化 JSON`),h(`td`,null,`缩进 2 空格高亮展示`)]),h(`tr`,null,[h(`td`,null,[w(`字符串 / 数字 / 布尔 / `),h(`code`,null,`nil`)]),h(`td`,null,`标量文本`),h(`td`,null,`直接展示值本身`)])])],-1),h(`pre`,{class:`help-code`},`-- 进度覆盖更新
report({ stage = "fetching", progress = "50%" })
sleep(500)
-- 最终输出结构化表格
report({
  { id = 1, name = "Alice", score = 98, active = true },
  { id = 2, name = "Bob",   score = 87, active = false },
})`,-1),h(`h4`,null,`sleep(ms) 与错误捕获（pcall）`,-1),h(`p`,null,[h(`code`,null,`sleep(ms)`),w(` 休眠指定毫秒数并响应取消；引擎调用或 JSON 解析失败时会抛出 Lua 错误，可用 `),h(`code`,null,`pcall`),w(` 捕获避免中断整个脚本。`)],-1),h(`pre`,{class:`help-code`},`for i = 1, 5 do
  local ok, res = pcall(engine.query, "mysql", "SELECT NOW() AS ts")
  if ok then
    print("第", i, "次成功:", res.rows[1][1])
    report(res)
  else
    print("第", i, "次失败:", res)
  end
  sleep(1000)
end`,-1)]])):u.value===`timer`?(t(),x(`div`,q,[...s[2]||=[h(`h3`,null,`定时器模块（timer）`,-1),h(`p`,{class:`help-desc`},[w(` 内置 `),h(`code`,null,`timer`),w(` 模块用于编写周期巡检、延迟触发和 Cron 定时任务。所有定时器都会自动响应点击「停止」并优雅退出，无需手动写 `),h(`code`,null,`while running()`),w(` 循环。 `)],-1),h(`h4`,null,`API 速查`,-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`函数`),h(`th`,null,`参数`),h(`th`,null,`返回值与退出条件`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,[h(`code`,null,`timer.after(ms, fn)`)]),h(`td`,null,[h(`code`,null,`ms`),w(`: 延迟毫秒数；`),h(`code`,null,`fn()`),w(`: 回调函数`)]),h(`td`,null,[w(`等待 `),h(`code`,null,`ms`),w(` 后执行一次并返回 `),h(`code`,null,`true`),w(`；等待期间点击「停止」则取消执行并返回 `),h(`code`,null,`false`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`timer.every(ms, fn [, immediate])`)]),h(`td`,null,[h(`code`,null,`ms`),w(`: 间隔毫秒（> 0）；`),h(`code`,null,`fn(tick)`),w(`: 回调；`),h(`code`,null,`immediate`),w(`: 是否先立即执行（默认 `),h(`code`,null,`false`),w(`）`)]),h(`td`,null,[w(`每轮传入递增序号 `),h(`code`,null,`tick`),w(`（从 1 开始）；回调返回 `),h(`code`,null,`false`),w(` 或点击「停止」时退出并返回总执行次数`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`timer.cron(expr, fn)`)]),h(`td`,null,[h(`code`,null,`expr`),w(`: 5 位或 6 位 Cron 表达式；`),h(`code`,null,`fn(tick)`),w(`: 回调`)]),h(`td`,null,[w(`按服务器本地时间定时触发；回调返回 `),h(`code`,null,`false`),w(` 或点击「停止」时退出并返回总执行次数`)])])])],-1),h(`h4`,null,`Cron 表达式格式`,-1),h(`p`,null,[w(`支持 `),h(`strong`,null,`5 位`),w(`（`),h(`code`,null,`分 时 日 月 周`),w(`，默认第 0 秒触发）与 `),h(`strong`,null,`6 位`),w(`（`),h(`code`,null,`秒 分 时 日 月 周`),w(`），字段支持 `),h(`code`,null,`*`),w(`、`),h(`code`,null,`*/n`),w(`、`),h(`code`,null,`a-b`),w(`、`),h(`code`,null,`a-b/n`),w(`、`),h(`code`,null,`a,b,c`),w(`（周 `),h(`code`,null,`0`),w(` 和 `),h(`code`,null,`7`),w(` 均代表周日）。`)],-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`表达式`),h(`th`,null,`位数`),h(`th`,null,`触发时机`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,[h(`code`,null,`*/10 * * * * *`)]),h(`td`,null,`6 位`),h(`td`,null,`每 10 秒触发一次（0, 10, 20, 30, 40, 50 秒）`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`0 */5 * * * *`)]),h(`td`,null,`6 位`),h(`td`,null,`每 5 分钟的第 0 秒触发`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`* * * * *`)]),h(`td`,null,`5 位`),h(`td`,null,`每分钟第 0 秒触发`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`*/5 * * * *`)]),h(`td`,null,`5 位`),h(`td`,null,`每 5 分钟触发一次`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`0 9 * * 1-5`)]),h(`td`,null,`5 位`),h(`td`,null,`每周一至周五 09:00 触发`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`30 2 1 * *`)]),h(`td`,null,`5 位`),h(`td`,null,`每月 1 日 02:30 触发`)])])],-1),h(`h4`,null,`完整示例：延迟 + 周期巡检`,-1),h(`pre`,{class:`help-code`},`-- 启动后先延迟 2 秒再进入周期巡检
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

print("巡检结束，共执行", total, "次")`,-1),h(`h4`,null,`完整示例：Cron 定时汇总`,-1),h(`pre`,{class:`help-code`},`-- 每分钟第 0 秒统计一次订单量
timer.cron("* * * * *", function(tick)
  local ok, res = pcall(engine.query, "mysql", "SELECT COUNT(*) AS cnt FROM orders")
  if ok then
    local cnt = res.rows[1][1]
    print(os.date("%Y-%m-%d %H:%M:%S"), "订单总数:", cnt)
    report({ tick = tick, orders = cnt, time = os.date("%H:%M:%S") })
  else
    print("查询失败:", res)
  end
end)`,-1),h(`h4`,null,`注意事项`,-1),h(`ul`,null,[h(`li`,null,[h(`code`,null,`timer.every`),w(` 和 `),h(`code`,null,`timer.cron`),w(` 会阻塞当前脚本直到退出，因此不要在同一脚本里并发调用两个无限循环定时器；建议每个定时任务单独建一个 script。`)]),h(`li`,null,[w(`如果回调函数内部抛出未捕获异常，会中止定时器并将任务状态置为 `),h(`code`,null,`error`),w(`；建议用 `),h(`code`,null,`pcall`),w(` 包裹外部引擎调用。`)])],-1)]])):u.value===`json`?(t(),x(`div`,J,[...s[3]||=[h(`h3`,null,`高效 JSON 模块（json）`,-1),h(`p`,{class:`help-desc`},[w(`底层使用 Go 高性能库 `),h(`code`,null,`github.com/goccy/go-json`),w(`，直接与 Lua 值互转。`)],-1),h(`h4`,null,`类型映射规则`,-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`Lua 类型`),h(`th`,null,`JSON 类型`),h(`th`,null,`注意事项`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,[h(`code`,null,`nil`)]),h(`td`,null,[h(`code`,null,`null`)]),h(`td`,null,[w(`table 中值为 `),h(`code`,null,`nil`),w(` 的键在 Lua 中等同不存在，不会输出`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`boolean`)]),h(`td`,null,[h(`code`,null,`true`),w(` / `),h(`code`,null,`false`)]),h(`td`,null,`一对一映射`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`number`)]),h(`td`,null,`整数 / 浮点数`),h(`td`,null,[w(`整数值自动输出为整数（无多余 `),h(`code`,null,`.0`),w(`）`)])]),h(`tr`,null,[h(`td`,null,[w(`连续 `),h(`code`,null,`1..n`),w(` 整数键 table`)]),h(`td`,null,[w(`JSON 数组 `),h(`code`,null,`[...]`)]),h(`td`,null,`若混有字符串键或索引不连续，会转为 JSON 对象`)]),h(`tr`,null,[h(`td`,null,[w(`空 table `),h(`code`,null,`{}`)]),h(`td`,null,[w(`JSON 对象 `),h(`code`,null,`{}`)]),h(`td`,null,[w(`Lua 无法区分空数组与空对象，默认编码为 `),h(`code`,null,`{}`)])])])],-1),h(`h4`,null,`json.encode(val)`,-1),h(`pre`,{class:`help-code`},`local raw = json.encode({
  user = "alice",
  age = 28,
  roles = { "admin", "ops" },
  meta = { region = "cn-east" },
})
print(raw)`,-1),h(`h4`,null,`json.decode(str)`,-1),h(`pre`,{class:`help-code`},`local ok, data = pcall(json.decode, '{"code":0,"items":[{"id":1},{"id":2}]}')
if not ok then
  print("JSON 格式错误:", data)
  return
end
print("item count:", #data.items)
report(data.items)`,-1)]])):u.value===`engine_api`?(t(),x(`div`,oe,[...s[4]||=[h(`h3`,null,`Engine 通用 API（engine）`,-1),h(`p`,{class:`help-desc`},[w(` 全局 `),h(`code`,null,`engine`),w(` 模块直接复用后端 `),h(`code`,null,`engine.Registry`),w(`，支持读写本系统 `),h(`code`,null,`config.yaml`),w(` 中配置的所有数据源。 调用失败时抛出 Lua 错误，可用 `),h(`code`,null,`pcall`),w(` 捕获。 `)],-1),h(`h4`,null,`函数签名`,-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`函数`),h(`th`,null,`参数`),h(`th`,null,`返回值`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,[h(`code`,null,`engine.list()`)]),h(`td`,null,`无`),h(`td`,null,[h(`code`,null,`{ { name=..., type=... }, ... }`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`engine.browse(name, path)`)]),h(`td`,null,[h(`code`,null,`name`),w(`: 引擎名；`),h(`code`,null,`path`),w(`: `),h(`code`,null,`BrowsePath`),w(` table（可省）`)]),h(`td`,null,[h(`code`,null,`{ nodes = { { id, name, kind, leaf, meta }, ... } }`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`engine.query(name, req)`)]),h(`td`,null,[h(`code`,null,`name`),w(`: 引擎名；`),h(`code`,null,`req`),w(`: SQL 字符串或 `),h(`code`,null,`QueryRequest`),w(` table`)]),h(`td`,null,[h(`code`,null,`{ columns, rows, docs, raw, limit, offset, has_more, message }`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`engine.mutate(name, req)`)]),h(`td`,null,[h(`code`,null,`name`),w(`: 引擎名；`),h(`code`,null,`req`),w(`: SQL 字符串或 `),h(`code`,null,`MutateRequest`),w(` table`)]),h(`td`,null,[h(`code`,null,`{ affected, message, raw }`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`engine.stream(name, sql, opts, fn)`)]),h(`td`,null,[h(`code`,null,`name`),w(`: SQL 引擎名；`),h(`code`,null,`sql`),w(`: SELECT 语句；`),h(`code`,null,`opts`),w(`: `),h(`code`,null,`{ cursor = "id", batch = 2000 }`),w(`（`),h(`code`,null,`cursor`),w(` 必填）；`),h(`code`,null,`fn(row, idx)`),w(`: 逐行回调，放在最后`)]),h(`td`,null,[w(`已读取总行数（`),h(`code`,null,`number`),w(`），回调返回 `),h(`code`,null,`false`),w(` 可提前停止`)])])])],-1),h(`h4`,null,`QueryRequest 字段速查（engine.query）`,-1),h(`p`,null,[w(`支持简写 `),h(`code`,null,`engine.query(name, sqlStr)`),w(`，等价于 `),h(`code`,null,`{ sql = sqlStr }`),w(`；各引擎只读取自己关心的字段，其余忽略。`)],-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`字段`),h(`th`,null,`适用引擎`),h(`th`,null,`含义`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,[h(`code`,null,`limit`)]),h(`td`,null,`通用`),h(`td`,null,`最多返回行数/文档数，默认 100，最大 1000`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`offset`)]),h(`td`,null,`通用`),h(`td`,null,`跳过行数/文档数或起始 offset（SQL 只截取结果集，不改写 SQL）`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`sql`)]),h(`td`,null,`SQL 类`),h(`td`,null,`SQL 查询语句（MySQL / TiDB / Doris / ClickHouse / RisingWave）`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`command`)]),h(`td`,null,`Redis / Mongo / RabbitMQ`),h(`td`,null,[w(`Redis 完整命令字符串（如 `),h(`code`,null,`"HGETALL k"`),w(`）；Mongo 支持 `),h(`code`,null,`count`),w(` / `),h(`code`,null,`distinct`),w(` / `),h(`code`,null,`aggregate`),w(`；RabbitMQ 留空为预览，`),h(`code`,null,`ack`),w(`/`),h(`code`,null,`consume`),w(` 为消费`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`key`)]),h(`td`,null,`Redis / S3`),h(`td`,null,[w(`Redis 未传 `),h(`code`,null,`command`),w(` 时默认执行 `),h(`code`,null,`GET key`),w(`；S3 对象 key`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`bucket`)]),h(`td`,null,`S3`),h(`td`,null,`S3 桶名`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`database`)]),h(`td`,null,`Mongo / RabbitMQ`),h(`td`,null,[w(`Mongo 库名；RabbitMQ vhost（默认 `),h(`code`,null,`/`),w(`）`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`collection`)]),h(`td`,null,`Mongo`),h(`td`,null,`集合名（必填）`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`filter`),w(` / `),h(`code`,null,`projection`),w(` / `),h(`code`,null,`sort`)]),h(`td`,null,`Mongo`),h(`td`,null,`find 条件、投影与排序（直接传 Lua table）`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`pipeline`),w(` / `),h(`code`,null,`field`)]),h(`td`,null,`Mongo`),h(`td`,null,[w(`聚合管道数组 / `),h(`code`,null,`distinct`),w(` 字段名`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`index`),w(` / `),h(`code`,null,`dsl`)]),h(`td`,null,`Elasticsearch`),h(`td`,null,[w(`索引名（必填）与 Search DSL（不传时默认 `),h(`code`,null,`match_all`),w(`）`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`queue`)]),h(`td`,null,`RabbitMQ`),h(`td`,null,`队列名（必填）`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`topic`),w(` / `),h(`code`,null,`partition`),w(` / `),h(`code`,null,`group_id`)]),h(`td`,null,`Kafka`),h(`td`,null,`Topic（必填）、分区号（默认 0）、消费组（传入后会提交位点）`)])])],-1),h(`h4`,null,`MutateRequest 字段速查（engine.mutate）`,-1),h(`p`,null,[w(`支持简写 `),h(`code`,null,`engine.mutate(name, sqlStr)`),w(`，等价于 `),h(`code`,null,`{ op = "sql", sql = sqlStr }`),w(`；返回 `),h(`code`,null,`{ affected, message, raw }`),w(`。`)],-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`字段`),h(`th`,null,`适用引擎`),h(`th`,null,`含义`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,[h(`code`,null,`op`)]),h(`td`,null,`非 SQL 引擎`),h(`td`,null,[w(`操作类型：Redis(`),h(`code`,null,`set`),w(`/`),h(`code`,null,`del`),w(`)、Mongo(`),h(`code`,null,`insertOne`),w(`/`),h(`code`,null,`insertMany`),w(`/`),h(`code`,null,`updateOne`),w(`/`),h(`code`,null,`updateMany`),w(`/`),h(`code`,null,`replaceOne`),w(`/`),h(`code`,null,`deleteOne`),w(`/`),h(`code`,null,`deleteMany`),w(`/`),h(`code`,null,`createIndex`),w(`/`),h(`code`,null,`dropIndex`),w(`)、ES(`),h(`code`,null,`create_index`),w(`/`),h(`code`,null,`put_mapping`),w(`/`),h(`code`,null,`delete_index`),w(`/`),h(`code`,null,`index`),w(`/`),h(`code`,null,`update`),w(`/`),h(`code`,null,`delete`),w(`)、Kafka(`),h(`code`,null,`produce`),w(`/`),h(`code`,null,`create_topic`),w(`/`),h(`code`,null,`delete_topic`),w(`/`),h(`code`,null,`set_offsets`),w(` 等)、RabbitMQ(`),h(`code`,null,`publish`),w(`/`),h(`code`,null,`create_queue`),w(`/`),h(`code`,null,`purge_queue`),w(`/`),h(`code`,null,`bind`),w(` 等)、S3(`),h(`code`,null,`put`),w(`/`),h(`code`,null,`delete`),w(`)`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`sql`)]),h(`td`,null,`SQL 类`),h(`td`,null,`写入 / DDL SQL 语句`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`key`),w(` / `),h(`code`,null,`value`)]),h(`td`,null,`Redis / Kafka / RabbitMQ / S3`),h(`td`,null,`Redis 键与值；Kafka 消息 key；RabbitMQ routing_key；S3 对象 key`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`database`),w(` / `),h(`code`,null,`collection`)]),h(`td`,null,`Mongo / RabbitMQ`),h(`td`,null,[w(`Mongo 库名与集合名；RabbitMQ vhost（`),h(`code`,null,`database`),w(`）`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`index`),w(` / `),h(`code`,null,`doc_id`)]),h(`td`,null,`Elasticsearch / Mongo`),h(`td`,null,[w(`ES 索引名与文档 ID；Mongo `),h(`code`,null,`dropIndex`),w(` 的索引名（`),h(`code`,null,`index`),w(`）`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`document`),w(` / `),h(`code`,null,`filter`)]),h(`td`,null,`Mongo / ES / Kafka / RabbitMQ`),h(`td`,null,`写入文档/配置体与更新删除过滤条件（直接传 Lua table）`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`topic`),w(` / `),h(`code`,null,`partition`),w(` / `),h(`code`,null,`group_id`)]),h(`td`,null,`Kafka`),h(`td`,null,`Topic、分区号、消费组（管理消费组/位点）`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`queue`),w(` / `),h(`code`,null,`exchange`)]),h(`td`,null,`RabbitMQ`),h(`td`,null,`队列名与交换机名`)]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`bucket`),w(` / `),h(`code`,null,`body`),w(` / `),h(`code`,null,`content_type`)]),h(`td`,null,`S3 / Kafka / RabbitMQ`),h(`td`,null,`S3 桶名、消息体或文件内容、内容类型`)])])],-1),h(`h4`,null,`engine.stream opts 字段速查`,-1),h(`table`,{class:`help-table`},[h(`thead`,null,[h(`tr`,null,[h(`th`,null,`字段`),h(`th`,null,`必填`),h(`th`,null,`默认值`),h(`th`,null,`含义`)])]),h(`tbody`,null,[h(`tr`,null,[h(`td`,null,[h(`code`,null,`cursor`)]),h(`td`,null,`是`),h(`td`,null,`无`),h(`td`,null,[w(`游标列规格：`),h(`code`,null,`"id"`),w(`、`),h(`code`,null,`"id desc"`),w(`、`),h(`code`,null,`"a,b"`),w(`、`),h(`code`,null,`"a,b desc"`),w(`；列必须在查询结果中且不能为 `),h(`code`,null,`NULL`)])]),h(`tr`,null,[h(`td`,null,[h(`code`,null,`batch`)]),h(`td`,null,`否`),h(`td`,null,[h(`code`,null,`2000`)]),h(`td`,null,[w(`每批拉取行数，最大 `),h(`code`,null,`20000`)])])])],-1),h(`h4`,null,`BrowsePath 字段速查`,-1),h(`ul`,null,[h(`li`,null,[h(`code`,null,`BrowsePath`),w(`：`),h(`code`,null,`database`),w(`、`),h(`code`,null,`schema`),w(`、`),h(`code`,null,`table`),w(`、`),h(`code`,null,`collection`),w(`、`),h(`code`,null,`index`),w(`、`),h(`code`,null,`prefix`),w(`、`),h(`code`,null,`bucket`),w(`、`),h(`code`,null,`topic`),w(`、`),h(`code`,null,`queue`),w(`、`),h(`code`,null,`exchange`),w(`、`),h(`code`,null,`vhost`),w(`、`),h(`code`,null,`key`),w(`、`),h(`code`,null,`group_id`),w(`、`),h(`code`,null,`kind`)])],-1),h(`h4`,null,`基础示例`,-1),h(`pre`,{class:`help-code`},`-- 1. 查看所有可用引擎
local list = engine.list()
for _, eng in ipairs(list) do
  print(eng.name, "(" .. eng.type .. ")")
end

-- 2. 浏览引擎顶层元数据（表 / 集合 / 索引 / Topic 等）
local meta = engine.browse("mysql", {})
report(meta.nodes)`,-1)]])):u.value===`sql`?(t(),x(`div`,se,[...s[5]||=[h(`h3`,null,`SQL 引擎 CRUD（MySQL / TiDB / Doris / ClickHouse / RisingWave）`,-1),h(`p`,{class:`help-desc`},[w(` 所有 SQL 引擎均支持 `),h(`code`,null,`engine.query(name, sqlStr)`),w(` 与 `),h(`code`,null,`engine.mutate(name, sqlStr)`),w(` 简写，也支持传入 table 指定 `),h(`code`,null,`limit`),w(` / `),h(`code`,null,`offset`),w(`。 `)],-1),h(`h4`,null,`Browse（浏览库表与表结构）`,-1),h(`pre`,{class:`help-code`},`-- 列出所有表
local tables = engine.browse("mysql", {})
print("表数量:", #(tables.nodes or {}))

-- 查看某张表的列信息
local cols = engine.browse("mysql", { table = "users" })
report(cols.nodes)`,-1),h(`h4`,null,`Create（新增单条 / 批量写入）`,-1),h(`pre`,{class:`help-code`},`local r = engine.mutate("mysql", [[
  INSERT INTO users (name, age, status)
  VALUES
    ('Alice', 28, 'active'),
    ('Bob',   32, 'active')
]])
print("插入行数:", r.affected)`,-1),h(`h4`,null,`Read（查询并遍历结果集）`,-1),h(`pre`,{class:`help-code`},`local res = engine.query("mysql", {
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
report(res)`,-1),h(`h4`,null,`Stream（按游标分批流式读取大表，与 TASK 一致）`,-1),h(`p`,null,[w(` 与 TASK 相同的 keyset 分页：每批执行一条 `),h(`code`,null,`WHERE 游标 > 上次值 ORDER BY 游标 LIMIT batch`),w(`，读完立即释放连接，逐行回调 `),h(`code`,null,`fn(row, idx)`),w(`，不会把整表装入内存。 `)],-1),h(`ul`,null,[h(`li`,null,[h(`code`,null,`opts.cursor`),w(`（`),h(`strong`,null,`必填`),w(`）：游标列，如 `),h(`code`,null,`"id"`),w(`；降序 `),h(`code`,null,`"id desc"`),w(`；多列 `),h(`code`,null,`"a,b"`),w(`。游标列需要唯一且非 NULL（通常是主键或自增 id），并且必须出现在 SELECT 结果中。`)]),h(`li`,null,[h(`code`,null,`opts.batch`),w(`：每批行数，默认 `),h(`code`,null,`2000`),w(`，上限 `),h(`code`,null,`20000`),w(`。`)]),h(`li`,null,[w(`回调返回 `),h(`code`,null,`false`),w(` 会立即停止，后续批次不再查询；点击「取消执行」会立即中断。`)]),h(`li`,null,`返回值为已读取的总行数。`),h(`li`,null,`支持引擎：MySQL、TiDB、Doris（已用真实数据源验证）；ClickHouse、RisingWave 已实现但未实测。`)],-1),h(`pre`,{class:`help-code`},`local total = 0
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
report({ scanned = count, total_amount = total })`,-1),h(`h4`,null,`Stream（降序读取与多列游标）`,-1),h(`pre`,{class:`help-code`},`-- 从最大 id 往回读
engine.stream("mysql", "SELECT id, name FROM users", { cursor = "id desc", batch = 1000 }, function(row, idx)
  print(idx, row.id, row.name)
  return idx < 100 -- 只读前 100 行
end)

-- 多列游标：(tenant_id, id) 组合为唯一键时使用
engine.stream("tidb", "SELECT tenant_id, id, payload FROM events", { cursor = "tenant_id,id", batch = 5000 }, function(row, idx)
  -- 处理 row.tenant_id / row.id / row.payload
end)`,-1),h(`h4`,null,`Update（更新）`,-1),h(`pre`,{class:`help-code`},`local r = engine.mutate("mysql", [[
  UPDATE users SET age = age + 1 WHERE name = 'Alice'
]])
print("影响行数:", r.affected)`,-1),h(`h4`,null,`Delete（删除）`,-1),h(`pre`,{class:`help-code`},`local r = engine.mutate("mysql", "DELETE FROM users WHERE name = 'Bob'")
print("删除行数:", r.affected)`,-1)]])):u.value===`redis`?(t(),x(`div`,ce,[...s[6]||=[h(`h3`,null,`Redis / Redis Cluster CRUD`,-1),h(`p`,{class:`help-desc`},[h(`code`,null,`engine.query`),w(` 支持执行完整 Redis 命令字符串（`),h(`code`,null,`{ command = "GET user:1001" }`),w(`）或直接按 key 读取（`),h(`code`,null,`{ key = "user:1001" }`),w(`）； `),h(`code`,null,`engine.mutate`),w(` 提供便捷的 `),h(`code`,null,`set`),w(` 与 `),h(`code`,null,`del`),w(` 操作。 `)],-1),h(`h4`,null,`Browse（扫描 Key）`,-1),h(`pre`,{class:`help-code`},`local res = engine.browse("redis", { prefix = "user:" })
report(res.nodes)`,-1),h(`h4`,null,`Create / Update（String / Hash / ZSet / List）`,-1),h(`pre`,{class:`help-code`},`-- String 写入（mutate set）
engine.mutate("redis", { op = "set", key = "user:1001", value = "Alice" })

-- String 写入并设置过期时间（query 执行 SET EX）
engine.query("redis", { command = "SET session:abc token_val EX 3600" })

-- Hash 写入
engine.query("redis", { command = "HSET profile:1001 name Alice age 28" })

-- Sorted Set 写入
engine.query("redis", { command = "ZADD rank:score 98.5 Alice 87.0 Bob" })`,-1),h(`h4`,null,`Read（读取各类数据结构）`,-1),h(`pre`,{class:`help-code`},`-- String 读取（支持 key 简写或完整 command）
local s = engine.query("redis", { key = "user:1001" })
print("GET:", s.rows)

-- Hash 读取（返回表格结构）
local h = engine.query("redis", { command = "HGETALL profile:1001" })
report(h)

-- ZSet 倒序 Top 10
local top = engine.query("redis", { command = "ZREVRANGE rank:score 0 9 WITHSCORES" })
print("Top:", top.rows or top.raw)`,-1),h(`h4`,null,`Delete（删除 Key / Field）`,-1),h(`pre`,{class:`help-code`},`-- 删除整个 key
local r = engine.mutate("redis", { op = "del", key = "user:1001" })
print("deleted:", r.affected)

-- 删除 Hash 中单个字段
engine.query("redis", { command = "HDEL profile:1001 age" })`,-1)]])):u.value===`mongo`?(t(),x(`div`,le,[...s[7]||=[h(`h3`,null,`MongoDB CRUD`,-1),h(`p`,{class:`help-desc`},[h(`code`,null,`filter`),w(`、`),h(`code`,null,`document`),w(`、`),h(`code`,null,`sort`),w(`、`),h(`code`,null,`projection`),w(`、`),h(`code`,null,`pipeline`),w(` 均可直接传 Lua table（自动序列化为 JSON）。 `),h(`code`,null,`engine.query`),w(` 返回的 `),h(`code`,null,`res.docs`),w(` 可直接通过 `),h(`code`,null,`report(res)`),w(` 渲染为表格。 `)],-1),h(`h4`,null,`Browse（列出集合）`,-1),h(`pre`,{class:`help-code`},`local cols = engine.browse("mongo", {})
report(cols.nodes)`,-1),h(`h4`,null,`Create（单条 / 批量插入）`,-1),h(`pre`,{class:`help-code`},`-- insertOne（op 也支持 "insert"）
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
})`,-1),h(`h4`,null,`Read（条件查询 / 投影排序 / 聚合 Pipeline）`,-1),h(`pre`,{class:`help-code`},`-- 条件查询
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
report(agg)`,-1),h(`h4`,null,`Update（更新 / 替换文档）`,-1),h(`pre`,{class:`help-code`},`-- updateOne / updateMany / replaceOne
local r = engine.mutate("mongo", {
  op = "updateOne",
  collection = "orders",
  filter = { order_no = "O-1002" },
  document = { ["$set"] = { status = "paid", paid_at = os.time() } },
})
print("修改文档数:", r.affected)`,-1),h(`h4`,null,`Delete（删除文档）与索引管理`,-1),h(`pre`,{class:`help-code`},`-- deleteOne / deleteMany
local r = engine.mutate("mongo", {
  op = "deleteMany",
  collection = "orders",
  filter = { status = "cancelled" },
})
print("删除文档数:", r.affected)

-- 创建 / 删除索引
engine.mutate("mongo", { op = "createIndex", collection = "orders", document = { keys = { order_no = 1 }, unique = true } })
engine.mutate("mongo", { op = "dropIndex",   collection = "orders", key = "order_no_1" })`,-1)]])):u.value===`es`?(t(),x(`div`,Y,[...s[8]||=[h(`h3`,null,`Elasticsearch CRUD`,-1),h(`p`,{class:`help-desc`},`支持索引管理、文档写入/更新/删除，以及完整 Search DSL（查询与聚合）。`,-1),h(`h4`,null,`Browse（列出索引）`,-1),h(`pre`,{class:`help-code`},`local idxs = engine.browse("es", {})
report(idxs.nodes)`,-1),h(`h4`,null,`Create（创建索引 / 写入文档）`,-1),h(`pre`,{class:`help-code`},`-- 创建索引（可选 settings / mappings）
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
print(r.message)`,-1),h(`h4`,null,`Read（DSL 条件查询）`,-1),h(`pre`,{class:`help-code`},`local res = engine.query("es", {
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
report(res)`,-1),h(`h4`,null,`Update（局部更新文档 / 更新 Mapping）`,-1),h(`pre`,{class:`help-code`},`-- 局部更新文档（doc 合并）
engine.mutate("es", {
  op = "update",
  index = "app_logs",
  doc_id = "log-1001",
  document = { level = "WARN", msg = "updated warning" },
})`,-1),h(`h4`,null,`Delete（删除文档 / 删除索引）`,-1),h(`pre`,{class:`help-code`},`-- 删除单条文档
engine.mutate("es", { op = "delete", index = "app_logs", doc_id = "log-1001" })

-- 删除整个索引（谨慎操作）
-- engine.mutate("es", { op = "delete_index", index = "app_logs" })`,-1)]])):u.value===`kafka`?(t(),x(`div`,X,[...s[9]||=[h(`h3`,null,`Kafka 读写与管理`,-1),h(`h4`,null,`Browse（列出 Topic / 消费组）`,-1),h(`pre`,{class:`help-code`},`local topics = engine.browse("kafka", {})
report(topics.nodes)`,-1),h(`h4`,null,`Create / Produce（发送消息）`,-1),h(`pre`,{class:`help-code`},`local r = engine.mutate("kafka", {
  op = "produce",
  topic = "order_events",
  key = "order-1001",
  body = json.encode({ event = "paid", order_id = 1001, ts = os.time() }),
})
print("发送结果:", r.affected, r.message)`,-1),h(`h4`,null,`Read（方式 1：按分区与 offset 读取，不提交位点）`,-1),h(`p`,null,[h(`code`,null,`offset = 0`),w(` 从最早开始，`),h(`code`,null,`offset < 0`),w(` 从最新开始，`),h(`code`,null,`offset > 0`),w(` 从指定绝对 offset 开始。`)],-1),h(`pre`,{class:`help-code`},`local res = engine.query("kafka", {
  topic = "order_events",
  partition = 0,
  offset = 0,
  limit = 20,
})
report(res)`,-1),h(`h4`,null,`Consume（方式 2：按消费组 group_id 消费并自动提交 offset）`,-1),h(`p`,null,[w(`传入 `),h(`code`,null,`group_id`),w(` 后按 Kafka Consumer Group 消费全部分区并自动提交位点，配合 `),h(`code`,null,`while running()`),w(` 与 `),h(`code`,null,`sleep`),w(` 持续消费（点击「停止」优雅退出）。`)],-1),h(`pre`,{class:`help-code`},`local total = 0
while running() do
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
end`,-1),h(`h4`,null,`Update / Delete（Topic 与消费组管理）`,-1),h(`pre`,{class:`help-code`},`-- 创建 Topic
engine.mutate("kafka", { op = "create_topic", topic = "demo_topic" })

-- 扩容分区
engine.mutate("kafka", { op = "create_partitions", topic = "demo_topic", partition = 6 })

-- 删除 Topic
engine.mutate("kafka", { op = "delete_topic", topic = "demo_topic" })

-- 删除消费组
engine.mutate("kafka", { op = "delete_consumer_group", group_id = "old_group" })`,-1)]])):u.value===`rabbitmq`?(t(),x(`div`,Z,[...s[10]||=[h(`h3`,null,`RabbitMQ 读写与管理`,-1),h(`h4`,null,`Browse（列出队列 / 交换机）`,-1),h(`pre`,{class:`help-code`},`local queues = engine.browse("rabbitmq", {})
report(queues.nodes)`,-1),h(`h4`,null,`Create / Publish（发布消息）`,-1),h(`pre`,{class:`help-code`},`-- 直接发送到指定队列（默认交换机 exchange=""）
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
})`,-1),h(`h4`,null,`Read（方式 1：预览队列消息，不消费 / 自动 requeue）`,-1),h(`pre`,{class:`help-code`},`local res = engine.query("rabbitmq", {
  queue = "demo_queue",
  limit = 10,
})
-- 列顺序: [1]=exchange, [2]=routing_key, [3]=body, [4]=content_type, [5]=message_count, [6]=redelivered
report(res)`,-1),h(`h4`,null,`Consume（方式 2：消费并 ACK，传入 command = "consume" 或 "ack"）`,-1),h(`p`,null,[w(`拉取消息并执行 ACK（从队列中移除）；结合 `),h(`code`,null,`while running()`),w(` 与 `),h(`code`,null,`sleep`),w(` 持续消费，点击「停止」优雅退出。`)],-1),h(`pre`,{class:`help-code`},`local total = 0
while running() do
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
end`,-1),h(`h4`,null,`Update / Delete（队列、交换机与绑定管理）`,-1),h(`pre`,{class:`help-code`},`-- 创建队列 / 交换机
engine.mutate("rabbitmq", { op = "create_queue", queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "create_exchange", exchange = "events_ex", value = "topic" })

-- 绑定 / 解绑（key 为 routing_key）
engine.mutate("rabbitmq", { op = "bind",   exchange = "events_ex", queue = "demo_queue", key = "order.*" })
engine.mutate("rabbitmq", { op = "unbind", exchange = "events_ex", queue = "demo_queue", key = "order.*" })

-- 清空队列 / 删除队列 / 删除交换机
engine.mutate("rabbitmq", { op = "purge_queue",     queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "delete_queue",    queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "delete_exchange", exchange = "events_ex" })`,-1)]])):u.value===`s3`?(t(),x(`div`,ue,[...s[11]||=[h(`h3`,null,`S3 对象存储 CRUD`,-1),h(`h4`,null,`Browse（列出 Bucket 或对象目录）`,-1),h(`pre`,{class:`help-code`},`-- 列出所有 Bucket
local buckets = engine.browse("s3", {})
print("Buckets:", #(buckets.nodes or {}))

-- 列出指定 Bucket 下某前缀的对象
local objs = engine.browse("s3", { bucket = "my-bucket", prefix = "reports/2026/" })
report(objs.nodes)`,-1),h(`h4`,null,`Create / Update（上传或覆盖对象）`,-1),h(`pre`,{class:`help-code`},`-- op 支持 "put" / "insert" / "update"
local r = engine.mutate("s3", {
  op = "put",
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
  body = json.encode({ date = os.date("%Y-%m-%d"), total = 1234 }),
  content_type = "application/json",
})
print("uploaded:", r.affected, r.message)`,-1),h(`h4`,null,`Read（读取对象内容）`,-1),h(`pre`,{class:`help-code`},`local obj = engine.query("s3", {
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
})
-- 若内容为 JSON 字符串，可解码后结构化展示
if type(obj.raw) == "string" then
  local ok, parsed = pcall(json.decode, obj.raw)
  report(ok and parsed or obj.raw)
else
  report(obj)
end`,-1),h(`h4`,null,`Delete（删除对象）`,-1),h(`pre`,{class:`help-code`},`local r = engine.mutate("s3", {
  op = "delete",
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
})
print("deleted:", r.affected)`,-1)]])):l(``,!0)])])]),_:1},8,[`model-value`])}}}),[[`__scopeId`,`data-v-99578670`]]),fe={class:`page-card lua-page`},pe={class:`lua-layout`},me={class:`lua-nav`},he={class:`nav-header`},ge={style:{display:`flex`,"align-items":`center`,gap:`6px`}},_e={class:`tree-node`},ve={class:`tree-count`},ye={class:`tree-children`},be={style:{display:`flex`,gap:`6px`,"margin-bottom":`8px`}},xe={class:`nav-list`},Se=[`onClick`],Ce=[`title`],we={key:0,class:`nav-status-badge is-running`},Te={key:1,class:`nav-status-badge is-stopping`},Ee={key:2,class:`nav-status-badge is-error`},De={key:0,class:`nav-empty`},Oe={class:`lua-main`},ke={class:`lua-toolbar`},Ae=[`title`],je={key:0,class:`exec-error-bar`},Me={key:0,class:`readonly-banner`},Ne={class:`output-title`},Pe={class:`output-sub`},Fe={key:0,class:`output-empty`},Ie={key:1,class:`print-pre`},Le={class:`output-title`},Re={class:`output-sub`},ze={key:0,class:`report-body`},Be={key:0,class:`output-empty`},Ve={key:2,class:`report-scalar`},He={key:3,class:`report-json`},Q=`__lua__`,Ue=`-- 长期运行 Lua 任务模板
-- running() 在任务运行中返回 true，点击「停止」后变为 false
-- sleep(ms) 在收到停止信号时会立即唤醒返回，方便安全收尾
local round = 0
while running() do
  round = round + 1
  print("第", round, "轮", os.date("%Y-%m-%d %H:%M:%S"))
  report({ round = round, updated_at = os.date("%H:%M:%S") })
  sleep(5000)
end
print("任务已优雅退出")
`,We=v(C({__name:`Lua`,setup(v){let C=i([]),O=i(!1),k=i(!0),A=i(``),j=i(1e4),M=i(null),N=i(``),P=i(!1),F=i(!1),I=i(!1),L=i(!1),R=i(!1),z=i(!1),B=i(!1),V=i([]),H=i(null),U=i(!1),W=i(null),G=i(`table`),K=_(()=>M.value===null?null:C.value.find(e=>e.id===M.value)??null),q=_(()=>K.value?.task.status??`stopped`),J=_(()=>q.value===`running`||q.value===`stopping`),oe=_(()=>{switch(q.value){case`running`:return`success`;case`stopping`:return`warning`;case`error`:return`danger`;default:return`info`}}),se=_(()=>z.value?V.value.length:K.value?.task.print_count??0),ce=_(()=>{let e=A.value.trim().toLowerCase();return e?C.value.filter(t=>t.name.toLowerCase().includes(e)):C.value}),le=[E.define(ie),D,ne.highest(T.of([{key:`Mod-s`,run:()=>(K.value&&!J.value&&Ge(),!0)}]))];function Y(){S(()=>{let e=H.value;e&&(e.scrollTop=e.scrollHeight)})}async function X(e){e!==null&&(z.value&&(z.value=!1,V.value=[],b.request(`lua_task_unsubscribe`,{payload:{query_id:e,channel:`print`}}).catch(()=>{})),B.value&&(B.value=!1,U.value=!1,W.value=null,b.request(`lua_task_unsubscribe`,{payload:{query_id:e,channel:`report`}}).catch(()=>{})))}async function Z(){O.value=!0;try{let e=await b.request(`lua_task_list`),t=Array.isArray(e?.scripts)?e.scripts:[];C.value=t,e?.max_print_lines&&(j.value=Number(e.max_print_lines)),M.value!==null&&(t.find(e=>e.id===M.value)||(await X(M.value),M.value=null))}catch(e){d.error(e?.message||`加载 script 列表失败`)}finally{O.value=!1}}async function ue(e){M.value!==e.id&&(await X(M.value),M.value=e.id,N.value=e.sql,V.value=[],U.value=!1,W.value=null)}async function We(){try{let{value:e}=await y.prompt(`请输入新 script 名称`,`新增 script`,{confirmButtonText:`创建`,cancelButtonText:`取消`,inputPlaceholder:`例如：订单巡检任务`,inputValidator:e=>e&&e.trim()?!0:`名称不能为空`}),t=e.trim(),n=await b.request(`saved_query_create`,{engine:Q,payload:{engine:Q,name:t,sql:Ue}});await Z();let r=C.value.find(e=>e.id===n.id);r&&await ue(r),d.success(`已创建`)}catch(e){if(e===`cancel`||e===`close`)return;d.error(e?.message||`创建失败`)}}async function Ge(e=!1){if(!K.value||J.value)return!1;I.value=!0;try{let t=await b.request(`saved_query_update`,{engine:Q,payload:{id:K.value.id,engine:Q,name:K.value.name,sql:N.value}});return K.value.sql=t.sql,K.value.updated_at=t.updated_at,e||d.success(`已保存`),!0}catch(e){return d.error(e?.message||`保存失败`),!1}finally{I.value=!1}}function Ke(){J.value||(N.value=ae(N.value))}async function qe(){if(K.value&&(N.value===K.value.sql||await Ge(!0))){P.value=!0;try{await b.request(`lua_task_start`,{payload:{query_id:K.value.id}}),V.value=[],U.value=!1,W.value=null,d.success(`任务已启动`)}catch(e){d.error(e?.message||`启动失败`)}finally{P.value=!1}}}async function Je(){if(K.value){F.value=!0;try{await b.request(`lua_task_stop`,{payload:{query_id:K.value.id}}),d.success(`任务已停止`)}catch(e){d.error(e?.message||`停止失败`)}finally{F.value=!1}}}async function Ye(){if(K.value&&!J.value){try{await y.confirm(`确认删除 script「${K.value.name}」及其日志与结果吗？`,`删除确认`,{type:`warning`,confirmButtonText:`删除`,cancelButtonText:`取消`})}catch{return}L.value=!0;try{let e=K.value.id;await X(e),await b.request(`saved_query_delete`,{engine:Q,payload:{id:e,engine:Q}}),M.value=null,await Z(),d.success(`已删除`)}catch(e){d.error(e?.message||`删除失败`)}finally{L.value=!1}}}async function Xe(){if(!K.value)return;let e=K.value.id;if(z.value)z.value=!1,V.value=[],b.request(`lua_task_unsubscribe`,{payload:{query_id:e,channel:`print`}}).catch(()=>{});else{z.value=!0;try{let t=await b.request(`lua_task_subscribe`,{payload:{query_id:e,channel:`print`}});M.value===e&&z.value&&(V.value=Array.isArray(t?.lines)?t.lines:[],Y())}catch(e){z.value=!1,d.error(e?.message||`订阅 print 失败`)}}}async function Ze(){if(!K.value)return;let e=K.value.id;if(B.value)B.value=!1,U.value=!1,W.value=null,b.request(`lua_task_unsubscribe`,{payload:{query_id:e,channel:`report`}}).catch(()=>{});else{B.value=!0;try{let t=await b.request(`lua_task_subscribe`,{payload:{query_id:e,channel:`report`}});M.value===e&&B.value&&(U.value=!!t?.has_report,W.value=t?.value??null)}catch(e){B.value=!1,d.error(e?.message||`订阅 report 失败`)}}}async function Qe(){if(K.value)try{await b.request(`lua_task_clear_print`,{payload:{query_id:K.value.id}}),V.value=[]}catch(e){d.error(e?.message||`清空 print 失败`)}}async function $e(){if(K.value)try{await b.request(`lua_task_clear_report`,{payload:{query_id:K.value.id}}),U.value=!1,W.value=null}catch(e){d.error(e?.message||`清空 report 失败`)}}let et=_(()=>{if(!U.value)return!1;let e=W.value;return typeof e!=`object`||!e}),$=_(()=>{if(!U.value||!W.value||typeof W.value!=`object`)return null;let e=W.value;if(Array.isArray(e.columns)&&Array.isArray(e.rows)){let t=e.columns.map(String);return{columns:t,rows:e.rows.map(e=>{if(Array.isArray(e)){let n={};return t.forEach((t,r)=>{n[t]=e[r]}),n}return e})}}if(Array.isArray(e.docs)&&e.docs.length&&typeof e.docs[0]==`object`){let t=new Set;return e.docs.forEach(e=>{e&&typeof e==`object`&&Object.keys(e).forEach(e=>t.add(e))}),{columns:Array.from(t),rows:e.docs}}if(Array.isArray(e)&&e.length&&typeof e[0]==`object`&&!Array.isArray(e[0])){let t=new Set;return e.forEach(e=>{e&&typeof e==`object`&&Object.keys(e).forEach(e=>t.add(e))}),{columns:Array.from(t),rows:e}}return null}),tt=_(()=>{if(!U.value)return``;try{return JSON.stringify(W.value,null,2)}catch{return String(W.value)}});function nt(e){if(e==null)return``;if(typeof e==`object`)try{return JSON.stringify(e)}catch{return String(e)}return String(e)}function rt(e){return e===null?`null`:e===void 0?`nil`:String(e)}let it=null;function at(e){if(e.event===`lua_task_status`&&e.data){let t=e.data,n=C.value.find(e=>e.id===t.query_id);n&&(n.task={...n.task,...t})}else if(e.event===`lua_task_print`&&e.data){if(Number(e.data.query_id)!==M.value||!z.value)return;if(e.data.cleared){V.value=[];return}let t=Array.isArray(e.data.lines)?e.data.lines:[];if(!t.length)return;V.value.push(...t),V.value.length>j.value&&V.value.splice(0,V.value.length-j.value),Y()}else if(e.event===`lua_task_report`&&e.data){if(Number(e.data.query_id)!==M.value||!B.value)return;U.value=!!e.data.has_report,W.value=e.data.value??null}}async function ot(){await Z();let e=M.value;if(e!==null){if(z.value)try{let t=await b.request(`lua_task_subscribe`,{payload:{query_id:e,channel:`print`}});M.value===e&&z.value&&(V.value=Array.isArray(t?.lines)?t.lines:[],Y())}catch{}if(B.value)try{let t=await b.request(`lua_task_subscribe`,{payload:{query_id:e,channel:`report`}});M.value===e&&B.value&&(U.value=!!t?.has_report,W.value=t?.value??null)}catch{}}}let st=null;return n(()=>{it=b.onEvent(at),st=b.onOpen(()=>{ot()}),Z()}),c(()=>{it&&it(),st&&st(),X(M.value)}),(n,i)=>{let c=g(`el-button`),d=g(`Plus`),_=g(`Minus`),v=g(`el-icon`),y=g(`el-input`),b=g(`el-tag`),S=g(`el-divider`),ne=g(`QuestionFilled`),T=g(`ArrowDown`),E=g(`ArrowRight`),D=g(`el-radio-button`),ie=g(`el-radio-group`),ae=g(`el-table-column`),Y=g(`el-table`);return t(),x(`div`,fe,[h(`div`,pe,[h(`div`,me,[h(`div`,he,[i[11]||=h(`span`,{class:`nav-header-title`},`导航`,-1),h(`div`,ge,[u(c,{link:``,type:`info`,onClick:i[0]||=e=>R.value=!0},{default:a(()=>[...i[9]||=[w(`帮助`,-1)]]),_:1}),u(c,{link:``,type:`primary`,loading:O.value,onClick:Z},{default:a(()=>[...i[10]||=[w(`刷新`,-1)]]),_:1},8,[`loading`])])]),h(`div`,_e,[h(`div`,{class:`tree-node-label`,onClick:i[1]||=e=>k.value=!k.value},[u(v,{class:`tree-caret`},{default:a(()=>[k.value?(t(),m(_,{key:1})):(t(),m(d,{key:0}))]),_:1}),i[12]||=h(`span`,null,`scripts`,-1),h(`span`,ve,`(`+r(C.value.length)+`)`,1)]),s(h(`div`,ye,[u(y,{modelValue:A.value,"onUpdate:modelValue":i[2]||=e=>A.value=e,clearable:``,size:`small`,placeholder:`搜索 script`,style:{"margin-bottom":`8px`}},null,8,[`modelValue`]),h(`div`,be,[u(c,{type:`primary`,size:`small`,style:{flex:`1`},onClick:We},{default:a(()=>[...i[13]||=[w(` 新增 script `,-1)]]),_:1})]),h(`div`,xe,[(t(!0),x(p,null,o(ce.value,n=>(t(),x(`div`,{key:n.id,class:e([`nav-item`,{active:M.value===n.id}]),onClick:e=>ue(n)},[h(`span`,{class:`nav-item-name`,title:n.name},r(n.name),9,Ce),n.task.status===`running`?(t(),x(`span`,we,`running`)):n.task.status===`stopping`?(t(),x(`span`,Te,`stopping`)):n.task.status===`error`?(t(),x(`span`,Ee,`error`)):l(``,!0)],10,Se))),128)),ce.value.length?l(``,!0):(t(),x(`div`,De,r(A.value.trim()?`无匹配 script`:`暂无 script，请点击「新增 script」`),1))])],512),[[ee,k.value]])])]),h(`div`,Oe,[K.value?(t(),x(p,{key:0},[h(`div`,ke,[h(`span`,{class:`current-query-name`,title:K.value.name},r(K.value.name),9,Ae),u(b,{type:oe.value,size:`small`},{default:a(()=>[w(r(q.value),1)]),_:1},8,[`type`]),u(S,{direction:`vertical`}),J.value?(t(),m(c,{key:1,size:`small`,type:`danger`,loading:F.value||q.value===`stopping`,onClick:Je},{default:a(()=>[w(r(q.value===`stopping`?`停止中...`:`停止`),1)]),_:1},8,[`loading`])):(t(),m(c,{key:0,size:`small`,type:`success`,loading:P.value,onClick:qe},{default:a(()=>[...i[14]||=[w(` 开始 `,-1)]]),_:1},8,[`loading`])),u(S,{direction:`vertical`}),u(c,{size:`small`,type:`primary`,plain:``,disabled:J.value,loading:I.value,onClick:Ge},{default:a(()=>[...i[15]||=[w(` 保存 `,-1)]]),_:1},8,[`disabled`,`loading`]),u(c,{size:`small`,plain:``,disabled:J.value||I.value,onClick:Ke},{default:a(()=>[...i[16]||=[w(` 格式化 `,-1)]]),_:1},8,[`disabled`]),u(c,{size:`small`,type:`danger`,plain:``,disabled:J.value,loading:L.value,onClick:Ye},{default:a(()=>[...i[17]||=[w(` 删除 `,-1)]]),_:1},8,[`disabled`,`loading`]),i[19]||=h(`div`,{style:{flex:`1`}},null,-1),u(c,{size:`small`,plain:``,onClick:i[3]||=e=>R.value=!0},{default:a(()=>[u(v,{style:{"margin-right":`4px`}},{default:a(()=>[u(ne)]),_:1}),i[18]||=w(` 帮助 `,-1)]),_:1})]),K.value.task.last_error?(t(),x(`div`,je,` 最近异常：`+r(K.value.task.last_error),1)):l(``,!0),h(`div`,{class:e([`lua-editor-wrap`,{"is-readonly":J.value}])},[J.value?(t(),x(`div`,Me,` 任务运行中，代码只读（请先点击「停止」后再编辑） `)):l(``,!0),u(te(re),{modelValue:N.value,"onUpdate:modelValue":i[4]||=e=>N.value=e,placeholder:`-- 在此编写 Lua 脚本，使用 while running() do ... sleep(5000) end 长期运行`,style:{height:`100%`,width:`100%`},autofocus:!1,disabled:J.value,"indent-with-tab":!0,"tab-size":2,extensions:le},null,8,[`modelValue`,`disabled`])],2),h(`div`,{class:e([`lua-output-panels`,{"has-expanded":z.value||B.value}])},[h(`div`,{class:e([`output-pane`,{"is-collapsed":!z.value}])},[h(`div`,{class:`output-header is-clickable`,onClick:Xe},[h(`span`,Ne,[u(v,{class:`pane-caret`},{default:a(()=>[z.value?(t(),m(T,{key:0})):(t(),m(E,{key:1}))]),_:1}),i[20]||=w(` print 输出 `,-1),h(`span`,Pe,` (`+r(se.value)+` / `+r(j.value)+` 行) `,1)]),h(`div`,{class:`output-actions`,onClick:i[5]||=f(()=>{},[`stop`])},[u(c,{link:``,size:`small`,onClick:Qe},{default:a(()=>[...i[21]||=[w(`清空`,-1)]]),_:1})])]),z.value?(t(),x(`div`,{key:0,ref_key:`printScrollRef`,ref:H,class:`print-body`},[V.value.length?(t(),x(`pre`,Ie,r(V.value.join(`
`)),1)):(t(),x(`div`,Fe,` 暂无 print 输出 `))],512)):l(``,!0)],2),h(`div`,{class:e([`output-pane`,{"is-collapsed":!B.value}])},[h(`div`,{class:`output-header is-clickable`,onClick:Ze},[h(`span`,Le,[u(v,{class:`pane-caret`},{default:a(()=>[B.value?(t(),m(T,{key:0})):(t(),m(E,{key:1}))]),_:1}),i[22]||=w(` report 输出 `,-1),h(`span`,Re,` (`+r(K.value.task.has_report||U.value?`有结果`:`无`)+`) `,1)]),h(`div`,{class:`output-actions`,onClick:i[7]||=f(()=>{},[`stop`])},[B.value&&$.value?(t(),m(ie,{key:0,modelValue:G.value,"onUpdate:modelValue":i[6]||=e=>G.value=e,size:`small`,style:{"margin-right":`8px`}},{default:a(()=>[u(D,{value:`table`},{default:a(()=>[...i[23]||=[w(`表格`,-1)]]),_:1}),u(D,{value:`json`},{default:a(()=>[...i[24]||=[w(`JSON`,-1)]]),_:1})]),_:1},8,[`modelValue`])):l(``,!0),u(c,{link:``,size:`small`,onClick:$e},{default:a(()=>[...i[25]||=[w(`清空`,-1)]]),_:1})])]),B.value?(t(),x(`div`,ze,[U.value?$.value&&G.value===`table`?(t(),m(Y,{key:1,data:$.value.rows,border:``,stripe:``,size:`small`,height:`100%`,style:{width:`100%`}},{default:a(()=>[(t(!0),x(p,null,o($.value.columns,e=>(t(),m(ae,{key:e,prop:e,label:e,"min-width":`120`,"show-overflow-tooltip":``},{default:a(({row:t})=>[h(`span`,null,r(nt(t[e])),1)]),_:2},1032,[`prop`,`label`]))),128))]),_:1},8,[`data`])):et.value?(t(),x(`div`,Ve,r(rt(W.value)),1)):(t(),x(`pre`,He,r(tt.value),1)):(t(),x(`div`,Be,` 暂无 report 输出（调用 report(val) 将覆盖展示在此处） `))])):l(``,!0)],2)],2)],64)):l(``,!0)])]),u(de,{modelValue:R.value,"onUpdate:modelValue":i[8]||=e=>R.value=e},null,8,[`modelValue`])])}}}),[[`__scopeId`,`data-v-674b6ab8`]]);export{We as default};