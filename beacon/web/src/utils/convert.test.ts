import { describe, expect, it } from 'vitest'
import { convertBytesToReadable, formatBytesCompact } from '@/utils/convert'

describe('convertBytesToReadable', () => {
    it('returns bytes for small values', () => {
        expect(convertBytesToReadable(0)).toBe('0.00 B')
        expect(convertBytesToReadable(512)).toBe('512.00 B')
    })

    it('converts to KB', () => {
        expect(convertBytesToReadable(1024)).toBe('1.00 KB')
        expect(convertBytesToReadable(2048)).toBe('2.00 KB')
    })

    it('converts to MB', () => {
        expect(convertBytesToReadable(1048576)).toBe('1.00 MB')
    })

    it('converts to GB', () => {
        expect(convertBytesToReadable(1073741824)).toBe('1.00 GB')
    })

    it('converts to TB', () => {
        expect(convertBytesToReadable(1099511627776)).toBe('1.00 TB')
    })

    it('stops at TB for very large values', () => {
        const result = convertBytesToReadable(1099511627776 * 1024)
        expect(result).toContain('TB')
    })
})

describe('formatBytesCompact', () => {
    it('keeps integer precision below MB so the metric line stays short', () => {
        expect(formatBytesCompact(0)).toBe('0 B')
        expect(formatBytesCompact(512)).toBe('512 B')
        expect(formatBytesCompact(1024)).toBe('1 KB')
        expect(formatBytesCompact(1536)).toBe('2 KB')
    })

    it('uses one decimal from MB upwards', () => {
        expect(formatBytesCompact(1048576)).toBe('1.0 MB')
        expect(formatBytesCompact(1073741824)).toBe('1.0 GB')
        expect(formatBytesCompact(1073741824 * 1.5)).toBe('1.5 GB')
        expect(formatBytesCompact(1099511627776)).toBe('1.0 TB')
    })

    it('treats non-finite or negative input as zero', () => {
        expect(formatBytesCompact(Number.NaN)).toBe('0 B')
        expect(formatBytesCompact(-1)).toBe('0 B')
        expect(formatBytesCompact(Number.POSITIVE_INFINITY)).toBe('0 B')
    })
})
