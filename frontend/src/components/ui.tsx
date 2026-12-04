// Small UI primitives in the shadcn style (Tailwind classes, no extra deps).
import type { ButtonHTMLAttributes, ReactNode } from 'react'

export function cx(...parts: Array<string | false | null | undefined>): string {
  return parts.filter(Boolean).join(' ')
}

type Variant = 'primary' | 'outline' | 'ghost' | 'danger'

export function Button({ variant = 'primary', className, ...props }: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant }) {
  const styles: Record<Variant, string> = {
    primary: 'bg-stone-900 text-white hover:bg-stone-700',
    outline: 'border border-stone-300 bg-white hover:bg-stone-100',
    ghost: 'hover:bg-stone-100',
    danger: 'bg-red-600 text-red-50 hover:bg-red-700',
  }
  return (
    <button
      className={cx('inline-flex items-center gap-2 rounded-md px-3 py-1.5 text-sm font-medium transition-colors disabled:opacity-50 disabled:pointer-events-none', styles[variant], className)}
      {...props}
    />
  )
}

export function Card({ title, actions, children, className }: { title?: ReactNode; actions?: ReactNode; children: ReactNode; className?: string }) {
  return (
    <section className={cx('rounded-lg border border-stone-200 bg-white p-4', className)}>
      {(title || actions) && (
        <div className="mb-3 flex items-center justify-between gap-2">
          {title && <h2 className="text-sm font-semibold text-stone-700">{title}</h2>}
          {actions}
        </div>
      )}
      {children}
    </section>
  )
}

export type Tone = 'neutral' | 'warn' | 'info' | 'good' | 'bad'

export function Badge({ tone = 'neutral', children, title }: { tone?: Tone; children: ReactNode; title?: string }) {
  const tones: Record<Tone, string> = {
    neutral: 'bg-stone-100 text-stone-700',
    warn: 'bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-200',
    info: 'bg-sky-100 text-sky-800 dark:bg-sky-950 dark:text-sky-200',
    good: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200',
    bad: 'bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-200',
  }
  return <span title={title} className={cx('inline-flex items-center rounded px-1.5 py-0.5 text-xs font-medium whitespace-nowrap', tones[tone])}>{children}</span>
}

export function Stat({ label, value, hint }: { label: string; value: ReactNode; hint?: string }) {
  return (
    <div>
      <div className="text-xs text-stone-500">{label}</div>
      <div className="text-lg font-semibold tabular-nums">{value}</div>
      {hint && <div className="text-xs text-stone-400">{hint}</div>}
    </div>
  )
}

export function Tabs<T extends string>({ tabs, value, onChange }: { tabs: Array<{ id: T; label: string }>; value: T; onChange: (t: T) => void }) {
  return (
    <div role="tablist" className="mb-4 flex gap-1 border-b border-stone-200">
      {tabs.map((t) => (
        <button
          key={t.id}
          role="tab"
          aria-selected={value === t.id}
          onClick={() => onChange(t.id)}
          className={cx('-mb-px border-b-2 px-3 py-2 text-sm', value === t.id ? 'border-stone-900 font-semibold' : 'border-transparent text-stone-500 hover:text-stone-800')}
        >
          {t.label}
        </button>
      ))}
    </div>
  )
}

export function Empty({ children }: { children: ReactNode }) {
  return <div className="rounded-lg border border-dashed border-stone-300 p-8 text-center text-sm text-stone-500">{children}</div>
}

export function ErrorBox({ error }: { error: unknown }) {
  if (!error) return null
  return <div role="alert" className="rounded-md border border-red-200 bg-red-50 p-3 text-sm text-red-800 dark:border-red-900 dark:bg-red-950 dark:text-red-200">{String(error)}</div>
}

export function Th({ children, right }: { children?: ReactNode; right?: boolean }) {
  return <th className={cx('border-b border-stone-200 px-2 py-1.5 text-xs font-medium text-stone-500', right ? 'text-right' : 'text-left')}>{children}</th>
}

export function Td({ children, right, className }: { children?: ReactNode; right?: boolean; className?: string }) {
  return <td className={cx('border-b border-stone-100 px-2 py-1.5 text-sm tabular-nums', right && 'text-right', className)}>{children}</td>
}
