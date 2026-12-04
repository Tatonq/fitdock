// Formatting helpers. All pure, all tested in format.test.ts.

/** Thai text with Gregorian years (2026, not 2569) to match the rest of the app. */
const locale = 'th-TH-u-ca-gregory'

/** Seconds per km -> "5:50". Returns "–" for missing or invalid values. */
export function pace(secPerKm: number | undefined | null): string {
  if (!secPerKm || !isFinite(secPerKm) || secPerKm <= 0) return '–'
  const total = Math.round(secPerKm)
  const m = Math.floor(total / 60)
  const s = total % 60
  return `${m}:${String(s).padStart(2, '0')}`
}

/** Pace from distance and moving time. */
export function paceOf(distanceM: number, seconds: number): string {
  if (!distanceM || distanceM <= 0) return '–'
  return pace((seconds / distanceM) * 1000)
}

/** Seconds -> "1:13:49" or "38:29". */
export function duration(seconds: number | undefined | null): string {
  if (seconds == null || !isFinite(seconds) || seconds < 0) return '–'
  const total = Math.round(seconds)
  const h = Math.floor(total / 3600)
  const m = Math.floor((total % 3600) / 60)
  const s = total % 60
  const ss = String(s).padStart(2, '0')
  return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${ss}` : `${m}:${ss}`
}

/** Metres -> "11.64 กม." (or miles). */
export function distance(m: number | undefined | null, units: 'km' | 'mi' = 'km'): string {
  if (m == null || !isFinite(m)) return '–'
  return units === 'mi' ? `${(m / 1609.344).toFixed(2)} ไมล์` : `${(m / 1000).toFixed(2)} กม.`
}

/** ISO time -> "2 ธ.ค. 2026 18:03" in local time. */
export function dateTime(iso: string): string {
  const d = new Date(iso)
  if (isNaN(d.getTime())) return '–'
  return d.toLocaleString(locale, { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' })
}

/** YYYY-MM-DD -> "จ. 1 ธ.ค." */
export function shortDate(ymd: string): string {
  const d = new Date(`${ymd}T00:00:00`)
  if (isNaN(d.getTime())) return ymd
  return d.toLocaleDateString(locale, { weekday: 'short', day: 'numeric', month: 'short' })
}

/** Local date as YYYY-MM-DD. */
export function ymd(d: Date): string {
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

/** Thai label for a workout step / lap intensity. */
export function intensityLabel(i: string): string {
  switch (i) {
    case 'warmup': return 'วอร์มอัพ'
    case 'active': return 'งานหลัก'
    case 'recovery': return 'พัก'
    case 'rest': return 'พัก'
    case 'cooldown': return 'คูลดาวน์'
    default: return '–'
  }
}
