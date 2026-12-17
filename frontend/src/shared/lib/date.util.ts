const DAY_MS = 24 * 60 * 60 * 1000

// "YYYY-MM-DD" parsed as UTC so timezones never shift the day
function parseIsoDate(value: string): number | null {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return null
  const time = Date.parse(`${value}T00:00:00Z`)
  return Number.isNaN(time) ? null : time
}

export function todayIso(): string {
  const now = new Date()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${now.getFullYear()}-${month}-${day}`
}

export function nightsBetween(checkIn: string, checkOut: string): number | null {
  const start = parseIsoDate(checkIn)
  const end = parseIsoDate(checkOut)
  if (start === null || end === null || end <= start) return null
  return Math.round((end - start) / DAY_MS)
}

export function formatDisplayDate(value: string): string {
  const time = parseIsoDate(value)
  if (time === null) return value
  return new Intl.DateTimeFormat(undefined, {
    day: 'numeric',
    month: 'short',
    timeZone: 'UTC',
  }).format(time)
}

export function toApiDate(value: string): string {
  const [year, month, day] = value.split('-')
  return `${day}-${month}-${year}`
}

export function pluralize(count: number, singular: string, plural = `${singular}s`): string {
  return `${count} ${count === 1 ? singular : plural}`
}
