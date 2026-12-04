import { Badge, type Tone } from './ui'

export interface FlagLike {
  kind: string
  info: boolean
  count?: number
  message: string
}

const labels: Record<string, string> = {
  stops: 'หยุด',
  hr_over: 'HR เกินเป้า',
  rest_no_drop: 'HR ไม่ลงตอนพัก',
  short_rep: 'ระยะสั้นลง',
  under_plan: 'วิ่งน้อยกว่าแผน',
  over_plan: 'วิ่งเกินแผน',
}

/** Short Thai label for a warning flag. */
export function flagLabel(f: FlagLike): string {
  const base = labels[f.kind] ?? f.kind
  return f.kind === 'stops' && f.count ? `${base} ${f.count} ครั้ง` : base
}

export function flagTone(f: FlagLike): Tone {
  if (f.info) return 'info'
  return f.kind === 'hr_over' || f.kind === 'rest_no_drop' ? 'bad' : 'warn'
}

export function FlagBadge({ flag }: { flag: FlagLike }) {
  return <Badge tone={flagTone(flag)} title={flag.message}>{flagLabel(flag)}</Badge>
}

export function FlagList({ flags }: { flags: FlagLike[] | null | undefined }) {
  if (!flags?.length) return null
  return (
    <span className="inline-flex flex-wrap gap-1">
      {flags.map((f, i) => <FlagBadge key={i} flag={f} />)}
    </span>
  )
}
