import { useEffect, useState } from 'react'
import { DetectWatches, ImportFolder, PullWatch } from '../../wailsjs/go/main/App'
import { EventsOn } from '../../wailsjs/runtime/runtime'
import type { device } from '../../wailsjs/go/models'
import { FolderOpen, RefreshCw, Watch } from 'lucide-react'
import { Button, Card, ErrorBox } from '../components/ui'

function ResultBox({ r }: { r: device.Result }) {
  return (
    <div className="mt-3 rounded-md bg-stone-50 p-3 text-sm">
      <div>
        รันใหม่ <b>{r.new}</b> · มีอยู่แล้ว <b>{r.duplicate}</b> · ไฟล์ workout/ตาราง/ยอดรวม <b>{r.other}</b> · เสีย <b>{r.failed}</b>
      </div>
      {r.errors?.length > 0 && (
        <ul className="mt-2 list-disc pl-5 text-xs text-red-700 dark:text-red-400">
          {r.errors.map((e, i) => <li key={i}>{e}</li>)}
        </ul>
      )}
    </div>
  )
}

export function ImportPage({ dropResult, onImported }: { dropResult: device.Result | null; onImported: () => void }) {
  const [watches, setWatches] = useState<device.Watch[] | null>(null)
  const [busy, setBusy] = useState(false)
  const [progress, setProgress] = useState<{ done: number; total: number } | null>(null)
  const [result, setResult] = useState<device.Result | null>(null)
  const [error, setError] = useState<unknown>()

  const detect = () => {
    setError(undefined)
    DetectWatches().then(setWatches).catch(setError)
  }
  useEffect(detect, [])
  useEffect(() => EventsOn('pull:progress', (p: { done: number; total: number }) => setProgress(p)), [])

  const run = async (job: () => Promise<device.Result>) => {
    setBusy(true)
    setError(undefined)
    setResult(null)
    setProgress(null)
    try {
      const r = await job()
      setResult(r)
      onImported()
    } catch (e) {
      setError(e)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <h1 className="text-xl font-bold">นำเข้า</h1>
      <Card title="นาฬิกาที่เสียบอยู่" actions={<Button variant="outline" onClick={detect} disabled={busy}><RefreshCw size={14} />ค้นหาใหม่</Button>}>
        {watches == null && <div className="text-sm text-stone-500">กำลังค้นหา…</div>}
        {watches?.length === 0 && (
          <div className="text-sm text-stone-600">
            ไม่เจอนาฬิกา ลองตรวจว่า:
            <ul className="mt-1 list-disc pl-5">
              <li>ใช้สายที่มากับนาฬิกา (บางสายชาร์จได้อย่างเดียว)</li>
              <li>ปลดล็อกนาฬิกา และตั้ง USB Mode เป็น MTP</li>
              <li>บน Windows ให้ปิด Garmin Express ก่อน</li>
            </ul>
          </div>
        )}
        <div className="space-y-2">
          {watches?.map((w) => (
            <div key={w.id} className="flex items-center justify-between rounded-md border border-stone-200 p-3">
              <div>
                <div className="font-medium">{w.model || w.label}</div>
                <div className="text-xs text-stone-500">หมายเลข {w.serial || 'อ่านไม่ได้'}</div>
              </div>
              <Button onClick={() => run(() => PullWatch(w))} disabled={busy}><Watch size={14} />ดึงรันใหม่</Button>
            </div>
          ))}
        </div>
        {busy && progress && (
          <div className="mt-3">
            <div className="h-2 overflow-hidden rounded bg-stone-200">
              <div className="h-full bg-stone-800 transition-all" style={{ width: `${(progress.done / Math.max(progress.total, 1)) * 100}%` }} />
            </div>
            <div className="mt-1 text-xs text-stone-500">{progress.done} / {progress.total} ไฟล์</div>
          </div>
        )}
      </Card>

      <Card title="จากโฟลเดอร์หรือไฟล์">
        <p className="mb-3 text-sm text-stone-600">เลือกโฟลเดอร์ที่มีไฟล์ .fit (เช่น สำเนาโฟลเดอร์ GARMIN) หรือ<b>ลากไฟล์ .fit มาวางที่หน้าต่างนี้</b></p>
        <Button variant="outline" onClick={() => run(ImportFolder)} disabled={busy}><FolderOpen size={14} />เลือกโฟลเดอร์…</Button>
      </Card>

      <ErrorBox error={error} />
      {result && <Card title="ผลการนำเข้า"><ResultBox r={result} /></Card>}
      {!result && dropResult && <Card title="ผลการนำเข้าไฟล์ที่ลากมา"><ResultBox r={dropResult} /></Card>}
    </div>
  )
}
