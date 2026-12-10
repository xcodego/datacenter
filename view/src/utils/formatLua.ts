/**
 * 轻量 Lua 代码格式化器：
 * - 保留单/双引号字符串、长字符串 [[...]] / [=[...]=]、单行注释与长注释原样不破坏
 * - 按 Lua 语法块（function / then / do / repeat / { / ( 与 end / until / else / elseif / } / )）自动 2 空格缩进
 * - 去除行尾多余空白，连续空行压缩为最多 1 行
 */

type Token = { kind: 'word' | 'punct'; value: string }

function matchLongBracketOpen(s: string, pos: number): number {
  if (s[pos] !== '[') return -1
  let i = pos + 1
  while (i < s.length && s[i] === '=') i++
  if (i < s.length && s[i] === '[') {
    return i - pos - 1 // '=' 的个数
  }
  return -1
}

function matchLongBracketClose(s: string, pos: number, level: number): boolean {
  if (s[pos] !== ']') return false
  for (let k = 0; k < level; k++) {
    if (s[pos + 1 + k] !== '=') return false
  }
  return s[pos + 1 + level] === ']'
}

export function formatLua(source: string, indentUnit = '  '): string {
  const normalized = source.replace(/\r\n?/g, '\n')
  const rawLines = normalized.split('\n')
  const out: string[] = []

  let indent = 0
  // -1 表示不在多行长字符串/长注释中；>= 0 表示对应的 '=' 数量
  let longLevel = -1
  let prevBlank = false

  for (let lineIdx = 0; lineIdx < rawLines.length; lineIdx++) {
    const raw = rawLines[lineIdx]

    // 如果当前行处于多行长字符串/长注释内部，原样保留该行（不改缩进），只检测何时结束
    if (longLevel >= 0) {
      out.push(raw.replace(/[ \t]+$/, ''))
      prevBlank = false
      for (let i = 0; i < raw.length; i++) {
        if (matchLongBracketClose(raw, i, longLevel)) {
          i += longLevel + 1
          longLevel = -1
          break
        }
      }
      continue
    }

    const trimmed = raw.trim()
    if (trimmed === '') {
      if (!prevBlank && out.length > 0) {
        out.push('')
        prevBlank = true
      }
      continue
    }
    prevBlank = false

    // 扫描本行有效代码 token（忽略字符串和注释内容）
    const tokens: Token[] = []
    let i = 0
    while (i < trimmed.length) {
      const ch = trimmed[i]

      // 注释
      if (ch === '-' && trimmed[i + 1] === '-') {
        const lvl = matchLongBracketOpen(trimmed, i + 2)
        if (lvl >= 0) {
          i += 4 + lvl
          let closed = false
          while (i < trimmed.length) {
            if (matchLongBracketClose(trimmed, i, lvl)) {
              i += lvl + 2
              closed = true
              break
            }
            i++
          }
          if (!closed) {
            longLevel = lvl
            break
          }
          continue
        }
        // 单行注释，本行剩余忽略
        break
      }

      // 长字符串
      if (ch === '[') {
        const lvl = matchLongBracketOpen(trimmed, i)
        if (lvl >= 0) {
          i += 2 + lvl
          let closed = false
          while (i < trimmed.length) {
            if (matchLongBracketClose(trimmed, i, lvl)) {
              i += lvl + 2
              closed = true
              break
            }
            i++
          }
          if (!closed) {
            longLevel = lvl
            break
          }
          continue
        }
      }

      // 普通字符串
      if (ch === '"' || ch === "'") {
        const quote = ch
        i++
        while (i < trimmed.length) {
          if (trimmed[i] === '\\') {
            i += 2
            continue
          }
          if (trimmed[i] === quote) {
            i++
            break
          }
          i++
        }
        continue
      }

      // 标识符 / 关键字
      if (/[A-Za-z_]/.test(ch)) {
        let j = i + 1
        while (j < trimmed.length && /[A-Za-z0-9_]/.test(trimmed[j])) j++
        // 排除属性访问如 t.end / t:end
        const prevChar = i > 0 ? trimmed[i - 1] : ''
        if (prevChar !== '.' && prevChar !== ':') {
          tokens.push({ kind: 'word', value: trimmed.slice(i, j) })
        }
        i = j
        continue
      }

      if (ch === '{' || ch === '}' || ch === '(' || ch === ')') {
        tokens.push({ kind: 'punct', value: ch })
      }
      i++
    }

    // 计算行首回退缩进（如 end / until / else / elseif / } / )）
    let leadingDedents = 0
    for (const tok of tokens) {
      if (
        (tok.kind === 'word' &&
          (tok.value === 'end' ||
            tok.value === 'until' ||
            tok.value === 'else' ||
            tok.value === 'elseif')) ||
        (tok.kind === 'punct' && (tok.value === '}' || tok.value === ')'))
      ) {
        leadingDedents++
      } else {
        break
      }
    }

    const lineIndent = Math.max(0, indent - leadingDedents)
    out.push(indentUnit.repeat(lineIndent) + normalizeLuaLine(trimmed))

    // 计算本行对后续行的净缩进变化
    let delta = 0
    for (let t = 0; t < tokens.length; t++) {
      const tok = tokens[t]
      if (tok.kind === 'word') {
        if (
          tok.value === 'function' ||
          tok.value === 'then' ||
          tok.value === 'do' ||
          tok.value === 'repeat'
        ) {
          delta++
        } else if (tok.value === 'end' || tok.value === 'until') {
          delta--
        } else if (tok.value === 'elseif') {
          // elseif 会与同行的 then 配对，净变化为 0
          delta--
        }
      } else {
        if (tok.value === '{' || tok.value === '(') {
          delta++
        } else if (tok.value === '}' || tok.value === ')') {
          delta--
        }
      }
    }

    indent = Math.max(0, indent + delta)
  }

  // 去掉末尾多余空行
  while (out.length > 0 && out[out.length - 1] === '') {
    out.pop()
  }

  return out.join('\n')
}

/**
 * 规范化单行 Lua 代码的行内空白（保护字符串与注释原样不改动）：
 * - 代码区连续空白压缩为单个空格
 * - 逗号/分号前去空格、后留单空格
 * - ( [ 后去空格，) ] 前去空格
 */
function normalizeLuaLine(line: string): string {
  let res = ''
  let i = 0
  let pendingSpace = false

  const emitSpace = () => {
    if (res && !res.endsWith(' ') && !res.endsWith('(') && !res.endsWith('[')) {
      res += ' '
    }
  }

  while (i < line.length) {
    const ch = line[i]

    // 空白
    if (ch === ' ' || ch === '\t') {
      pendingSpace = true
      i++
      continue
    }

    // 注释：从 -- 到行尾或长注释结束原样保留
    if (ch === '-' && line[i + 1] === '-') {
      if (pendingSpace) emitSpace()
      pendingSpace = false
      const lvl = matchLongBracketOpen(line, i + 2)
      if (lvl >= 0) {
        let j = i + 4 + lvl
        while (j < line.length) {
          if (matchLongBracketClose(line, j, lvl)) {
            j += lvl + 2
            break
          }
          j++
        }
        res += line.slice(i, j)
        i = j
        continue
      }
      res += line.slice(i).replace(/[ \t]+$/, '')
      break
    }

    // 长字符串原样保留
    if (ch === '[') {
      const lvl = matchLongBracketOpen(line, i)
      if (lvl >= 0) {
        if (pendingSpace) emitSpace()
        pendingSpace = false
        let j = i + 2 + lvl
        while (j < line.length) {
          if (matchLongBracketClose(line, j, lvl)) {
            j += lvl + 2
            break
          }
          j++
        }
        res += line.slice(i, j)
        i = j
        continue
      }
    }

    // 普通字符串原样保留
    if (ch === '"' || ch === "'") {
      if (pendingSpace) emitSpace()
      pendingSpace = false
      const quote = ch
      let j = i + 1
      while (j < line.length) {
        if (line[j] === '\\') {
          j += 2
          continue
        }
        if (line[j] === quote) {
          j++
          break
        }
        j++
      }
      res += line.slice(i, j)
      i = j
      continue
    }

    // 逗号 / 分号：前去空格，后强制补单空格（除非后面紧跟结束符或行尾）
    if (ch === ',' || ch === ';') {
      res = res.replace(/[ \t]+$/, '') + ch
      pendingSpace = true
      i++
      continue
    }

    // 右括号：前去空格
    if (ch === ')' || ch === ']') {
      res = res.replace(/[ \t]+$/, '') + ch
      pendingSpace = false
      i++
      continue
    }

    // 左括号：保留其前必要空格，吞掉其后紧跟空格
    if (ch === '(' || ch === '[') {
      if (pendingSpace) emitSpace()
      pendingSpace = false
      res += ch
      i++
      continue
    }

    if (pendingSpace) {
      emitSpace()
      pendingSpace = false
    }
    res += ch
    i++
  }

  return res.replace(/[ \t]+$/, '')
}
