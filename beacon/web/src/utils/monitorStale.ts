/**
 * 监控数据过期态的展示格式化（beacon/web/DESIGN.md §7.5）。
 * 单调的秒数 → 中文时长；时间戳 → 稿面「最后采样」的两种精度。
 */
import { dayjs } from 'element-plus'

type Translator = (key: string, params?: Record<string, unknown>) => string

/** 把「已中断多少秒」格式化为时长：<60 秒 → 秒；<60 分钟 → 分钟；否则小时 + 分钟。 */
export function formatMonitorAge(seconds: number, t?: Translator): string {
    if (!Number.isFinite(seconds) || seconds <= 0) {
        return t ? t('monitor.stalePanel.durationZero') : '0 分钟'
    }
    const total = Math.floor(seconds)
    if (total < 60) {
        return t ? t('monitor.stalePanel.durationSeconds', { count: total }) : `${total} 秒`
    }
    const minutes = Math.floor(total / 60)
    if (minutes < 60) {
        return t ? t('monitor.stalePanel.durationMinutes', { count: minutes }) : `${minutes} 分钟`
    }
    const hours = Math.floor(minutes / 60)
    const rest = minutes % 60
    if (t) {
        return rest > 0
            ? t('monitor.stalePanel.durationHoursMinutes', { hours, minutes: rest })
            : t('monitor.stalePanel.durationHours', { hours })
    }
    return rest > 0 ? `${hours} 小时 ${rest} 分钟` : `${hours} 小时`
}

/** 完整采样时刻：YYYY-MM-DD HH:mm:ss，零值回落 `-`。 */
export function formatSampleTime(epochSeconds: number): string {
    if (!epochSeconds) {
        return '-'
    }
    return dayjs.unix(epochSeconds).format('YYYY-MM-DD HH:mm:ss')
}

/** 指标值旁的短时刻：HH:mm:ss，零值回落 `-`。 */
export function formatSampleClock(epochSeconds: number): string {
    if (!epochSeconds) {
        return '-'
    }
    return dayjs.unix(epochSeconds).format('HH:mm:ss')
}
