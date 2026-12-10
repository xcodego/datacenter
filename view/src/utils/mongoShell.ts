/** Mongo shell 风格 JS：db.col.find / aggregate / insert / update / delete */

export type MongoParsed =
  | {
      kind: 'find'
      collection: string
      filter: unknown
      projection?: unknown
      limit?: number
      skip?: number
      sort?: unknown
      findOne?: boolean
    }
  | {
      kind: 'aggregate'
      collection: string
      pipeline: unknown[]
      limit?: number
    }
  | {
      kind: 'count'
      collection: string
      filter: unknown
    }
  | {
      kind: 'distinct'
      collection: string
      field: string
      filter?: unknown
    }
  | {
      kind: 'insertOne'
      collection: string
      document: unknown
    }
  | {
      kind: 'insertMany'
      collection: string
      documents: unknown[]
    }
  | {
      kind: 'updateOne' | 'updateMany'
      collection: string
      filter: unknown
      update: unknown
    }
  | {
      kind: 'deleteOne' | 'deleteMany'
      collection: string
      filter: unknown
    }
  | {
      kind: 'replaceOne'
      collection: string
      filter: unknown
      replacement: unknown
    }
  | {
      kind: 'createIndex'
      collection: string
      keys: unknown
      options?: unknown
    }
  | {
      kind: 'dropIndex'
      collection: string
      index: string
    }

const READ_KINDS = new Set(['find', 'aggregate', 'count', 'distinct'])

export function isMongoRead(p: MongoParsed): boolean {
  return READ_KINDS.has(p.kind)
}

function stripComments(src: string): string {
  return src
    .replace(/\/\*[\s\S]*?\*\//g, ' ')
    .replace(/(^|[^:])\/\/[^\n]*/g, '$1')
}

/** 按 ; 拆分，忽略字符串/正则里的分号 */
export function splitMongoStatements(text: string): string[] {
  const src = stripComments(text)
  const out: string[] = []
  let cur = ''
  let quote: '"' | "'" | '`' | null = null
  let escape = false
  let depth = 0
  for (let i = 0; i < src.length; i++) {
    const ch = src[i]
    if (quote) {
      cur += ch
      if (escape) {
        escape = false
        continue
      }
      if (ch === '\\') {
        escape = true
        continue
      }
      if (ch === quote) quote = null
      continue
    }
    if (ch === '"' || ch === "'" || ch === '`') {
      quote = ch
      cur += ch
      continue
    }
    if (ch === '(' || ch === '[' || ch === '{') {
      depth++
      cur += ch
      continue
    }
    if (ch === ')' || ch === ']' || ch === '}') {
      depth = Math.max(0, depth - 1)
      cur += ch
      continue
    }
    if (ch === ';' && depth === 0) {
      const s = cur.trim()
      if (s) out.push(s)
      cur = ''
      continue
    }
    cur += ch
  }
  const last = cur.trim()
  if (last) out.push(last)
  return out
}

function matchParens(src: string, openIdx: number): number {
  if (src[openIdx] !== '(') return -1
  let depth = 0
  let quote: '"' | "'" | '`' | null = null
  let escape = false
  for (let i = openIdx; i < src.length; i++) {
    const ch = src[i]
    if (quote) {
      if (escape) {
        escape = false
        continue
      }
      if (ch === '\\') {
        escape = true
        continue
      }
      if (ch === quote) quote = null
      continue
    }
    if (ch === '"' || ch === "'" || ch === '`') {
      quote = ch
      continue
    }
    if (ch === '(') depth++
    else if (ch === ')') {
      depth--
      if (depth === 0) return i
    }
  }
  return -1
}

/** 顶层逗号拆参数 */
function splitArgs(argsSrc: string): string[] {
  const s = argsSrc.trim()
  if (!s) return []
  const parts: string[] = []
  let cur = ''
  let depth = 0
  let quote: '"' | "'" | '`' | null = null
  let escape = false
  for (let i = 0; i < s.length; i++) {
    const ch = s[i]
    if (quote) {
      cur += ch
      if (escape) {
        escape = false
        continue
      }
      if (ch === '\\') {
        escape = true
        continue
      }
      if (ch === quote) quote = null
      continue
    }
    if (ch === '"' || ch === "'" || ch === '`') {
      quote = ch
      cur += ch
      continue
    }
    if (ch === '(' || ch === '[' || ch === '{') {
      depth++
      cur += ch
      continue
    }
    if (ch === ')' || ch === ']' || ch === '}') {
      depth = Math.max(0, depth - 1)
      cur += ch
      continue
    }
    if (ch === ',' && depth === 0) {
      parts.push(cur.trim())
      cur = ''
      continue
    }
    cur += ch
  }
  if (cur.trim()) parts.push(cur.trim())
  return parts
}

function evalMongoExpr(src: string): unknown {
  const code = src.trim()
  if (!code) return undefined
  // eslint-disable-next-line no-new-func
  const fn = new Function(`
    const ObjectId = (id) => ({ $oid: String(id) });
    const ISODate = (s) => ({ $date: s != null && s !== '' ? new Date(s).toISOString() : new Date().toISOString() });
    const NumberInt = (n) => Number(n);
    // 超出 Number.MAX_SAFE_INTEGER 时保留字符串，避免 Long 丢精度
    const NumberLong = (n) => {
      const s = String(n);
      try {
        const bi = BigInt(s);
        if (bi > BigInt(Number.MAX_SAFE_INTEGER) || bi < BigInt(Number.MIN_SAFE_INTEGER)) return s;
      } catch {}
      return Number(s);
    };
    const NumberDecimal = (n) => String(n);
    const UUID = (s) => String(s);
    const MinKey = () => ({ $minKey: 1 });
    const MaxKey = () => ({ $maxKey: 1 });
    return (${code});
  `)
  return fn()
}

function parseCollectionCall(stmt: string): { collection: string; rest: string } | null {
  const s = stmt.trim()
  const getCol = /^db\.getCollection\s*\(\s*(['"`])([^'"`]+)\1\s*\)\s*/.exec(s)
  if (getCol) {
    return { collection: getCol[2], rest: s.slice(getCol[0].length) }
  }
  const m = /^db\.([A-Za-z_][\w]*)\s*/.exec(s)
  if (m) {
    return { collection: m[1], rest: s.slice(m[0].length) }
  }
  return null
}

type ChainCall = { method: string; args: string[] }

function parseChain(rest: string): ChainCall[] {
  const calls: ChainCall[] = []
  let s = rest.trim()
  while (s.startsWith('.')) {
    s = s.slice(1).trim()
    const nameMatch = /^([A-Za-z_][\w]*)\s*/.exec(s)
    if (!nameMatch) break
    const method = nameMatch[1]
    s = s.slice(nameMatch[0].length)
    if (!s.startsWith('(')) {
      throw new Error(`期望 ${method}(...)`)
    }
    const end = matchParens(s, 0)
    if (end < 0) throw new Error(`${method}(...) 括号不匹配`)
    const argsSrc = s.slice(1, end)
    calls.push({ method, args: splitArgs(argsSrc) })
    s = s.slice(end + 1).trim()
  }
  if (s) throw new Error(`无法解析的尾部：${s.slice(0, 60)}`)
  return calls
}

export function parseMongoShell(stmt: string): MongoParsed {
  const raw = stmt.trim().replace(/;+\s*$/, '')
  if (!raw) throw new Error('语句为空')
  if (!/^db\./.test(raw)) {
    throw new Error('请使用 mongo shell 语法，例如 db.users.find({}).limit(100)')
  }
  const col = parseCollectionCall(raw)
  if (!col) throw new Error('无法解析 collection，试试 db.col.find({}) 或 db.getCollection("a-b").find({})')
  const calls = parseChain(col.rest)
  if (!calls.length) throw new Error('缺少方法，例如 .find({}) / .aggregate([...])')

  const head = calls[0]
  const chain = calls.slice(1)
  let limit: number | undefined
  let skip: number | undefined
  let sort: unknown
  for (const c of chain) {
    const m = c.method.toLowerCase()
    if (m === 'limit') {
      limit = Number(evalMongoExpr(c.args[0] ?? '0'))
    } else if (m === 'skip') {
      skip = Number(evalMongoExpr(c.args[0] ?? '0'))
    } else if (m === 'sort') {
      sort = evalMongoExpr(c.args[0] ?? '{}')
    } else if (m === 'pretty' || m === 'toarray' || m === 'explain') {
      // ignore display helpers
    } else {
      throw new Error(`不支持链式方法 .${c.method}()`)
    }
  }

  const method = head.method
  const args = head.args

  switch (method) {
    case 'find': {
      const filter = args[0] != null && args[0] !== '' ? evalMongoExpr(args[0]) : {}
      const projection = args[1] != null && args[1] !== '' ? evalMongoExpr(args[1]) : undefined
      return {
        kind: 'find',
        collection: col.collection,
        filter: filter ?? {},
        projection,
        limit: limit ?? 100,
        skip,
        sort,
      }
    }
    case 'findOne': {
      const filter = args[0] != null && args[0] !== '' ? evalMongoExpr(args[0]) : {}
      const projection = args[1] != null && args[1] !== '' ? evalMongoExpr(args[1]) : undefined
      return {
        kind: 'find',
        collection: col.collection,
        filter: filter ?? {},
        projection,
        limit: 1,
        findOne: true,
        sort,
      }
    }
    case 'aggregate': {
      const pipeline = args[0] != null && args[0] !== '' ? evalMongoExpr(args[0]) : []
      if (!Array.isArray(pipeline)) throw new Error('aggregate 参数必须是数组')
      return {
        kind: 'aggregate',
        collection: col.collection,
        pipeline,
        limit: limit ?? 1000,
      }
    }
    case 'countDocuments':
    case 'count': {
      const filter = args[0] != null && args[0] !== '' ? evalMongoExpr(args[0]) : {}
      return { kind: 'count', collection: col.collection, filter: filter ?? {} }
    }
    case 'distinct': {
      if (!args[0]) throw new Error('distinct 需要字段名，例如 db.col.distinct("name")')
      const field = String(evalMongoExpr(args[0]))
      const filter = args[1] != null && args[1] !== '' ? evalMongoExpr(args[1]) : undefined
      return { kind: 'distinct', collection: col.collection, field, filter }
    }
    case 'insertOne': {
      if (!args[0]) throw new Error('insertOne 需要文档')
      return { kind: 'insertOne', collection: col.collection, document: evalMongoExpr(args[0]) }
    }
    case 'insertMany': {
      const docs = args[0] != null ? evalMongoExpr(args[0]) : []
      if (!Array.isArray(docs)) throw new Error('insertMany 参数必须是数组')
      return { kind: 'insertMany', collection: col.collection, documents: docs }
    }
    case 'updateOne':
    case 'updateMany': {
      if (args.length < 2) throw new Error(`${method}(filter, update) 需要两个参数`)
      return {
        kind: method,
        collection: col.collection,
        filter: evalMongoExpr(args[0]),
        update: evalMongoExpr(args[1]),
      }
    }
    case 'deleteOne':
    case 'deleteMany': {
      if (!args[0]) throw new Error(`${method} 需要 filter`)
      return {
        kind: method,
        collection: col.collection,
        filter: evalMongoExpr(args[0]),
      }
    }
    case 'replaceOne': {
      if (args.length < 2) throw new Error('replaceOne(filter, replacement) 需要两个参数')
      return {
        kind: 'replaceOne',
        collection: col.collection,
        filter: evalMongoExpr(args[0]),
        replacement: evalMongoExpr(args[1]),
      }
    }
    case 'createIndex': {
      if (!args[0]) throw new Error('createIndex 需要 keys，例如 db.col.createIndex({ a: 1 })')
      const keys = evalMongoExpr(args[0])
      if (!keys || typeof keys !== 'object' || Array.isArray(keys)) {
        throw new Error('createIndex 的 keys 必须是对象')
      }
      const options = args[1] != null && args[1] !== '' ? evalMongoExpr(args[1]) : undefined
      return { kind: 'createIndex', collection: col.collection, keys, options }
    }
    case 'dropIndex': {
      if (!args[0]) throw new Error('dropIndex 需要索引名')
      return { kind: 'dropIndex', collection: col.collection, index: String(evalMongoExpr(args[0])) }
    }
    default:
      throw new Error(`暂不支持 db.${col.collection}.${method}(...)`)
  }
}

export function validateMongoShell(text: string): string | null {
  const stmts = splitMongoStatements(text)
  if (!stmts.length) return '查询内容为空'
  for (const s of stmts) {
    try {
      parseMongoShell(s)
    } catch (e: any) {
      return e?.message || String(e)
    }
  }
  return null
}
