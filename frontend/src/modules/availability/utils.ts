import type { EntryView } from './api'

export const DAY_INDICES = [0, 1, 2, 3, 4, 5, 6] as const

export function parseISODateLocal(dateStr: string): Date | null {
  const [y, m, d] = dateStr.split('-').map(Number)
  if (!y || !m || !d) return null
  return new Date(y, m - 1, d)
}

export function formatISODateLocal(date: Date): string {
  const y = String(date.getFullYear())
  const m = String(date.getMonth() + 1).padStart(2, '0')
  const d = String(date.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

export function formatDateDMY(dateStr: string): string {
  const [y, m, d] = dateStr.split('-')
  if (!y || !m || !d) return dateStr
  return `${d}/${m}/${y}`
}

export function formatWeekRange(weekStart: string): string {
  const start = parseISODateLocal(weekStart)
  if (!start) return weekStart
  const end = new Date(start.getFullYear(), start.getMonth(), start.getDate() + 6)
  return `${formatDateDMY(weekStart)} – ${formatDateDMY(formatISODateLocal(end))}`
}

export function getCurrentMondayISO(now: Date = new Date()): string {
  const dow = (now.getDay() + 6) % 7 // 0 = Monday .. 6 = Sunday
  const monday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - dow)
  return formatISODateLocal(monday)
}

export function isMondayISO(dateStr: string): boolean {
  const d = parseISODateLocal(dateStr)
  if (!d) return false
  return d.getDay() === 1
}

export function formatHours(value: number): string {
  const rounded = Math.round(value * 10) / 10
  return `${String(rounded).replace('.', ',')} h`
}

export function sumDayHours(entries: Array<{ dia: number; durada_hores: number }>, dia: number) {
  return entries.filter((e) => e.dia === dia).reduce((acc, e) => acc + e.durada_hores, 0)
}

export function isValidHalfHourStep(value: number): boolean {
  return (
    Number.isFinite(value) &&
    value >= 0.5 &&
    value <= 24 &&
    Math.abs(value * 2 - Math.round(value * 2)) < 1e-9
  )
}

export function groupEntriesByDay(entries: EntryView[]): Record<number, EntryView[]> {
  const grouped: Record<number, EntryView[]> = { 0: [], 1: [], 2: [], 3: [], 4: [], 5: [], 6: [] }
  for (const e of entries) {
    if (!grouped[e.dia]) grouped[e.dia] = []
    grouped[e.dia].push(e)
  }
  for (const d of DAY_INDICES) {
    grouped[d].sort((a, b) => a.ordre - b.ordre)
  }
  return grouped
}
