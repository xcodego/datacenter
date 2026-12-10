/** Parse JSON text without losing integers beyond Number.MAX_SAFE_INTEGER (kept as strings). */
export function parseJSONLossless(text: string): any {
  const max = BigInt(Number.MAX_SAFE_INTEGER)
  const min = BigInt(Number.MIN_SAFE_INTEGER)
  const marked = String(text).replace(
    /"(?:\\.|[^"\\])*"|(-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?)/g,
    (m, num?: string) => {
      if (num === undefined) return m
      if (/[.eE]/.test(num)) return m
      try {
        const bi = BigInt(num)
        if (bi > max || bi < min) return `"${num}"`
      } catch {
        /* keep as-is */
      }
      return m
    },
  )
  return JSON.parse(marked)
}
