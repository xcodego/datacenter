import{A as e,B as t,E as n,F as r,L as i,O as a,P as o,T as s,U as c,V as l,_ as u,b as d,c as f,d as p,f as m,g as h,h as g,k as ee,l as te,m as _,o as v,s as ne,t as y,v as b,w as x,x as S,y as C}from"./index-DgMOarcO.js";import{F as re,M as ie,c as w,d as ae,i as T,n as oe,r as E,t as se}from"./dist-B4M1UxIx.js";function D(e){return RegExp(`^(?:`+e.join(`|`)+`)`,`i`)}function O(e){return RegExp(`^(?:`+e.join(`|`)+`)$`,`i`)}var k=O(`_G,_VERSION,assert,collectgarbage,dofile,error,getfenv,getmetatable,ipairs,load,loadfile,loadstring,module,next,pairs,pcall,print,rawequal,rawget,rawset,require,select,setfenv,setmetatable,tonumber,tostring,type,unpack,xpcall,coroutine.create,coroutine.resume,coroutine.running,coroutine.status,coroutine.wrap,coroutine.yield,debug.debug,debug.getfenv,debug.gethook,debug.getinfo,debug.getlocal,debug.getmetatable,debug.getregistry,debug.getupvalue,debug.setfenv,debug.sethook,debug.setlocal,debug.setmetatable,debug.setupvalue,debug.traceback,close,flush,lines,read,seek,setvbuf,write,io.close,io.flush,io.input,io.lines,io.open,io.output,io.popen,io.read,io.stderr,io.stdin,io.stdout,io.tmpfile,io.type,io.write,math.abs,math.acos,math.asin,math.atan,math.atan2,math.ceil,math.cos,math.cosh,math.deg,math.exp,math.floor,math.fmod,math.frexp,math.huge,math.ldexp,math.log,math.log10,math.max,math.min,math.modf,math.pi,math.pow,math.rad,math.random,math.randomseed,math.sin,math.sinh,math.sqrt,math.tan,math.tanh,os.clock,os.date,os.difftime,os.execute,os.exit,os.getenv,os.remove,os.rename,os.setlocale,os.time,os.tmpname,package.cpath,package.loaded,package.loaders,package.loadlib,package.path,package.preload,package.seeall,string.byte,string.char,string.dump,string.find,string.format,string.gmatch,string.gsub,string.len,string.lower,string.match,string.rep,string.reverse,string.sub,string.upper,table.concat,table.insert,table.maxn,table.remove,table.sort`.split(`,`)),A=O([`and`,`break`,`elseif`,`false`,`nil`,`not`,`or`,`return`,`true`,`function`,`end`,`if`,`then`,`else`,`do`,`while`,`repeat`,`until`,`for`,`in`,`local`]),j=O([`function`,`if`,`repeat`,`do`,`\\(`,`{`]),M=O([`end`,`until`,`\\)`,`}`]),N=D([`end`,`until`,`\\)`,`}`,`else`,`elseif`]);function P(e){for(var t=0;e.eat(`=`);)++t;return e.eat(`[`),t}function F(e,t){var n=e.next();return n==`-`&&e.eat(`-`)?e.eat(`[`)&&/[\[=]/.test(e.peek())?(t.cur=I(P(e),`comment`))(e,t):(e.skipToEnd(),`comment`):n==`"`||n==`'`?(t.cur=L(n))(e,t):n==`[`&&/[\[=]/.test(e.peek())?(t.cur=I(P(e),`string`))(e,t):/\d/.test(n)?(e.eatWhile(/[\w.%]/),`number`):/[\w_]/.test(n)?(e.eatWhile(/[\w\\\-_.]/),`variable`):null}function I(e,t){return function(n,r){for(var i=null,a;(a=n.next())!=null;)if(i==null)a==`]`&&(i=0);else if(a==`=`)++i;else if(a==`]`&&i==e){r.cur=F;break}else i=null;return t}}function L(e){return function(t,n){for(var r=!1,i;(i=t.next())!=null&&(i!=e||r);)r=!r&&i==`\\`;return r||(n.cur=F),`string`}}var ce={name:`lua`,startState:function(){return{basecol:0,indentDepth:0,cur:F}},token:function(e,t){if(e.eatSpace())return null;var n=t.cur(e,t),r=e.current();return n==`variable`&&(A.test(r)?n=`keyword`:k.test(r)&&(n=`builtin`)),n!=`comment`&&n!=`string`&&(j.test(r)?++t.indentDepth:M.test(r)&&--t.indentDepth),n},indent:function(e,t,n){var r=N.test(t);return e.basecol+n.unit*(e.indentDepth-+!!r)},languageData:{indentOnInput:/^\s*(?:end|until|else|\)|\})$/,commentTokens:{line:`--`,block:{open:`--[[`,close:`]]--`}}}};function R(e,t){if(e[t]!==`[`)return-1;let n=t+1;for(;n<e.length&&e[n]===`=`;)n++;return n<e.length&&e[n]===`[`?n-t-1:-1}function z(e,t,n){if(e[t]!==`]`)return!1;for(let r=0;r<n;r++)if(e[t+1+r]!==`=`)return!1;return e[t+1+n]===`]`}function le(e,t=`  `){let n=e.replace(/\r\n?/g,`
`).split(`
`),r=[],i=0,a=-1,o=!1;for(let e=0;e<n.length;e++){let s=n[e];if(a>=0){r.push(s.replace(/[ \t]+$/,``)),o=!1;for(let e=0;e<s.length;e++)if(z(s,e,a)){e+=a+1,a=-1;break}continue}let c=s.trim();if(c===``){!o&&r.length>0&&(r.push(``),o=!0);continue}o=!1;let l=[],u=0;for(;u<c.length;){let e=c[u];if(e===`-`&&c[u+1]===`-`){let e=R(c,u+2);if(e>=0){u+=4+e;let t=!1;for(;u<c.length;){if(z(c,u,e)){u+=e+2,t=!0;break}u++}if(!t){a=e;break}continue}break}if(e===`[`){let e=R(c,u);if(e>=0){u+=2+e;let t=!1;for(;u<c.length;){if(z(c,u,e)){u+=e+2,t=!0;break}u++}if(!t){a=e;break}continue}}if(e===`"`||e===`'`){let t=e;for(u++;u<c.length;)if(c[u]===`\\`)u+=2;else{if(c[u]===t){u++;break}u++}}else if(/[A-Za-z_]/.test(e)){let e=u+1;for(;e<c.length&&/[A-Za-z0-9_]/.test(c[e]);)e++;let t=u>0?c[u-1]:``;t!==`.`&&t!==`:`&&l.push({kind:`word`,value:c.slice(u,e)}),u=e}else(e===`{`||e===`}`||e===`(`||e===`)`)&&l.push({kind:`punct`,value:e}),u++}let d=0;for(let e of l)if(e.kind===`word`&&(e.value===`end`||e.value===`until`||e.value===`else`||e.value===`elseif`)||e.kind===`punct`&&(e.value===`}`||e.value===`)`))d++;else break;let f=Math.max(0,i-d);r.push(t.repeat(f)+B(c));let p=0;for(let e=0;e<l.length;e++){let t=l[e];t.kind===`word`?t.value===`function`||t.value===`then`||t.value===`do`||t.value===`repeat`?p++:(t.value===`end`||t.value===`until`||t.value===`elseif`)&&p--:t.value===`{`||t.value===`(`?p++:(t.value===`}`||t.value===`)`)&&p--}i=Math.max(0,i+p)}for(;r.length>0&&r[r.length-1]===``;)r.pop();return r.join(`
`)}function B(e){let t=``,n=0,r=!1,i=()=>{t&&!t.endsWith(` `)&&!t.endsWith(`(`)&&!t.endsWith(`[`)&&(t+=` `)};for(;n<e.length;){let a=e[n];if(a===` `||a===`	`)r=!0,n++;else{if(a===`-`&&e[n+1]===`-`){r&&i(),r=!1;let a=R(e,n+2);if(a>=0){let r=n+4+a;for(;r<e.length;){if(z(e,r,a)){r+=a+2;break}r++}t+=e.slice(n,r),n=r;continue}t+=e.slice(n).replace(/[ \t]+$/,``);break}if(a===`[`){let a=R(e,n);if(a>=0){r&&i(),r=!1;let o=n+2+a;for(;o<e.length;){if(z(e,o,a)){o+=a+2;break}o++}t+=e.slice(n,o),n=o;continue}}if(a===`"`||a===`'`){r&&i(),r=!1;let o=a,s=n+1;for(;s<e.length;)if(e[s]===`\\`)s+=2;else{if(e[s]===o){s++;break}s++}t+=e.slice(n,s),n=s}else a===`,`||a===`;`?(t=t.replace(/[ \t]+$/,``)+a,r=!0,n++):a===`)`||a===`]`?(t=t.replace(/[ \t]+$/,``)+a,r=!1,n++):a===`(`||a===`[`?(r&&i(),r=!1,t+=a,n++):(r&&=(i(),!1),t+=a,n++)}}return t.replace(/[ \t]+$/,``)}var V={engine:[w(`list()`,{label:`list`,type:`function`,detail:`() -> table`,info:`列出所有已注册的数据引擎`}),w('browse("${1:name}", { ${2} })',{label:`browse`,type:`function`,detail:`(name, path?) -> table`,info:`浏览数据源结构（库/表/索引/主题等）`}),w('query("${1:name}", ${2:"SELECT 1"})',{label:`query`,type:`function`,detail:`(name, req) -> table`,info:`向数据引擎发起查询（SQL 字符串或参数 table）`}),w('mutate("${1:name}", ${2:{ op = "" }})',{label:`mutate`,type:`function`,detail:`(name, req) -> table`,info:`向数据引擎执行写入/更新/删除/管理操作`}),w('stream("${1:name}", "${2:SELECT * FROM tbl}", { cursor = "${3:id}", batch = 2000 }, function(row, idx)\n  ${4}\nend)',{label:`stream`,type:`function`,detail:`(name, sql, opts, fn) -> number`,info:`按游标分批流式读取 SQL 大表；回调返回 false 可提前终止`})],timer:[w(`after(\${1:3000}, function()
  \${2}
end)`,{label:`after`,type:`function`,detail:`(ms, fn) -> boolean`,info:`延迟 ms 毫秒后执行一次 fn()；停止时取消并返回 false`}),w("every(${1:5000}, function(tick)\n  ${2}\nend, ${3:true})",{label:`every`,type:`function`,detail:`(ms, fn, immediate?) -> number`,info:`每隔 ms 毫秒执行 fn(tick)；回调返回 false 或停止时退出`}),w(`cron("\${1:*/10 * * * * *}", function(tick)
  \${2}
end)`,{label:`cron`,type:`function`,detail:`(expr, fn) -> number`,info:`按 5 位或 6 位 Cron 表达式定时触发 fn(tick)`})],json:[w("encode(${1:val})",{label:`encode`,type:`function`,detail:`(val) -> string`,info:`将 Lua 值编码为 JSON 字符串`}),w("decode(${1:str})",{label:`decode`,type:`function`,detail:`(str) -> any`,info:`将 JSON 字符串解码为 Lua table/值`})],os:[{label:`time`,type:`function`,detail:`(table?) -> number`,info:`返回当前 Unix 时间戳（秒）`},{label:`clock`,type:`function`,detail:`() -> number`,info:`返回 CPU 时间（秒）`},w('date("${1:%Y-%m-%d %H:%M:%S}")',{label:`date`,type:`function`,detail:`(fmt?, time?) -> string|table`,info:`格式化时间`}),{label:`difftime`,type:`function`,detail:`(t2, t1) -> number`,info:`计算两个时间戳差值（秒）`}],string:[{label:`format`,type:`function`,detail:`(fmt, ...)`},{label:`sub`,type:`function`,detail:`(s, i, j?)`},{label:`find`,type:`function`,detail:`(s, pattern, init?, plain?)`},{label:`match`,type:`function`,detail:`(s, pattern, init?)`},{label:`gmatch`,type:`function`,detail:`(s, pattern)`},{label:`gsub`,type:`function`,detail:`(s, pattern, repl, n?)`},{label:`len`,type:`function`,detail:`(s)`},{label:`lower`,type:`function`,detail:`(s)`},{label:`upper`,type:`function`,detail:`(s)`},{label:`rep`,type:`function`,detail:`(s, n)`},{label:`byte`,type:`function`,detail:`(s, i?, j?)`},{label:`char`,type:`function`,detail:`(...)`}],table:[{label:`insert`,type:`function`,detail:`(list, pos?, value)`},{label:`remove`,type:`function`,detail:`(list, pos?)`},{label:`concat`,type:`function`,detail:`(list, sep?, i?, j?)`},{label:`sort`,type:`function`,detail:`(list, comp?)`},{label:`maxn`,type:`function`,detail:`(tbl)`}],math:[{label:`abs`,type:`function`,detail:`(x)`},{label:`floor`,type:`function`,detail:`(x)`},{label:`ceil`,type:`function`,detail:`(x)`},{label:`max`,type:`function`,detail:`(x, ...)`},{label:`min`,type:`function`,detail:`(x, ...)`},{label:`random`,type:`function`,detail:`(m?, n?)`},{label:`sqrt`,type:`function`,detail:`(x)`},{label:`pow`,type:`function`,detail:`(x, y)`},{label:`huge`,type:`constant`,detail:`number`}]},H=[w(`function loop()
  \${1}
  sleep(\${2:5000})
end`,{label:`loop`,type:`function`,detail:`任务主循环`,info:`可选全局函数：定义后由引擎持续循环调用，返回 false 或点击停止退出`,boost:10}),w("print(${1})",{label:`print`,type:`function`,detail:`(...)`,info:`输出日志到 print 面板（table 自动转为单行 JSON）`,boost:8}),w("report(${1})",{label:`report`,type:`function`,detail:`(val)`,info:`覆盖式结构化结果输出到 report 面板`,boost:8}),w("sleep(${1:1000})",{label:`sleep`,type:`function`,detail:`(ms)`,info:`休眠指定毫秒数；点击停止时立即唤醒正常返回`,boost:8}),{label:`engine`,type:`namespace`,detail:`内置模块`,info:`数据引擎读写模块 (list/browse/query/mutate/stream)`,boost:7},{label:`timer`,type:`namespace`,detail:`内置模块`,info:`定时器模块 (after/every/cron)`,boost:7},{label:`json`,type:`namespace`,detail:`内置模块`,info:`JSON 编解码模块 (encode/decode)`,boost:7},{label:`os`,type:`namespace`,detail:`安全时间库`,info:`os.time / os.clock / os.date / os.difftime`},{label:`string`,type:`namespace`,detail:`标准库`},{label:`table`,type:`namespace`,detail:`标准库`},{label:`math`,type:`namespace`,detail:`标准库`},{label:`coroutine`,type:`namespace`,detail:`标准库`},{label:`ipairs`,type:`function`,detail:`(t)`},{label:`pairs`,type:`function`,detail:`(t)`},{label:`next`,type:`function`,detail:`(table, index?)`},{label:`tonumber`,type:`function`,detail:`(e, base?)`},{label:`tostring`,type:`function`,detail:`(e)`},{label:`type`,type:`function`,detail:`(v)`},{label:`pcall`,type:`function`,detail:`(f, ...)`},{label:`xpcall`,type:`function`,detail:`(f, err)`},{label:`error`,type:`function`,detail:`(message, level?)`},{label:`assert`,type:`function`,detail:`(v, message?)`},{label:`select`,type:`function`,detail:`(index, ...)`},{label:`unpack`,type:`function`,detail:`(list, i?, j?)`},{label:`setmetatable`,type:`function`,detail:`(table, metatable)`},{label:`getmetatable`,type:`function`,detail:`(object)`},...[`local`,`function`,`return`,`if`,`then`,`elseif`,`else`,`end`,`for`,`in`,`do`,`while`,`repeat`,`until`,`break`,`and`,`or`,`not`,`true`,`false`,`nil`].map(e=>({label:e,type:`keyword`}))];function U(e){let t=e.matchBefore(/\b([a-zA-Z_]\w*)\.(\w*)$/);if(t){let e=t.text.indexOf(`.`),n=V[t.text.slice(0,e)];return n?{from:t.from+e+1,options:n,validFor:/^\w*$/}:null}let n=e.matchBefore(/\b[a-zA-Z_]\w*$/);return!n&&!e.explicit?null:{from:n?n.from:e.pos,options:H,validFor:/^\w*$/}}var ue=T({override:[U],activateOnTyping:!0}),W={class:`help-layout`},G={class:`help-nav`},de=[`onClick`],fe={class:`help-body`},K={key:0,class:`help-section`},pe={key:1,class:`help-section`},q={key:2,class:`help-section`},J={key:3,class:`help-section`},Y={key:4,class:`help-section`},me={key:5,class:`help-section`},he={key:6,class:`help-section`},X={key:7,class:`help-section`},ge={key:8,class:`help-section`},_e={key:9,class:`help-section`},ve={key:10,class:`help-section`},ye=v(S({__name:`LuaHelpDrawer`,props:{modelValue:{type:Boolean}},emits:[`update:modelValue`],setup(t,{emit:n}){let r=n,s=i(`io`),d=[{id:`io`,title:`输出与流程控制`},{id:`timer`,title:`定时器 (timer)`},{id:`json`,title:`高效 JSON 模块`},{id:`engine_api`,title:`Engine 通用 API`},{id:`sql`,title:`SQL 引擎 CRUD`},{id:`redis`,title:`Redis CRUD`},{id:`mongo`,title:`MongoDB CRUD`},{id:`es`,title:`Elasticsearch CRUD`},{id:`kafka`,title:`Kafka 读写与管理`},{id:`rabbitmq`,title:`RabbitMQ 读写与管理`},{id:`s3`,title:`S3 对象存储 CRUD`}];return(n,i)=>{let f=e(`el-drawer`);return a(),h(f,{"model-value":t.modelValue,title:`LUA 脚本帮助文档`,size:`960px`,"onUpdate:modelValue":i[0]||=e=>r(`update:modelValue`,e)},{default:o(()=>[g(`div`,W,[g(`aside`,G,[(a(),b(m,null,ee(d,e=>g(`div`,{key:e.id,class:l([`help-nav-item`,{active:s.value===e.id}]),onClick:t=>s.value=e.id},c(e.title),11,de)),64))]),g(`div`,fe,[s.value===`io`?(a(),b(`div`,K,[...i[1]||=[g(`h3`,null,`输出与流程控制`,-1),g(`p`,{class:`help-desc`},[C(` 脚本运行在独立的 `),g(`strong`,null,`Lua 5.1`),C(`（`),g(`code`,null,`gopher-lua`),C(`）沙箱中，每次执行拥有全新状态，互不干扰。 `)],-1),g(`h4`,null,`可用标准库与沙箱限制`,-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`类别`),g(`th`,null,`内容`),g(`th`,null,`说明`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,`已开放`),g(`td`,null,[g(`code`,null,`base`),C(`、`),g(`code`,null,`table`),C(`、`),g(`code`,null,`string`),C(`、`),g(`code`,null,`math`),C(`、`),g(`code`,null,`coroutine`)]),g(`td`,null,[C(`完整 Lua 5.1 标准库（已移除 `),g(`code`,null,`dofile`),C(` / `),g(`code`,null,`loadfile`),C(`）`)])]),g(`tr`,null,[g(`td`,null,`安全 os`),g(`td`,null,[g(`code`,null,`os.time`),C(`、`),g(`code`,null,`os.clock`),C(`、`),g(`code`,null,`os.date`),C(`、`),g(`code`,null,`os.difftime`)]),g(`td`,null,[C(`仅保留时间函数，禁止 `),g(`code`,null,`os.execute`),C(` / `),g(`code`,null,`os.remove`),C(` / `),g(`code`,null,`os.getenv`)])]),g(`tr`,null,[g(`td`,null,`已禁用`),g(`td`,null,[g(`code`,null,`io`),C(`、`),g(`code`,null,`package`),C(`、`),g(`code`,null,`debug`)]),g(`td`,null,`禁止读写本地文件、加载外部模块与调试注入`)]),g(`tr`,null,[g(`td`,null,`循环与停止`),g(`td`,null,[C(`可选 `),g(`code`,null,`function loop()`),C(` + `),g(`code`,null,`sleep(ms)`)]),g(`td`,null,[C(`定义全局 `),g(`code`,null,`function loop()`),C(` 后由引擎自动循环调用；点击「停止」立即唤醒 `),g(`code`,null,`sleep`),C(`，本轮 `),g(`code`,null,`loop()`),C(` 结束后优雅退出；超过 `),g(`code`,null,`lua_stop_timeout_sec`),C(`（默认 10 秒）未退出则强制中断`)])])])],-1),g(`h4`,null,`长期运行与编辑限制`,-1),g(`p`,null,`每个 Lua script 都是服务端长期运行的后台任务，关闭或刷新页面不会中断任务，服务重启后也会自动恢复之前运行中的任务。`,-1),g(`ul`,null,[g(`li`,null,[g(`strong`,null,`运行中只读`),C(`：任务处于 `),g(`code`,null,`running`),C(` 或 `),g(`code`,null,`stopping`),C(` 状态时，编辑器只读且后端禁止修改脚本代码；需先点击「停止」，停止后方可编辑保存（支持 `),g(`code`,null,`⌘/Ctrl+S`),C(`）。`)]),g(`li`,null,[g(`strong`,null,`print / report 折叠面板`),C(`：默认收起，输出均持久化保存在服务端（`),g(`code`,null,`print`),C(` 最多保留最新 `),g(`strong`,null,`10,000 行`),C(`，超出自动删除最早记录）。仅在展开面板时拉取历史并实时推送，均支持手动清空。`)])],-1),g(`h4`,null,`执行模型：顶层初始化 + 可选 function loop()`,-1),g(`p`,null,[C(`引擎内置了任务主循环，脚本无需手写 `),g(`code`,null,`while`),C(` 循环，支持两种写法：`)],-1),g(`ul`,null,[g(`li`,null,[g(`strong`,null,[C(`一次性脚本（不定义 `),g(`code`,null,`loop`),C(`）`)]),C(`：直接编写顶层代码，启动后顺序执行一次，执行完毕任务自动变为 `),g(`code`,null,`stopped`),C(`。`)]),g(`li`,null,[g(`strong`,null,[C(`长期运行任务（定义全局 `),g(`code`,null,`function loop()`),C(`）`)]),C(`：顶层代码在启动时只执行一次（适合初始化变量、配置和工具函数）；随后引擎会持续循环调用 `),g(`code`,null,`loop()`),C(`，直到点击「停止」或 `),g(`code`,null,`loop()`),C(` 显式 `),g(`code`,null,`return false`),C(` 主动结束任务。`)]),g(`li`,null,[g(`strong`,null,[g(`code`,null,`sleep(ms)`),C(` 与优雅停止`)]),C(`：在 `),g(`code`,null,`loop()`),C(` 中调用 `),g(`code`,null,`sleep(ms)`),C(` 控制轮询间隔；点击「停止」时正在等待的 `),g(`code`,null,`sleep(ms)`),C(` 会立刻正常返回（不抛错），当前这一轮 `),g(`code`,null,`loop()`),C(` 结束后引擎自动退出循环。若超过停止超时时间（默认 10 秒）仍未退出，服务端将强制中止 VM。`)]),g(`li`,null,[g(`strong`,null,[C(`与 `),g(`code`,null,`timer`),C(` 的区别`)]),C(`：简单轮询/消息消费推荐用 `),g(`code`,null,`function loop()`),C(` + `),g(`code`,null,`sleep(ms)`),C(`；固定间隔或 Cron 定时任务可直接把 `),g(`code`,null,`timer.every`),C(` / `),g(`code`,null,`timer.cron`),C(` 写在顶层，无需再定义 `),g(`code`,null,`loop()`),C(`。`)])],-1),g(`pre`,{class:`help-code`},`-- 顶层初始化（启动时只执行一次）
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
end`,-1),g(`h4`,null,`timer 定时器模块`,-1),g(`p`,null,[C(`内置 `),g(`code`,null,`timer`),C(` 模块支持延迟执行、固定间隔循环以及 Cron 定时任务，所有定时器都会自动响应点击「停止」并优雅退出，回调返回 `),g(`code`,null,`false`),C(` 也可主动结束。`)],-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`函数`),g(`th`,null,`参数`),g(`th`,null,`说明`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`timer.after(ms, fn)`)]),g(`td`,null,`毫秒数、回调函数`),g(`td`,null,[C(`延迟 `),g(`code`,null,`ms`),C(` 毫秒后执行一次 `),g(`code`,null,`fn()`),C(`；若等待期间任务停止则取消执行并返回 `),g(`code`,null,`false`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`timer.every(ms, fn [, immediate])`)]),g(`td`,null,`间隔毫秒、回调、是否立即执行`),g(`td`,null,[C(`每隔 `),g(`code`,null,`ms`),C(` 毫秒执行一次 `),g(`code`,null,`fn(tick)`),C(`（`),g(`code`,null,`tick`),C(` 从 1 递增）；`),g(`code`,null,`immediate=true`),C(` 时先立刻执行一次；回调返回 `),g(`code`,null,`false`),C(` 或停止任务时退出`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`timer.cron(expr, fn)`)]),g(`td`,null,`5 位或 6 位 Cron 表达式、回调`),g(`td`,null,[C(`按本地时间定时触发 `),g(`code`,null,`fn(tick)`),C(`：5 位为 `),g(`code`,null,`分 时 日 月 周`),C(`，6 位为 `),g(`code`,null,`秒 分 时 日 月 周`),C(`，支持 `),g(`code`,null,`*`),C(`、`),g(`code`,null,`*/n`),C(`、`),g(`code`,null,`a-b`),C(`、`),g(`code`,null,`a,b`)])])])],-1),g(`pre`,{class:`help-code`},`-- 1. 延迟 3 秒执行一次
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
end)`,-1),g(`h4`,null,`print(...)`,-1),g(`p`,null,[C(`标准输出。将所有参数用制表符 `),g(`code`,null,`\\t`),C(` 拼接为一行，保存在服务端（最多保留最新 10,000 行），展开 `),g(`code`,null,`print 输出`),C(` 面板时实时追加显示。其中 `),g(`strong`,null,`table 会自动转为单行 JSON`),C(`（不输出内存地址），循环引用与函数分别显示为 `),g(`code`,null,`"<循环引用>"`),C(`、`),g(`code`,null,`"<function>"`),C(`。`)],-1),g(`pre`,{class:`help-code`},`print("任务开始", os.date("%Y-%m-%d %H:%M:%S"))
print("count =", 42, "ok =", true, "empty =", nil)
-- table 直接打印即为 JSON
print("row:", { a = 1, b = { 2, 3 } })   -- row:	{"a":1,"b":[2,3]}`,-1),g(`h4`,null,`report(val)`,-1),g(`p`,null,[C(`结构化结果输出。实时推送到下方`),g(`strong`,null,`右侧`),C(`面板，`),g(`strong`,null,`多次调用会覆盖`),C(`上一次内容。`)],-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`传入数据类型`),g(`th`,null,`右侧渲染方式`),g(`th`,null,`说明`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`{ columns = {...}, rows = { {...} } }`)]),g(`td`,null,[g(`code`,null,`el-table`),C(` 表格（可切 JSON）`)]),g(`td`,null,[C(`直接兼容 SQL 引擎 `),g(`code`,null,`engine.query`),C(` 返回值`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`{ docs = { {...}, ... } }`)]),g(`td`,null,[g(`code`,null,`el-table`),C(` 表格（可切 JSON）`)]),g(`td`,null,[C(`直接兼容 MongoDB / ES `),g(`code`,null,`engine.query`),C(` 返回值`)])]),g(`tr`,null,[g(`td`,null,[C(`对象数组 `),g(`code`,null,`{ {k=v}, {k=v} }`)]),g(`td`,null,[g(`code`,null,`el-table`),C(` 表格（可切 JSON）`)]),g(`td`,null,`自动汇总所有对象键作为表头列`)]),g(`tr`,null,[g(`td`,null,`普通 table / 嵌套数组`),g(`td`,null,`格式化 JSON`),g(`td`,null,`缩进 2 空格高亮展示`)]),g(`tr`,null,[g(`td`,null,[C(`字符串 / 数字 / 布尔 / `),g(`code`,null,`nil`)]),g(`td`,null,`标量文本`),g(`td`,null,`直接展示值本身`)])])],-1),g(`pre`,{class:`help-code`},`-- 进度覆盖更新
report({ stage = "fetching", progress = "50%" })
sleep(500)
-- 最终输出结构化表格
report({
  { id = 1, name = "Alice", score = 98, active = true },
  { id = 2, name = "Bob",   score = 87, active = false },
})`,-1),g(`h4`,null,`sleep(ms) 与错误捕获（pcall）`,-1),g(`p`,null,[g(`code`,null,`sleep(ms)`),C(` 休眠指定毫秒数并响应取消；引擎调用或 JSON 解析失败时会抛出 Lua 错误，可用 `),g(`code`,null,`pcall`),C(` 捕获避免中断整个脚本。`)],-1),g(`pre`,{class:`help-code`},`for i = 1, 5 do
  local ok, res = pcall(engine.query, "mysql", "SELECT NOW() AS ts")
  if ok then
    print("第", i, "次成功:", res.rows[1][1])
    report(res)
  else
    print("第", i, "次失败:", res)
  end
  sleep(1000)
end`,-1)]])):s.value===`timer`?(a(),b(`div`,pe,[...i[2]||=[g(`h3`,null,`定时器模块（timer）`,-1),g(`p`,{class:`help-desc`},[C(` 内置 `),g(`code`,null,`timer`),C(` 模块用于编写周期巡检、延迟触发和 Cron 定时任务。所有定时器都会自动响应点击「停止」并优雅退出，直接写在顶层即可，无需定义 `),g(`code`,null,`function loop()`),C(`。 `)],-1),g(`h4`,null,`API 速查`,-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`函数`),g(`th`,null,`参数`),g(`th`,null,`返回值与退出条件`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`timer.after(ms, fn)`)]),g(`td`,null,[g(`code`,null,`ms`),C(`: 延迟毫秒数；`),g(`code`,null,`fn()`),C(`: 回调函数`)]),g(`td`,null,[C(`等待 `),g(`code`,null,`ms`),C(` 后执行一次并返回 `),g(`code`,null,`true`),C(`；等待期间点击「停止」则取消执行并返回 `),g(`code`,null,`false`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`timer.every(ms, fn [, immediate])`)]),g(`td`,null,[g(`code`,null,`ms`),C(`: 间隔毫秒（> 0）；`),g(`code`,null,`fn(tick)`),C(`: 回调；`),g(`code`,null,`immediate`),C(`: 是否先立即执行（默认 `),g(`code`,null,`false`),C(`）`)]),g(`td`,null,[C(`每轮传入递增序号 `),g(`code`,null,`tick`),C(`（从 1 开始）；回调返回 `),g(`code`,null,`false`),C(` 或点击「停止」时退出并返回总执行次数`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`timer.cron(expr, fn)`)]),g(`td`,null,[g(`code`,null,`expr`),C(`: 5 位或 6 位 Cron 表达式；`),g(`code`,null,`fn(tick)`),C(`: 回调`)]),g(`td`,null,[C(`按服务器本地时间定时触发；回调返回 `),g(`code`,null,`false`),C(` 或点击「停止」时退出并返回总执行次数`)])])])],-1),g(`h4`,null,`Cron 表达式格式`,-1),g(`p`,null,[C(`支持 `),g(`strong`,null,`5 位`),C(`（`),g(`code`,null,`分 时 日 月 周`),C(`，默认第 0 秒触发）与 `),g(`strong`,null,`6 位`),C(`（`),g(`code`,null,`秒 分 时 日 月 周`),C(`），字段支持 `),g(`code`,null,`*`),C(`、`),g(`code`,null,`*/n`),C(`、`),g(`code`,null,`a-b`),C(`、`),g(`code`,null,`a-b/n`),C(`、`),g(`code`,null,`a,b,c`),C(`（周 `),g(`code`,null,`0`),C(` 和 `),g(`code`,null,`7`),C(` 均代表周日）。`)],-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`表达式`),g(`th`,null,`位数`),g(`th`,null,`触发时机`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`*/10 * * * * *`)]),g(`td`,null,`6 位`),g(`td`,null,`每 10 秒触发一次（0, 10, 20, 30, 40, 50 秒）`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`0 */5 * * * *`)]),g(`td`,null,`6 位`),g(`td`,null,`每 5 分钟的第 0 秒触发`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`* * * * *`)]),g(`td`,null,`5 位`),g(`td`,null,`每分钟第 0 秒触发`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`*/5 * * * *`)]),g(`td`,null,`5 位`),g(`td`,null,`每 5 分钟触发一次`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`0 9 * * 1-5`)]),g(`td`,null,`5 位`),g(`td`,null,`每周一至周五 09:00 触发`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`30 2 1 * *`)]),g(`td`,null,`5 位`),g(`td`,null,`每月 1 日 02:30 触发`)])])],-1),g(`h4`,null,`完整示例：延迟 + 周期巡检`,-1),g(`pre`,{class:`help-code`},`-- 启动后先延迟 2 秒再进入周期巡检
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

print("巡检结束，共执行", total, "次")`,-1),g(`h4`,null,`完整示例：Cron 定时汇总`,-1),g(`pre`,{class:`help-code`},`-- 每分钟第 0 秒统计一次订单量
timer.cron("* * * * *", function(tick)
  local ok, res = pcall(engine.query, "mysql", "SELECT COUNT(*) AS cnt FROM orders")
  if ok then
    local cnt = res.rows[1][1]
    print(os.date("%Y-%m-%d %H:%M:%S"), "订单总数:", cnt)
    report({ tick = tick, orders = cnt, time = os.date("%H:%M:%S") })
  else
    print("查询失败:", res)
  end
end)`,-1),g(`h4`,null,`注意事项`,-1),g(`ul`,null,[g(`li`,null,[g(`code`,null,`timer.every`),C(` 和 `),g(`code`,null,`timer.cron`),C(` 会阻塞当前脚本直到退出，因此不要在同一脚本里并发调用两个无限循环定时器；建议每个定时任务单独建一个 script。`)]),g(`li`,null,[C(`如果回调函数内部抛出未捕获异常，会中止定时器并将任务状态置为 `),g(`code`,null,`error`),C(`；建议用 `),g(`code`,null,`pcall`),C(` 包裹外部引擎调用。`)])],-1)]])):s.value===`json`?(a(),b(`div`,q,[...i[3]||=[g(`h3`,null,`高效 JSON 模块（json）`,-1),g(`p`,{class:`help-desc`},[C(`底层使用 Go 高性能库 `),g(`code`,null,`github.com/goccy/go-json`),C(`，直接与 Lua 值互转。`)],-1),g(`h4`,null,`类型映射规则`,-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`Lua 类型`),g(`th`,null,`JSON 类型`),g(`th`,null,`注意事项`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`nil`)]),g(`td`,null,[g(`code`,null,`null`)]),g(`td`,null,[C(`table 中值为 `),g(`code`,null,`nil`),C(` 的键在 Lua 中等同不存在，不会输出`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`boolean`)]),g(`td`,null,[g(`code`,null,`true`),C(` / `),g(`code`,null,`false`)]),g(`td`,null,`一对一映射`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`number`)]),g(`td`,null,`整数 / 浮点数`),g(`td`,null,[C(`整数值自动输出为整数（无多余 `),g(`code`,null,`.0`),C(`）`)])]),g(`tr`,null,[g(`td`,null,[C(`连续 `),g(`code`,null,`1..n`),C(` 整数键 table`)]),g(`td`,null,[C(`JSON 数组 `),g(`code`,null,`[...]`)]),g(`td`,null,`若混有字符串键或索引不连续，会转为 JSON 对象`)]),g(`tr`,null,[g(`td`,null,[C(`空 table `),g(`code`,null,`{}`)]),g(`td`,null,[C(`JSON 对象 `),g(`code`,null,`{}`)]),g(`td`,null,[C(`Lua 无法区分空数组与空对象，默认编码为 `),g(`code`,null,`{}`)])])])],-1),g(`h4`,null,`json.encode(val)`,-1),g(`pre`,{class:`help-code`},`local raw = json.encode({
  user = "alice",
  age = 28,
  roles = { "admin", "ops" },
  meta = { region = "cn-east" },
})
print(raw)`,-1),g(`h4`,null,`json.decode(str)`,-1),g(`pre`,{class:`help-code`},`local ok, data = pcall(json.decode, '{"code":0,"items":[{"id":1},{"id":2}]}')
if not ok then
  print("JSON 格式错误:", data)
  return
end
print("item count:", #data.items)
report(data.items)`,-1)]])):s.value===`engine_api`?(a(),b(`div`,J,[...i[4]||=[g(`h3`,null,`Engine 通用 API（engine）`,-1),g(`p`,{class:`help-desc`},[C(` 全局 `),g(`code`,null,`engine`),C(` 模块直接复用后端 `),g(`code`,null,`engine.Registry`),C(`，支持读写本系统 `),g(`code`,null,`config.yaml`),C(` 中配置的所有数据源。 调用失败时抛出 Lua 错误，可用 `),g(`code`,null,`pcall`),C(` 捕获。 `)],-1),g(`h4`,null,`函数签名`,-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`函数`),g(`th`,null,`参数`),g(`th`,null,`返回值`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`engine.list()`)]),g(`td`,null,`无`),g(`td`,null,[g(`code`,null,`{ { name=..., type=... }, ... }`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`engine.browse(name, path)`)]),g(`td`,null,[g(`code`,null,`name`),C(`: 引擎名；`),g(`code`,null,`path`),C(`: `),g(`code`,null,`BrowsePath`),C(` table（可省）`)]),g(`td`,null,[g(`code`,null,`{ nodes = { { id, name, kind, leaf, meta }, ... } }`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`engine.query(name, req)`)]),g(`td`,null,[g(`code`,null,`name`),C(`: 引擎名；`),g(`code`,null,`req`),C(`: SQL 字符串或 `),g(`code`,null,`QueryRequest`),C(` table`)]),g(`td`,null,[g(`code`,null,`{ columns, rows, docs, raw, limit, offset, has_more, message }`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`engine.mutate(name, req)`)]),g(`td`,null,[g(`code`,null,`name`),C(`: 引擎名；`),g(`code`,null,`req`),C(`: SQL 字符串或 `),g(`code`,null,`MutateRequest`),C(` table`)]),g(`td`,null,[g(`code`,null,`{ affected, message, raw }`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`engine.kafka_writer(name [, opts])`)]),g(`td`,null,[g(`code`,null,`name`),C(`: kafka 引擎名；`),g(`code`,null,`opts`),C(` 可选 `),g(`code`,null,`batch_size`),C(`/`),g(`code`,null,`batch_ms`),C(`/`),g(`code`,null,`batch_bytes`),C(`/`),g(`code`,null,`reconnect_ms`),C(`（默认 5000 / 1000 / 10MiB / 1000）`)]),g(`td`,null,[C(`脚本级 Writer；失败固定间隔重连；`),g(`code`,null,`close`),C(` 只 flush 一次`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`engine.rabbit_writer(name [, opts])`)]),g(`td`,null,[g(`code`,null,`name`),C(`: rabbitmq 引擎名；`),g(`code`,null,`opts`),C(` 可选 `),g(`code`,null,`batch_size`),C(`/`),g(`code`,null,`batch_ms`),C(`/`),g(`code`,null,`reconnect_ms`),C(`/`),g(`code`,null,`vhost`),C(`（默认 5000 / 1000 / 1000 / 引擎 vhost）`)]),g(`td`,null,`脚本级 Writer；本地攒批 + Confirm + 断线重连；脚本结束自动 flush`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`engine.stream(name, sql, opts, fn)`)]),g(`td`,null,[g(`code`,null,`name`),C(`: SQL 引擎名；`),g(`code`,null,`sql`),C(`: SELECT 语句；`),g(`code`,null,`opts`),C(`: `),g(`code`,null,`{ cursor = "id", batch = 2000 }`),C(`（`),g(`code`,null,`cursor`),C(` 必填）；`),g(`code`,null,`fn(row, idx)`),C(`: 逐行回调，放在最后`)]),g(`td`,null,[C(`已读取总行数（`),g(`code`,null,`number`),C(`），回调返回 `),g(`code`,null,`false`),C(` 可提前停止`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`engine.consume(name, opts, fn)`)]),g(`td`,null,[g(`code`,null,`name`),C(`: `),g(`strong`,null,`kafka`),C(` 或 `),g(`strong`,null,`rabbitmq`),C(` 引擎名；`),g(`code`,null,`opts`),C(` 按引擎分表（见下方）；`),g(`code`,null,`fn(msg, idx)`),C(`: 逐条回调（自带常驻循环，勿再写 `),g(`code`,null,`loop`),C(`）`)]),g(`td`,null,[C(`已 Commit/ACK 成功条数；回调 `),g(`code`,null,`true`),C(` 确认，`),g(`code`,null,`false`),C(` 则 `),g(`code`,null,`retry_ms`),C(` 后重试本条`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`engine.consume_batch(name, opts, fn)`)]),g(`td`,null,[g(`code`,null,`name`),C(`: kafka / rabbitmq；`),g(`code`,null,`opts`),C(` 含 `),g(`code`,null,`batch_max`),C(`/`),g(`code`,null,`batch_ms`),C(` 等（见下方）；`),g(`code`,null,`fn(msgs, batch_idx)`),C(`: 整批回调`)]),g(`td`,null,[C(`已确认`),g(`strong`,null,`消息`),C(`条数；`),g(`code`,null,`true`),C(` 整批提交/ACK，`),g(`code`,null,`false`),C(` 整批重试；多 `),g(`code`,null,`readers`),C(` 各攒各的`)])])])],-1),g(`h4`,null,`QueryRequest 字段速查（engine.query）`,-1),g(`p`,null,[C(`支持简写 `),g(`code`,null,`engine.query(name, sqlStr)`),C(`，等价于 `),g(`code`,null,`{ sql = sqlStr }`),C(`；各引擎只读取自己关心的字段，其余忽略。`)],-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`字段`),g(`th`,null,`适用引擎`),g(`th`,null,`含义`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`limit`)]),g(`td`,null,`通用`),g(`td`,null,`最多返回行数/文档数，默认 100，最大 1000`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`offset`)]),g(`td`,null,`通用`),g(`td`,null,`跳过行数/文档数或起始 offset（SQL 只截取结果集，不改写 SQL）`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`sql`)]),g(`td`,null,`SQL 类`),g(`td`,null,`SQL 查询语句（MySQL / TiDB / Doris / ClickHouse / RisingWave）`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`command`)]),g(`td`,null,`Redis / Mongo / RabbitMQ`),g(`td`,null,[C(`Redis 完整命令字符串（如 `),g(`code`,null,`"HGETALL k"`),C(`）；Mongo 支持 `),g(`code`,null,`count`),C(` / `),g(`code`,null,`distinct`),C(` / `),g(`code`,null,`aggregate`),C(`；RabbitMQ 留空为预览，`),g(`code`,null,`ack`),C(`/`),g(`code`,null,`consume`),C(` 为消费`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`key`)]),g(`td`,null,`Redis / S3`),g(`td`,null,[C(`Redis 未传 `),g(`code`,null,`command`),C(` 时默认执行 `),g(`code`,null,`GET key`),C(`；S3 对象 key`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`bucket`)]),g(`td`,null,`S3`),g(`td`,null,`S3 桶名`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`database`)]),g(`td`,null,`Mongo / RabbitMQ`),g(`td`,null,[C(`Mongo 库名；RabbitMQ vhost（默认 `),g(`code`,null,`/`),C(`）`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`collection`)]),g(`td`,null,`Mongo`),g(`td`,null,`集合名（必填）`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`filter`),C(` / `),g(`code`,null,`projection`),C(` / `),g(`code`,null,`sort`)]),g(`td`,null,`Mongo`),g(`td`,null,`find 条件、投影与排序（直接传 Lua table）`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`pipeline`),C(` / `),g(`code`,null,`field`)]),g(`td`,null,`Mongo`),g(`td`,null,[C(`聚合管道数组 / `),g(`code`,null,`distinct`),C(` 字段名`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`index`),C(` / `),g(`code`,null,`dsl`)]),g(`td`,null,`Elasticsearch`),g(`td`,null,[C(`索引名（必填）与 Search DSL（不传时默认 `),g(`code`,null,`match_all`),C(`）`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`queue`)]),g(`td`,null,`RabbitMQ`),g(`td`,null,`队列名（必填）`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`topic`),C(` / `),g(`code`,null,`partition`),C(` / `),g(`code`,null,`group_id`)]),g(`td`,null,`Kafka`),g(`td`,null,`Topic（必填）、分区号（默认 0）、消费组（传入后会提交位点）`)])])],-1),g(`h4`,null,`MutateRequest 字段速查（engine.mutate）`,-1),g(`p`,null,[C(`支持简写 `),g(`code`,null,`engine.mutate(name, sqlStr)`),C(`，等价于 `),g(`code`,null,`{ op = "sql", sql = sqlStr }`),C(`；返回 `),g(`code`,null,`{ affected, message, raw }`),C(`。`)],-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`字段`),g(`th`,null,`适用引擎`),g(`th`,null,`含义`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`op`)]),g(`td`,null,`非 SQL 引擎`),g(`td`,null,[C(`操作类型：Redis(`),g(`code`,null,`set`),C(`/`),g(`code`,null,`del`),C(`)、Mongo(`),g(`code`,null,`insertOne`),C(`/`),g(`code`,null,`insertMany`),C(`/`),g(`code`,null,`updateOne`),C(`/`),g(`code`,null,`updateMany`),C(`/`),g(`code`,null,`replaceOne`),C(`/`),g(`code`,null,`deleteOne`),C(`/`),g(`code`,null,`deleteMany`),C(`/`),g(`code`,null,`createIndex`),C(`/`),g(`code`,null,`dropIndex`),C(`)、ES(`),g(`code`,null,`create_index`),C(`/`),g(`code`,null,`put_mapping`),C(`/`),g(`code`,null,`delete_index`),C(`/`),g(`code`,null,`index`),C(`/`),g(`code`,null,`update`),C(`/`),g(`code`,null,`delete`),C(`)、Kafka(`),g(`code`,null,`produce`),C(`/`),g(`code`,null,`create_topic`),C(`/`),g(`code`,null,`delete_topic`),C(`/`),g(`code`,null,`set_offsets`),C(` 等)、RabbitMQ(`),g(`code`,null,`publish`),C(`/`),g(`code`,null,`create_queue`),C(`/`),g(`code`,null,`purge_queue`),C(`/`),g(`code`,null,`bind`),C(` 等)、S3(`),g(`code`,null,`put`),C(`/`),g(`code`,null,`delete`),C(`)`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`sql`)]),g(`td`,null,`SQL 类`),g(`td`,null,`写入 / DDL SQL 语句`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`key`),C(` / `),g(`code`,null,`value`)]),g(`td`,null,`Redis / Kafka / RabbitMQ / S3`),g(`td`,null,`Redis 键与值；Kafka 消息 key；RabbitMQ routing_key；S3 对象 key`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`database`),C(` / `),g(`code`,null,`collection`)]),g(`td`,null,`Mongo / RabbitMQ`),g(`td`,null,[C(`Mongo 库名与集合名；RabbitMQ vhost（`),g(`code`,null,`database`),C(`）`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`index`),C(` / `),g(`code`,null,`doc_id`)]),g(`td`,null,`Elasticsearch / Mongo`),g(`td`,null,[C(`ES 索引名与文档 ID；Mongo `),g(`code`,null,`dropIndex`),C(` 的索引名（`),g(`code`,null,`index`),C(`）`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`document`),C(` / `),g(`code`,null,`filter`)]),g(`td`,null,`Mongo / ES / Kafka / RabbitMQ`),g(`td`,null,`写入文档/配置体与更新删除过滤条件（直接传 Lua table）`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`topic`),C(` / `),g(`code`,null,`partition`),C(` / `),g(`code`,null,`group_id`)]),g(`td`,null,`Kafka`),g(`td`,null,`Topic、分区号、消费组（管理消费组/位点）`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`queue`),C(` / `),g(`code`,null,`exchange`)]),g(`td`,null,`RabbitMQ`),g(`td`,null,`队列名与交换机名`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`bucket`),C(` / `),g(`code`,null,`body`),C(` / `),g(`code`,null,`content_type`)]),g(`td`,null,`S3 / Kafka / RabbitMQ`),g(`td`,null,`S3 桶名、消息体或文件内容、内容类型`)])])],-1),g(`h4`,null,`engine.stream opts 字段速查`,-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`字段`),g(`th`,null,`必填`),g(`th`,null,`默认值`),g(`th`,null,`含义`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`cursor`)]),g(`td`,null,`是`),g(`td`,null,`无`),g(`td`,null,[C(`游标列规格：`),g(`code`,null,`"id"`),C(`、`),g(`code`,null,`"id desc"`),C(`、`),g(`code`,null,`"a,b"`),C(`、`),g(`code`,null,`"a,b desc"`),C(`；列必须在查询结果中且不能为 `),g(`code`,null,`NULL`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`batch`)]),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`2000`)]),g(`td`,null,[C(`每批拉取行数，最大 `),g(`code`,null,`20000`)])])])],-1),g(`h4`,null,`engine.consume / consume_batch 共用语义`,-1),g(`p`,null,[C(`签名：`),g(`code`,null,`engine.consume(name, opts, fn)`),C(` / `),g(`code`,null,`engine.consume_batch(name, opts, fn)`),C(`。支持 `),g(`strong`,null,`Kafka`),C(` 与 `),g(`strong`,null,`RabbitMQ`),C(`。自带常驻循环，勿再写 `),g(`code`,null,`function loop()`),C(`。回调 `),g(`code`,null,`true`),C(`=确认，`),g(`code`,null,`false`),C(`=不确认并 `),g(`code`,null,`retry_ms`),C(` 后重试。多 `),g(`code`,null,`readers`),C(` 各拉各的 / 各攒各的；Lua 回调加锁串行。`)],-1),g(`h4`,null,`Kafka：consume opts`,-1),g(`p`,null,[C(`未列出的键忽略；数值类 `),g(`code`,null,`<= 0`),C(` 回落默认（`),g(`code`,null,`commit_interval_ms`),C(` 的 `),g(`code`,null,`0`),C(` 表示关闭按时间合批）。`)],-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`字段`),g(`th`,null,`类型`),g(`th`,null,`必填`),g(`th`,null,`默认值`),g(`th`,null,`含义`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`topic`)]),g(`td`,null,`string`),g(`td`,null,`是`),g(`td`,null,`无`),g(`td`,null,`要消费的 Topic 名称；空则报错`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`group_id`)]),g(`td`,null,`string`),g(`td`,null,`是`),g(`td`,null,`无`),g(`td`,null,`消费组 ID；分区分配与位点持久化；同组多实例分担分区`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`offset`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,`最早`),g(`td`,null,[C(`仅该组对应分区`),g(`strong`,null,`无已提交位点`),C(`时生效：未传/`),g(`code`,null,`>=0`),C(`=最早，`),g(`code`,null,`<0`),C(`=最新；已有位点则忽略。不是绝对位移`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`retry_ms`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`1000`)]),g(`td`,null,[C(`回调返回 `),g(`code`,null,`false`),C(` 后重试同一条前的等待毫秒`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`idle_ms`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`500`)]),g(`td`,null,`暂无消息时的空闲等待毫秒`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`min_bytes`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`1`)]),g(`td`,null,[C(`Fetch `),g(`code`,null,`MinBytes`),C(`；`),g(`code`,null,`1`),C(` 表示 1 字节消息也会尽快返回`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`max_bytes`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`10000000`)]),g(`td`,null,[C(`Fetch `),g(`code`,null,`MaxBytes`),C(`（约 10MB）`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`max_wait_ms`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`500`)]),g(`td`,null,[C(`Fetch `),g(`code`,null,`MaxWait`),C(`：为凑齐 `),g(`code`,null,`min_bytes`),C(` 最多等待的毫秒`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`commit_batch_size`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`1`)]),g(`td`,null,[C(`位点合批：回调 `),g(`code`,null,`true`),C(` 攒够该条数后一次性提交；`),g(`code`,null,`1`),C(`=每条立即提交；每个 Reader 各自合批`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`commit_interval_ms`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`0`)]),g(`td`,null,[C(`位点合批时间窗：有 pending 时距首条超过该毫秒则刷出；`),g(`code`,null,`0`),C(`=不按时间合批。与 `),g(`code`,null,`commit_batch_size`),C(` 先到先刷`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`readers`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`1`)]),g(`td`,null,[C(`同消费组并行 Reader 数（最大 `),g(`code`,null,`64`),C(`）。多 Reader 并行 Fetch，分区由组再均衡；Lua 回调加锁串行`)])])])],-1),g(`p`,null,[C(`回调 `),g(`code`,null,`fn(msg, idx)`),C(`：`),g(`code`,null,`msg`),C(` 含 `),g(`code`,null,`partition`),C(` / `),g(`code`,null,`offset`),C(` / `),g(`code`,null,`key`),C(` / `),g(`code`,null,`value`),C(` / `),g(`code`,null,`time`),C(`；返回 `),g(`code`,null,`true`),C(` 纳入合批；停止前 flush pending。`)],-1),g(`h4`,null,`RabbitMQ：consume opts`,-1),g(`p`,null,[C(`断线按固定 `),g(`code`,null,`reconnect_ms`),C(`（默认 1s，不退避）重连；缺 exchange/queue 时按固定默认自动创建并 Bind（建队参数不可配置）。语义为 `),g(`strong`,null,`at-least-once`),C(`。`)],-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`字段`),g(`th`,null,`类型`),g(`th`,null,`必填`),g(`th`,null,`默认值`),g(`th`,null,`含义`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`queue`)]),g(`td`,null,`string`),g(`td`,null,`是`),g(`td`,null,`无`),g(`td`,null,`队列名；空则报错`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`exchange`)]),g(`td`,null,`string`),g(`td`,null,`是`),g(`td`,null,`无`),g(`td`,null,`交换机名；不存在则自动建（topic/durable）并 Bind`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`routing_key`)]),g(`td`,null,`string`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`""`)]),g(`td`,null,`绑定路由键`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`vhost`),C(` / `),g(`code`,null,`database`)]),g(`td`,null,`string`),g(`td`,null,`否`),g(`td`,null,[C(`数据源或 `),g(`code`,null,`/`)]),g(`td`,null,[C(`vhost（`),g(`code`,null,`vhost`),C(` 优先）`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`prefetch`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`10`),C(`（batch 默认 `),g(`code`,null,`batch_max`),C(`）`)]),g(`td`,null,`channel QoS prefetch`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`reconnect_ms`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`1000`)]),g(`td`,null,`断线重连固定间隔（毫秒），不退避`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`retry_ms`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`1000`)]),g(`td`,null,[C(`回调 `),g(`code`,null,`false`),C(` 后重试间隔`)])]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`idle_ms`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`500`)]),g(`td`,null,`暂无消息时空闲等待`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`readers`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`1`)]),g(`td`,null,`并行 consumer（最大 64）；各独立 channel，各拉各的`)])])],-1),g(`p`,null,[C(`自动建资源固定参数：Queue `),g(`code`,null,`durable=true`),C(` / 非 autoDelete / 非 exclusive；Exchange `),g(`code`,null,`type=topic`),C(` / durable。每次建连/重连都会 ensure + Bind。`)],-1),g(`p`,null,[C(`回调 `),g(`code`,null,`fn(msg, idx)`),C(`：`),g(`code`,null,`msg`),C(` 含 `),g(`code`,null,`exchange`),C(`、`),g(`code`,null,`routing_key`),C(`/`),g(`code`,null,`key`),C(`、`),g(`code`,null,`value`),C(`/`),g(`code`,null,`body`),C(`、`),g(`code`,null,`content_type`),C(`、`),g(`code`,null,`redelivered`),C(`、`),g(`code`,null,`time`),C(`。返回 `),g(`code`,null,`true`),C(` ACK；停止时未 ACK 会 `),g(`code`,null,`Nack(requeue=true)`),C(`（连接仍可用时）。`)],-1),g(`h4`,null,`engine.consume_batch 额外字段（Kafka / RabbitMQ）`,-1),g(`p`,null,[C(`先攒批再整批回调/确认。Kafka 复用上方 Kafka opts（忽略 commit_*）；RabbitMQ 复用上方 Rabbit opts。多 `),g(`code`,null,`readers`),C(),g(`strong`,null,`各攒各的`),C(`。`)],-1),g(`table`,{class:`help-table`},[g(`thead`,null,[g(`tr`,null,[g(`th`,null,`字段`),g(`th`,null,`类型`),g(`th`,null,`必填`),g(`th`,null,`默认值`),g(`th`,null,`含义`)])]),g(`tbody`,null,[g(`tr`,null,[g(`td`,null,[g(`code`,null,`batch_max`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`100`)]),g(`td`,null,`一批最多攒几条（上限 10000）`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`batch_ms`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`1000`)]),g(`td`,null,`距本批首条最多等待毫秒；超时有多少交多少`)]),g(`tr`,null,[g(`td`,null,[g(`code`,null,`readers`)]),g(`td`,null,`number`),g(`td`,null,`否`),g(`td`,null,[g(`code`,null,`1`)]),g(`td`,null,[C(`并行 Reader；`),g(`strong`,null,`各攒各的`),C(`，不跨 Reader 拼批`)])])])],-1),g(`p`,null,[C(`回调 `),g(`code`,null,`fn(msgs, batch_idx)`),C(`：返回 `),g(`code`,null,`true`),C(` 整批 Commit/ACK，`),g(`code`,null,`false`),C(` 整批 `),g(`code`,null,`retry_ms`),C(` 后重试。攒批中停止：未交付批次不回调；RabbitMQ 对已 Fetch 未 ACK 的 requeue。`)],-1),g(`h4`,null,`BrowsePath 字段速查`,-1),g(`ul`,null,[g(`li`,null,[g(`code`,null,`BrowsePath`),C(`：`),g(`code`,null,`database`),C(`、`),g(`code`,null,`schema`),C(`、`),g(`code`,null,`table`),C(`、`),g(`code`,null,`collection`),C(`、`),g(`code`,null,`index`),C(`、`),g(`code`,null,`prefix`),C(`、`),g(`code`,null,`bucket`),C(`、`),g(`code`,null,`topic`),C(`、`),g(`code`,null,`queue`),C(`、`),g(`code`,null,`exchange`),C(`、`),g(`code`,null,`vhost`),C(`、`),g(`code`,null,`key`),C(`、`),g(`code`,null,`group_id`),C(`、`),g(`code`,null,`kind`)])],-1),g(`h4`,null,`基础示例`,-1),g(`pre`,{class:`help-code`},`-- 1. 查看所有可用引擎
local list = engine.list()
for _, eng in ipairs(list) do
  print(eng.name, "(" .. eng.type .. ")")
end

-- 2. 浏览引擎顶层元数据（表 / 集合 / 索引 / Topic 等）
local meta = engine.browse("mysql", {})
report(meta.nodes)`,-1)]])):s.value===`sql`?(a(),b(`div`,Y,[...i[5]||=[g(`h3`,null,`SQL 引擎 CRUD（MySQL / TiDB / Doris / ClickHouse / RisingWave）`,-1),g(`p`,{class:`help-desc`},[C(` 所有 SQL 引擎均支持 `),g(`code`,null,`engine.query(name, sqlStr)`),C(` 与 `),g(`code`,null,`engine.mutate(name, sqlStr)`),C(` 简写，也支持传入 table 指定 `),g(`code`,null,`limit`),C(` / `),g(`code`,null,`offset`),C(`。 `)],-1),g(`h4`,null,`Browse（浏览库表与表结构）`,-1),g(`pre`,{class:`help-code`},`-- 列出所有表
local tables = engine.browse("mysql", {})
print("表数量:", #(tables.nodes or {}))

-- 查看某张表的列信息
local cols = engine.browse("mysql", { table = "users" })
report(cols.nodes)`,-1),g(`h4`,null,`Create（新增单条 / 批量写入）`,-1),g(`pre`,{class:`help-code`},`local r = engine.mutate("mysql", [[
  INSERT INTO users (name, age, status)
  VALUES
    ('Alice', 28, 'active'),
    ('Bob',   32, 'active')
]])
print("插入行数:", r.affected)`,-1),g(`h4`,null,`Read（查询并遍历结果集）`,-1),g(`pre`,{class:`help-code`},`local res = engine.query("mysql", {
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
report(res)`,-1),g(`h4`,null,`Stream（按游标分批流式读取大表，与 TASK 一致）`,-1),g(`p`,null,[C(` 与 TASK 相同的 keyset 分页：每批执行一条 `),g(`code`,null,`WHERE 游标 > 上次值 ORDER BY 游标 LIMIT batch`),C(`，读完立即释放连接，逐行回调 `),g(`code`,null,`fn(row, idx)`),C(`，不会把整表装入内存。 `)],-1),g(`ul`,null,[g(`li`,null,[g(`code`,null,`opts.cursor`),C(`（`),g(`strong`,null,`必填`),C(`）：游标列，如 `),g(`code`,null,`"id"`),C(`；降序 `),g(`code`,null,`"id desc"`),C(`；多列 `),g(`code`,null,`"a,b"`),C(`。游标列需要唯一且非 NULL（通常是主键或自增 id），并且必须出现在 SELECT 结果中。`)]),g(`li`,null,[g(`code`,null,`opts.batch`),C(`：每批行数，默认 `),g(`code`,null,`2000`),C(`，上限 `),g(`code`,null,`20000`),C(`。`)]),g(`li`,null,[C(`回调返回 `),g(`code`,null,`false`),C(` 会立即停止，后续批次不再查询；点击「取消执行」会立即中断。`)]),g(`li`,null,`返回值为已读取的总行数。`),g(`li`,null,`支持引擎：MySQL、TiDB、Doris（已用真实数据源验证）；ClickHouse、RisingWave 已实现但未实测。`)],-1),g(`pre`,{class:`help-code`},`local total = 0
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
report({ scanned = count, total_amount = total })`,-1),g(`h4`,null,`Stream（降序读取与多列游标）`,-1),g(`pre`,{class:`help-code`},`-- 从最大 id 往回读
engine.stream("mysql", "SELECT id, name FROM users", { cursor = "id desc", batch = 1000 }, function(row, idx)
  print(idx, row.id, row.name)
  return idx < 100 -- 只读前 100 行
end)

-- 多列游标：(tenant_id, id) 组合为唯一键时使用
engine.stream("tidb", "SELECT tenant_id, id, payload FROM events", { cursor = "tenant_id,id", batch = 5000 }, function(row, idx)
  -- 处理 row.tenant_id / row.id / row.payload
end)`,-1),g(`h4`,null,`Update（更新）`,-1),g(`pre`,{class:`help-code`},`local r = engine.mutate("mysql", [[
  UPDATE users SET age = age + 1 WHERE name = 'Alice'
]])
print("影响行数:", r.affected)`,-1),g(`h4`,null,`Delete（删除）`,-1),g(`pre`,{class:`help-code`},`local r = engine.mutate("mysql", "DELETE FROM users WHERE name = 'Bob'")
print("删除行数:", r.affected)`,-1)]])):s.value===`redis`?(a(),b(`div`,me,[...i[6]||=[g(`h3`,null,`Redis / Redis Cluster CRUD`,-1),g(`p`,{class:`help-desc`},[g(`code`,null,`engine.query`),C(` 支持执行完整 Redis 命令字符串（`),g(`code`,null,`{ command = "GET user:1001" }`),C(`）或直接按 key 读取（`),g(`code`,null,`{ key = "user:1001" }`),C(`）； `),g(`code`,null,`engine.mutate`),C(` 提供便捷的 `),g(`code`,null,`set`),C(` 与 `),g(`code`,null,`del`),C(` 操作。 `)],-1),g(`h4`,null,`Browse（扫描 Key）`,-1),g(`pre`,{class:`help-code`},`local res = engine.browse("redis", { prefix = "user:" })
report(res.nodes)`,-1),g(`h4`,null,`Create / Update（String / Hash / ZSet / List）`,-1),g(`pre`,{class:`help-code`},`-- String 写入（mutate set）
engine.mutate("redis", { op = "set", key = "user:1001", value = "Alice" })

-- String 写入并设置过期时间（query 执行 SET EX）
engine.query("redis", { command = "SET session:abc token_val EX 3600" })

-- Hash 写入
engine.query("redis", { command = "HSET profile:1001 name Alice age 28" })

-- Sorted Set 写入
engine.query("redis", { command = "ZADD rank:score 98.5 Alice 87.0 Bob" })`,-1),g(`h4`,null,`Read（读取各类数据结构）`,-1),g(`pre`,{class:`help-code`},`-- String 读取（支持 key 简写或完整 command）
local s = engine.query("redis", { key = "user:1001" })
print("GET:", s.rows)

-- Hash 读取（返回表格结构）
local h = engine.query("redis", { command = "HGETALL profile:1001" })
report(h)

-- ZSet 倒序 Top 10
local top = engine.query("redis", { command = "ZREVRANGE rank:score 0 9 WITHSCORES" })
print("Top:", top.rows or top.raw)`,-1),g(`h4`,null,`Delete（删除 Key / Field）`,-1),g(`pre`,{class:`help-code`},`-- 删除整个 key
local r = engine.mutate("redis", { op = "del", key = "user:1001" })
print("deleted:", r.affected)

-- 删除 Hash 中单个字段
engine.query("redis", { command = "HDEL profile:1001 age" })`,-1)]])):s.value===`mongo`?(a(),b(`div`,he,[...i[7]||=[g(`h3`,null,`MongoDB CRUD`,-1),g(`p`,{class:`help-desc`},[g(`code`,null,`filter`),C(`、`),g(`code`,null,`document`),C(`、`),g(`code`,null,`sort`),C(`、`),g(`code`,null,`projection`),C(`、`),g(`code`,null,`pipeline`),C(` 均可直接传 Lua table（自动序列化为 JSON）。 `),g(`code`,null,`engine.query`),C(` 返回的 `),g(`code`,null,`res.docs`),C(` 可直接通过 `),g(`code`,null,`report(res)`),C(` 渲染为表格。 `)],-1),g(`h4`,null,`Browse（列出集合）`,-1),g(`pre`,{class:`help-code`},`local cols = engine.browse("mongo", {})
report(cols.nodes)`,-1),g(`h4`,null,`Create（单条 / 批量插入）`,-1),g(`pre`,{class:`help-code`},`-- insertOne（op 也支持 "insert"）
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
})`,-1),g(`h4`,null,`Read（条件查询 / 投影排序 / 聚合 Pipeline）`,-1),g(`pre`,{class:`help-code`},`-- 条件查询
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
report(agg)`,-1),g(`h4`,null,`Update（更新 / 替换文档）`,-1),g(`pre`,{class:`help-code`},`-- updateOne / updateMany / replaceOne
local r = engine.mutate("mongo", {
  op = "updateOne",
  collection = "orders",
  filter = { order_no = "O-1002" },
  document = { ["$set"] = { status = "paid", paid_at = os.time() } },
})
print("修改文档数:", r.affected)`,-1),g(`h4`,null,`Delete（删除文档）与索引管理`,-1),g(`pre`,{class:`help-code`},`-- deleteOne / deleteMany
local r = engine.mutate("mongo", {
  op = "deleteMany",
  collection = "orders",
  filter = { status = "cancelled" },
})
print("删除文档数:", r.affected)

-- 创建 / 删除索引
engine.mutate("mongo", { op = "createIndex", collection = "orders", document = { keys = { order_no = 1 }, unique = true } })
engine.mutate("mongo", { op = "dropIndex",   collection = "orders", key = "order_no_1" })`,-1)]])):s.value===`es`?(a(),b(`div`,X,[...i[8]||=[g(`h3`,null,`Elasticsearch CRUD`,-1),g(`p`,{class:`help-desc`},`支持索引管理、文档写入/更新/删除，以及完整 Search DSL（查询与聚合）。`,-1),g(`h4`,null,`Browse（列出索引）`,-1),g(`pre`,{class:`help-code`},`local idxs = engine.browse("es", {})
report(idxs.nodes)`,-1),g(`h4`,null,`Create（创建索引 / 写入文档）`,-1),g(`pre`,{class:`help-code`},`-- 创建索引（可选 settings / mappings）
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
print(r.message)`,-1),g(`h4`,null,`Read（DSL 条件查询）`,-1),g(`pre`,{class:`help-code`},`local res = engine.query("es", {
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
report(res)`,-1),g(`h4`,null,`Update（局部更新文档 / 更新 Mapping）`,-1),g(`pre`,{class:`help-code`},`-- 局部更新文档（doc 合并）
engine.mutate("es", {
  op = "update",
  index = "app_logs",
  doc_id = "log-1001",
  document = { level = "WARN", msg = "updated warning" },
})`,-1),g(`h4`,null,`Delete（删除文档 / 删除索引）`,-1),g(`pre`,{class:`help-code`},`-- 删除单条文档
engine.mutate("es", { op = "delete", index = "app_logs", doc_id = "log-1001" })

-- 删除整个索引（谨慎操作）
-- engine.mutate("es", { op = "delete_index", index = "app_logs" })`,-1)]])):s.value===`kafka`?(a(),b(`div`,ge,[...i[9]||=[g(`h3`,null,`Kafka 读写与管理`,-1),g(`h4`,null,`Browse（列出 Topic / 消费组）`,-1),g(`pre`,{class:`help-code`},`local topics = engine.browse("kafka", {})
report(topics.nodes)`,-1),g(`h4`,null,`Create / Produce（发送消息）`,-1),g(`p`,null,[C(`mutate produce 复用引擎级 Writer（默认攒批 5000 / 1000ms / 10MiB，同步 ACK）。高吞吐请用下方 `),g(`code`,null,`kafka_writer`),C(`。`)],-1),g(`pre`,{class:`help-code`},`local r = engine.mutate("kafka", {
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
})`,-1),g(`h4`,null,`高效写出：engine.kafka_writer（脚本级异步 Writer）`,-1),g(`p`,null,[C(`生命周期跟脚本；连续 `),g(`code`,null,`write`),C(` 按攒批合批；失败固定 `),g(`code`,null,`reconnect_ms`),C(` 重连。关闭时只 flush 一次，发不出也退出。`)],-1),g(`pre`,{class:`help-code`},`local w = engine.kafka_writer("kafka", {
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
-- w:close() 可选；脚本结束也会自动 close（只试一次 flush）`,-1),g(`h4`,null,`Read（方式 1：按分区与 offset 读取，不提交位点）`,-1),g(`p`,null,[g(`code`,null,`offset = 0`),C(` 从最早开始，`),g(`code`,null,`offset < 0`),C(` 从最新开始，`),g(`code`,null,`offset > 0`),C(` 从指定绝对 offset 开始。`)],-1),g(`pre`,{class:`help-code`},`local res = engine.query("kafka", {
  topic = "order_events",
  partition = 0,
  offset = 0,
  limit = 20,
})
report(res)`,-1),g(`h4`,null,`Consume（方式 2：engine.query + group_id，拉一批并自动提交）`,-1),g(`p`,null,[C(`传入 `),g(`code`,null,`group_id`),C(` 后按消费组拉取并`),g(`strong`,null,`立即自动提交`),C(`位点（单次最多约 8 秒）。持续消费且需按处理结果决定是否提交时，请用下方方式 3。`)],-1),g(`pre`,{class:`help-code`},`local res = engine.query("kafka", {
  topic = "order_events",
  group_id = "lua_worker_group",
  limit = 50,
})
report(res)`,-1),g(`h4`,null,`Consume（方式 3：engine.consume，持续消费 + 回调决定提交）`,-1),g(`p`,null,[C(`自带常驻循环，写在顶层即可，`),g(`strong`,null,`不要`),C(`再定义 `),g(`code`,null,`function loop()`),C(`。完整字段说明见「Engine 通用 API」→ Kafka consume opts。`)],-1),g(`pre`,{class:`help-code`},`local n = engine.consume("kafka", {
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
print("committed:", n)`,-1),g(`h4`,null,`Consume（方式 4：engine.consume_batch，攒批处理 + 整批提交）`,-1),g(`p`,null,[C(`按 `),g(`code`,null,`batch_max`),C(` / `),g(`code`,null,`batch_ms`),C(` 先攒一批再回调。多 `),g(`code`,null,`readers`),C(` 时`),g(`strong`,null,`各攒各的`),C(`。完整字段见「Engine 通用 API」→ consume_batch 额外字段。`)],-1),g(`pre`,{class:`help-code`},`local n = engine.consume_batch("kafka", {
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
print("committed:", n)`,-1),g(`h4`,null,`Update / Delete（Topic 与消费组管理）`,-1),g(`pre`,{class:`help-code`},`-- 创建 Topic
engine.mutate("kafka", { op = "create_topic", topic = "demo_topic" })

-- 扩容分区
engine.mutate("kafka", { op = "create_partitions", topic = "demo_topic", partition = 6 })

-- 删除 Topic
engine.mutate("kafka", { op = "delete_topic", topic = "demo_topic" })

-- 删除消费组
engine.mutate("kafka", { op = "delete_consumer_group", group_id = "old_group" })`,-1)]])):s.value===`rabbitmq`?(a(),b(`div`,_e,[...i[10]||=[g(`h3`,null,`RabbitMQ 读写与管理`,-1),g(`h4`,null,`Browse（列出队列 / 交换机）`,-1),g(`pre`,{class:`help-code`},`local queues = engine.browse("rabbitmq", {})
report(queues.nodes)`,-1),g(`h4`,null,`Create / Publish（发布消息）`,-1),g(`p`,null,[C(`mutate publish 走引擎级长寿命 AMQP + Confirm（按 vhost 复用）。高吞吐请用下方 `),g(`code`,null,`rabbit_writer`),C(`。`)],-1),g(`pre`,{class:`help-code`},`-- 直接发送到指定队列（默认交换机 exchange=""）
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
})`,-1),g(`h4`,null,`高效写出：engine.rabbit_writer（脚本级攒批 Writer）`,-1),g(`p`,null,[C(`本地按 `),g(`code`,null,`batch_size`),C(`/`),g(`code`,null,`batch_ms`),C(` 攒批后 AMQP Confirm；写出失败按 `),g(`code`,null,`reconnect_ms`),C(` 重连重试（broker 重启后可继续写）；脚本结束 / 停止前自动 flush+close。`)],-1),g(`pre`,{class:`help-code`},`local w = engine.rabbit_writer("rabbitmq", {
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
-- w:close() 可选；脚本结束也会自动 close`,-1),g(`h4`,null,`Read（方式 1：预览队列消息，不消费 / 自动 requeue）`,-1),g(`pre`,{class:`help-code`},`local res = engine.query("rabbitmq", {
  queue = "demo_queue",
  limit = 10,
})
-- 列顺序: [1]=exchange, [2]=routing_key, [3]=body, [4]=content_type, [5]=message_count, [6]=redelivered
report(res)`,-1),g(`h4`,null,`Consume（方式 2：query 拉一批并 ACK，command = "consume" / "ack"）`,-1),g(`p`,null,`单次拉取并 ACK。持续消费且需按回调决定是否确认、断线自动重连时，请用下方方式 3 / 4。`,-1),g(`pre`,{class:`help-code`},`local res = engine.query("rabbitmq", {
  queue = "demo_queue",
  command = "consume", -- 也支持 "ack"
  limit = 50,
})
report(res)`,-1),g(`h4`,null,`Consume（方式 3：engine.consume，持续消费 + 回调 ACK + 自动重连）`,-1),g(`p`,null,[C(`自带常驻循环，写在顶层即可，`),g(`strong`,null,`不要`),C(`再定义 `),g(`code`,null,`function loop()`),C(`。`),g(`code`,null,`queue`),C(`/`),g(`code`,null,`exchange`),C(` 必填；缺则按固定默认自动创建并 Bind。断线固定 1s 重连（可改 `),g(`code`,null,`reconnect_ms`),C(`）。完整字段见「Engine 通用 API」→ RabbitMQ consume opts。`)],-1),g(`pre`,{class:`help-code`},`local n = engine.consume("rabbitmq", {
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
print("acked:", n)`,-1),g(`h4`,null,`Consume（方式 4：engine.consume_batch，攒批处理 + 整批 ACK）`,-1),g(`p`,null,[C(`按 `),g(`code`,null,`batch_max`),C(` / `),g(`code`,null,`batch_ms`),C(` 先攒一批再回调。多 `),g(`code`,null,`readers`),C(` 时`),g(`strong`,null,`各攒各的`),C(`。broker 重启后自动重连继续消费。`)],-1),g(`pre`,{class:`help-code`},`local n = engine.consume_batch("rabbitmq", {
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
print("acked:", n)`,-1),g(`h4`,null,`Update / Delete（队列、交换机与绑定管理）`,-1),g(`pre`,{class:`help-code`},`-- 创建队列 / 交换机
engine.mutate("rabbitmq", { op = "create_queue", queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "create_exchange", exchange = "events_ex", value = "topic" })

-- 绑定 / 解绑（key 为 routing_key）
engine.mutate("rabbitmq", { op = "bind",   exchange = "events_ex", queue = "demo_queue", key = "order.*" })
engine.mutate("rabbitmq", { op = "unbind", exchange = "events_ex", queue = "demo_queue", key = "order.*" })

-- 清空队列 / 删除队列 / 删除交换机
engine.mutate("rabbitmq", { op = "purge_queue",     queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "delete_queue",    queue = "demo_queue" })
engine.mutate("rabbitmq", { op = "delete_exchange", exchange = "events_ex" })`,-1)]])):s.value===`s3`?(a(),b(`div`,ve,[...i[11]||=[g(`h3`,null,`S3 对象存储 CRUD`,-1),g(`h4`,null,`Browse（列出 Bucket 或对象目录）`,-1),g(`pre`,{class:`help-code`},`-- 列出所有 Bucket
local buckets = engine.browse("s3", {})
print("Buckets:", #(buckets.nodes or {}))

-- 列出指定 Bucket 下某前缀的对象
local objs = engine.browse("s3", { bucket = "my-bucket", prefix = "reports/2026/" })
report(objs.nodes)`,-1),g(`h4`,null,`Create / Update（上传或覆盖对象）`,-1),g(`pre`,{class:`help-code`},`-- op 支持 "put" / "insert" / "update"
local r = engine.mutate("s3", {
  op = "put",
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
  body = json.encode({ date = os.date("%Y-%m-%d"), total = 1234 }),
  content_type = "application/json",
})
print("uploaded:", r.affected, r.message)`,-1),g(`h4`,null,`Read（读取对象内容）`,-1),g(`pre`,{class:`help-code`},`local obj = engine.query("s3", {
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
})
-- 若内容为 JSON 字符串，可解码后结构化展示
if type(obj.raw) == "string" then
  local ok, parsed = pcall(json.decode, obj.raw)
  report(ok and parsed or obj.raw)
else
  report(obj)
end`,-1),g(`h4`,null,`Delete（删除对象）`,-1),g(`pre`,{class:`help-code`},`local r = engine.mutate("s3", {
  op = "delete",
  bucket = "my-bucket",
  key = "reports/2026/daily.json",
})
print("deleted:", r.affected)`,-1)]])):u(``,!0)])])]),_:1},8,[`model-value`])}}}),[[`__scopeId`,`data-v-3d516c79`]]),be={class:`page-card lua-page`},xe={class:`lua-layout`},Se={class:`lua-nav`},Ce={class:`nav-header`},we={style:{display:`flex`,"align-items":`center`,gap:`6px`}},Te={class:`tree-node`},Ee={class:`tree-count`},De={class:`tree-children`},Oe={style:{display:`flex`,gap:`6px`,"margin-bottom":`8px`}},ke={class:`nav-list`},Ae=[`onClick`],je=[`title`],Me={key:0,class:`nav-status-badge is-running`},Ne={key:1,class:`nav-status-badge is-stopping`},Pe={key:2,class:`nav-status-badge is-error`},Fe={key:0,class:`nav-empty`},Ie={class:`lua-main`},Le={class:`lua-toolbar`},Re=[`title`],ze={key:0,class:`exec-error-bar`},Be={key:0,class:`readonly-banner`},Ve={class:`output-title`},He={class:`output-sub`},Ue={key:0,class:`output-empty`},We={key:1,class:`print-pre`},Ge={class:`output-title`},Ke={class:`output-sub`},qe={key:0,class:`report-body`},Je={key:0,class:`output-empty`},Ye={key:2,class:`report-scalar`},Xe={key:3,class:`report-json`},Z=`__lua__`,Ze=`-- 顶层代码在启动时只执行一次（适合初始化状态、配置、工具函数）
-- 若定义了全局 function loop()，引擎会自动循环调用直到点击「停止」或 loop() 返回 false
-- 若未定义 loop()，顶层代码执行完毕后任务自动正常退出
-- sleep(ms) 在收到停止信号时会立即唤醒返回，方便本轮结束后优雅退出
local round = 0

function loop()
  round = round + 1
  print("第", round, "轮", os.date("%Y-%m-%d %H:%M:%S"))
  report({ round = round, updated_at = os.date("%H:%M:%S") })
  sleep(5000)
end
`,Qe=v(S({__name:`Lua`,setup(v){let S=i([]),w=i(!1),T=i(!0),D=i(``),O=i(1e4),k=i(null),A=i(``),j=i(!1),M=i(!1),N=i(!1),P=i(!1),F=i(!1),I=i(!1),L=i(!1),R=i([]),z=i(null),B=i(!1),V=i(null),H=i(`table`),U=_(()=>k.value===null?null:S.value.find(e=>e.id===k.value)??null),W=_(()=>U.value?.task.status??`stopped`),G=_(()=>W.value===`running`||W.value===`stopping`),de=_(()=>{switch(W.value){case`running`:return`success`;case`stopping`:return`warning`;case`error`:return`danger`;default:return`info`}}),fe=_(()=>I.value?R.value.length:U.value?.task.print_count??0),K=_(()=>{let e=D.value.trim().toLowerCase();return e?S.value.filter(t=>t.name.toLowerCase().includes(e)):S.value}),pe=[ae.define(ce),se,ue,re.highest(ie.of([{key:`Tab`,run:E},{key:`Mod-s`,run:()=>(U.value&&!G.value&&X(),!0)}]))];function q(){x(()=>{let e=z.value;e&&(e.scrollTop=e.scrollHeight)})}async function J(e){e!==null&&(I.value&&(I.value=!1,R.value=[],y.request(`lua_task_unsubscribe`,{payload:{query_id:e,channel:`print`}}).catch(()=>{})),L.value&&(L.value=!1,B.value=!1,V.value=null,y.request(`lua_task_unsubscribe`,{payload:{query_id:e,channel:`report`}}).catch(()=>{})))}async function Y(){w.value=!0;try{let e=await y.request(`lua_task_list`),t=Array.isArray(e?.scripts)?e.scripts:[];S.value=t,e?.max_print_lines&&(O.value=Number(e.max_print_lines)),k.value!==null&&(t.find(e=>e.id===k.value)||(await J(k.value),k.value=null))}catch(e){f.error(e?.message||`加载 script 列表失败`)}finally{w.value=!1}}async function me(e){k.value!==e.id&&(await J(k.value),k.value=e.id,A.value=e.sql,R.value=[],B.value=!1,V.value=null)}async function he(){try{let{value:e}=await ne.prompt(`请输入新 script 名称`,`新增 script`,{confirmButtonText:`创建`,cancelButtonText:`取消`,inputPlaceholder:`例如：订单巡检任务`,inputValidator:e=>e&&e.trim()?!0:`名称不能为空`}),t=e.trim(),n=await y.request(`saved_query_create`,{engine:Z,payload:{engine:Z,name:t,sql:Ze}});await Y();let r=S.value.find(e=>e.id===n.id);r&&await me(r),f.success(`已创建`)}catch(e){if(e===`cancel`||e===`close`)return;f.error(e?.message||`创建失败`)}}async function X(e=!1){if(!U.value||G.value)return!1;N.value=!0;try{let t=await y.request(`saved_query_update`,{engine:Z,payload:{id:U.value.id,engine:Z,name:U.value.name,sql:A.value}});return U.value.sql=t.sql,U.value.updated_at=t.updated_at,e||f.success(`已保存`),!0}catch(e){return f.error(e?.message||`保存失败`),!1}finally{N.value=!1}}function ge(){G.value||(A.value=le(A.value))}async function _e(){if(U.value&&(A.value===U.value.sql||await X(!0))){j.value=!0;try{await y.request(`lua_task_start`,{payload:{query_id:U.value.id}}),R.value=[],B.value=!1,V.value=null,f.success(`任务已启动`)}catch(e){f.error(e?.message||`启动失败`)}finally{j.value=!1}}}async function ve(){if(U.value){M.value=!0;try{await y.request(`lua_task_stop`,{payload:{query_id:U.value.id}}),f.success(`任务已停止`)}catch(e){f.error(e?.message||`停止失败`)}finally{M.value=!1}}}async function Qe(){if(U.value&&!G.value){try{await ne.confirm(`确认删除 script「${U.value.name}」及其日志与结果吗？`,`删除确认`,{type:`warning`,confirmButtonText:`删除`,cancelButtonText:`取消`})}catch{return}P.value=!0;try{let e=U.value.id;await J(e),await y.request(`saved_query_delete`,{engine:Z,payload:{id:e,engine:Z}}),k.value=null,await Y(),f.success(`已删除`)}catch(e){f.error(e?.message||`删除失败`)}finally{P.value=!1}}}async function $e(){if(!U.value)return;let e=U.value.id;if(I.value)I.value=!1,R.value=[],y.request(`lua_task_unsubscribe`,{payload:{query_id:e,channel:`print`}}).catch(()=>{});else{I.value=!0;try{let t=await y.request(`lua_task_subscribe`,{payload:{query_id:e,channel:`print`}});k.value===e&&I.value&&(R.value=Array.isArray(t?.lines)?t.lines:[],q())}catch(e){I.value=!1,f.error(e?.message||`订阅 print 失败`)}}}async function et(){if(!U.value)return;let e=U.value.id;if(L.value)L.value=!1,B.value=!1,V.value=null,y.request(`lua_task_unsubscribe`,{payload:{query_id:e,channel:`report`}}).catch(()=>{});else{L.value=!0;try{let t=await y.request(`lua_task_subscribe`,{payload:{query_id:e,channel:`report`}});k.value===e&&L.value&&(B.value=!!t?.has_report,V.value=t?.value??null)}catch(e){L.value=!1,f.error(e?.message||`订阅 report 失败`)}}}async function tt(){if(U.value)try{await y.request(`lua_task_clear_print`,{payload:{query_id:U.value.id}}),R.value=[]}catch(e){f.error(e?.message||`清空 print 失败`)}}async function nt(){if(U.value)try{await y.request(`lua_task_clear_report`,{payload:{query_id:U.value.id}}),B.value=!1,V.value=null}catch(e){f.error(e?.message||`清空 report 失败`)}}let rt=_(()=>{if(!B.value)return!1;let e=V.value;return typeof e!=`object`||!e}),Q=_(()=>{if(!B.value||!V.value||typeof V.value!=`object`)return null;let e=V.value;if(Array.isArray(e.columns)&&Array.isArray(e.rows)){let t=e.columns.map(String);return{columns:t,rows:e.rows.map(e=>{if(Array.isArray(e)){let n={};return t.forEach((t,r)=>{n[t]=e[r]}),n}return e})}}if(Array.isArray(e.docs)&&e.docs.length&&typeof e.docs[0]==`object`){let t=new Set;return e.docs.forEach(e=>{e&&typeof e==`object`&&Object.keys(e).forEach(e=>t.add(e))}),{columns:Array.from(t),rows:e.docs}}if(Array.isArray(e)&&e.length&&typeof e[0]==`object`&&!Array.isArray(e[0])){let t=new Set;return e.forEach(e=>{e&&typeof e==`object`&&Object.keys(e).forEach(e=>t.add(e))}),{columns:Array.from(t),rows:e}}return null}),it=_(()=>{if(!B.value)return``;try{return JSON.stringify(V.value,null,2)}catch{return String(V.value)}});function at(e){if(e==null)return``;if(typeof e==`object`)try{return JSON.stringify(e)}catch{return String(e)}return String(e)}function ot(e){return e===null?`null`:e===void 0?`nil`:String(e)}let st=null;function ct(e){if(e.event===`lua_task_status`&&e.data){let t=e.data,n=S.value.find(e=>e.id===t.query_id);n&&(n.task={...n.task,...t})}else if(e.event===`lua_task_print`&&e.data){if(Number(e.data.query_id)!==k.value||!I.value)return;if(e.data.cleared){R.value=[];return}let t=Array.isArray(e.data.lines)?e.data.lines:[];if(!t.length)return;R.value.push(...t),R.value.length>O.value&&R.value.splice(0,R.value.length-O.value),q()}else if(e.event===`lua_task_report`&&e.data){if(Number(e.data.query_id)!==k.value||!L.value)return;B.value=!!e.data.has_report,V.value=e.data.value??null}}async function lt(){await Y();let e=k.value;if(e!==null){if(I.value)try{let t=await y.request(`lua_task_subscribe`,{payload:{query_id:e,channel:`print`}});k.value===e&&I.value&&(R.value=Array.isArray(t?.lines)?t.lines:[],q())}catch{}if(L.value)try{let t=await y.request(`lua_task_subscribe`,{payload:{query_id:e,channel:`report`}});k.value===e&&L.value&&(B.value=!!t?.has_report,V.value=t?.value??null)}catch{}}}let $=null;return n(()=>{st=y.onEvent(ct),$=y.onOpen(()=>{lt()}),Y()}),s(()=>{st&&st(),$&&$(),J(k.value)}),(n,i)=>{let s=e(`el-button`),f=e(`Plus`),_=e(`Minus`),v=e(`el-icon`),ne=e(`el-input`),y=e(`el-tag`),x=e(`el-divider`),re=e(`QuestionFilled`),ie=e(`ArrowDown`),ae=e(`ArrowRight`),E=e(`el-radio-button`),se=e(`el-radio-group`),ce=e(`el-table-column`),le=e(`el-table`);return a(),b(`div`,be,[g(`div`,xe,[g(`div`,Se,[g(`div`,Ce,[i[11]||=g(`span`,{class:`nav-header-title`},`导航`,-1),g(`div`,we,[d(s,{link:``,type:`info`,onClick:i[0]||=e=>F.value=!0},{default:o(()=>[...i[9]||=[C(`帮助`,-1)]]),_:1}),d(s,{link:``,type:`primary`,loading:w.value,onClick:Y},{default:o(()=>[...i[10]||=[C(`刷新`,-1)]]),_:1},8,[`loading`])])]),g(`div`,Te,[g(`div`,{class:`tree-node-label`,onClick:i[1]||=e=>T.value=!T.value},[d(v,{class:`tree-caret`},{default:o(()=>[T.value?(a(),h(_,{key:1})):(a(),h(f,{key:0}))]),_:1}),i[12]||=g(`span`,null,`scripts`,-1),g(`span`,Ee,`(`+c(S.value.length)+`)`,1)]),r(g(`div`,De,[d(ne,{modelValue:D.value,"onUpdate:modelValue":i[2]||=e=>D.value=e,clearable:``,size:`small`,placeholder:`搜索 script`,style:{"margin-bottom":`8px`}},null,8,[`modelValue`]),g(`div`,Oe,[d(s,{type:`primary`,size:`small`,style:{flex:`1`},onClick:he},{default:o(()=>[...i[13]||=[C(` 新增 script `,-1)]]),_:1})]),g(`div`,ke,[(a(!0),b(m,null,ee(K.value,e=>(a(),b(`div`,{key:e.id,class:l([`nav-item`,{active:k.value===e.id}]),onClick:t=>me(e)},[g(`span`,{class:`nav-item-name`,title:e.name},c(e.name),9,je),e.task.status===`running`?(a(),b(`span`,Me,`running`)):e.task.status===`stopping`?(a(),b(`span`,Ne,`stopping`)):e.task.status===`error`?(a(),b(`span`,Pe,`error`)):u(``,!0)],10,Ae))),128)),K.value.length?u(``,!0):(a(),b(`div`,Fe,c(D.value.trim()?`无匹配 script`:`暂无 script，请点击「新增 script」`),1))])],512),[[te,T.value]])])]),g(`div`,Ie,[U.value?(a(),b(m,{key:0},[g(`div`,Le,[g(`span`,{class:`current-query-name`,title:U.value.name},c(U.value.name),9,Re),d(y,{type:de.value,size:`small`},{default:o(()=>[C(c(W.value),1)]),_:1},8,[`type`]),d(x,{direction:`vertical`}),G.value?(a(),h(s,{key:1,size:`small`,type:`danger`,loading:M.value||W.value===`stopping`,onClick:ve},{default:o(()=>[C(c(W.value===`stopping`?`停止中...`:`停止`),1)]),_:1},8,[`loading`])):(a(),h(s,{key:0,size:`small`,type:`success`,loading:j.value,onClick:_e},{default:o(()=>[...i[14]||=[C(` 开始 `,-1)]]),_:1},8,[`loading`])),d(x,{direction:`vertical`}),d(s,{size:`small`,type:`primary`,plain:``,disabled:G.value,loading:N.value,onClick:X},{default:o(()=>[...i[15]||=[C(` 保存 `,-1)]]),_:1},8,[`disabled`,`loading`]),d(s,{size:`small`,plain:``,disabled:G.value||N.value,onClick:ge},{default:o(()=>[...i[16]||=[C(` 格式化 `,-1)]]),_:1},8,[`disabled`]),d(s,{size:`small`,type:`danger`,plain:``,disabled:G.value,loading:P.value,onClick:Qe},{default:o(()=>[...i[17]||=[C(` 删除 `,-1)]]),_:1},8,[`disabled`,`loading`]),i[19]||=g(`div`,{style:{flex:`1`}},null,-1),d(s,{size:`small`,plain:``,onClick:i[3]||=e=>F.value=!0},{default:o(()=>[d(v,{style:{"margin-right":`4px`}},{default:o(()=>[d(re)]),_:1}),i[18]||=C(` 帮助 `,-1)]),_:1})]),U.value.task.last_error?(a(),b(`div`,ze,` 最近异常：`+c(U.value.task.last_error),1)):u(``,!0),g(`div`,{class:l([`lua-editor-wrap`,{"is-readonly":G.value}])},[G.value?(a(),b(`div`,Be,` 任务运行中，代码只读（请先点击「停止」后再编辑） `)):u(``,!0),d(t(oe),{modelValue:A.value,"onUpdate:modelValue":i[4]||=e=>A.value=e,placeholder:`-- 顶层代码只执行一次；定义 function loop() 后由引擎持续循环调用，点击「停止」优雅退出`,style:{height:`100%`,width:`100%`},autofocus:!1,disabled:G.value,"indent-with-tab":!0,"tab-size":2,extensions:pe},null,8,[`modelValue`,`disabled`])],2),g(`div`,{class:l([`lua-output-panels`,{"has-expanded":I.value||L.value}])},[g(`div`,{class:l([`output-pane`,{"is-collapsed":!I.value}])},[g(`div`,{class:`output-header is-clickable`,onClick:$e},[g(`span`,Ve,[d(v,{class:`pane-caret`},{default:o(()=>[I.value?(a(),h(ie,{key:0})):(a(),h(ae,{key:1}))]),_:1}),i[20]||=C(` print 输出 `,-1),g(`span`,He,` (`+c(fe.value)+` / `+c(O.value)+` 行) `,1)]),g(`div`,{class:`output-actions`,onClick:i[5]||=p(()=>{},[`stop`])},[d(s,{link:``,size:`small`,onClick:tt},{default:o(()=>[...i[21]||=[C(`清空`,-1)]]),_:1})])]),I.value?(a(),b(`div`,{key:0,ref_key:`printScrollRef`,ref:z,class:`print-body`},[R.value.length?(a(),b(`pre`,We,c(R.value.join(`
`)),1)):(a(),b(`div`,Ue,` 暂无 print 输出 `))],512)):u(``,!0)],2),g(`div`,{class:l([`output-pane`,{"is-collapsed":!L.value}])},[g(`div`,{class:`output-header is-clickable`,onClick:et},[g(`span`,Ge,[d(v,{class:`pane-caret`},{default:o(()=>[L.value?(a(),h(ie,{key:0})):(a(),h(ae,{key:1}))]),_:1}),i[22]||=C(` report 输出 `,-1),g(`span`,Ke,` (`+c(U.value.task.has_report||B.value?`有结果`:`无`)+`) `,1)]),g(`div`,{class:`output-actions`,onClick:i[7]||=p(()=>{},[`stop`])},[L.value&&Q.value?(a(),h(se,{key:0,modelValue:H.value,"onUpdate:modelValue":i[6]||=e=>H.value=e,size:`small`,style:{"margin-right":`8px`}},{default:o(()=>[d(E,{value:`table`},{default:o(()=>[...i[23]||=[C(`表格`,-1)]]),_:1}),d(E,{value:`json`},{default:o(()=>[...i[24]||=[C(`JSON`,-1)]]),_:1})]),_:1},8,[`modelValue`])):u(``,!0),d(s,{link:``,size:`small`,onClick:nt},{default:o(()=>[...i[25]||=[C(`清空`,-1)]]),_:1})])]),L.value?(a(),b(`div`,qe,[B.value?Q.value&&H.value===`table`?(a(),h(le,{key:1,data:Q.value.rows,border:``,stripe:``,size:`small`,height:`100%`,style:{width:`100%`}},{default:o(()=>[(a(!0),b(m,null,ee(Q.value.columns,e=>(a(),h(ce,{key:e,prop:e,label:e,"min-width":`120`,"show-overflow-tooltip":``},{default:o(({row:t})=>[g(`span`,null,c(at(t[e])),1)]),_:2},1032,[`prop`,`label`]))),128))]),_:1},8,[`data`])):rt.value?(a(),b(`div`,Ye,c(ot(V.value)),1)):(a(),b(`pre`,Xe,c(it.value),1)):(a(),b(`div`,Je,` 暂无 report 输出（调用 report(val) 将覆盖展示在此处） `))])):u(``,!0)],2)],2)],64)):u(``,!0)])]),d(ye,{modelValue:F.value,"onUpdate:modelValue":i[8]||=e=>F.value=e},null,8,[`modelValue`])])}}}),[[`__scopeId`,`data-v-c3981661`]]);export{Qe as default};