/** 来自 config.yaml 的 title（服务端注入 index.html 的 <title>） */
export function getAppTitle(): string {
  const t = typeof document !== 'undefined' ? document.title.trim() : ''
  return t || '数据中心'
}
