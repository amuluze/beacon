import { flushPromises, shallowMount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import HostMonitor from './index.vue'

const clock = vi.hoisted(() => ({ unixTime: 1_000 }))

const selectionState = vi.hoisted(() => {
    const state = {
        selectedAgentID: 'agent-a',
        isAgentEmpty: false,
        ensureSelectedAgent: vi.fn<() => Promise<string>>(),
        loadAgents: vi.fn<() => Promise<string>>(),
    }
    state.ensureSelectedAgent.mockImplementation(async () => state.selectedAgentID)
    state.loadAgents.mockImplementation(async () => state.selectedAgentID)
    return state
})

const apiMocks = vi.hoisted(() => ({
    queryCPUInfo: vi.fn(),
    queryCPUUsage: vi.fn(),
    queryDiskInfo: vi.fn(),
    queryDiskUsage: vi.fn(),
    queryMemInfo: vi.fn(),
    queryMemUsage: vi.fn(),
    queryNetConnUsage: vi.fn(),
    queryNetworkUsage: vi.fn(),
}))

const containerApiMocks = vi.hoisted(() => ({
    queryContainersUsage: vi.fn(),
}))

const {
    queryCPUInfo,
    queryCPUUsage,
    queryDiskInfo,
    queryDiskUsage,
    queryMemInfo,
    queryMemUsage,
    queryNetConnUsage,
    queryNetworkUsage,
} = apiMocks

vi.mock('element-plus', async (importOriginal) => {
    const actual = await importOriginal<typeof import('element-plus')>()
    const dayjs = Object.assign(
        (value?: number) => ({
            format: () => String(value ?? ''),
            unix: () => clock.unixTime++,
        }),
        {
            unix: (value: number) => ({ format: () => String(value) }),
        },
    )
    return {
        ...actual,
        dayjs,
    }
})

vi.mock('@/hooks/useAgentSelection', async () => {
    const { computed } = await import('vue')
    return {
        useAgentSelection: () => ({
            selectedAgentID: computed({
                get: () => selectionState.selectedAgentID,
                set: value => selectionState.selectedAgentID = value,
            }),
            isAgentEmpty: computed(() => selectionState.isAgentEmpty),
            agentParams: computed(() => selectionState.selectedAgentID ? { agent_id: selectionState.selectedAgentID } : {}),
            ensureSelectedAgent: selectionState.ensureSelectedAgent,
            loadAgents: selectionState.loadAgents,
        }),
    }
})

vi.mock('@/api/host', () => apiMocks)
vi.mock('@/api/container', () => containerApiMocks)

vi.mock('vue-i18n', async () => {
    const { ref } = await import('vue')
    const { default: zh } = await import('@/languages/modules/zh')
    const t = (key: string, params?: Record<string, unknown>) => {
        const value = key.split('.').reduce<any>((acc, part) => acc?.[part], zh)
        if (typeof value !== 'string')
            return key
        return params ? value.replace(/\{(\w+)\}/g, (_, name) => String(params[name] ?? '')) : value
    }
    return {
        useI18n: () => ({ t, locale: ref('zh') }),
        createI18n: () => ({ global: { t } }),
    }
})

const ElSelectStub = defineComponent({
    name: 'ElSelect',
    props: {
        modelValue: Number,
    },
    emits: ['update:modelValue'],
    template: '<div data-testid="density-select"><slot /></div>',
})

const EchartsStub = defineComponent({
    name: 'Echarts',
    props: {
        option: {
            type: Object,
            required: true,
        },
    },
    template: '<div class="echarts-stub" />',
})

function trendData(value: number, timestamp = 900) {
    return { data: { data: [{ timestamp, value }] } }
}

const AgentEmptyStateStub = defineComponent({
    name: 'AgentEmptyState',
    emits: ['refresh'],
    template: '<div data-testid="agent-empty" />',
})

const mountedWrappers: Array<{ unmount: () => void }> = []

function mountHostMonitor(options: { track?: boolean } = {}) {
    const wrapper = shallowMount(HostMonitor, {
        global: {
            stubs: {
                AgentEmptyState: AgentEmptyStateStub,
                DataStaleTag: { template: '<span />' },
                // 上下文条是真实组件，密度选择器需要能被测试直接驱动
                MonitorContextBar: false,
                Echarts: EchartsStub,
                echarts: EchartsStub,
                ElOption: { template: '<span />' },
                ElSelect: ElSelectStub,
            },
        },
    })
    if (options.track !== false)
        mountedWrappers.push(wrapper)
    return wrapper
}

function chartOptions(wrapper: ReturnType<typeof mountHostMonitor>): Record<string, any>[] {
    const charts = wrapper.findAllComponents({ name: 'Index' })
    return charts.map(chart => chart.props('option') as Record<string, any>)
}

beforeEach(() => {
    vi.clearAllMocks()
    clock.unixTime = 1_000
    selectionState.selectedAgentID = 'agent-a'
    selectionState.isAgentEmpty = false

    queryCPUInfo.mockResolvedValue({ data: { percent: 12.3, stale: false, timestamp: 100 } })
    queryCPUUsage.mockResolvedValue(trendData(12.3))
    queryMemInfo.mockResolvedValue({ data: { percent: 45.6, total: 2048, used: 1024, stale: false, timestamp: 100 } })
    queryMemUsage.mockResolvedValue(trendData(45.6))
    queryDiskInfo.mockResolvedValue({
        data: {
            info: [{
                device: 'disk0',
                percent: 68.4,
                total: 66 * 1024 ** 3,
                used: Math.round(0.684 * 66 * 1024 ** 3),
                timestamp: 100,
            }],
            freshness: { collected_at: 100, age_seconds: 0, stale: false, degraded: false },
        },
    })
    queryDiskUsage.mockResolvedValue({
        data: {
            usage: [{
                device: 'disk0',
                data: [{ timestamp: 900, io_read: 1024, io_write: 2048 }],
                space: [{ timestamp: 900, value: 68.4 }],
            }],
        },
    })
    queryNetworkUsage.mockResolvedValue({
        data: { usage: [{ ethernet: 'eth0', data: [{ timestamp: 900, bytes_recv: 4096, bytes_sent: 8192 }] }] },
    })
    queryNetConnUsage.mockResolvedValue({
        data: {
            points: [
                { timestamp: 800, total: 40, established: 20, time_wait: 9, listen: 5, close_wait: 2 },
                { timestamp: 900, total: 52, established: 31, time_wait: 12, listen: 6, close_wait: 3 },
            ],
        },
    })
    containerApiMocks.queryContainersUsage.mockResolvedValue({
        data: { cpu_usage: {}, mem_usage: {}, freshness: { collected_at: 0 } },
    })
})

afterEach(() => {
    mountedWrappers.splice(0).forEach(wrapper => wrapper.unmount())
})

describe('host monitor time density', () => {
    it('renders the six host charts inside the unified workspace grid', () => {
        const wrapper = mountHostMonitor()

        // 高度约束已统一到全局 .am-chart-area，host 视图复用全局 class，
        // 不再保留 host-monitor__* 局部覆盖，确保与容器监控图表高度一致。
        expect(wrapper.find('.host-monitor').exists()).toBe(true)
        expect(wrapper.findAll('.am-chart-grid')).toHaveLength(1)
        // 六张卡按 2 列三行排布：磁盘容量与网络连接数并排占第 3 行，共 3 个 row / 6 个图区 / 6 张图卡。
        expect(wrapper.findAll('.am-chart-row')).toHaveLength(3)
        expect(wrapper.findAll('.am-chart-area')).toHaveLength(6)
        expect(wrapper.findAll('.am-chart-card')).toHaveLength(6)
        expect(wrapper.text()).not.toContain('agent.openTerminal')
    })

    it('preserves runtime axis formatters and timestamped numeric series values', async () => {
        const wrapper = mountHostMonitor()
        await flushPromises()

        const options = chartOptions(wrapper)
        expect(options).toHaveLength(6)
        // 磁盘 IO（索引 2）与网络（索引 3）的纵轴用运行时格式化函数；
        // 磁盘容量（索引 4）固定 0–100% 刻度，连接数（索引 5）为整数刻度，均无需自定义格式化。
        expect(typeof options[2].yAxis[0].axisLabel.formatter).toBe('function')
        expect(typeof options[3].yAxis[0].axisLabel.formatter).toBe('function')
        expect(options[4].yAxis[0].max).toBe(100)
        expect(options[5].yAxis[0].minInterval).toBe(1)
        options.forEach((option) => {
            option.series.forEach((series: { data: unknown[] }) => {
                expect(series.data.every((point) => {
                    return Array.isArray(point) && typeof point[0] === 'number' && typeof point[1] === 'number'
                })).toBe(true)
            })
        })
    })

    it('uses one shared five-minute window for every request and chart after density changes', async () => {
        const wrapper = mountHostMonitor()
        await flushPromises()
        clock.unixTime = 3_000

        wrapper.findComponent(ElSelectStub).vm.$emit('update:modelValue', 300)
        await flushPromises()

        const expectedRange = { agent_id: 'agent-a', start_time: 2_700, end_time: 3_000 }
        expect(queryCPUUsage).toHaveBeenLastCalledWith(expectedRange)
        expect(queryMemUsage).toHaveBeenLastCalledWith(expectedRange)
        expect(queryDiskUsage).toHaveBeenLastCalledWith(expectedRange)
        expect(queryNetworkUsage).toHaveBeenLastCalledWith(expectedRange)
        chartOptions(wrapper).forEach((option) => {
            expect(option.xAxis).toMatchObject({
                type: 'time',
                min: 2_700_000,
                max: 3_000_000,
            })
        })
    })

    it('ignores a stale response from the previous density', async () => {
        let resolveOld!: (value: ReturnType<typeof trendData>) => void
        let resolveCurrent!: (value: ReturnType<typeof trendData>) => void
        queryCPUUsage
            .mockReset()
            .mockImplementationOnce(async () => new Promise(resolve => resolveOld = resolve))
            .mockImplementationOnce(async () => new Promise(resolve => resolveCurrent = resolve))

        const wrapper = mountHostMonitor()
        await flushPromises()
        wrapper.findComponent(ElSelectStub).vm.$emit('update:modelValue', 120)
        await flushPromises()

        resolveCurrent(trendData(22))
        await flushPromises()
        expect(chartOptions(wrapper)[0].series[0].data.map((point: [number, number]) => point[1])).toEqual([22])

        resolveOld(trendData(81))
        await flushPromises()
        expect(chartOptions(wrapper)[0].series[0].data.map((point: [number, number]) => point[1])).toEqual([22])
    })
})

describe('host monitor chart legends and series colors', () => {
    const tokenValues: Record<string, string> = {
        '--am-chart-1': '#0A7C79',
        '--am-chart-2': '#4FB8B4',
        '--am-chart-3': '#7C5CE0',
        '--am-chart-4': '#B45309',
        '--am-chart-5': '#047857',
        '--am-chart-6': '#E11D48',
        '--am-accent-warning': '#B45309',
        '--am-foreground-secondary': '#475569',
    }

    function stubTokenValues() {
        const original = window.getComputedStyle.bind(window)
        return vi.spyOn(window, 'getComputedStyle').mockImplementation((element) => {
            const style = original(element)
            return new Proxy(style, {
                get(target, property) {
                    if (property === 'getPropertyValue')
                        return (name: string) => tokenValues[name] ?? target.getPropertyValue(name)
                    const value = Reflect.get(target, property)
                    return typeof value === 'function' ? value.bind(target) : value
                },
            })
        })
    }

    it('names multi-series legends per design wording and colors them by chart tokens', async () => {
        const spy = stubTokenValues()
        const wrapper = mountHostMonitor()
        await flushPromises()

        const options = chartOptions(wrapper)
        const [cpu, mem, disk, net] = options

        // ECharts 6 图例默认在底部，会压住时间轴；主机图卡统一固定在绘图区右上方。
        options.forEach((option) => {
            expect(option.legend.left).toBe('right')
            expect(option.legend.top).toBe(0)
            expect(option.legend.bottom).toBe('auto')
        })

        // 单序列卡：CPU 取 chart-1，内存取 accent-warning
        expect(cpu.legend.data).toEqual(['CPU 使用率'])
        expect(cpu.series[0].lineStyle.color).toBe('#0A7C79')
        expect(mem.legend.data).toEqual(['内存使用率'])
        expect(mem.series[0].lineStyle.color).toBe('#B45309')

        // 多序列卡：图例文案按稿成文，序列色取 chart-1 / chart-5
        expect(disk.legend.data).toEqual(['读', '写'])
        expect(disk.series.map((series: { name: string }) => series.name)).toEqual(['读', '写'])
        expect(disk.series[0].lineStyle.color).toBe('#0A7C79')
        expect(disk.series[1].lineStyle.color).toBe('#047857')
        expect(disk.legend.textStyle.color).toBe('#475569')

        expect(net.legend.data).toEqual(['接收', '发送'])
        expect(net.series.map((series: { name: string }) => series.name)).toEqual(['接收', '发送'])
        expect(net.series[0].lineStyle.color).toBe('#0A7C79')
        expect(net.series[1].lineStyle.color).toBe('#047857')

        spy.mockRestore()
    })

    it('prefixes legend names with the device when multiple disks are reported', async () => {
        queryDiskUsage.mockResolvedValue({
            data: {
                usage: [
                    { device: 'disk0', data: [{ timestamp: 900, io_read: 1, io_write: 2 }], space: [{ timestamp: 900, value: 30 }] },
                    { device: 'disk1', data: [{ timestamp: 900, io_read: 3, io_write: 4 }], space: [{ timestamp: 900, value: 72.5 }] },
                ],
            },
        })
        const spy = stubTokenValues()
        const wrapper = mountHostMonitor()
        await flushPromises()

        const disk = chartOptions(wrapper)[2]
        expect(disk.legend.data).toEqual(['disk0 读', 'disk0 写', 'disk1 读', 'disk1 写'])
        expect(disk.series.map((series: { name: string }) => series.name)).toEqual(['disk0 读', 'disk0 写', 'disk1 读', 'disk1 写'])

        // 容量卡一设备一条序列，图例直接用设备名，色板自 chart-1 起按序取用。
        const diskSpace = chartOptions(wrapper)[4]
        expect(diskSpace.legend.data).toEqual(['disk0', 'disk1'])
        expect(diskSpace.series.map((series: { name: string }) => series.name)).toEqual(['disk0', 'disk1'])
        expect(diskSpace.series[0].lineStyle.color).toBe('#0A7C79')
        expect(diskSpace.series[1].lineStyle.color).toBe('#4FB8B4')
        expect(diskSpace.series[1].data[0][1]).toBe(72.5)

        spy.mockRestore()
    })
})

describe('host monitor metric summaries', () => {
    it('summarises the latest sample under each chart title', async () => {
        const wrapper = mountHostMonitor()
        await flushPromises()

        const metrics = wrapper.findAll('.am-chart-card-percent').map(metric => metric.text())
        expect(metrics).toEqual([
            '当前 12.3%',
            '1.00 KB / 2.00 KB · 45.6%',
            '读 1.00 KB/s / 写 2.00 KB/s',
            '接收 4.00 KB/s · 发送 8.00 KB/s',
            // 容量卡与内存卡同构：绝对值回答「还剩多少 G」，百分比回答「占了多少比例」。
            '45.1 GB / 66.0 GB · 68.4%',
            '总数 52 · ESTABLISHED 31',
        ])
    })

    it('clears the disk, network and connection series when the latest window has no samples', async () => {
        queryDiskUsage.mockResolvedValue({ data: { usage: [] } })
        queryNetworkUsage.mockResolvedValue({ data: { usage: [] } })
        queryNetConnUsage.mockResolvedValue({ data: { points: [] } })

        const wrapper = mountHostMonitor()
        await flushPromises()

        const [, , disk, net, diskSpace, netConn] = chartOptions(wrapper)
        expect(disk.series).toEqual([])
        expect(disk.legend.data).toEqual([])
        expect(net.series).toEqual([])
        expect(net.legend.data).toEqual([])
        expect(diskSpace.series).toEqual([])
        expect(diskSpace.legend.data).toEqual([])
        expect(netConn.series).toEqual([])
        expect(netConn.legend.data).toEqual([])

        const metrics = wrapper.findAll('.am-chart-card-percent').map(metric => metric.text())
        expect(metrics[2]).toBe('读 - / 写 -')
        expect(metrics[3]).toBe('接收 - · 发送 -')
        // 容量卡回退到 disk_info 最新快照，趋势窗口为空时仍保留最后容量。
        expect(metrics[4]).toBe('45.1 GB / 66.0 GB · 68.4%')
        expect(metrics[5]).toBe('-')
    })

    it('plots connection total and established series from the connection trend', async () => {
        const wrapper = mountHostMonitor()
        await flushPromises()

        const netConn = chartOptions(wrapper)[5]
        expect(netConn.legend.data).toEqual(['连接总数', 'ESTABLISHED'])
        expect(netConn.series.map((series: { name: string }) => series.name)).toEqual(['连接总数', 'ESTABLISHED'])
        // 连接数没有网卡维度，序列直接来自 point 列，按时间戳升序。
        expect(netConn.series[0].data.map((point: [number, number]) => point[1])).toEqual([40, 52])
        expect(netConn.series[1].data.map((point: [number, number]) => point[1])).toEqual([20, 31])
    })

    it('shows disk usage in absolute units and sums every reported device', async () => {
        queryDiskInfo.mockResolvedValue({
            data: {
                info: [
                    { device: 'disk0', percent: 30, total: 100 * 1024 ** 3, used: 30 * 1024 ** 3, timestamp: 100 },
                    { device: 'disk1', percent: 80, total: 50 * 1024 ** 3, used: 40 * 1024 ** 3, timestamp: 100 },
                ],
                freshness: { collected_at: 100, age_seconds: 0, stale: false, degraded: false },
            },
        })
        queryDiskUsage.mockResolvedValue({
            data: {
                usage: [
                    { device: 'disk0', data: [{ timestamp: 900, io_read: 1, io_write: 2 }], space: [{ timestamp: 900, value: 30 }] },
                    { device: 'disk1', data: [{ timestamp: 900, io_read: 3, io_write: 4 }], space: [{ timestamp: 900, value: 80 }] },
                ],
            },
        })

        const wrapper = mountHostMonitor()
        await flushPromises()

        // 已用 / 总容量按所有磁盘合计，峰值取磁盘维度而不是合计后的比例。
        expect(wrapper.findAll('.am-chart-card-percent')[4].text()).toBe('70.0 GB / 150.0 GB · 80.0%')
    })

    it('falls back to the percentage wording when disk capacity bytes are missing', async () => {
        // disk_info 缺样本时只有百分比序列可用：不编造绝对值，退回块数与峰值口径。
        queryDiskInfo.mockResolvedValue({ data: { info: [] } })
        queryDiskUsage.mockResolvedValue({
            data: { usage: [{ device: 'disk0', data: [{ timestamp: 900, io_read: 1, io_write: 2 }], space: [{ timestamp: 900, value: 68.4 }] }] },
        })

        const wrapper = mountHostMonitor()
        await flushPromises()

        expect(wrapper.findAll('.am-chart-card-percent')[4].text()).toBe('最高 68.4% · 1 块磁盘')
    })

    it('keeps the last disk sample in the stale panel when the trend window is empty', async () => {
        queryCPUInfo.mockResolvedValue({
            data: {
                percent: 12.3,
                stale: true,
                timestamp: 100,
                freshness: { collected_at: 100, age_seconds: 999, stale: true, degraded: true },
            },
        })
        queryDiskUsage.mockResolvedValue({ data: { usage: [] } })

        const wrapper = mountHostMonitor()
        await flushPromises()

        const panel = wrapper.findComponent({ name: 'MonitorStalePanel' })
        expect(panel.exists()).toBe(true)
        const kpis = panel.props('kpis') as Array<{ key: string, value: string }>
        expect(kpis.find(item => item.key === 'disk')?.value).toBe('68.4%')
        expect(wrapper.findAll('.am-chart-grid')).toHaveLength(0)
    })

    it('does not sum capacity when any reported device lacks a valid total', async () => {
        queryDiskInfo.mockResolvedValue({
            data: {
                info: [
                    { device: 'disk0', percent: 30, total: 100 * 1024 ** 3, used: 30 * 1024 ** 3, timestamp: 100 },
                    { device: 'disk1', percent: 80, total: 0, used: 0, timestamp: 100 },
                ],
                freshness: { collected_at: 100, age_seconds: 0, stale: false, degraded: false },
            },
        })
        queryDiskUsage.mockResolvedValue({
            data: {
                usage: [
                    { device: 'disk0', data: [{ timestamp: 900, io_read: 1, io_write: 2 }], space: [{ timestamp: 900, value: 30 }] },
                    { device: 'disk1', data: [{ timestamp: 900, io_read: 3, io_write: 4 }], space: [{ timestamp: 900, value: 80 }] },
                ],
            },
        })

        const wrapper = mountHostMonitor()
        await flushPromises()

        expect(wrapper.findAll('.am-chart-card-percent')[4].text()).toBe('最高 80.0% · 2 块磁盘')
    })

    it('only appends absolute capacity to the matching sample timestamp', async () => {
        const wrapper = mountHostMonitor()
        await flushPromises()

        const formatter = chartOptions(wrapper)[4].tooltip.formatter
        expect(formatter([{ seriesName: 'disk0', value: [900_000, 68.4] }])).toBe('disk0: 68.4%')
        expect(formatter([{ seriesName: 'disk0', value: [100_000, 68.4] }])).toContain('45.1 GB / 66.0 GB')
    })

    it('uses the latest connection sample outside the window and marks it stale', async () => {
        queryNetConnUsage.mockResolvedValue({
            data: {
                points: [],
                latest: { timestamp: 700, total: 70, established: 44, time_wait: 10, listen: 5, close_wait: 2 },
                freshness: { collected_at: 700, age_seconds: 999, stale: true, degraded: true },
            },
        })

        const wrapper = mountHostMonitor()
        await flushPromises()

        expect(wrapper.findAll('.am-chart-card-percent')[5].text()).toBe('总数 70 · ESTABLISHED 44')
        expect(chartOptions(wrapper)[5].series).toEqual([])
    })

    it('shows an uncaptured state for legacy agents without connection samples', async () => {
        queryCPUInfo.mockResolvedValue({
            data: {
                percent: 12.3,
                stale: true,
                timestamp: 100,
                freshness: { collected_at: 100, age_seconds: 999, stale: true, degraded: true },
            },
        })
        queryNetConnUsage.mockResolvedValue({ data: { points: [] } })

        const wrapper = mountHostMonitor()
        await flushPromises()

        const panel = wrapper.findComponent({ name: 'MonitorStalePanel' })
        expect(panel.exists()).toBe(true)
        const kpis = panel.props('kpis') as Array<{ key: string, value: string, note: string }>
        const netConnKpi = kpis.find(item => item.key === 'net_conn')
        expect(netConnKpi?.value).toBe('未采集')
        expect(netConnKpi?.note).toContain('旧版 Agent 未上报或采集不可用')
        const rows = panel.props('rows') as Array<{ key: string, value: string }>
        expect(rows.find(item => item.key === 'net_conn')?.value).toBe('未采集')
    })
})

describe('host monitor empty state and polling', () => {
    it('replaces the chart grid with the agent empty state when no agent is available', async () => {
        selectionState.isAgentEmpty = true

        const wrapper = mountHostMonitor()
        await flushPromises()

        expect(wrapper.find('[data-testid="agent-empty"]').exists()).toBe(true)
        expect(wrapper.findAll('.am-chart-grid')).toHaveLength(0)
    })

    it('reloads agents and refreshes the charts from the empty state action', async () => {
        selectionState.isAgentEmpty = true

        const wrapper = mountHostMonitor()
        await flushPromises()
        queryCPUUsage.mockClear()

        wrapper.findComponent(AgentEmptyStateStub).vm.$emit('refresh')
        await flushPromises()

        expect(selectionState.loadAgents).toHaveBeenCalled()
        expect(queryCPUUsage).toHaveBeenCalledTimes(1)
    })

    it('polls the agent every ten seconds and stops polling on unmount', async () => {
        const setIntervalSpy = vi.spyOn(globalThis, 'setInterval')
        const clearIntervalSpy = vi.spyOn(globalThis, 'clearInterval')

        const wrapper = mountHostMonitor({ track: false })
        await flushPromises()

        const [poll, interval] = setIntervalSpy.mock.calls.at(-1) as [() => void, number]
        expect(interval).toBe(10_000)

        queryCPUUsage.mockClear()
        poll()
        await flushPromises()
        expect(queryCPUUsage).toHaveBeenCalledTimes(1)

        wrapper.unmount()
        expect(clearIntervalSpy).toHaveBeenCalled()

        setIntervalSpy.mockRestore()
        clearIntervalSpy.mockRestore()
    })
})
