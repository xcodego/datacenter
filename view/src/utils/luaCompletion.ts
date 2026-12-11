import {
  autocompletion,
  snippetCompletion,
  type Completion,
  type CompletionContext,
  type CompletionResult,
} from '@codemirror/autocomplete'

const MODULE_MEMBERS: Record<string, Completion[]> = {
  engine: [
    snippetCompletion('list()', {
      label: 'list',
      type: 'function',
      detail: '() -> table',
      info: '列出所有已注册的数据引擎',
    }),
    snippetCompletion('browse("${1:name}", { ${2} })', {
      label: 'browse',
      type: 'function',
      detail: '(name, path?) -> table',
      info: '浏览数据源结构（库/表/索引/主题等）',
    }),
    snippetCompletion('query("${1:name}", ${2:"SELECT 1"})', {
      label: 'query',
      type: 'function',
      detail: '(name, req) -> table',
      info: '向数据引擎发起查询（SQL 字符串或参数 table）',
    }),
    snippetCompletion('mutate("${1:name}", ${2:{ op = "" }})', {
      label: 'mutate',
      type: 'function',
      detail: '(name, req) -> table',
      info: '向数据引擎执行写入/更新/删除/管理操作',
    }),
    snippetCompletion(
      'stream("${1:name}", "${2:SELECT * FROM tbl}", { cursor = "${3:id}", batch = 2000 }, function(row, idx)\n  ${4}\nend)',
      {
        label: 'stream',
        type: 'function',
        detail: '(name, sql, opts, fn) -> number',
        info: '按游标分批流式读取 SQL 大表；回调返回 false 可提前终止',
      },
    ),
  ],
  timer: [
    snippetCompletion('after(${1:3000}, function()\n  ${2}\nend)', {
      label: 'after',
      type: 'function',
      detail: '(ms, fn) -> boolean',
      info: '延迟 ms 毫秒后执行一次 fn()；停止时取消并返回 false',
    }),
    snippetCompletion('every(${1:5000}, function(tick)\n  ${2}\nend, ${3:true})', {
      label: 'every',
      type: 'function',
      detail: '(ms, fn, immediate?) -> number',
      info: '每隔 ms 毫秒执行 fn(tick)；回调返回 false 或停止时退出',
    }),
    snippetCompletion('cron("${1:*/10 * * * * *}", function(tick)\n  ${2}\nend)', {
      label: 'cron',
      type: 'function',
      detail: '(expr, fn) -> number',
      info: '按 5 位或 6 位 Cron 表达式定时触发 fn(tick)',
    }),
  ],
  json: [
    snippetCompletion('encode(${1:val})', {
      label: 'encode',
      type: 'function',
      detail: '(val) -> string',
      info: '将 Lua 值编码为 JSON 字符串',
    }),
    snippetCompletion('decode(${1:str})', {
      label: 'decode',
      type: 'function',
      detail: '(str) -> any',
      info: '将 JSON 字符串解码为 Lua table/值',
    }),
  ],
  os: [
    { label: 'time', type: 'function', detail: '(table?) -> number', info: '返回当前 Unix 时间戳（秒）' },
    { label: 'clock', type: 'function', detail: '() -> number', info: '返回 CPU 时间（秒）' },
    snippetCompletion('date("${1:%Y-%m-%d %H:%M:%S}")', {
      label: 'date',
      type: 'function',
      detail: '(fmt?, time?) -> string|table',
      info: '格式化时间',
    }),
    { label: 'difftime', type: 'function', detail: '(t2, t1) -> number', info: '计算两个时间戳差值（秒）' },
  ],
  string: [
    { label: 'format', type: 'function', detail: '(fmt, ...)' },
    { label: 'sub', type: 'function', detail: '(s, i, j?)' },
    { label: 'find', type: 'function', detail: '(s, pattern, init?, plain?)' },
    { label: 'match', type: 'function', detail: '(s, pattern, init?)' },
    { label: 'gmatch', type: 'function', detail: '(s, pattern)' },
    { label: 'gsub', type: 'function', detail: '(s, pattern, repl, n?)' },
    { label: 'len', type: 'function', detail: '(s)' },
    { label: 'lower', type: 'function', detail: '(s)' },
    { label: 'upper', type: 'function', detail: '(s)' },
    { label: 'rep', type: 'function', detail: '(s, n)' },
    { label: 'byte', type: 'function', detail: '(s, i?, j?)' },
    { label: 'char', type: 'function', detail: '(...)' },
  ],
  table: [
    { label: 'insert', type: 'function', detail: '(list, pos?, value)' },
    { label: 'remove', type: 'function', detail: '(list, pos?)' },
    { label: 'concat', type: 'function', detail: '(list, sep?, i?, j?)' },
    { label: 'sort', type: 'function', detail: '(list, comp?)' },
    { label: 'maxn', type: 'function', detail: '(tbl)' },
  ],
  math: [
    { label: 'abs', type: 'function', detail: '(x)' },
    { label: 'floor', type: 'function', detail: '(x)' },
    { label: 'ceil', type: 'function', detail: '(x)' },
    { label: 'max', type: 'function', detail: '(x, ...)' },
    { label: 'min', type: 'function', detail: '(x, ...)' },
    { label: 'random', type: 'function', detail: '(m?, n?)' },
    { label: 'sqrt', type: 'function', detail: '(x)' },
    { label: 'pow', type: 'function', detail: '(x, y)' },
    { label: 'huge', type: 'constant', detail: 'number' },
  ],
}

const GLOBAL_COMPLETIONS: Completion[] = [
  snippetCompletion('function loop()\n  ${1}\n  sleep(${2:5000})\nend', {
    label: 'loop',
    type: 'function',
    detail: '任务主循环',
    info: '可选全局函数：定义后由引擎持续循环调用，返回 false 或点击停止退出',
    boost: 10,
  }),
  snippetCompletion('print(${1})', {
    label: 'print',
    type: 'function',
    detail: '(...)',
    info: '输出日志到 print 面板（table 自动转为单行 JSON）',
    boost: 8,
  }),
  snippetCompletion('report(${1})', {
    label: 'report',
    type: 'function',
    detail: '(val)',
    info: '覆盖式结构化结果输出到 report 面板',
    boost: 8,
  }),
  snippetCompletion('sleep(${1:1000})', {
    label: 'sleep',
    type: 'function',
    detail: '(ms)',
    info: '休眠指定毫秒数；点击停止时立即唤醒正常返回',
    boost: 8,
  }),
  { label: 'engine', type: 'namespace', detail: '内置模块', info: '数据引擎读写模块 (list/browse/query/mutate/stream)', boost: 7 },
  { label: 'timer', type: 'namespace', detail: '内置模块', info: '定时器模块 (after/every/cron)', boost: 7 },
  { label: 'json', type: 'namespace', detail: '内置模块', info: 'JSON 编解码模块 (encode/decode)', boost: 7 },
  { label: 'os', type: 'namespace', detail: '安全时间库', info: 'os.time / os.clock / os.date / os.difftime' },
  { label: 'string', type: 'namespace', detail: '标准库' },
  { label: 'table', type: 'namespace', detail: '标准库' },
  { label: 'math', type: 'namespace', detail: '标准库' },
  { label: 'coroutine', type: 'namespace', detail: '标准库' },
  // Lua 5.1 常用全局函数
  { label: 'ipairs', type: 'function', detail: '(t)' },
  { label: 'pairs', type: 'function', detail: '(t)' },
  { label: 'next', type: 'function', detail: '(table, index?)' },
  { label: 'tonumber', type: 'function', detail: '(e, base?)' },
  { label: 'tostring', type: 'function', detail: '(e)' },
  { label: 'type', type: 'function', detail: '(v)' },
  { label: 'pcall', type: 'function', detail: '(f, ...)' },
  { label: 'xpcall', type: 'function', detail: '(f, err)' },
  { label: 'error', type: 'function', detail: '(message, level?)' },
  { label: 'assert', type: 'function', detail: '(v, message?)' },
  { label: 'select', type: 'function', detail: '(index, ...)' },
  { label: 'unpack', type: 'function', detail: '(list, i?, j?)' },
  { label: 'setmetatable', type: 'function', detail: '(table, metatable)' },
  { label: 'getmetatable', type: 'function', detail: '(object)' },
  // Lua 5.1 关键字
  ...[
    'local',
    'function',
    'return',
    'if',
    'then',
    'elseif',
    'else',
    'end',
    'for',
    'in',
    'do',
    'while',
    'repeat',
    'until',
    'break',
    'and',
    'or',
    'not',
    'true',
    'false',
    'nil',
  ].map((kw): Completion => ({ label: kw, type: 'keyword' })),
]

function luaCompletionSource(context: CompletionContext): CompletionResult | null {
  // 1. 模块成员补全：如 engine. / timer. / json. / os. / string. / table. / math.
  const member = context.matchBefore(/\b([a-zA-Z_]\w*)\.(\w*)$/)
  if (member) {
    const dotIdx = member.text.indexOf('.')
    const modName = member.text.slice(0, dotIdx)
    const options = MODULE_MEMBERS[modName]
    if (options) {
      return {
        from: member.from + dotIdx + 1,
        options,
        validFor: /^\w*$/,
      }
    }
    return null
  }

  // 2. 全局符号 / 关键字补全
  const word = context.matchBefore(/\b[a-zA-Z_]\w*$/)
  if (!word && !context.explicit) return null
  return {
    from: word ? word.from : context.pos,
    options: GLOBAL_COMPLETIONS,
    validFor: /^\w*$/,
  }
}

export const luaAutocompletion = autocompletion({
  override: [luaCompletionSource],
  activateOnTyping: true,
})
