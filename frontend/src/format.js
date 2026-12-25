const plural = (n, one, few, many) => {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return one
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) return few
  return many
}

export const scrobblesWord = (n) => plural(n, 'прослушивание', 'прослушивания', 'прослушиваний')

export function number(value) {
  return new Intl.NumberFormat('ru-RU').format(value || 0)
}

export function playsLabel(count) {
  return `${number(count)} ${scrobblesWord(count)}`
}

function zoned(timezone) {
  return timezone ? { timeZone: timezone } : {}
}

export function timeAgo(iso, timezone) {
  if (!iso) return ''
  const date = new Date(iso)
  const seconds = Math.round((Date.now() - date.getTime()) / 1000)

  if (seconds < 60) return 'только что'
  const minutes = Math.round(seconds / 60)
  if (minutes < 60) return `${minutes} ${plural(minutes, 'минуту', 'минуты', 'минут')} назад`
  const hours = Math.round(minutes / 60)
  if (hours < 24) return `${hours} ${plural(hours, 'час', 'часа', 'часов')} назад`

  return dateTime(iso, timezone)
}

export function dateTime(iso, timezone) {
  return new Date(iso).toLocaleString('ru-RU', {
    day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit', ...zoned(timezone),
  })
}

export function time(iso, timezone) {
  return new Date(iso).toLocaleTimeString('ru-RU', { hour: '2-digit', minute: '2-digit', ...zoned(timezone) })
}

export function dayTitle(iso, timezone) {
  const title = new Date(iso).toLocaleDateString('ru-RU', {
    weekday: 'long', day: 'numeric', month: 'long', year: 'numeric', ...zoned(timezone),
  })
  return title.charAt(0).toUpperCase() + title.slice(1)
}

export function dayKey(iso, timezone) {
  // YYYY-MM-DD in the time zone of the user
  return new Date(iso).toLocaleDateString('sv-SE', zoned(timezone))
}

// a date "YYYY-MM-DD" without the time zone shift
export function shortDate(value, withYear = false) {
  const [y, m, d] = value.split('-').map(Number)
  return new Date(Date.UTC(y, m - 1, d)).toLocaleDateString('ru-RU', {
    day: 'numeric', month: 'long', ...(withYear ? { year: 'numeric' } : {}), timeZone: 'UTC',
  })
}

export function duration(seconds) {
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.round((seconds % 3600) / 60)
  if (hours === 0) return `${minutes} мин`
  return `${hours} ч ${minutes} мин`
}

export function delta(current, previous) {
  if (!previous) return current ? null : 0
  return Math.round(((current - previous) / previous) * 100)
}

export const weekdays = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс']
export const weekdaysFull = ['понедельник', 'вторник', 'среда', 'четверг', 'пятница', 'суббота', 'воскресенье']

export const periods = [
  { value: '7day', label: '7 дней' },
  { value: '1month', label: '30 дней' },
  { value: '3month', label: '90 дней' },
  { value: '6month', label: '180 дней' },
  { value: '12month', label: 'Год' },
  { value: 'overall', label: 'Всё время' },
]

export const periodLabel = (value) => periods.find((p) => p.value === value)?.label || value
