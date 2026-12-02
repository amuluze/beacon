/**
 * @Author     : Amu
 * @Date       : 2024/3/12 13:17
 * @Description:
 */

export function convertBytesToReadable(bytes: number): string {
    const units = ['B', 'KB', 'MB', 'GB', 'TB']
    let unitIndex = 0
    while (bytes >= 1024 && unitIndex < units.length - 1) {
        bytes /= 1024
        unitIndex++
    }
    return `${bytes.toFixed(2)} ${units[unitIndex]}`
}

/**
 * 紧凑容量格式化：KB 以下保留整数，MB 起保留一位小数，用于图卡指标行。
 * 与 convertBytesToReadable 的区别只在精度——指标行要和百分比挤在同一行，
 * 两位小数会把「已用 / 总容量」拉得过长。
 */
export function formatBytesCompact(bytes: number): string {
    if (!Number.isFinite(bytes) || bytes <= 0)
        return '0 B'
    const units = ['B', 'KB', 'MB', 'GB', 'TB']
    let value = bytes
    let unitIndex = 0
    while (value >= 1024 && unitIndex < units.length - 1) {
        value /= 1024
        unitIndex++
    }
    const digits = unitIndex <= 1 ? 0 : 1
    return `${value.toFixed(digits)} ${units[unitIndex]}`
}
