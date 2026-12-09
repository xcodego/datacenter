/**
 * 格式化/美化 RisingWave DDL（SHOW CREATE TABLE / MATERIALIZED VIEW / SINK）
 * 保持单引号字符串、双引号标识符与注释内容不变。
 */

interface Token {
  type: 'word' | 'string' | 'ident' | 'comment' | 'lparen' | 'rparen' | 'comma' | 'punct'
  value: string
  upper?: string
}

function tokenize(sql: string): Token[] {
  const tokens: Token[] = []
  let i = 0
  const n = sql.length

  while (i < n) {
    const ch = sql[i]!
    // whitespace
    if (/\s/.test(ch)) {
      i++
      continue
    }
    // line comment
    if (ch === '-' && sql[i + 1] === '-') {
      let j = i + 2
      while (j < n && sql[j] !== '\n') j++
      tokens.push({ type: 'comment', value: sql.slice(i, j) })
      i = j
      continue
    }
    // block comment
    if (ch === '/' && sql[i + 1] === '*') {
      let j = i + 2
      while (j < n && !(sql[j] === '*' && sql[j + 1] === '/')) j++
      j = Math.min(n, j + 2)
      tokens.push({ type: 'comment', value: sql.slice(i, j) })
      i = j
      continue
    }
    // single-quoted string
    if (ch === "'") {
      let j = i + 1
      while (j < n) {
        if (sql[j] === "'") {
          if (sql[j + 1] === "'") {
            j += 2
            continue
          }
          j++
          break
        }
        j++
      }
      tokens.push({ type: 'string', value: sql.slice(i, j) })
      i = j
      continue
    }
    // double-quoted identifier
    if (ch === '"') {
      let j = i + 1
      while (j < n) {
        if (sql[j] === '"') {
          if (sql[j + 1] === '"') {
            j += 2
            continue
          }
          j++
          break
        }
        j++
      }
      tokens.push({ type: 'ident', value: sql.slice(i, j) })
      i = j
      continue
    }
    if (ch === '(') {
      tokens.push({ type: 'lparen', value: '(' })
      i++
      continue
    }
    if (ch === ')') {
      tokens.push({ type: 'rparen', value: ')' })
      i++
      continue
    }
    if (ch === ',') {
      tokens.push({ type: 'comma', value: ',' })
      i++
      continue
    }
    // word (identifier / keyword / number)
    if (/[A-Za-z0-9_$]/.test(ch)) {
      let j = i + 1
      while (j < n && /[A-Za-z0-9_$]/.test(sql[j]!)) j++
      const val = sql.slice(i, j)
      tokens.push({ type: 'word', value: val, upper: val.toUpperCase() })
      i = j
      continue
    }
    // multi-char operators: ::, !=, <>, <=, >=, ->, ->>, ||
    const two = sql.slice(i, i + 2)
    const three = sql.slice(i, i + 3)
    if (three === '->>') {
      tokens.push({ type: 'punct', value: three })
      i += 3
      continue
    }
    if (['::', '!=', '<>', '<=', '>=', '->', '||'].includes(two)) {
      tokens.push({ type: 'punct', value: two })
      i += 2
      continue
    }
    tokens.push({ type: 'punct', value: ch })
    i++
  }

  return tokens
}

function needSpace(prev: Token | undefined, curr: Token): boolean {
  if (!prev) return false
  if (curr.type === 'comma' || curr.type === 'rparen') return false
  if (prev.type === 'lparen') return false
  if (curr.value === '.' || prev.value === '.') return false
  if (curr.value === '::' || prev.value === '::') return false
  if (curr.value === ';') return false
  if (curr.type === 'lparen') {
    // 关键字后的 '(' 保留空格，如 WITH (, IN (, VALUES (, ON (, AS (
    if (prev.type === 'word') {
      const kw = prev.upper || ''
      return [
        'WITH', 'AS', 'IN', 'NOT', 'AND', 'OR', 'ON', 'USING', 'VALUES',
        'ENCODE', 'OVER', 'FILTER', 'KEY', 'PARTITION', 'BY', 'EXISTS',
        'CASE', 'WHEN', 'THEN', 'ELSE', 'FROM', 'JOIN', 'WHERE', 'HAVING',
      ].includes(kw)
    }
    // 表名后（如 CREATE TABLE t (...)）由展开逻辑处理，这里默认不加空格
    return prev.type === 'punct'
  }
  return true
}

function matchWords(tokens: Token[], idx: number, words: string[]): boolean {
  for (let k = 0; k < words.length; k++) {
    const t = tokens[idx + k]
    if (!t || t.type !== 'word' || t.upper !== words[k]) return false
  }
  return true
}

function findMatchingParen(tokens: Token[], lparenIdx: number): number {
  let depth = 0
  for (let i = lparenIdx; i < tokens.length; i++) {
    if (tokens[i]!.type === 'lparen') depth++
    else if (tokens[i]!.type === 'rparen') {
      depth--
      if (depth === 0) return i
    }
  }
  return tokens.length - 1
}

function joinTokens(tokens: Token[]): string {
  let out = ''
  for (let i = 0; i < tokens.length; i++) {
    const t = tokens[i]!
    if (needSpace(tokens[i - 1], t)) out += ' '
    out += t.value
  }
  return out
}

function splitTopLevelCommas(tokens: Token[]): Token[][] {
  const parts: Token[][] = []
  let cur: Token[] = []
  let depth = 0
  for (const t of tokens) {
    if (t.type === 'lparen') depth++
    else if (t.type === 'rparen') depth--
    if (t.type === 'comma' && depth === 0) {
      parts.push(cur)
      cur = []
    } else {
      cur.push(t)
    }
  }
  if (cur.length > 0) parts.push(cur)
  return parts
}

const MAJOR_MULTI_CLAUSES: string[][] = [
  ['LEFT', 'OUTER', 'JOIN'],
  ['RIGHT', 'OUTER', 'JOIN'],
  ['FULL', 'OUTER', 'JOIN'],
  ['LEFT', 'JOIN'],
  ['RIGHT', 'JOIN'],
  ['INNER', 'JOIN'],
  ['FULL', 'JOIN'],
  ['CROSS', 'JOIN'],
  ['GROUP', 'BY'],
  ['ORDER', 'BY'],
  ['UNION', 'ALL'],
  ['ON', 'CONFLICT'],
  ['APPEND', 'ONLY'],
]

const MAJOR_SINGLE_CLAUSES = new Set([
  'SELECT',
  'FROM',
  'JOIN',
  'WHERE',
  'HAVING',
  'LIMIT',
  'OFFSET',
  'UNION',
  'INTERSECT',
  'EXCEPT',
  'WINDOW',
  'FORMAT',
  'ENCODE',
  'INCLUDE',
])

export function formatRisingWaveSQL(sql: string): string {
  const trimmed = (sql || '').trim()
  if (!trimmed) return ''

  const tokens = tokenize(trimmed)
  if (tokens.length === 0) return trimmed

  // 判断是否为 CREATE TABLE 语句，用于在表名后的首个 '(' 展开列定义
  const isCreateTable =
    matchWords(tokens, 0, ['CREATE', 'TABLE']) ||
    matchWords(tokens, 0, ['CREATE', 'SOURCE'])
  let tableColsExpanded = false

  const lines: string[] = []
  let currentLine = ''
  let prevToken: Token | undefined
  let inSelectList = false
  let inWhereOrHaving = false
  let depth = 0

  const flushLine = () => {
    const s = currentLine.trimEnd()
    if (s) lines.push(s)
    currentLine = ''
    prevToken = undefined
  }

  const appendToken = (t: Token, indent = '') => {
    if (!currentLine) {
      currentLine = indent + t.value
    } else {
      if (needSpace(prevToken, t)) currentLine += ' '
      currentLine += t.value
    }
    prevToken = t
  }

  let i = 0
  while (i < tokens.length) {
    const t = tokens[i]!

    // 处理需要展开的顶层括号块：
    // 1) CREATE TABLE / SOURCE 的列定义括号
    // 2) WITH (...)
    // 3) ENCODE <fmt> (...)
    if (t.type === 'lparen' && depth === 0) {
      const prev1 = tokens[i - 1]
      const prev2 = tokens[i - 2]
      const isWithBlock = prev1?.type === 'word' && prev1.upper === 'WITH'
      const isEncodeOpts = prev2?.type === 'word' && prev2.upper === 'ENCODE'
      const isTableCols = isCreateTable && !tableColsExpanded && !isWithBlock && !isEncodeOpts

      if (isTableCols || isWithBlock || isEncodeOpts) {
        const closeIdx = findMatchingParen(tokens, i)
        const inner = tokens.slice(i + 1, closeIdx)
        const items = splitTopLevelCommas(inner)
        if (isTableCols) tableColsExpanded = true

        if (items.length > 0) {
          if (currentLine && !currentLine.endsWith(' ')) currentLine += ' '
          currentLine += '('
          flushLine()
          for (let idx = 0; idx < items.length; idx++) {
            const itemStr = joinTokens(items[idx]!)
            const suffix = idx < items.length - 1 ? ',' : ''
            lines.push(`  ${itemStr}${suffix}`)
          }
          currentLine = ')'
          prevToken = tokens[closeIdx]
          i = closeIdx + 1
          continue
        }
      }
    }

    // 顶层关键字换行
    if (depth === 0 && t.type === 'word') {
      // 检查多词子句
      let matchedMulti: string[] | null = null
      for (const kw of MAJOR_MULTI_CLAUSES) {
        if (matchWords(tokens, i, kw)) {
          matchedMulti = kw
          break
        }
      }
      if (matchedMulti) {
        inSelectList = false
        inWhereOrHaving = false
        if (currentLine) flushLine()
        for (let k = 0; k < matchedMulti.length; k++) {
          appendToken(tokens[i + k]!)
        }
        i += matchedMulti.length
        continue
      }

      // WITH (...) 换行
      if (t.upper === 'WITH' && tokens[i + 1]?.type === 'lparen') {
        inSelectList = false
        inWhereOrHaving = false
        if (currentLine) flushLine()
        appendToken(t)
        i++
        continue
      }

      // AS SELECT / AS WITH 换行（视图/物化视图定义）
      if (
        t.upper === 'AS' &&
        tokens[i + 1]?.type === 'word' &&
        (tokens[i + 1]!.upper === 'SELECT' || tokens[i + 1]!.upper === 'WITH')
      ) {
        appendToken(t)
        flushLine()
        i++
        continue
      }

      // 单词主子句换行
      if (MAJOR_SINGLE_CLAUSES.has(t.upper || '')) {
        inSelectList = t.upper === 'SELECT'
        inWhereOrHaving = t.upper === 'WHERE' || t.upper === 'HAVING'
        if (currentLine) flushLine()
        appendToken(t)
        i++
        continue
      }

      // WHERE / HAVING 中的 AND / OR 换行缩进
      if (inWhereOrHaving && (t.upper === 'AND' || t.upper === 'OR')) {
        flushLine()
        appendToken(t, '  ')
        i++
        continue
      }
    }

    // SELECT 列表中的顶层逗号换行缩进
    if (depth === 0 && inSelectList && t.type === 'comma') {
      appendToken(t)
      flushLine()
      currentLine = '  '
      prevToken = undefined
      i++
      continue
    }

    if (t.type === 'lparen') depth++
    else if (t.type === 'rparen') depth = Math.max(0, depth - 1)

    appendToken(t)
    i++
  }

  flushLine()
  return lines.join('\n')
}
