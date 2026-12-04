import { useEffect, useState } from 'react'
import { Monitor, Moon, Sun } from 'lucide-react'
import { DeleteDevice, ExportDevice, GetSettings, LibraryDir, SaveSettings } from '../../wailsjs/go/main/App'
import { store } from '../../wailsjs/go/models'
import { Badge, Button, Card, ErrorBox, cx } from '../components/ui'
import { getThemePref, setThemePref, type ThemePref } from '../lib/theme'

const themes: Array<{ id: ThemePref; label: string; icon: typeof Sun }> = [
  { id: 'system', label: 'ตามระบบ', icon: Monitor },
  { id: 'light', label: 'สว่าง', icon: Sun },
  { id: 'dark', label: 'มืด', icon: Moon },
]

export function SettingsPage({ devices, onChanged }: { devices: store.Device[]; onChanged: () => void }) {
  const [s, setS] = useState<store.Settings | null>(null)
  const [dir, setDir] = useState('')
  const [error, setError] = useState<unknown>()
  const [msg, setMsg] = useState('')
  const [confirm, setConfirm] = useState<{ serial: string; step: 1 | 2 } | null>(null)
  const [theme, setTheme] = useState<ThemePref>(getThemePref)
  const [themeError, setThemeError] = useState<unknown>()

  useEffect(() => {
    GetSettings().then(setS).catch(setError)
    LibraryDir().then(setDir).catch(() => {})
  }, [])

  if (!s) return <ErrorBox error={error} />
  const set = (patch: Partial<store.Settings>) => {
    setS(new store.Settings({ ...s, ...patch }))
    setMsg('')
  }
  const save = async () => {
    setError(undefined)
    try {
      await SaveSettings(s)
      setMsg('บันทึกแล้ว')
      onChanged()
    } catch (e) {
      setError(e)
    }
  }
  const exportZip = async (serial: string) => {
    setError(undefined)
    try {
      const p = await ExportDevice(serial)
      if (p) setMsg(`ส่งออกแล้วที่ ${p}`)
    } catch (e) {
      setError(e)
    }
  }
  const del = async (serial: string) => {
    if (!confirm || confirm.serial !== serial) return setConfirm({ serial, step: 1 })
    if (confirm.step === 1) return setConfirm({ serial, step: 2 })
    setConfirm(null)
    try {
      await DeleteDevice(serial)
      setMsg('ลบข้อมูลในโปรแกรมแล้ว (ไฟล์ในนาฬิกาไม่ถูกแตะ)')
      onChanged()
    } catch (e) {
      setError(e)
    }
  }
  // The theme applies at once and is saved on its own, without the unsaved
  // edits in the "ทั่วไป" card.
  const chooseTheme = async (t: ThemePref) => {
    setTheme(t)
    setThemePref(t)
    setS(new store.Settings({ ...s, theme: t }))
    setThemeError(undefined)
    try {
      const saved = await GetSettings()
      await SaveSettings(new store.Settings({ ...saved, theme: t }))
    } catch (e) {
      setThemeError(e)
    }
  }
  const zone = (i: number, v: number) => set({ hrZones: s.hrZones.map((z, k) => (k === i ? v : z)) })

  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <h1 className="text-xl font-bold">ตั้งค่า</h1>
      <Card title="ทั่วไป">
        <div className="grid gap-4 sm:grid-cols-2">
          <label className="text-sm">นาฬิกาที่แสดงเป็นค่าเริ่มต้น
            <select value={s.deviceSerial} onChange={(e) => set({ deviceSerial: e.target.value })} className="mt-1 block w-full rounded border border-stone-300 bg-white p-1">
              <option value="">นาฬิกาที่ดึงล่าสุด</option>
              {devices.map((d) => <option key={d.serial} value={d.serial}>{d.model || d.serial} ({d.runs} รัน)</option>)}
            </select>
          </label>
          <label className="text-sm">หน่วยระยะ
            <select value={s.units} onChange={(e) => set({ units: e.target.value })} className="mt-1 block w-full rounded border border-stone-300 bg-white p-1">
              <option value="km">กิโลเมตร</option>
              <option value="mi">ไมล์</option>
            </select>
          </label>
          <div className="text-sm">ช่วง HR สำหรับกราฟประสิทธิภาพ
            <div className="mt-1 flex items-center gap-2">
              <input type="number" value={s.effLow} onChange={(e) => set({ effLow: Number(e.target.value) })} className="w-20 rounded border border-stone-300 p-1" />
              –
              <input type="number" value={s.effHigh} onChange={(e) => set({ effHigh: Number(e.target.value) })} className="w-20 rounded border border-stone-300 p-1" />
              bpm
            </div>
          </div>
          <div className="text-sm">โซน HR (ขอบบนของโซน 1–4)
            <div className="mt-1 flex gap-1">
              {s.hrZones.map((z, i) => <input key={i} type="number" value={z} onChange={(e) => zone(i, Number(e.target.value))} className="w-16 rounded border border-stone-300 p-1" />)}
            </div>
          </div>
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={s.mapEnabled} onChange={(e) => set({ mapEnabled: e.target.checked })} />
            แสดงแผนที่ (ต้องใช้อินเทอร์เน็ต) <Badge tone="warn">ยังไม่ได้ทำ</Badge>
          </label>
        </div>
        <div className="mt-4 flex items-center gap-3">
          <Button onClick={save}>บันทึก</Button>
          {msg && <span className="text-sm text-emerald-700 dark:text-emerald-400">{msg}</span>}
        </div>
        <ErrorBox error={error} />
      </Card>

      <Card title="หน้าตา">
        <div role="radiogroup" aria-label="ธีม" className="inline-flex rounded-md border border-stone-300 p-0.5">
          {themes.map((t) => (
            <button
              key={t.id}
              role="radio"
              aria-checked={theme === t.id}
              onClick={() => chooseTheme(t.id)}
              className={cx(
                'inline-flex min-h-11 items-center gap-2 rounded px-4 text-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stone-900',
                theme === t.id ? 'bg-stone-900 font-medium text-white' : 'text-stone-600 hover:bg-stone-100',
              )}
            >
              <t.icon size={16} />
              {t.label}
            </button>
          ))}
        </div>
        <div className="mt-2 text-xs text-stone-500">เปลี่ยนทันทีและบันทึกให้เอง · "ตามระบบ" จะสลับตามการตั้งค่าของเครื่อง</div>
        <ErrorBox error={themeError} />
      </Card>

      <Card title="ข้อมูลในเครื่อง">
        <div className="mb-3 text-xs text-stone-500">เก็บที่ <code>{dir}</code> · ข้อมูลไม่ถูกส่งออกนอกเครื่อง</div>
        <ul className="divide-y divide-stone-100">
          {devices.map((d) => (
            <li key={d.serial} className="flex flex-wrap items-center gap-2 py-2 text-sm">
              <span className="flex-1">{d.model || 'นาฬิกา'} · {d.serial} · {d.runs} รัน</span>
              <Button variant="outline" onClick={() => exportZip(d.serial)}>ส่งออก .zip</Button>
              <Button variant="danger" onClick={() => del(d.serial)}>
                {confirm?.serial === d.serial ? (confirm.step === 1 ? 'ยืนยันลบ?' : 'ยืนยันอีกครั้ง: ลบถาวร') : 'ลบข้อมูล'}
              </Button>
              {confirm?.serial === d.serial && <Button variant="ghost" onClick={() => setConfirm(null)}>ยกเลิก</Button>}
            </li>
          ))}
        </ul>
      </Card>
    </div>
  )
}
