import { useMemo } from 'react'
import type uPlot from 'uplot'
import { Efficiency, GetSettings, Notes, Weekly } from '../../wailsjs/go/main/App'
import { Chart } from '../components/Chart'
import { Card, Empty, ErrorBox, Td, Th } from '../components/ui'
import { distance, duration, pace, shortDate } from '../lib/format'
import { useAsync } from '../lib/useAsync'

export function TrendsPage({ serial, units, reloadKey }: { serial: string; units: 'km' | 'mi'; reloadKey: number }) {
  const weeks = useAsync(() => Weekly(serial), [serial, reloadKey])
  const eff = useAsync(() => Efficiency(serial), [serial, reloadKey])
  const notes = useAsync(() => Notes(serial), [serial, reloadKey])
  const settings = useAsync(() => GetSettings(), [reloadKey])

  const recent = useMemo(() => (weeks.data ?? []).slice(-16), [weeks.data])
  const maxKm = Math.max(1, ...recent.map((w) => w.distanceM))

  const effChart = useMemo(() => {
    const pts = eff.data ?? []
    if (pts.length < 2) return null
    const x = pts.map((p) => new Date(`${p.date}T12:00:00`).getTime() / 1000)
    const morning = pts.map((p) => (p.morning ? p.paceS : null))
    const evening = pts.map((p) => (p.morning ? null : p.paceS))
    const opts: Omit<uPlot.Options, 'width' | 'height'> = {
      scales: { y: { dir: -1 } as uPlot.Scale },
      axes: [{}, { values: (_u, vals) => vals.map((v) => pace(v)), label: 'pace' }],
      series: [
        {},
        { label: 'เช้า', stroke: '--chart-am', points: { show: true, size: 6 }, width: 0 },
        { label: 'เย็น', stroke: '--chart-pm', points: { show: true, size: 6 }, width: 0 },
      ],
    }
    return { opts, data: [x, morning, evening] as uPlot.AlignedData }
  }, [eff.data])

  const notesByWeek = useMemo(() => {
    const m: Record<string, string[]> = {}
    for (const n of notes.data ?? []) {
      const d = new Date(`${n.date}T00:00:00`)
      const monday = new Date(d)
      monday.setDate(d.getDate() - ((d.getDay() + 6) % 7))
      const p = (v: number) => String(v).padStart(2, '0')
      const k = `${monday.getFullYear()}-${p(monday.getMonth() + 1)}-${p(monday.getDate())}`
      ;(m[k] ??= []).push(`${n.category ? n.category + ': ' : ''}${n.text}`)
    }
    return m
  }, [notes.data])

  return (
    <div className="space-y-4">
      <h1 className="text-xl font-bold">แนวโน้ม</h1>
      <ErrorBox error={weeks.error ?? eff.error} />
      {weeks.data?.length === 0 && <Empty>ยังไม่มีข้อมูล</Empty>}
      {recent.length > 0 && (
        <Card title="รายสัปดาห์ (16 สัปดาห์ล่าสุด)">
          <table className="w-full">
            <thead>
              <tr><Th>สัปดาห์</Th><Th>ระยะ</Th><Th right>รัน</Th><Th right>เวลา</Th><Th right>TE รวม</Th><Th right>ป้ายเตือน</Th><Th right>ตามแผน</Th><Th>บันทึก</Th></tr>
            </thead>
            <tbody>
              {recent.map((w) => (
                <tr key={w.start}>
                  <Td className="whitespace-nowrap">{shortDate(w.start)}</Td>
                  <Td className="w-1/3">
                    <div className="flex items-center gap-2">
                      <div className="h-3 rounded bg-teal-600" style={{ width: `${(w.distanceM / maxKm) * 100}%` }} />
                      <span className="whitespace-nowrap text-xs">{distance(w.distanceM, units)}</span>
                    </div>
                  </Td>
                  <Td right>{w.runs}</Td>
                  <Td right>{duration(w.movingS)}</Td>
                  <Td right>{w.te.toFixed(1)}</Td>
                  <Td right>{w.warnings || '–'}</Td>
                  <Td right>{w.scheduled ? `${w.completed}/${w.scheduled}` : '–'}</Td>
                  <Td className="max-w-xs text-xs text-stone-600">{notesByWeek[w.start]?.join(' · ')}</Td>
                </tr>
              ))}
            </tbody>
          </table>
        </Card>
      )}
      <Card title={`ประสิทธิภาพ: pace เฉลี่ยตอน HR ${settings.data?.effLow ?? ''}–${settings.data?.effHigh ?? ''}`}>
        {effChart ? <Chart options={effChart.opts} data={effChart.data} height={240} /> : <div className="text-sm text-stone-500">ต้องมีอย่างน้อย 2 รันที่วิ่งอยู่ในช่วง HR นี้ไม่น้อยกว่า 2 นาที</div>}
        <p className="mt-2 text-xs text-stone-500">จุดสูงขึ้น = วิ่งเร็วขึ้นที่ HR เท่าเดิม · แยกเช้า/เย็นเพราะอากาศต่างกันมาก · เปลี่ยนช่วง HR ได้ที่หน้าตั้งค่า</p>
      </Card>
    </div>
  )
}
