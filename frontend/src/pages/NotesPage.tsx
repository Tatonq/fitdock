import { useState } from 'react'
import { DeleteNote, Notes, SaveNote } from '../../wailsjs/go/main/App'
import { store } from '../../wailsjs/go/models'
import { Badge, Button, Card, Empty, ErrorBox } from '../components/ui'
import { shortDate, ymd } from '../lib/format'
import { useAsync } from '../lib/useAsync'

const categories = ['ป่วย', 'บริจาคเลือด', 'เดินทาง', 'ท้องไม่ดี', 'นอนน้อย', 'อื่น ๆ']

export function NotesPage({ serial }: { serial: string }) {
  const { data, error, reload } = useAsync(() => Notes(serial), [serial])
  const [edit, setEdit] = useState<store.Note>(() => new store.Note({ id: 0, deviceSerial: serial, date: ymd(new Date()), category: categories[0], text: '' }))
  const [saveError, setSaveError] = useState<unknown>()

  const save = async () => {
    setSaveError(undefined)
    try {
      await SaveNote(new store.Note({ ...edit, deviceSerial: serial }))
      setEdit(new store.Note({ id: 0, deviceSerial: serial, date: ymd(new Date()), category: categories[0], text: '' }))
      reload()
    } catch (e) {
      setSaveError(e)
    }
  }
  const remove = async (id: number) => {
    await DeleteNote(id)
    reload()
  }

  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <h1 className="text-xl font-bold">บันทึกนอกนาฬิกา</h1>
      <p className="text-sm text-stone-600">จดเรื่องที่นาฬิกาไม่รู้แต่มีผลกับตัวเลข เช่น ป่วย บริจาคเลือด เดินทาง บันทึกจะขึ้นในหน้าแนวโน้มของสัปดาห์นั้น</p>
      <Card title={edit.id ? 'แก้บันทึก' : 'เพิ่มบันทึก'}>
        <div className="flex flex-wrap items-end gap-2">
          <label className="text-xs text-stone-500">วันที่<input type="date" value={edit.date} onChange={(e) => setEdit(new store.Note({ ...edit, date: e.target.value }))} className="mt-1 block rounded border border-stone-300 p-1 text-sm" /></label>
          <label className="text-xs text-stone-500">หมวด
            <select value={edit.category} onChange={(e) => setEdit(new store.Note({ ...edit, category: e.target.value }))} className="mt-1 block rounded border border-stone-300 bg-white p-1 text-sm">
              {categories.map((c) => <option key={c}>{c}</option>)}
            </select>
          </label>
          <label className="min-w-60 flex-1 text-xs text-stone-500">รายละเอียด<input value={edit.text} onChange={(e) => setEdit(new store.Note({ ...edit, text: e.target.value }))} className="mt-1 block w-full rounded border border-stone-300 p-1 text-sm" /></label>
          <Button onClick={save} disabled={!serial}>{edit.id ? 'บันทึก' : 'เพิ่ม'}</Button>
          {edit.id > 0 && <Button variant="ghost" onClick={() => setEdit(new store.Note({ id: 0, deviceSerial: serial, date: ymd(new Date()), category: categories[0], text: '' }))}>ยกเลิก</Button>}
        </div>
        {!serial && <div className="mt-2 text-xs text-stone-500">ต้องนำเข้ารันจากนาฬิกาก่อน จึงจะเพิ่มบันทึกได้</div>}
        <ErrorBox error={saveError} />
      </Card>
      <ErrorBox error={error} />
      {data?.length === 0 && <Empty>ยังไม่มีบันทึก</Empty>}
      {!!data?.length && (
        <Card>
          <ul className="divide-y divide-stone-100">
            {data.map((n) => (
              <li key={n.id} className="flex items-center gap-3 py-2 text-sm">
                <span className="w-28 shrink-0 text-stone-500">{shortDate(n.date)}</span>
                <Badge>{n.category}</Badge>
                <span className="flex-1">{n.text}</span>
                <Button variant="ghost" onClick={() => setEdit(n)}>แก้</Button>
                <Button variant="ghost" onClick={() => remove(n.id)}>ลบ</Button>
              </li>
            ))}
          </ul>
        </Card>
      )}
    </div>
  )
}
