import { useMemo, useState } from 'react'
import type uPlot from 'uplot'
import { GetActivity, GetSeries, SaveFeel } from '../../wailsjs/go/main/App'
import { store, type main } from '../../wailsjs/go/models'
import { Chart } from '../components/Chart'
import { FlagBadge, FlagList } from '../components/FlagBadge'
import { ArrowLeft } from 'lucide-react'
import { Badge, Button, Card, ErrorBox, Stat, Tabs, Td, Th } from '../components/ui'
import { dateTime, distance, duration, intensityLabel, pace, paceOf } from '../lib/format'
import { useAsync } from '../lib/useAsync'

export type Tab = 'summary' | 'splits' | 'plan' | 'charts' | 'form' | 'feel'

export function RunDetail({ id, units, onBack, initialTab = 'summary' }: { id: number; units: 'km' | 'mi'; onBack: () => void; initialTab?: Tab }) {
  const { data: d, error, reload } = useAsync(() => GetActivity(id), [id])
  const [tab, setTab] = useState<Tab>(initialTab)

  return (
    <div className="space-y-4">
      <div className="flex items-center gap-3">
        <Button variant="ghost" onClick={onBack}><ArrowLeft size={14} />กลับ</Button>
        <h1 className="text-xl font-bold">{d ? d.row.workoutName || d.row.sport : 'กำลังโหลด…'}</h1>
        {d && <span className="text-sm text-stone-500">{dateTime(d.row.start)}</span>}
      </div>
      <ErrorBox error={error} />
      {d && (
        <>
          <FlagList flags={d.flags} />
          <Tabs<Tab>
            value={tab}
            onChange={setTab}
            tabs={[
              { id: 'summary', label: 'สรุป' },
              { id: 'splits', label: 'Split' },
              { id: 'plan', label: 'แผนเทียบของจริง' },
              { id: 'charts', label: 'กราฟ' },
              { id: 'form', label: 'ท่าวิ่ง' },
              { id: 'feel', label: 'ความรู้สึก' },
            ]}
          />
          {tab === 'summary' && <Summary d={d} units={units} />}
          {tab === 'splits' && <Splits d={d} units={units} />}
          {tab === 'plan' && <PlanVsActual d={d} units={units} />}
          {tab === 'charts' && <Charts id={id} />}
          {tab === 'form' && <Form d={d} />}
          {tab === 'feel' && <FeelForm id={id} feel={d.feel} onSaved={reload} />}
        </>
      )}
    </div>
  )
}

function Summary({ d, units }: { d: main.ActivityDetail; units: 'km' | 'mi' }) {
  const r = d.row
  return (
    <Card>
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-4">
        <Stat label="ระยะ" value={distance(r.distanceM, units)} />
        <Stat label="เวลาที่วิ่งจริง" value={duration(r.movingS)} hint={`เวลาทั้งหมด ${duration(r.elapsedS)}`} />
        <Stat label="pace (จากเวลาที่วิ่งจริง)" value={paceOf(r.distanceM, r.movingS)} hint={`จากเวลาทั้งหมด ${paceOf(r.distanceM, r.elapsedS)}`} />
        <Stat label="หยุด" value={`${d.stops} ครั้ง`} hint={`รวม ${duration(d.stoppedS)}`} />
        <Stat label="HR เฉลี่ย / สูงสุด" value={`${r.avgHR || '–'} / ${r.maxHR || '–'}`} />
        <Stat label="กำลังเฉลี่ย" value={r.avgPower ? `${r.avgPower} W` : '–'} />
        <Stat label="Cadence" value={d.dynamics.cadenceSpm ? `${d.dynamics.cadenceSpm} spm` : '–'} />
        <Stat label="Training Effect" value={r.teAerobic ? `${r.teAerobic.toFixed(1)} / ${r.teAnaerobic.toFixed(1)}` : '–'} hint="aerobic / anaerobic" />
        <Stat label="อุณหภูมิ" value={d.tempC != null ? `${d.tempC}°C` : '–'} hint="จากข้อมือ ไม่ใช่อากาศจริง" />
        <Stat label="เวลาตามแผน" value={d.plannedS ? duration(d.plannedS) : '–'} />
      </div>
      {d.efforts.length > 0 && (
        <div className="mt-4 text-sm text-stone-600">
          เร็วที่สุดในรันนี้: {d.efforts.map((e) => `${e.distanceM >= 21000 ? 'HM' : `${e.distanceM / 1000} กม.`} ${duration(e.timeS)}`).join(' · ')}
        </div>
      )}
    </Card>
  )
}

function Splits({ d, units }: { d: main.ActivityDetail; units: 'km' | 'mi' }) {
  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Card title="รายกิโลเมตร">
        <table className="w-full">
          <thead><tr><Th>กม.</Th><Th right>pace</Th><Th right>เวลา</Th><Th right>HR</Th></tr></thead>
          <tbody>
            {d.splits.map((s) => (
              <tr key={s.km}>
                <Td>{s.distanceM < 999 ? `${s.km} (${Math.round(s.distanceM)} ม.)` : s.km}</Td>
                <Td right>{paceOf(s.distanceM, s.movingS)}</Td>
                <Td right>{duration(s.elapsedS)}</Td>
                <Td right>{s.avgHR || '–'}</Td>
              </tr>
            ))}
          </tbody>
        </table>
      </Card>
      <Card title="ราย lap">
        <table className="w-full">
          <thead><tr><Th>lap</Th><Th>ช่วง</Th><Th right>ระยะ</Th><Th right>pace</Th><Th right>HR</Th><Th right>spm</Th></tr></thead>
          <tbody>
            {d.laps.map((l) => (
              <tr key={l.index}>
                <Td>{l.index + 1}</Td>
                <Td>{intensityLabel(l.intensity)}</Td>
                <Td right>{distance(l.distanceM, units)}</Td>
                <Td right>{paceOf(l.distanceM, l.movingS)}</Td>
                <Td right>{l.avgHR || '–'}</Td>
                <Td right>{l.cadenceSpm || '–'}</Td>
              </tr>
            ))}
          </tbody>
        </table>
      </Card>
    </div>
  )
}

function PlanVsActual({ d, units }: { d: main.ActivityDetail; units: 'km' | 'mi' }) {
  if (d.occurrences.length <= 1 && d.occurrences[0]?.stepIndex === -1) {
    return <Card>รันนี้ไม่ได้ใช้ workout จึงไม่มีแผนให้เทียบ</Card>
  }
  return (
    <Card title={`แผน ${d.plannedS ? duration(d.plannedS) : ''}`}>
      <table className="w-full">
        <thead>
          <tr><Th>ขั้น</Th><Th>เป้า</Th><Th right>ระยะ</Th><Th right>pace</Th><Th right>HR เฉลี่ย</Th><Th right>อยู่ในเป้า</Th><Th>ป้าย</Th></tr>
        </thead>
        <tbody>
          {d.occurrences.map((o, i) => {
            const flags = d.flags.filter((f) => f.occurrence === i)
            const target = o.targetHigh ? `HR ${o.targetLow}–${o.targetHigh}` : ''
            const planned = o.plannedS ? duration(o.plannedS) : o.plannedM ? distance(o.plannedM, units) : ''
            const inTarget = o.targetHigh && o.movingS ? `${Math.round((1 - o.aboveS / o.movingS) * 100)}%` : '–'
            return (
              <tr key={i}>
                <Td>
                  <div className="font-medium">{intensityLabel(o.intensity)}{o.repeat > 1 ? ` รอบ ${o.repeat}` : ''}</div>
                  <div className="max-w-xs truncate text-xs text-stone-500">{o.stepName}</div>
                </Td>
                <Td><div>{planned}</div><div className="text-xs text-stone-500">{target}</div></Td>
                <Td right>{distance(o.distanceM, units)}</Td>
                <Td right>{paceOf(o.distanceM, o.movingS)}</Td>
                <Td right>
                  {o.avgHR || '–'}
                  {o.intensity === 'recovery' && o.minHR > 0 && <div className="text-xs text-stone-500">ต่ำสุด {o.minHR}</div>}
                </Td>
                <Td right>{inTarget}</Td>
                <Td>{flags.map((f, k) => <FlagBadge key={k} flag={f} />)}</Td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </Card>
  )
}

function Charts({ id }: { id: number }) {
  const { data: s, error } = useAsync(() => GetSeries(id), [id])
  const built = useMemo(() => {
    if (!s) return null
    const x = s.t
    const nil = (v: number[]) => v.map((n) => (n > 0 ? n : null))
    // Slower than 15:00/km is walking or standing; hide it so the run stays readable.
    const runPace = (v: number[]) => v.map((n) => (n > 0 && n <= 900 ? n : null))
    const axis = (label: string, scale: string, side: 1 | 3 = 3, fmt?: (v: number) => string): uPlot.Axis => ({
      label, scale, side, values: fmt ? (_u, vals) => vals.map(fmt) : undefined,
    })
    const xAxis: uPlot.Axis = { values: (_u, vals) => vals.map((v) => duration(v)) }
    const mk = (label: string, color: string, invert = false, fmt?: (v: number) => string) =>
      ({
        scales: { x: { time: false }, y: { dir: invert ? -1 : 1 } as uPlot.Scale },
        axes: [xAxis, axis(label, 'y', 3, fmt)],
        series: [{}, { label, stroke: color, width: 1.5, spanGaps: false }],
        cursor: { sync: { key: `run-${id}` } },
      }) as Omit<uPlot.Options, 'width' | 'height'>
    return [
      { title: 'pace (ต่อ กม.)', opts: mk('pace', '#0f766e', true, (v) => pace(v)), data: [x, runPace(s.pace)] as uPlot.AlignedData },
      { title: 'HR', opts: mk('HR', '#dc2626'), data: [x, nil(s.hr)] as uPlot.AlignedData },
      { title: 'cadence (spm)', opts: mk('spm', '#6d28d9'), data: [x, nil(s.cad)] as uPlot.AlignedData },
    ]
  }, [s, id])
  return (
    <div className="space-y-4">
      <ErrorBox error={error} />
      {built?.map((c) => (
        <Card key={c.title} title={c.title}>
          <Chart options={c.opts} data={c.data} height={180} />
        </Card>
      ))}
      {built && <div className="text-xs text-stone-500">ลากบนกราฟเพื่อซูม ดับเบิลคลิกเพื่อกลับไปดูทั้งรัน เคอร์เซอร์ของทั้ง 3 กราฟเลื่อนไปด้วยกัน</div>}
    </div>
  )
}

function Form({ d }: { d: main.ActivityDetail }) {
  const f = d.dynamics
  if (!f.stepLengthM && !f.stanceTimeMs) return <Card>รันนี้ไม่มีข้อมูลท่าวิ่ง</Card>
  return (
    <Card>
      <div className="grid grid-cols-2 gap-4 sm:grid-cols-5">
        <Stat label="Cadence" value={f.cadenceSpm ? `${f.cadenceSpm} spm` : '–'} />
        <Stat label="ระยะก้าว" value={f.stepLengthM ? `${f.stepLengthM.toFixed(2)} ม.` : '–'} />
        <Stat label="เวลาเท้าแตะพื้น" value={f.stanceTimeMs ? `${Math.round(f.stanceTimeMs)} ms` : '–'} />
        <Stat label="การกระเด้ง" value={f.vertOscCm ? `${f.vertOscCm.toFixed(1)} ซม.` : '–'} />
        <Stat label="Vertical ratio" value={f.vertRatio ? `${f.vertRatio.toFixed(1)}%` : '–'} />
      </div>
    </Card>
  )
}

const feels = ['', 'แย่มาก', 'แย่', 'ปกติ', 'ดี', 'ดีมาก']

function FeelForm({ id, feel, onSaved }: { id: number; feel: store.Feel; onSaved: () => void }) {
  const [rpe, setRpe] = useState(feel.rpe)
  const [f, setF] = useState(feel.feel)
  const [note, setNote] = useState(feel.note)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState<unknown>()
  const [saved, setSaved] = useState(false)

  const save = async () => {
    setSaving(true)
    setError(undefined)
    try {
      await SaveFeel(id, new store.Feel({ rpe, feel: f, note }))
      setSaved(true)
      onSaved()
    } catch (e) {
      setError(e)
    } finally {
      setSaving(false)
    }
  }
  return (
    <Card>
      <div className="space-y-4">
        <div>
          <div className="mb-1 text-sm font-medium">RPE (ความเหนื่อย 1–10)</div>
          <div className="flex flex-wrap gap-1">
            {[1, 2, 3, 4, 5, 6, 7, 8, 9, 10].map((n) => (
              <Button key={n} variant={rpe === n ? 'primary' : 'outline'} onClick={() => { setRpe(rpe === n ? 0 : n); setSaved(false) }}>{n}</Button>
            ))}
          </div>
        </div>
        <div>
          <div className="mb-1 text-sm font-medium">รู้สึกยังไง</div>
          <div className="flex flex-wrap gap-1">
            {[1, 2, 3, 4, 5].map((n) => (
              <Button key={n} variant={f === n ? 'primary' : 'outline'} onClick={() => { setF(f === n ? 0 : n); setSaved(false) }}>{feels[n]}</Button>
            ))}
          </div>
        </div>
        <label className="block text-sm font-medium">
          โน้ต
          <textarea value={note} onChange={(e) => { setNote(e.target.value); setSaved(false) }} rows={3} className="mt-1 w-full rounded border border-stone-300 p-2 text-sm font-normal" placeholder="เช่น ท้องไม่ดี, อากาศร้อน, คนเยอะ" />
        </label>
        <div className="flex items-center gap-3">
          <Button onClick={save} disabled={saving}>บันทึก</Button>
          {saved && <Badge tone="good">บันทึกแล้ว</Badge>}
          <span className="text-xs text-stone-500">เก็บในโปรแกรมนี้เท่านั้น ไม่ได้ส่งกลับเข้า Garmin</span>
        </div>
        <ErrorBox error={error} />
      </div>
    </Card>
  )
}
