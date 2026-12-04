import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FlagBadge, flagLabel, flagTone } from './FlagBadge'

const flag = (kind: string, extra: Partial<{ info: boolean; count: number }> = {}) =>
  ({ kind, info: false, message: `msg ${kind}`, ...extra })

describe('FlagBadge', () => {
  it.each([
    ['stops', 'หยุด 9 ครั้ง', { count: 9 }],
    ['hr_over', 'HR เกินเป้า', {}],
    ['rest_no_drop', 'พักไม่ลง', {}],
    ['short_rep', 'ระยะขาด', { info: true }],
    ['under_plan', 'ต่ำกว่าแผน', {}],
    ['over_plan', 'เกินแผน', {}],
  ])('renders %s as %s', (kind, label, extra) => {
    render(<FlagBadge flag={flag(kind, extra)} />)
    const el = screen.getByText(label)
    expect(el.getAttribute('title')).toBe(`msg ${kind}`)
  })

  it('uses tones by severity', () => {
    expect(flagTone(flag('rest_no_drop'))).toBe('bad')
    expect(flagTone(flag('stops', { count: 1 }))).toBe('warn')
    expect(flagTone(flag('short_rep', { info: true }))).toBe('info')
  })

  it('falls back to the raw kind', () => {
    expect(flagLabel(flag('new_kind'))).toBe('new_kind')
  })
})
