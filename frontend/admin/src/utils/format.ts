// 表格时间列格式化：把 ISO 时间转为 "YYYY-MM-DD HH:mm:ss"。
export function formatTime(value?: string | null): string {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(
    d.getMinutes(),
  )}:${pad(d.getSeconds())}`
}

// el-table column formatter 适配签名。
export function fmtTime(_row: unknown, _col: unknown, value: string): string {
  return formatTime(value)
}

// 金额格式化：保留两位小数。
export function fmtMoney(value: number | undefined): string {
  return `￥${Number(value || 0).toFixed(2)}`
}
