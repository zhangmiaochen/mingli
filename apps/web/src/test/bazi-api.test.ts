import { describe, expect, it } from 'vitest'

import { ApiError } from '@/api/http'
import { parseBaziChartResult } from '@/api/bazi'
import { makeBaziFixture } from '@/test/baziFixture'

describe('BaZi API parser', () => {
  it('accepts the preview chart payload and preserves its rules and relations', () => {
    const fixture = makeBaziFixture()
    const parsed = parseBaziChartResult(fixture)

    expect(parsed).toEqual(fixture)
    expect(parsed.profile.status).toBe('preview')
    expect(parsed.chart.year.ganZhi).toBe('庚午')
    expect(parsed.chart.time.ganZhi).toBe('癸未')
    expect(parsed.chart.relations.map((relation) => relation.kindLabel)).toEqual(['地支六合', '地支三会'])
    expect(parsed.chart.day.hiddenStems.some((hidden) => hidden.touGan)).toBe(true)
    expect(parsed.time.ziHourMode).toBe('A')
  })

  it('rejects non-preview profiles and malformed chart data', () => {
    const nonPreview = makeBaziFixture()
    nonPreview.profile.status = 'approved' as never
    expect(() => parseBaziChartResult(nonPreview)).toThrow(ApiError)

    const missingPillar = makeBaziFixture() as unknown as Record<string, unknown>
    missingPillar.chart = { ...(missingPillar.chart as Record<string, unknown>), time: null }
    expect(() => parseBaziChartResult(missingPillar)).toThrow(ApiError)

    const badMode = makeBaziFixture() as unknown as Record<string, unknown>
    badMode.input = { ...(badMode.input as Record<string, unknown>), ziHourMode: 'D' }
    expect(() => parseBaziChartResult(badMode)).toThrow(ApiError)

    expect(() => parseBaziChartResult(null)).toThrow(ApiError)
  })
})
