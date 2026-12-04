import { useState } from 'react'
import { WeekPlan } from '../../wailsjs/go/main/App'
import { Badge, Button, Card, Empty, ErrorBox, type Tone } from '../components/ui'
import { shortDate, ymd } from '../lib/format'
import { useAsync } from '../lib/useAsync'

const status: Record<string, { label: string; tone: Tone }> = {
  done: { label: 'ทำแล้ว', tone: 'good' },
  skipped: { label: 'ข้าม', tone: 'bad' },
  upcoming: { label: 'ยังไม่ถึง', tone: 'neutral' },
  extra: { label: 'นอกแผน', tone: 'info' },
}

export function PlanPage({ serial, onOpenRun }: { serial: string; onOpenRun: (id: number) => void }) {
  const [day, setDay] = useState(() => new Date())
  const { data, error, loading } = useAsync(() => WeekPlan(serial, ymd(day)), [serial, day])
  const shift = (days: number) => setDay((d) => new Date(d.getFullYear(), d.getMonth(), d.getDate() + days))

  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <div className="flex items-center gap-2">
        <h1 className="mr-auto text-xl font-bold">แผนซ้อม</h1>
        <Button variant="outline" onClick={() => shift(-7)}>← สัปดาห์ก่อน</Button>
        <Button variant="outline" onClick={() => setDay(new Date())}>สัปดาห์นี้</Button>
        <Button variant="outline" onClick={() => shift(7)}>สัปดาห์หน้า →</Button>
      </div>
      <ErrorBox error={error} />
      {!loading && data?.length === 0 && <Empty>สัปดาห์นี้ยังไม่มีแผนหรือรัน ตารางซ้อมอ่านจากนาฬิกา กดดึงรันใหม่ที่หน้านำเข้าเพื่ออัปเดต</Empty>}
      {!!data?.length && (
        <Card>
          <ul className="divide-y divide-stone-100">
            {data.map((p, i) => (
              <li key={i} className="flex items-center gap-3 py-2">
                <span className="w-28 shrink-0 text-sm text-stone-500">{shortDate(p.date)}</span>
                <span className="min-w-0 flex-1 truncate text-sm">{p.name}</span>
                <Badge tone={status[p.status]?.tone}>{status[p.status]?.label ?? p.status}</Badge>
                {p.activityId > 0 && <Button variant="ghost" onClick={() => onOpenRun(p.activityId)}>ดูรัน</Button>}
              </li>
            ))}
          </ul>
        </Card>
      )}
      <p className="text-xs text-stone-500">หน้านี้ดูได้อย่างเดียว ถ้าจะสร้างหรือย้ายวัน workout ให้ทำใน Garmin Connect แล้วซิงก์เข้านาฬิกา</p>
    </div>
  )
}
