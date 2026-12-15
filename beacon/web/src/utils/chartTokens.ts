/**
 * @Description: 图表序列色与图例文字色统一从设计 token 解析，避免写死色值。
 * 与 beacon/web/DESIGN.md §5.1（chart-1..chart-6 图表序列色）保持单一来源。
 */

export const CHART_SERIES_TOKENS = [
    '--am-chart-1',
    '--am-chart-2',
    '--am-chart-3',
    '--am-chart-4',
    '--am-chart-5',
    '--am-chart-6',
]

const CHART_LEGEND_TEXT_TOKEN = '--am-foreground-secondary'

/** 读取单个设计 token 的当前主题取值，浏览器外返回空串。 */
export function resolveChartTokenValue(token: string): string {
    if (typeof window === 'undefined')
        return ''
    return getComputedStyle(document.documentElement).getPropertyValue(token).trim()
}

/** 图表序列色板，顺序与 chart-1..chart-6 一致。 */
export function resolveChartPalette(): string[] {
    if (typeof window === 'undefined')
        return CHART_SERIES_TOKENS.map(() => '')
    const styles = getComputedStyle(document.documentElement)
    return CHART_SERIES_TOKENS.map(token => styles.getPropertyValue(token).trim())
}

/** 图例文字色，取次级前景色，暗色主题下同样可读。 */
export function resolveChartLegendTextColor(): string {
    return resolveChartTokenValue(CHART_LEGEND_TEXT_TOKEN)
}

/** 图例文字样式：13px 次级前景色（§7.1）。 */
export function chartLegendTextStyle(): { color: string, fontSize: number } {
    return { color: resolveChartLegendTextColor(), fontSize: 13 }
}

const CHART_AXIS_TEXT_TOKEN = '--am-foreground-muted'

/** 坐标轴刻度文字样式（§7.1：11px mono muted，右对齐由 ECharts 默认承担）。 */
export function chartAxisTextStyle(): { color: string, fontFamily: string, fontSize: number } {
    const mono = resolveChartTokenValue('--am-font-mono') || 'Geist Mono'
    return {
        color: resolveChartTokenValue(CHART_AXIS_TEXT_TOKEN),
        fontFamily: `${mono}, SFMono-Regular, Consolas, monospace`,
        fontSize: 11,
    }
}

/** 把坐标轴文字 token 写进 option（xAxis / yAxis 支持单对象与数组两种形态）。 */
export function applyChartAxisText(option: Record<string, any>): void {
    const style = chartAxisTextStyle()
    const axes = [option.xAxis, option.yAxis]
        .flatMap(axis => (Array.isArray(axis) ? axis : [axis]))
        .filter((axis): axis is Record<string, any> => Boolean(axis) && typeof axis === 'object')
    for (const axis of axes)
        axis.axisLabel = { ...(axis.axisLabel ?? {}), ...style }
}

/** 便捷包装：克隆后写入坐标轴文字 token。 */
export function withChartAxisText<T extends Record<string, any>>(option: T): T {
    applyChartAxisText(option)
    return option
}
