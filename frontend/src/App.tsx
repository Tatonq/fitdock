import { useCallback, useEffect, useState, type ComponentType } from 'react'
import { CalendarDays, Download, Footprints, NotebookPen, Settings, Trophy, TrendingUp } from 'lucide-react'
import { Devices, GetSettings, ImportFiles, Version } from '../wailsjs/go/main/App'
import { OnFileDrop, OnFileDropOff } from '../wailsjs/runtime/runtime'
import type { device, store } from '../wailsjs/go/models'
import { cx } from './components/ui'
import { setThemePref } from './lib/theme'
import { ImportPage } from './pages/ImportPage'
import { RunsPage } from './pages/RunsPage'
import { RunDetail, type Tab } from './pages/RunDetail'
import { TrendsPage } from './pages/TrendsPage'
import { PlanPage } from './pages/PlanPage'
import { StatsPage } from './pages/StatsPage'
import { NotesPage } from './pages/NotesPage'
import { SettingsPage } from './pages/SettingsPage'

type Page = 'import' | 'runs' | 'trends' | 'plan' | 'stats' | 'notes' | 'settings'

const nav: Array<{ id: Page; label: string; icon: ComponentType<{ size?: number }> }> = [
  { id: 'import', label: 'นำเข้า', icon: Download },
  { id: 'runs', label: 'การวิ่ง', icon: Footprints },
  { id: 'trends', label: 'แนวโน้ม', icon: TrendingUp },
  { id: 'plan', label: 'แผนซ้อม', icon: CalendarDays },
  { id: 'stats', label: 'สถิติ', icon: Trophy },
  { id: 'notes', label: 'บันทึก', icon: NotebookPen },
  { id: 'settings', label: 'ตั้งค่า', icon: Settings },
]

// Start page from the URL hash, e.g. #trends or #run/12 (handy for screenshots).
function initial(): { page: Page; runId: number | null; tab?: Tab } {
  const h = window.location.hash.slice(1)
  const run = /^run\/(\d+)(?:\/(\w+))?$/.exec(h)
  if (run) return { page: 'runs', runId: Number(run[1]), tab: run[2] as Tab | undefined }
  return { page: nav.some((n) => n.id === h) ? (h as Page) : 'runs', runId: null }
}

export default function App() {
  const [page, setPage] = useState<Page>(() => initial().page)
  const [runId, setRunId] = useState<number | null>(() => initial().runId)
  const [devices, setDevices] = useState<store.Device[]>([])
  const [serial, setSerial] = useState('')
  const [settings, setSettings] = useState<store.Settings | null>(null)
  const [version, setVersion] = useState('')
  const [dropResult, setDropResult] = useState<device.Result | null>(null)
  const [libTick, setLibTick] = useState(0) // bump to reload data after import/delete

  const refresh = useCallback(async () => {
    const [ds, st] = await Promise.all([Devices(), GetSettings()])
    setDevices(ds)
    setSettings(st)
    setThemePref(st.theme)
    setSerial((cur) => (cur && ds.some((d) => d.serial === cur) ? cur : st.deviceSerial || ds[0]?.serial || ''))
    setLibTick((t) => t + 1)
  }, [])

  useEffect(() => {
    refresh().catch(() => setPage('import'))
    Version().then(setVersion).catch(() => {})
  }, [refresh])

  // Files dropped anywhere on the window are imported.
  useEffect(() => {
    OnFileDrop((_x, _y, paths) => {
      ImportFiles(paths).then((r) => {
        setDropResult(r)
        setPage('import')
        refresh()
      })
    }, false)
    return () => OnFileDropOff()
  }, [refresh])

  const units = settings?.units === 'mi' ? 'mi' : 'km'
  const open = (p: Page) => {
    setRunId(null)
    setPage(p)
  }
  const openRun = (id: number) => {
    setPage('runs')
    setRunId(id)
  }

  return (
    <div className="flex h-full">
      <aside className="flex w-48 shrink-0 flex-col border-r border-stone-200 bg-white">
        <div className="px-4 py-4 text-lg font-bold">fitdock</div>
        <nav className="flex flex-col gap-0.5 px-2">
          {nav.map((n) => (
            <button
              key={n.id}
              onClick={() => open(n.id)}
              className={cx('flex items-center gap-2 rounded-md px-3 py-2 text-left text-sm', page === n.id ? 'bg-stone-900 text-white' : 'hover:bg-stone-100')}
            >
              <n.icon size={16} />
              {n.label}
            </button>
          ))}
        </nav>
        <div className="mt-auto p-3">
          {devices.length > 0 && (
            <label className="block text-xs text-stone-500">
              นาฬิกา
              <select className="mt-1 w-full rounded border border-stone-300 bg-white p-1 text-sm" value={serial} onChange={(e) => setSerial(e.target.value)}>
                {devices.map((d) => (
                  <option key={d.serial} value={d.serial}>{d.model || d.serial}</option>
                ))}
              </select>
            </label>
          )}
          <div className="mt-2 text-[10px] text-stone-400">{version}</div>
        </div>
      </aside>
      <main className="min-w-0 flex-1 overflow-y-auto p-6">
        {page === 'import' && <ImportPage dropResult={dropResult} onImported={refresh} />}
        {page === 'runs' && runId == null && <RunsPage serial={serial} units={units} reloadKey={libTick} onOpen={setRunId} onImport={() => open('import')} />}
        {page === 'runs' && runId != null && <RunDetail id={runId} units={units} onBack={() => setRunId(null)} initialTab={initial().runId === runId ? initial().tab : undefined} />}
        {page === 'trends' && <TrendsPage serial={serial} units={units} reloadKey={libTick} />}
        {page === 'plan' && <PlanPage serial={serial} onOpenRun={openRun} />}
        {page === 'stats' && <StatsPage serial={serial} units={units} reloadKey={libTick} onOpenRun={openRun} />}
        {page === 'notes' && <NotesPage serial={serial} />}
        {page === 'settings' && <SettingsPage devices={devices} onChanged={refresh} />}
      </main>
    </div>
  )
}
