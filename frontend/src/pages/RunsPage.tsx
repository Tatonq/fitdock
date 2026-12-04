import { useState } from 'react'
import { ListActivities } from '../../wailsjs/go/main/App'
import { store } from '../../wailsjs/go/models'
import { FlagList } from '../components/FlagBadge'
import { Button, Empty, ErrorBox, Td, Th } from '../components/ui'
import { dateTime, distance, duration, paceOf } from '../lib/format'
import { useAsync } from '../lib/useAsync'

export function RunsPage({ serial, units, reloadKey, onOpen, onImport }: {
  serial: string; units: 'km' | 'mi'; reloadKey: number; onOpen: (id: number) => void; onImport: () => void
}) {
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const [query, setQuery] = useState('')
  const [all, setAll] = useState(false)
  const { data, error, loading } = useAsync(
    () => ListActivities(new store.Filter({ serial, from, to, query, sport: all ? '' : 'running' })),
    [serial, from, to, query, all, reloadKey],
  )

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-end gap-3">
        <h1 className="mr-auto text-xl font-bold">การวิ่ง</h1>
        <label className="text-xs text-stone-500">ตั้งแต่<input type="date" value={from} onChange={(e) => setFrom(e.target.value)} className="ml-1 rounded border border-stone-300 p-1 text-sm" /></label>
        <label className="text-xs text-stone-500">ถึง<input type="date" value={to} onChange={(e) => setTo(e.target.value)} className="ml-1 rounded border border-stone-300 p-1 text-sm" /></label>
        <label className="flex items-center gap-1 text-xs text-stone-500"><input type="checkbox" checked={all} onChange={(e) => setAll(e.target.checked)} />แสดงกิจกรรมอื่นด้วย</label>
        <input placeholder="ค้นชื่อ workout" value={query} onChange={(e) => setQuery(e.target.value)} className="rounded border border-stone-300 p-1 text-sm" />
      </div>
      <ErrorBox error={error} />
      {!loading && data?.length === 0 && (
        <Empty>
          ยังไม่มีรันในโปรแกรม <Button variant="outline" className="ml-2" onClick={onImport}>ไปที่หน้านำเข้า</Button>
        </Empty>
      )}
      {!!data?.length && (
        <div className="overflow-x-auto rounded-lg border border-stone-200 bg-white">
          <table className="w-full">
            <thead>
              <tr><Th>วันที่</Th><Th>ชื่อ</Th><Th right>ระยะ</Th><Th right>pace</Th><Th right>HR</Th><Th right>TE</Th><Th right>RPE</Th><Th>ป้าย</Th></tr>
            </thead>
            <tbody>
              {data.map((r) => (
                <tr key={r.id} onClick={() => onOpen(r.id)} className="cursor-pointer hover:bg-stone-50">
                  <Td className="whitespace-nowrap">{dateTime(r.start)}</Td>
                  <Td className="max-w-xs truncate">{r.workoutName || r.sport}</Td>
                  <Td right>{distance(r.distanceM, units)}</Td>
                  <Td right>{paceOf(r.distanceM, r.movingS)}</Td>
                  <Td right>{r.avgHR || '–'}</Td>
                  <Td right>{r.teAerobic ? r.teAerobic.toFixed(1) : '–'}</Td>
                  <Td right>{r.rpe || '–'}</Td>
                  <Td><FlagList flags={r.flags} /></Td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {!!data?.length && <div className="text-xs text-stone-500">ทั้งหมด {data.length} รัน · เวลารวมที่วิ่งจริง {duration(data.reduce((s, r) => s + r.movingS, 0))}</div>}
    </div>
  )
}
