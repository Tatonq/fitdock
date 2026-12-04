import { describe, expect, it } from 'vitest'
import { distance, duration, intensityLabel, pace, paceOf, ymd } from './format'

describe('pace', () => {
  it('formats seconds per km', () => {
    expect(pace(350.301)).toBe('5:50')
    expect(pace(353.335)).toBe('5:53')
    expect(pace(334.558)).toBe('5:35')
  })
  it('rounds 59.6 s up into the next minute', () => {
    expect(pace(359.6)).toBe('6:00')
  })
  it('handles missing values', () => {
    expect(pace(0)).toBe('–')
    expect(pace(undefined)).toBe('–')
    expect(pace(Infinity)).toBe('–')
  })
  it('derives pace from distance and time', () => {
    expect(paceOf(1000, 350.301)).toBe('5:50')
    expect(paceOf(0, 100)).toBe('–')
  })
})

describe('duration', () => {
  it('formats hours, minutes, seconds', () => {
    expect(duration(4429)).toBe('1:13:49')
    expect(duration(2309)).toBe('38:29')
    expect(duration(5)).toBe('0:05')
  })
  it('handles missing values', () => {
    expect(duration(undefined)).toBe('–')
    expect(duration(-1)).toBe('–')
  })
})

describe('distance', () => {
  it('formats km and miles', () => {
    expect(distance(11641.54)).toBe('11.64 กม.')
    expect(distance(1609.344, 'mi')).toBe('1.00 ไมล์')
  })
})

describe('misc', () => {
  it('formats local dates', () => {
    expect(ymd(new Date(2026, 11, 2))).toBe('2026-12-02')
  })
  it('labels intensities in Thai', () => {
    expect(intensityLabel('recovery')).toBe('พัก')
    expect(intensityLabel('unknown')).toBe('–')
  })
})
