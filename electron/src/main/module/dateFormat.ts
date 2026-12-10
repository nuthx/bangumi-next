const MONTH_NAMES = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December'
]

const MONTH_ABBR = [
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'May',
  'Jun',
  'Jul',
  'Aug',
  'Sep',
  'Oct',
  'Nov',
  'Dec'
]

const DAY_NAMES = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
const DAY_ABBR = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']

/**
 * Formats a YYYY-MM-DD (or YYYY-M-D) date string using Arrow-compatible tokens
 * (e.g. YYMMDD, YYYY-MM-DD, YYYY-MM, MMM YYYY, YY-MM-DD).
 */
export function formatDateArrow(rawDate: string, format: string): string {
  const parts = rawDate
    .trim()
    .split('-')
    .map((p) => parseInt(p, 10))
  const year = parts[0] || 1000
  const month = parts[1] || 1
  const day = parts[2] || 1

  const dateObj = new Date(Date.UTC(year, month - 1, day))
  const dow = dateObj.getUTCDay()

  const tokens: Record<string, string> = {
    YYYY: String(year).padStart(4, '0'),
    YY: String(year).padStart(4, '0').slice(-2),
    MMMM: MONTH_NAMES[month - 1] ?? '',
    MMM: MONTH_ABBR[month - 1] ?? '',
    MM: String(month).padStart(2, '0'),
    M: String(month),
    DD: String(day).padStart(2, '0'),
    D: String(day),
    dddd: DAY_NAMES[dow] ?? '',
    ddd: DAY_ABBR[dow] ?? '',
    d: String(dow === 0 ? 7 : dow)
  }

  const tokenRegex = /\[([^\]]*)\]|YYYY|YY|MMMM|MMM|MM|M|DD|D|dddd|ddd|d/g
  return format.replace(tokenRegex, (match, escaped: string | undefined) => {
    if (escaped !== undefined) return escaped
    return tokens[match] ?? match
  })
}
