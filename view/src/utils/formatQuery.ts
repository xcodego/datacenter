/**
 * Query 编辑器格式化工具：支持 SQL、Redis 命令、ES Dev Tools / DSL。
 */

export type FormatResult =
  | { ok: true; text: string }
  | { ok: false; error: string }

/** 校验并格式化 SQL */
export function formatSQLChecked(source: string): FormatResult {
  const err = validateSQL(source)
  if (err) return { ok: false, error: err }
  return { ok: true, text: formatSQL(source) }
}

function validateSQL(source: string): string | null {
  const raw = source.replace(/\r\n?/g, '\n').trim()
  if (!raw) return '选中内容为空'
  let i = 0
  let paren = 0
  while (i < raw.length) {
    const ch = raw[i]
    if (ch === "'" || ch === '"' || ch === '`') {
      const q = ch
      i++
      let closed = false
      while (i < raw.length) {
        if (raw[i] === '\\') {
          i += 2
          continue
        }
        if (raw[i] === q) {
          if (raw[i + 1] === q) {
            i += 2
            continue
          }
          i++
          closed = true
          break
        }
        i++
      }
      if (!closed) return `SQL 语法错误：存在未闭合的引号 ${q}`
      continue
    }
    if (ch === '-' && raw[i + 1] === '-') {
      while (i < raw.length && raw[i] !== '\n') i++
      continue
    }
    if (ch === '/' && raw[i + 1] === '*') {
      i += 2
      let closed = false
      while (i < raw.length) {
        if (raw[i] === '*' && raw[i + 1] === '/') {
          i += 2
          closed = true
          break
        }
        i++
      }
      if (!closed) return 'SQL 语法错误：存在未闭合的块注释 /* ... */'
      continue
    }
    if (ch === '(') paren++
    else if (ch === ')') {
      paren--
      if (paren < 0) return 'SQL 语法错误：存在多余的右括号 )'
    }
    i++
  }
  if (paren > 0) return `SQL 语法错误：有 ${paren} 个左括号 ( 未闭合`
  return null
}

/** 格式化 SQL（保护引号字符串与注释，主要子句换行缩进，多语句按分号空行分隔） */
export function formatSQL(source: string): string {
  const raw = source.replace(/\r\n?/g, '\n').trim()
  if (!raw) return ''

  // 先按分号切分多条 SQL（忽略字符串与注释内的分号）
  const stmts = splitSQLPreserve(raw)
  return stmts.map((s) => formatSingleSQL(s)).join('\n\n')
}

function splitSQLPreserve(src: string): string[] {
  const out: string[] = []
  let start = 0
  let i = 0
  while (i < src.length) {
    const ch = src[i]
    if (ch === "'" || ch === '"' || ch === '`') {
      const q = ch
      i++
      while (i < src.length) {
        if (src[i] === '\\') {
          i += 2
          continue
        }
        if (src[i] === q) {
          if (src[i + 1] === q) {
            i += 2
            continue
          }
          i++
          break
        }
        i++
      }
      continue
    }
    if (ch === '-' && src[i + 1] === '-') {
      while (i < src.length && src[i] !== '\n') i++
      continue
    }
    if (ch === '/' && src[i + 1] === '*') {
      i += 2
      while (i < src.length && !(src[i] === '*' && src[i + 1] === '/')) i++
      i += 2
      continue
    }
    if (ch === ';') {
      const part = src.slice(start, i + 1).trim()
      if (part) out.push(part)
      start = i + 1
    }
    i++
  }
  const tail = src.slice(start).trim()
  if (tail) out.push(tail)
  return out
}

const SQL_CLAUSE_MULTI = [
  'LEFT OUTER JOIN',
  'RIGHT OUTER JOIN',
  'FULL OUTER JOIN',
  'LEFT JOIN',
  'RIGHT JOIN',
  'INNER JOIN',
  'FULL JOIN',
  'CROSS JOIN',
  'GROUP BY',
  'ORDER BY',
  'UNION ALL',
  'INSERT INTO',
  'DELETE FROM',
]

const SQL_CLAUSE_SINGLE = new Set([
  'SELECT',
  'FROM',
  'WHERE',
  'JOIN',
  'ON',
  'HAVING',
  'LIMIT',
  'OFFSET',
  'UNION',
  'VALUES',
  'SET',
  'UPDATE',
])

const SQL_SUB_CLAUSE = new Set(['AND', 'OR'])

type SQLTok = { kind: 'word' | 'str' | 'comment' | 'punct' | 'ws'; value: string }

function tokenizeSQL(src: string): SQLTok[] {
  const toks: SQLTok[] = []
  let i = 0
  while (i < src.length) {
    const ch = src[i]
    if (/\s/.test(ch)) {
      let j = i + 1
      while (j < src.length && /\s/.test(src[j])) j++
      toks.push({ kind: 'ws', value: src.slice(i, j) })
      i = j
      continue
    }
    if (ch === '-' && src[i + 1] === '-') {
      let j = i + 2
      while (j < src.length && src[j] !== '\n') j++
      toks.push({ kind: 'comment', value: src.slice(i, j) })
      i = j
      continue
    }
    if (ch === '/' && src[i + 1] === '*') {
      let j = i + 2
      while (j < src.length && !(src[j] === '*' && src[j + 1] === '/')) j++
      j = Math.min(src.length, j + 2)
      toks.push({ kind: 'comment', value: src.slice(i, j) })
      i = j
      continue
    }
    if (ch === "'" || ch === '"' || ch === '`') {
      const q = ch
      let j = i + 1
      while (j < src.length) {
        if (src[j] === '\\') {
          j += 2
          continue
        }
        if (src[j] === q) {
          if (src[j + 1] === q) {
            j += 2
            continue
          }
          j++
          break
        }
        j++
      }
      toks.push({ kind: 'str', value: src.slice(i, j) })
      i = j
      continue
    }
    if (/[A-Za-z_]/.test(ch)) {
      let j = i + 1
      while (j < src.length && /[A-Za-z0-9_$]/.test(src[j])) j++
      toks.push({ kind: 'word', value: src.slice(i, j) })
      i = j
      continue
    }
    toks.push({ kind: 'punct', value: ch })
    i++
  }
  return toks
}

function formatSingleSQL(src: string): string {
  const rawToks = tokenizeSQL(src)
  // 去掉多余空白，保留非空白 token
  const toks = rawToks.filter((t) => t.kind !== 'ws')
  if (!toks.length) return ''

  let out = ''
  let parenDepth = 0

  const appendSpaceIfNeeded = () => {
    if (!out || out.endsWith('\n') || out.endsWith(' ') || out.endsWith('(') || out.endsWith('.')) return
    out += ' '
  }

  for (let i = 0; i < toks.length; i++) {
    const t = toks[i]

    if (t.kind === 'comment') {
      if (out && !out.endsWith('\n')) out += '\n'
      out += t.value + '\n'
      continue
    }

    if (t.kind === 'word' && parenDepth === 0) {
      // 检查多词关键字
      let matchedMulti = ''
      let matchedLen = 0
      for (const phrase of SQL_CLAUSE_MULTI) {
        const parts = phrase.split(' ')
        if (i + parts.length <= toks.length) {
          let ok = true
          for (let k = 0; k < parts.length; k++) {
            if (toks[i + k].kind !== 'word' || toks[i + k].value.toUpperCase() !== parts[k]) {
              ok = false
              break
            }
          }
          if (ok) {
            matchedMulti = phrase
            matchedLen = parts.length
            break
          }
        }
      }
      if (matchedMulti) {
        if (out && !out.endsWith('\n')) out = out.replace(/[ \t]+$/, '') + '\n'
        out += matchedMulti
        i += matchedLen - 1
        continue
      }

      const up = t.value.toUpperCase()
      if (SQL_CLAUSE_SINGLE.has(up)) {
        if (out && !out.endsWith('\n')) out = out.replace(/[ \t]+$/, '') + '\n'
        out += up
        continue
      }
      if (SQL_SUB_CLAUSE.has(up)) {
        if (out && !out.endsWith('\n')) out = out.replace(/[ \t]+$/, '') + '\n  '
        out += up
        continue
      }
    }

    if (t.kind === 'punct') {
      if (t.value === '(') {
        parenDepth++
        const prev = i > 0 ? toks[i - 1] : null
        // 函数调用名后不加空格，关键字后加空格
        if (prev && prev.kind === 'word' && (SQL_CLAUSE_SINGLE.has(prev.value.toUpperCase()) || SQL_SUB_CLAUSE.has(prev.value.toUpperCase()))) {
          appendSpaceIfNeeded()
        }
        out += '('
        continue
      }
      if (t.value === ')') {
        parenDepth = Math.max(0, parenDepth - 1)
        out = out.replace(/[ \t]+$/, '') + ')'
        continue
      }
      if (t.value === ',') {
        out = out.replace(/[ \t]+$/, '') + ', '
        continue
      }
      if (t.value === ';') {
        out = out.replace(/[ \t]+$/, '') + ';'
        continue
      }
      if (t.value === '.') {
        out = out.replace(/[ \t]+$/, '') + '.'
        continue
      }
    }

    appendSpaceIfNeeded()
    out += t.value
  }

  return out
    .split('\n')
    .map((l) => l.replace(/[ \t]+$/, ''))
    .join('\n')
    .trim()
}

/** 校验并格式化 Redis 命令 */
export function formatRedisChecked(source: string): FormatResult {
  const lines = source.replace(/\r\n?/g, '\n').split('\n')
  let hasCmd = false
  for (let idx = 0; idx < lines.length; idx++) {
    const trimmed = lines[idx].trim()
    if (!trimmed || trimmed.startsWith('#') || trimmed.startsWith('//') || trimmed.startsWith('--')) {
      continue
    }
    hasCmd = true
    const err = validateRedisLine(trimmed, idx + 1)
    if (err) return { ok: false, error: err }
  }
  if (!hasCmd) return { ok: false, error: '选中内容中没有可格式化的 Redis 命令' }
  return { ok: true, text: formatRedis(source) }
}

function validateRedisLine(line: string, lineNo: number): string | null {
  let i = 0
  let firstTok = ''
  while (i < line.length) {
    while (i < line.length && /\s/.test(line[i])) i++
    if (i >= line.length) break
    const ch = line[i]
    if (ch === '"' || ch === "'") {
      const q = ch
      i++
      let closed = false
      while (i < line.length) {
        if (line[i] === '\\') {
          i += 2
          continue
        }
        if (line[i] === q) {
          i++
          closed = true
          break
        }
        i++
      }
      if (!closed) return `第 ${lineNo} 行 Redis 语法错误：存在未闭合的引号 ${q}`
      if (!firstTok) firstTok = q
    } else {
      let j = i + 1
      while (j < line.length && !/\s/.test(line[j])) j++
      if (!firstTok) firstTok = line.slice(i, j)
      i = j
    }
  }
  if (!/^[A-Za-z][A-Za-z0-9_.:-]*$/.test(firstTok)) {
    return `第 ${lineNo} 行 Redis 语法错误：无效的命令名 "${firstTok}"`
  }
  return null
}

/** 格式化 Redis 命令：命令名大写、参数单空格分隔，保护引号字符串与注释行 */
export function formatRedis(source: string): string {
  const lines = source.replace(/\r\n?/g, '\n').split('\n')
  const out: string[] = []
  let prevBlank = false

  for (const raw of lines) {
    const trimmed = raw.trim()
    if (!trimmed) {
      if (!prevBlank && out.length > 0) {
        out.push('')
        prevBlank = true
      }
      continue
    }
    prevBlank = false
    if (trimmed.startsWith('#') || trimmed.startsWith('//') || trimmed.startsWith('--')) {
      out.push(trimmed)
      continue
    }
    const parts = splitRedisLine(trimmed)
    if (parts.length > 0) {
      parts[0] = parts[0].toUpperCase()
      out.push(parts.join(' '))
    } else {
      out.push(trimmed)
    }
  }
  while (out.length > 0 && out[out.length - 1] === '') out.pop()
  return out.join('\n')
}

function splitRedisLine(line: string): string[] {
  const parts: string[] = []
  let i = 0
  while (i < line.length) {
    while (i < line.length && /\s/.test(line[i])) i++
    if (i >= line.length) break
    const ch = line[i]
    if (ch === '"' || ch === "'") {
      const q = ch
      let j = i + 1
      while (j < line.length) {
        if (line[j] === '\\') {
          j += 2
          continue
        }
        if (line[j] === q) {
          j++
          break
        }
        j++
      }
      parts.push(line.slice(i, j))
      i = j
    } else {
      let j = i + 1
      while (j < line.length && !/\s/.test(line[j])) j++
      parts.push(line.slice(i, j))
      i = j
    }
  }
  return parts
}

const ES_HTTP_LINE = /^(GET|POST|PUT|DELETE|HEAD|PATCH)\s+(.+)$/i

/** 校验并格式化 ES Dev Tools / JSON DSL */
export function formatEsDSLChecked(source: string): FormatResult {
  const normalized = source.replace(/\r\n?/g, '\n').trim()
  if (!normalized) return { ok: false, error: '选中内容为空' }

  if (normalized.startsWith('{') || normalized.startsWith('[')) {
    try {
      return { ok: true, text: JSON.stringify(JSON.parse(normalized), null, 2) }
    } catch (e: any) {
      return { ok: false, error: `ES DSL JSON 语法错误：${e?.message || String(e)}` }
    }
  }

  const lines = normalized.split('\n')
  const blocks: { head: string; bodyLines: string[] }[] = []
  let current: { head: string; bodyLines: string[] } | null = null

  for (let idx = 0; idx < lines.length; idx++) {
    const trimmed = lines[idx].trim()
    const m = trimmed.match(ES_HTTP_LINE)
    if (m) {
      if (current) blocks.push(current)
      current = { head: `${m[1].toUpperCase()} ${m[2].trim()}`, bodyLines: [] }
    } else if (current) {
      current.bodyLines.push(lines[idx])
    } else if (trimmed) {
      return {
        ok: false,
        error: `第 ${idx + 1} 行 ES Dev Tools 语法错误：首行应为 "GET/POST/PUT/DELETE /path" 或合法 JSON`,
      }
    }
  }
  if (current) blocks.push(current)
  if (!blocks.length) return { ok: false, error: '选中内容为空' }

  const formattedBlocks: string[] = []
  for (const b of blocks) {
    const bodyRaw = b.bodyLines.join('\n').trim()
    if (!bodyRaw) {
      formattedBlocks.push(b.head)
      continue
    }
    try {
      const formatted = JSON.stringify(JSON.parse(bodyRaw), null, 2)
      formattedBlocks.push(`${b.head}\n${formatted}`)
    } catch (e: any) {
      return { ok: false, error: `请求 "${b.head}" 的 JSON 语法错误：${e?.message || String(e)}` }
    }
  }
  return { ok: true, text: formattedBlocks.join('\n\n') }
}

/** 格式化 ES Dev Tools / JSON DSL */
export function formatEsDSL(source: string): string {
  const normalized = source.replace(/\r\n?/g, '\n').trim()
  if (!normalized) return ''

  // 如果是纯 JSON，直接格式化
  if (normalized.startsWith('{') || normalized.startsWith('[')) {
    try {
      return JSON.stringify(JSON.parse(normalized), null, 2)
    } catch {
      return normalized
    }
  }

  // 按 Dev Tools 块（METHOD /path + 可选 JSON body）逐段格式化
  const lines = normalized.split('\n')
  const blocks: { head: string; bodyLines: string[] }[] = []
  let current: { head: string; bodyLines: string[] } | null = null

  for (const line of lines) {
    const m = line.trim().match(ES_HTTP_LINE)
    if (m) {
      if (current) blocks.push(current)
      current = { head: `${m[1].toUpperCase()} ${m[2].trim()}`, bodyLines: [] }
    } else if (current) {
      current.bodyLines.push(line)
    } else if (line.trim()) {
      current = { head: line.trim(), bodyLines: [] }
    }
  }
  if (current) blocks.push(current)

  return blocks
    .map((b) => {
      const bodyRaw = b.bodyLines.join('\n').trim()
      if (!bodyRaw) return b.head
      try {
        const formatted = JSON.stringify(JSON.parse(bodyRaw), null, 2)
        return `${b.head}\n${formatted}`
      } catch {
        return `${b.head}\n${bodyRaw}`
      }
    })
    .join('\n\n')
}
