import { GetStats } from '../../wailsjs/go/main/App'
import { Button, Card, Empty, ErrorBox, Td, Th } from '../components/ui'
import { dateTime, distance, duration, pace } from '../lib/format'
import { useAsync } from '../lib/useAsync'

const sportLabel = (s: string) => ({ running: 'วิ่ง', cycling: 'ปั่นจักรยาน', swimming: 'ว่ายน้ำ', '': 'ทุกกีฬา' } as Record<string, string>)[s] ?? s
const effortLabel = (m: number) => (m >= 21000 ? 'ฮาล์ฟมาราธอน' : `${m / 1000} กม.`)

export function StatsPage({ serial, units, reloadKey, onOpenRun }: { serial: string; units: 'km' | 'mi'; reloadKey: number; onOpenRun: (id: number) => void }) {
  const { data, error } = useAsync(() => GetStats(serial), [serial, reloadKey])
  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <h1 className="text-xl font-bold">สถิติ</h1>
      <ErrorBox error={error} />
      <Card title="เร็วที่สุด (คำนวณจากข้อมูลรายวินาที)">
        {data?.best.length === 0 && <Empty>ยังไม่มีรัน</Empty>}
        {!!data?.best.length && (
          <table className="w-full">
            <thead><tr><Th>ระยะ</Th><Th right>เวลา</Th><Th right>pace</Th><Th>วันที่</Th><Th /></tr></thead>
            <tbody>
              {data.best.map((b) => (
                <tr key={b.distanceM}>
                  <Td>{effortLabel(b.distanceM)}</Td>
                  <Td right>{duration(b.timeS)}</Td>
                  <Td right>{pace((b.timeS / b.distanceM) * 1000)}</Td>
                  <Td>{dateTime(b.start)}</Td>
                  <Td right><Button variant="ghost" onClick={() => onOpenRun(b.activityId)}>ดูรัน</Button></Td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Card>
      <Card title="ยอดรวมสะสมในนาฬิกา (Totals.fit)">
        {data?.totals.length === 0 && <div className="text-sm text-stone-500">ยังไม่มีไฟล์ยอดรวม ดึงรันจากนาฬิกาเพื่ออ่าน</div>}
        {!!data?.totals.length && (
          <table className="w-full">
            <thead><tr><Th>กีฬา</Th><Th right>ครั้ง</Th><Th right>ระยะ</Th><Th right>เวลา</Th></tr></thead>
            <tbody>
              {data.totals.map((t, i) => (
                <tr key={i}>
                  <Td>{sportLabel(t.sport)}</Td>
                  <Td right>{t.sessions}</Td>
                  <Td right>{distance(t.distanceM, units)}</Td>
                  <Td right>{duration(t.timerS)}</Td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </Card>
    </div>
  )
}
