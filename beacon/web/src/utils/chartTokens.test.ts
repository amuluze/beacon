import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import {
    applyChartAxisText,
    chartAxisTextStyle,
    withChartAxisText,
} from './chartTokens'

const MUTED_TOKEN = '--am-foreground-muted'
const MONO_TOKEN = '--am-font-mono'

function setToken(name: string, value: string) {
    document.documentElement.style.setProperty(name, value)
}

describe('chart axis text tokens (beacon/web/DESIGN.md §7.1)', () => {
    beforeEach(() => {
        setToken(MUTED_TOKEN, '#7C8CA3')
        setToken(MONO_TOKEN, 'Geist Mono')
    })

    afterEach(() => {
        document.documentElement.style.removeProperty(MUTED_TOKEN)
        document.documentElement.style.removeProperty(MONO_TOKEN)
    })

    it('reads the muted foreground, mono family and 11px size from theme tokens', () => {
        expect(chartAxisTextStyle()).toEqual({
            color: '#7C8CA3',
            fontFamily: 'Geist Mono, SFMono-Regular, Consolas, monospace',
            fontSize: 11,
        })
    })

    it('falls back to the Geist Mono stack when the mono token is missing', () => {
        document.documentElement.style.removeProperty(MONO_TOKEN)
        expect(chartAxisTextStyle().fontFamily).toBe('Geist Mono, SFMono-Regular, Consolas, monospace')
    })

    it('styles a single xAxis/yAxis and keeps an existing formatter', () => {
        const option: Record<string, any> = {
            xAxis: { type: 'time' },
            yAxis: { type: 'value', axisLabel: { formatter: '{value} %' } },
        }

        const result = withChartAxisText(option)

        expect(result).toBe(option)
        expect(option.xAxis.axisLabel).toMatchObject({ color: '#7C8CA3', fontSize: 11 })
        expect(option.yAxis.axisLabel).toMatchObject({ formatter: '{value} %', color: '#7C8CA3' })
    })

    it('styles every entry of array axes without dropping their geometry', () => {
        const option: Record<string, any> = {
            xAxis: [{ type: 'time' }],
            yAxis: [
                { type: 'value', min: 0, max: 100, interval: 20 },
                { type: 'value' },
            ],
        }

        applyChartAxisText(option)

        expect(option.xAxis[0].axisLabel).toMatchObject({ color: '#7C8CA3', fontFamily: expect.stringContaining('Geist Mono') })
        expect(option.yAxis).toHaveLength(2)
        for (const axis of option.yAxis)
            expect(axis.axisLabel).toMatchObject({ color: '#7C8CA3', fontSize: 11 })
        expect(option.yAxis[0]).toMatchObject({ min: 0, max: 100, interval: 20 })
    })

    it('tolerates options without axes', () => {
        expect(() => applyChartAxisText({ series: [] })).not.toThrow()
        expect(() => applyChartAxisText({ xAxis: null, yAxis: undefined })).not.toThrow()
    })
})
