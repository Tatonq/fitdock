import { useEffect, useRef } from 'react'
import uPlot from 'uplot'
import 'uplot/dist/uPlot.min.css'
import { useDark } from '../lib/theme'

/** Thin uPlot wrapper that resizes with its container. A series stroke written as
 *  a CSS variable name (e.g. '--chart-hr') is read from index.css, so charts
 *  follow the light / dark theme. */
export function Chart({ options, data, height = 220 }: { options: Omit<uPlot.Options, 'width' | 'height'>; data: uPlot.AlignedData; height?: number }) {
  const box = useRef<HTMLDivElement>(null)
  const dark = useDark()
  useEffect(() => {
    const el = box.current
    if (!el) return
    const css = getComputedStyle(document.documentElement)
    const color = (c: unknown) => (typeof c === 'string' && c.startsWith('--') ? css.getPropertyValue(c).trim() : c)
    const axis = css.getPropertyValue('--chart-axis').trim()
    const grid = css.getPropertyValue('--chart-grid').trim()
    const themed = {
      ...options,
      axes: (options.axes ?? [{}, {}]).map((a) => ({
        stroke: axis,
        grid: { show: true, stroke: grid, width: 1 },
        ticks: { show: true, stroke: grid, width: 1 },
        ...a,
      })),
      series: options.series.map((s) => ({
        ...s,
        stroke: color(s.stroke) as uPlot.Series['stroke'],
        // Point centres take the card colour instead of uPlot's fixed white.
        ...(s.points ? { points: { fill: css.getPropertyValue('--color-white').trim(), ...s.points } } : {}),
      })),
    }
    const plot = new uPlot({ ...themed, width: el.clientWidth || 600, height }, data, el)
    const ro = new ResizeObserver(() => plot.setSize({ width: el.clientWidth, height }))
    ro.observe(el)
    return () => {
      ro.disconnect()
      plot.destroy()
    }
  }, [options, data, height, dark])
  return <div ref={box} className="w-full" />
}
