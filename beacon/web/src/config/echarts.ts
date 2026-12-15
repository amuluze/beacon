/**
 * @Author     : Amu
 * @Date       : 2024/11/26 12:00
 * @Description:
 */
import type { EChartsOption } from '@/components/Echarts/echarts.ts'

const bytesPerSecondUnits = ['B/s', 'KB/s', 'MB/s', 'GB/s', 'TB/s']
const byteUnits = ['B', 'KB', 'MB', 'GB', 'TB']

function seriesMetricValue(value: unknown): number {
    if (Array.isArray(value))
        return Number(value[1] ?? 0)
    return Number(value)
}

function formatBytes(bytes: number): string {
    let value = bytes
    let unitIndex = 0
    while (Math.abs(value) >= 1024 && unitIndex < byteUnits.length - 1) {
        value /= 1024
        unitIndex++
    }
    return `${value.toFixed(2)} ${byteUnits[unitIndex]}`
}

function formatPercentageTooltip(params: any[]): string {
    return `${seriesMetricValue(params[0]?.value)}%`
}

// ECharts 6 的图例默认定位在底部，会与时间轴标签重叠；主机图卡统一锚定到绘图区右上方。
function timeAxis() {
    return {
        type: 'time',
        boundaryGap: false,
    }
}

export function formatBytesPerSecond(bytesPerSecond: number): string {
    let value = bytesPerSecond
    let unitIndex = 0
    while (Math.abs(value) >= 1024 && unitIndex < bytesPerSecondUnits.length - 1) {
        value /= 1024
        unitIndex++
    }
    return `${value.toFixed(2)} ${bytesPerSecondUnits[unitIndex]}`
}

export const cpuTrendingOption = {
    tooltip: {
        trigger: 'axis',
        formatter: formatPercentageTooltip,
        axisPointer: {
            type: 'cross',
            label: {
                backgroundColor: '#6a7985',
            },
        },
    },
    legend: {
        data: [{ name: 'CPU 使用率' }],
        left: 'right',
        top: 0,
        bottom: 'auto',
    },
    grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
    },
    xAxis: timeAxis(),
    yAxis: [
        {
            type: 'value',
            min: 0,
            max: 100,
            interval: 20,
            axisLabel: {
                show: true,
                formatter: '{value} %',
            },
        },
    ],
    series: [
        {
            name: 'CPU 使用率',
            type: 'line',
            smooth: true,
            lineStyle: {
                width: 2,
            },
            data: [],
        },
    ],
} as EChartsOption

export const memTrendingOption = {
    tooltip: {
        trigger: 'axis',
        formatter: formatPercentageTooltip,
        axisPointer: {
            type: 'cross',
            label: {
                backgroundColor: '#6a7985',
            },
        },
    },
    legend: {
        data: ['内存使用率'],
        left: 'right',
        top: 0,
        bottom: 'auto',
    },
    grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
    },
    xAxis: timeAxis(),
    yAxis: [
        {
            type: 'value',
            min: 0,
            max: 100,
            interval: 20,
            axisLabel: {
                show: true,
                formatter: '{value} %',
            },
        },
    ],
    series: [
        {
            name: '内存使用率',
            type: 'line',
            smooth: true,
            lineStyle: {
                width: 2,
            },
            data: [],
        },
    ],
} as EChartsOption

export const diskTrendingOption = {
    tooltip: {
        trigger: 'axis',
        formatter(params: any): string {
            let res = ''
            params.forEach((item: any) => {
                res += `${item.seriesName}: ${formatBytesPerSecond(seriesMetricValue(item.value))}<br/>`
            })
            return res
        },
        axisPointer: {
            type: 'cross',
            label: {
                backgroundColor: '#6a7985',
            },
        },
    },
    legend: {
        data: ['读', '写'],
        left: 'right',
        top: 0,
        bottom: 'auto',
    },
    grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
    },
    xAxis: timeAxis(),
    yAxis: [
        {
            type: 'value',
            min: 0,
            axisLabel: {
                show: true,
                formatter: formatBytesPerSecond,
            },
        },
    ],
    series: [
        {
            name: 'Read',
            type: 'line',
            smooth: true,
            lineStyle: {
                width: 2,
            },
            data: [],
        },
        {
            name: 'Write',
            type: 'line',
            smooth: true,
            lineStyle: {
                width: 2,
            },
            data: [],
        },
    ],
} as EChartsOption

// §7.1 磁盘容量卡：纵轴与 CPU / 内存一致固定 0–100%，每块磁盘一条百分比曲线。
export const diskSpaceTrendingOption = {
    tooltip: {
        trigger: 'axis',
        formatter(params: any): string {
            let res = ''
            params.forEach((item: any) => {
                res += `${item.seriesName}: ${seriesMetricValue(item.value).toFixed(1)}%<br/>`
            })
            return res
        },
        axisPointer: {
            type: 'cross',
            label: {
                backgroundColor: '#6a7985',
            },
        },
    },
    legend: {
        data: [],
        left: 'right',
        top: 0,
        bottom: 'auto',
    },
    grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
    },
    xAxis: timeAxis(),
    yAxis: [
        {
            type: 'value',
            min: 0,
            max: 100,
            interval: 20,
            axisLabel: {
                show: true,
                formatter: '{value} %',
            },
        },
    ],
    series: [],
} as EChartsOption

export const netTrendingOption = {
    tooltip: {
        trigger: 'axis',
        formatter(params: any): string {
            let res = ''
            params.forEach((item: any) => {
                res += `${item.seriesName}: ${formatBytesPerSecond(seriesMetricValue(item.value))}<br/>`
            })
            return res
        },
        axisPointer: {
            type: 'cross',
            label: {
                backgroundColor: '#6a7985',
            },
        },
    },
    legend: {
        data: ['接收', '发送'],
        left: 'right',
        top: 0,
        bottom: 'auto',
    },
    grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
    },
    xAxis: timeAxis(),
    yAxis: [
        {
            type: 'value',
            min: 0,
            axisLabel: {
                show: true,
                formatter: formatBytesPerSecond,
            },
        },
    ],
    series: [
        {
            name: 'Receive',
            type: 'line',
            smooth: true,
            lineStyle: {
                width: 2,
            },
            data: [],
        },
        {
            name: 'Send',
            type: 'line',
            smooth: true,
            lineStyle: {
                width: 2,
            },
            data: [],
        },
    ],
} as EChartsOption

// 网络连接数：连接数量纲为「条」，纵轴为整数、无固定上界（不像占用率那样恒为 0–100）。
export const netConnTrendingOption = {
    tooltip: {
        trigger: 'axis',
        formatter(params: any): string {
            let res = ''
            params.forEach((item: any) => {
                res += `${item.seriesName}: ${seriesMetricValue(item.value).toFixed(0)} 条<br/>`
            })
            return res
        },
        axisPointer: {
            type: 'cross',
            label: {
                backgroundColor: '#6a7985',
            },
        },
    },
    legend: {
        data: [],
        left: 'right',
        top: 0,
        bottom: 'auto',
    },
    grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
    },
    xAxis: timeAxis(),
    yAxis: [
        {
            type: 'value',
            min: 0,
            // 连接数只能是整数，minInterval 避免出现 2.5 个连接这类刻度。
            minInterval: 1,
            axisLabel: {
                show: true,
                formatter: '{value}',
            },
        },
    ],
    series: [],
} as EChartsOption

export const containerCpuOption = {
    title: {
        text: 'CPU',
        // §7.2 图内名：左上角 14/600
        left: 0,
        top: 0,
        textStyle: {
            fontSize: 14,
            fontWeight: 600,
        },
    },
    tooltip: {
        trigger: 'axis',
        formatter: formatPercentageTooltip,
        axisPointer: {
            type: 'cross',
            label: {
                backgroundColor: '#6a7985',
            },
        },
    },
    legend: {
        show: false,
        data: [],
    },
    grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
    },
    xAxis: timeAxis(),
    // §7.2 CPU 纵轴为百分比刻度，刻度带 ` %` 后缀；上界随数据自适应。
    yAxis: {
        type: 'value',
        axisLabel: {
            show: true,
            formatter: '{value} %',
        },
    },
    series: [],
} as EChartsOption

export const containerMemOption = {
    title: {
        text: '内存',
        // §7.2 图内名：左上角 14/600
        left: 0,
        top: 0,
        textStyle: {
            fontSize: 14,
            fontWeight: 600,
        },
    },
    tooltip: {
        trigger: 'axis',
        formatter(params: any): string {
            let res = ''
            params.forEach((item: any) => {
                res += `${item.seriesName}: ${formatBytes(seriesMetricValue(item.value))}<br/>`
            })
            return res
        },
        axisPointer: {
            type: 'cross',
            label: {
                backgroundColor: '#6a7985',
            },
        },
    },
    legend: {
        show: false,
        data: [],
    },
    grid: {
        left: '3%',
        right: '4%',
        bottom: '3%',
        containLabel: true,
    },
    xAxis: timeAxis(),
    yAxis: {
        type: 'value',
        axisLabel: {
            show: true,
            formatter: formatBytes,
        },
    },
    series: [],
} as EChartsOption
