// 日期工具：生成 YYYY-MM-DD，及统计页时间范围预设。
function toDateStr(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
}

// 按预设返回 [begin, end]（均为 YYYY-MM-DD）。
export function rangeByPreset(preset: number): [string, string] {
  const today = new Date()
  const end = new Date(today)
  const begin = new Date(today)

  switch (preset) {
    case 1: // 今日
      break
    case 2: // 近7天
      begin.setDate(today.getDate() - 6)
      break
    case 3: // 近30天
      begin.setDate(today.getDate() - 29)
      break
    case 4: {
      // 本周（周一为起点）
      const day = today.getDay() || 7
      begin.setDate(today.getDate() - day + 1)
      break
    }
    case 5: // 本月
      begin.setDate(1)
      break
    default:
      begin.setDate(today.getDate() - 6)
  }
  return [toDateStr(begin), toDateStr(end)]
}

// 把逗号分隔字符串转数组（后端统计接口返回格式）。
export function splitCsv(s: string | undefined): string[] {
  if (!s) return []
  return s.split(',')
}
