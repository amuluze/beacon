<script setup lang="ts">
import type { EChartsOption } from '@/components/Echarts/echarts.ts'
import type { DiskIO, DiskUsage, Freshness, NetConnPoint, NetIO, NetUsage } from '@/interface/host.ts'

import { queryContainersUsage } from '@/api/container'
import { queryCPUInfo, queryCPUUsage, queryDiskInfo, queryDiskUsage, queryMemInfo, queryMemUsage, queryNetConnUsage, queryNetworkUsage } from '@/api/host'
import AgentEmptyState from '@/components/Agent/AgentEmptyState.vue'
import DataStaleTag from '@/components/Agent/DataStaleTag.vue'
import MonitorContextBar from '@/components/Agent/MonitorContextBar.vue'
import MonitorStalePanel from '@/components/Agent/MonitorStalePanel.vue'
import type { StaleDetailRow, StaleKpi } from '@/components/Agent/MonitorStalePanel.vue'
import AgentSelect from '@/layout/navbar/AgentSelect.vue'
import { cpuTrendingOption, diskSpaceTrendingOption, diskTrendingOption, formatBytesPerSecond, memTrendingOption, netConnTrendingOption, netTrendingOption } from '@/config/echarts.ts'
import { convertBytesToReadable, formatBytesCompact } from '@/utils/convert.ts'
import { dayjs } from 'element-plus'
import { cloneDeep, set } from 'lodash-es'
import { useAgentSelection } from '@/hooks/useAgentSelection'
import { useI18n } from 'vue-i18n'
import IconCable from '~icons/lucide/cable'
import IconCpu from '~icons/lucide/cpu'
import IconDatabase from '~icons/lucide/database'
import IconHardDrive from '~icons/lucide/hard-drive'
import IconMemoryStick from '~icons/lucide/memory-stick'
import IconNetwork from '~icons/lucide/network'
import { applyMonitorTimeRange, toMonitorSeriesPoint } from '@/utils/monitorChart'
import type { MonitorTimeRange } from '@/utils/monitorChart'
import { formatSampleClock } from '@/utils/monitorStale'
import { chartLegendTextStyle, resolveChartPalette, resolveChartTokenValue, withChartAxisText } from '@/utils/chartTokens'

const { t, locale } = useI18n()

// Agent switcher
const { selectedAgentID: currentAgent, isAgentEmpty, agentParams, ensureSelectedAgent, loadAgents } = useAgentSelection({ immediate: false })
watch(currentAgent, () => {
  void refreshAll()
})
watch(locale, () => {
  void refreshAll()
})

// Time density
const timeDensity = ref(600)
const lastUpdated = ref(0)
const options = computed(() => [
  { value: 120, label: t('monitor.densityMinutes', { count: 2 }) },
  { value: 300, label: t('monitor.densityMinutes', { count: 5 }) },
  { value: 600, label: t('monitor.densityMinutes', { count: 10 }) },
  { value: 1800, label: t('monitor.densityMinutes', { count: 30 }) },
  { value: 3600, label: t('monitor.densityHours', { count: 1 }) },
  { value: 43200, label: t('monitor.densityHours', { count: 12 }) },
  { value: 86400, label: t('monitor.densityHours', { count: 24 }) },
])
watch(timeDensity, () => {
  void refreshAll()
})

let latestRefreshID = 0

function isLatestRefresh(refreshID: number): boolean {
  return refreshID === latestRefreshID
}

// §7.1 序列色统一从设计 token 解析，色值缺失时回退 ECharts 默认调色板
function seriesColorStyle(color: string) {
  return color
    ? { lineStyle: { width: 2, color }, itemStyle: { color } }
    : { lineStyle: { width: 2 } }
}

interface DiskSeriesName {
  read: string
  write: string
}

interface NetSeriesName {
  receive: string
  send: string
}

// §7.1 多序列图例按稿成文：磁盘「读 / 写」、网络「接收 / 发送」；多设备时补设备标识
function diskSeriesNames(devices: string[]): DiskSeriesName[] {
  const multi = devices.length > 1
  const read = t('monitor.chart.read')
  const write = t('monitor.chart.write')
  return devices.map(device => ({
    read: multi ? `${device} ${read}` : read,
    write: multi ? `${device} ${write}` : write,
  }))
}

function netSeriesNames(ethernets: string[]): NetSeriesName[] {
  const multi = ethernets.length > 1
  const receive = t('monitor.chart.receive')
  const send = t('monitor.chart.send')
  return ethernets.map(ethernet => ({
    receive: multi ? `${ethernet} ${receive}` : receive,
    send: multi ? `${ethernet} ${send}` : send,
  }))
}

// CPU
const cpuPercent = ref('0.0%')
const cpuCores = ref(0)
const cpuStale = ref(false)
const cpuTimestamp = ref(0)
const cpuFreshness = ref<Freshness>({ collected_at: 0, age_seconds: 0, stale: false, degraded: false })
const cpuOption = reactive<EChartsOption>(withChartAxisText(cloneDeep(cpuTrendingOption)))
async function renderCPUPercent(refreshID: number) {
  const { data } = await queryCPUInfo({ ...agentParams.value } as any)
  if (!isLatestRefresh(refreshID))
    return
  cpuPercent.value = `${data.percent.toFixed(1)}%`
  cpuCores.value = Number(data.cores) || 0
  cpuStale.value = Boolean(data.stale)
  cpuTimestamp.value = data.timestamp
  if (data.freshness)
    cpuFreshness.value = data.freshness
}
async function renderCPU(param: MonitorTimeRange, refreshID: number) {
  const { data } = await queryCPUUsage(param as any)
  if (!isLatestRefresh(refreshID))
    return
  const cpuData = data.data
  // §7.1 CPU 序列色取 chart-1 token
  const color = resolveChartPalette()[0]
  const cpuName = t('monitor.chart.cpuUsage')
  set(cpuOption, 'legend.data', [cpuName])
  set(cpuOption, 'legend.textStyle', chartLegendTextStyle())
  set(cpuOption, 'series', [{
    name: cpuName,
    data: cpuData.map((item: any) => toMonitorSeriesPoint(item.timestamp, Number(item.value.toFixed(1)))),
    type: 'line',
    smooth: true,
    showSymbol: false,
    ...seriesColorStyle(color),
  }])
}

// Memory
const memInfo = ref({ percent: '0%', total: '0', used: '0', stale: false, timestamp: 0 })
const memFreshness = ref<Freshness>({ collected_at: 0, age_seconds: 0, stale: false, degraded: false })
const memOption = reactive<EChartsOption>(withChartAxisText(cloneDeep(memTrendingOption)))
async function renderMemInfo(refreshID: number) {
  const { data } = await queryMemInfo({ ...agentParams.value } as any)
  if (!isLatestRefresh(refreshID))
    return
  memInfo.value.percent = `${data.percent.toFixed(1)}%`
  memInfo.value.total = convertBytesToReadable(data.total)
  memInfo.value.used = convertBytesToReadable(data.used)
  memInfo.value.stale = Boolean(data.stale)
  memInfo.value.timestamp = data.timestamp
  if (data.freshness)
    memFreshness.value = data.freshness
}
async function renderMem(param: MonitorTimeRange, refreshID: number) {
  const { data } = await queryMemUsage(param as any)
  if (!isLatestRefresh(refreshID))
    return
  const memData = data.data
  // §7.1 内存序列色取 accent-warning 语义色
  const color = resolveChartTokenValue('--am-accent-warning')
  const memName = t('monitor.chart.memUsage')
  set(memOption, 'legend.data', [memName])
  set(memOption, 'legend.textStyle', chartLegendTextStyle())
  set(memOption, 'series', [{
    name: memName,
    data: memData.map((item: any) => toMonitorSeriesPoint(item.timestamp, Number(item.value.toFixed(1)))),
    type: 'line',
    smooth: true,
    showSymbol: false,
    ...seriesColorStyle(color),
  }])
}

// Disk
const diskInfo = ref<{ device: string, percent: number, stale?: boolean, timestamp?: number }[]>([])
const diskIo = ref({ read: '-', write: '-' })
const diskFreshness = ref<Freshness>({ collected_at: 0, age_seconds: 0, stale: false, degraded: false })
const diskStale = computed(() => diskInfo.value.some(item => item.stale) || diskFreshness.value.stale)
// 趋势窗口内每块磁盘的最新占用百分比，图卡曲线沿用趋势。
const diskSpaceLatest = ref<{ device: string, percent: number }[]>([])
// 每块磁盘的实际用量（字节），供指标行与 tooltip 成「多少 G / 多少 M」；
// 百分比序列本身跨盘可比，绝对用量来自同一批 disk_info 样本。
const diskSpaceBytes = ref<Record<string, { used: number, total: number } | null>>({})
// 字节样本对应的采集时刻（Unix 秒），tooltip 只在该点显示绝对用量，避免历史点被最新值污染。
const diskSpaceBytesAt = ref<Record<string, number>>({})
// 最新占用百分比：优先 disk_info 的最新快照，缺失时回退趋势窗口的最后点。
const diskLatest = computed(() => {
  if (diskInfo.value.length)
    return diskInfo.value.map(item => ({ device: item.device, percent: item.percent }))
  return diskSpaceLatest.value
})
// 容量序列的最后采样时刻，供 disk_info 缺失时兜底标签时间。
const diskSpaceLatestAt = ref(0)
const diskTimestamp = computed(() => diskInfo.value.find(item => item.stale)?.timestamp || diskInfo.value[0]?.timestamp || diskSpaceLatestAt.value || 0)
const diskOption = reactive<EChartsOption>(withChartAxisText(cloneDeep(diskTrendingOption)))
const diskSpaceOption = reactive<EChartsOption>(withChartAxisText(cloneDeep(diskSpaceTrendingOption)))

async function renderDiskInfo(refreshID: number) {
  const { data } = await queryDiskInfo({ ...agentParams.value } as any)
  if (!isLatestRefresh(refreshID))
    return
  diskInfo.value = (data.info || []).map((item: any) => ({
    device: item.device,
    percent: Number.isFinite(Number(item.percent)) ? Number(item.percent) : 0,
    stale: Boolean(item.stale),
    timestamp: item.timestamp,
  }))
  // 字节值单独留存：指标行与 tooltip 要「多少 G / 多少 M」。
  // 缺失或非正的 total 视为没有样本，避免把不完整容量当成 0 计入合计。
  diskSpaceBytes.value = Object.fromEntries(
    (data.info || []).map((item: any) => {
      const used = Number(item.used)
      const total = Number(item.total)
      return [item.device, Number.isFinite(used) && Number.isFinite(total) && total > 0 ? { used, total } : null]
    }),
  )
  diskSpaceBytesAt.value = Object.fromEntries(
    (data.info || []).map((item: any) => [item.device, Number(item.timestamp) || 0]),
  )
  if (data.freshness)
    diskFreshness.value = data.freshness
}
function generateDiskSeriesData(data: DiskUsage[], names: DiskSeriesName[]) {
  const series: any[] = []
  // §7.1 读序列取 chart-1、写序列取 chart-5
  const palette = resolveChartPalette()
  data.forEach((i: DiskUsage, index: number) => {
    const name = names[index]
    series.push({ name: name.read, data: i.data.map((v: DiskIO) => toMonitorSeriesPoint(v.timestamp, v.io_read)), type: 'line', smooth: true, showSymbol: false, ...seriesColorStyle(palette[0]) })
    series.push({ name: name.write, data: i.data.map((v: DiskIO) => toMonitorSeriesPoint(v.timestamp, v.io_write)), type: 'line', smooth: true, showSymbol: false, ...seriesColorStyle(palette[4]) })
  })
  return series
}
// §7.1 容量卡序列色按 chart-1 起循环取用，设备多于 6 块时复用色板。
function generateDiskSpaceSeriesData(data: DiskUsage[]) {
  const palette = resolveChartPalette()
  return data.map((item: DiskUsage, index: number) => ({
    name: item.device,
    data: (item.space || []).map(v => toMonitorSeriesPoint(v.timestamp, Number(v.value.toFixed(1)))),
    type: 'line',
    smooth: true,
    showSymbol: false,
    ...seriesColorStyle(palette[index % palette.length]),
  }))
}
async function renderDisk(param: MonitorTimeRange, refreshID: number) {
  const { data } = await queryDiskUsage(param as any)
  if (!isLatestRefresh(refreshID))
    return
  if (!data.usage || data.usage.length === 0) {
    set(diskOption, 'series', [])
    set(diskOption, 'legend.data', [])
    set(diskSpaceOption, 'series', [])
    set(diskSpaceOption, 'legend.data', [])
    diskIo.value = { read: '-', write: '-' }
    diskSpaceLatest.value = []
    diskSpaceLatestAt.value = 0
    return
  }
  const lastIo = data.usage[0]?.data?.[data.usage[0].data.length - 1]
  diskIo.value = lastIo
    ? { read: formatBytesPerSecond(lastIo.io_read), write: formatBytesPerSecond(lastIo.io_write) }
    : { read: '-', write: '-' }
  const names = diskSeriesNames(data.usage.map((item: DiskUsage) => item.device))
  set(diskOption, 'legend.data', names.flatMap(name => [name.read, name.write]))
  set(diskOption, 'legend.textStyle', chartLegendTextStyle())
  set(diskOption, 'series', generateDiskSeriesData(data.usage, names))

  // 容量序列与 IO 序列同源同一批数据，不再额外发起请求。
  const devices = data.usage.map((item: DiskUsage) => item.device)
  set(diskSpaceOption, 'legend.data', devices)
  set(diskSpaceOption, 'legend.textStyle', chartLegendTextStyle())
  set(diskSpaceOption, 'series', generateDiskSpaceSeriesData(data.usage))
  // 容量 tooltip 在百分比后补绝对用量（如 `45.1 GB / 66.0 GB`），
  // 读的是 disk_info 同一批样本：百分比回答「占了多少比例」，字节数回答「还剩几个 G」。
  set(diskSpaceOption, 'tooltip.formatter', (params: any) => {
    const items = Array.isArray(params) ? params : [params]
    return items.map((item: any) => {
      const pointAt = Math.round(Number(Array.isArray(item.value) ? item.value[0] : 0) / 1000)
      const percent = Number(Array.isArray(item.value) ? item.value[1] : item.value)
      const bytesAt = diskSpaceBytesAt.value[item.seriesName]
      // 只在悬停点与 disk_info 样本同刻时补绝对用量；历史点不能复用最新快照。
      const bytes = bytesAt && pointAt === bytesAt ? diskSpaceBytes.value[item.seriesName] : null
      const usage = bytes ? ` · ${formatBytesCompact(bytes.used)} / ${formatBytesCompact(bytes.total)}` : ''
      return `${item.seriesName}: ${percent.toFixed(1)}%${usage}`
    }).join('<br/>')
  })
  diskSpaceLatest.value = data.usage.map((item: DiskUsage) => {
    const points = item.space || []
    return { device: item.device, percent: points[points.length - 1]?.value ?? 0 }
  })
  diskSpaceLatestAt.value = Math.max(
    0,
    ...data.usage.map((item: DiskUsage) => item.space?.[item.space.length - 1]?.timestamp ?? 0),
  )
}

// Network
const netInfo = ref<{ ethernet: string, read: string, write: string }[]>([])
const netTimestamp = ref(0)
const netOption = reactive<EChartsOption>(withChartAxisText(cloneDeep(netTrendingOption)))
async function renderNet(param: MonitorTimeRange, refreshID: number) {
  const { data } = await queryNetworkUsage(param as any)
  if (!isLatestRefresh(refreshID))
    return
  if (!data.usage || data.usage.length === 0) {
    netInfo.value = []
    netTimestamp.value = 0
    set(netOption, 'series', [])
    set(netOption, 'legend.data', [])
    return
  }
  netTimestamp.value = data.usage[0]?.data?.[data.usage[0].data.length - 1]?.timestamp || 0
  netInfo.value = data.usage.map((item: NetUsage) => ({
    ethernet: item.ethernet,
    read: formatBytesPerSecond(item.data[item.data.length - 1]?.bytes_recv || 0),
    write: formatBytesPerSecond(item.data[item.data.length - 1]?.bytes_sent || 0),
  }))
  const series: any[] = []
  // §7.1 接收序列取 chart-1、发送序列取 chart-5
  const palette = resolveChartPalette()
  const names = netSeriesNames(data.usage.map((item: NetUsage) => item.ethernet))
  data.usage.forEach((i: NetUsage, index: number) => {
    const name = names[index]
    series.push({ name: name.receive, data: i.data.map((v: NetIO) => toMonitorSeriesPoint(v.timestamp, v.bytes_recv)), type: 'line', smooth: true, showSymbol: false, ...seriesColorStyle(palette[0]) })
    series.push({ name: name.send, data: i.data.map((v: NetIO) => toMonitorSeriesPoint(v.timestamp, v.bytes_sent)), type: 'line', smooth: true, showSymbol: false, ...seriesColorStyle(palette[4]) })
  })
  set(netOption, 'legend.data', names.flatMap(name => [name.receive, name.send]))
  set(netOption, 'legend.textStyle', chartLegendTextStyle())
  set(netOption, 'series', series)
}

// TCP 连接数：按主机统计，没有网卡维度，指标行给出总数与 ESTABLISHED。
const netConnOption = reactive<EChartsOption>(withChartAxisText(cloneDeep(netConnTrendingOption)))
set(netConnOption, 'tooltip.formatter', (params: any) => {
  const items = Array.isArray(params) ? params : [params]
  return items.map((item: any) => {
    const raw = Array.isArray(item.value) ? item.value[1] : item.value
    return `${item.seriesName}: ${t('monitor.chart.connectionsTooltip', { value: Number(raw ?? 0).toFixed(0) })}`
  }).join('<br/>')
})
const netConnInfo = ref<{ total: number, established: number, timeWait: number } | null>(null)
const netConnTimestamp = ref(0)
const netConnFreshness = ref<Freshness>({ collected_at: 0, age_seconds: 0, stale: false, degraded: false })
async function renderNetConn(param: MonitorTimeRange, refreshID: number) {
  const { data } = await queryNetConnUsage(param as any)
  if (!isLatestRefresh(refreshID))
    return
  const points: NetConnPoint[] = data.points || []
  // 窗口外的最新样本仍要用于过期面板；只有从未采集过才显示“未采集”。
  const latest = data.latest ?? points[points.length - 1] ?? null
  if (!latest) {
    netConnInfo.value = null
    netConnTimestamp.value = 0
    netConnFreshness.value = { collected_at: 0, age_seconds: 0, stale: false, degraded: false }
    set(netConnOption, 'series', [])
    set(netConnOption, 'legend.data', [])
    return
  }
  netConnTimestamp.value = latest.timestamp
  netConnInfo.value = { total: latest.total, established: latest.established, timeWait: latest.time_wait }
  if (data.freshness)
    netConnFreshness.value = data.freshness
  if (points.length === 0) {
    set(netConnOption, 'series', [])
    set(netConnOption, 'legend.data', [])
    return
  }
  // §7.1 连接总数取 chart-4、ESTABLISHED 取 chart-2：前者是总量，后者是真正活跃的那部分。
  const palette = resolveChartPalette()
  const totalName = t('monitor.chart.connectionTotal')
  const establishedName = t('monitor.chart.established')
  const series = [
    {
      name: totalName,
      data: points.map(p => toMonitorSeriesPoint(p.timestamp, p.total)),
      type: 'line',
      smooth: true,
      showSymbol: false,
      ...seriesColorStyle(palette[3]),
    },
    {
      name: establishedName,
      data: points.map(p => toMonitorSeriesPoint(p.timestamp, p.established)),
      type: 'line',
      smooth: true,
      showSymbol: false,
      ...seriesColorStyle(palette[1]),
    },
  ]
  set(netConnOption, 'legend.data', [totalName, establishedName])
  set(netConnOption, 'legend.textStyle', chartLegendTextStyle())
  set(netConnOption, 'series', series)
}

// §7.1 图卡指标行：标题下方的 mono 指标值（语义色）；核数是稿面的「· N 核」上下文
const cpuMetric = computed(() => cpuCores.value > 0
  ? t('monitor.chart.currentWithCores', { percent: cpuPercent.value, cores: cpuCores.value })
  : t('monitor.chart.current', { percent: cpuPercent.value }))
const memMetric = computed(() => `${memInfo.value.used} / ${memInfo.value.total} · ${memInfo.value.percent}`)
const diskMaxPercent = computed(() => {
  if (!diskLatest.value.length)
    return '-'
  const max = Math.max(...diskLatest.value.map(item => Number.isFinite(item.percent) ? item.percent : 0))
  return `${max.toFixed(1)}%`
})
// 占用最高的那块设备名，过期态脚注指向它而不是列表首块。
const diskPeakDevice = computed(() => {
  if (!diskLatest.value.length)
    return '-'
  const peak = diskLatest.value.reduce((acc, item) => item.percent > acc.percent ? item : acc)
  return peak.device
})
// 全部磁盘的已用 / 总容量合计，成「多少 G / 多少 M」的绝对值。
// 以 disk_info 的最新快照为设备全集；只有每块设备都拿到有效 total 才合计，
// 缺一块就退回百分比口径，避免把不完整容量算小。
const diskSpaceTotalBytes = computed(() => {
  const devices = diskInfo.value.map(item => item.device)
  if (!devices.length)
    return null
  const covered = devices.every((device) => {
    const bytes = diskSpaceBytes.value[device]
    return Boolean(bytes && Number.isFinite(bytes.used) && Number.isFinite(bytes.total) && bytes.total > 0)
  })
  if (!covered)
    return null
  const sum = devices.reduce((acc, device) => {
    const bytes = diskSpaceBytes.value[device]
    if (!bytes)
      return acc
    return { used: acc.used + bytes.used, total: acc.total + bytes.total }
  }, { used: 0, total: 0 })
  return sum.total > 0 ? sum : null
})
// 容量卡指标行改成「已用 / 总容量 + 最高占用」，与内存卡 `used / total · percent` 同构：
// 绝对值回答「还剩多少 G」，百分比回答「占了多少比例」，两个问题都要答。
// 字节数来自 disk_info 最新快照；容量缺失时退回「最高 X% · N 块磁盘」，不编造绝对值。
const diskSpaceMetric = computed(() => {
  if (!diskLatest.value.length)
    return '-'
  const bytes = diskSpaceTotalBytes.value
  if (!bytes)
    return t('monitor.chart.peakDisks', { percent: diskMaxPercent.value, count: diskLatest.value.length })
  return `${formatBytesCompact(bytes.used)} / ${formatBytesCompact(bytes.total)} · ${diskMaxPercent.value}`
})
const diskMetric = computed(() => t('monitor.chart.readWrite', { read: diskIo.value.read, write: diskIo.value.write }))
const netMetric = computed(() => t('monitor.chart.receiveSend', { receive: netInfo.value[0]?.read ?? '-', send: netInfo.value[0]?.write ?? '-' }))
// 连接数卡指标行：总数是水位，ESTABLISHED 才代表真正在通信的连接。
const netConnMetric = computed(() => {
  if (!netConnInfo.value)
    return '-'
  return t('monitor.chart.connections', { total: netConnInfo.value.total, established: netConnInfo.value.established })
})
const netConnStale = computed(() => Boolean(netConnInfo.value) && netConnFreshness.value.stale)

// §7.5 数据过期：任一主机指标过期即进入过期态；卡片保留最后采样值，不判断阈值。
const containerStale = ref({ avgCpu: '-', memSum: '-', lastSampleAt: 0 })

async function renderContainerStale(param: MonitorTimeRange, refreshID: number) {
  try {
    const { data } = await queryContainersUsage(param as any)
    if (!isLatestRefresh(refreshID))
      return
    const cpuMap = (data.cpu_usage || {}) as unknown as Record<string, { value: number }[]>
    const memMap = (data.mem_usage || {}) as unknown as Record<string, { value: number }[]>
    const cpuLast: number[] = []
    const memLast: number[] = []
    Object.values(cpuMap).forEach((series) => {
      const point = series?.[series.length - 1]
      if (point && Number.isFinite(point.value))
        cpuLast.push(point.value)
    })
    Object.values(memMap).forEach((series) => {
      const point = series?.[series.length - 1]
      if (point && Number.isFinite(point.value))
        memLast.push(point.value)
    })
    const avgCpu = cpuLast.length
      ? t('monitor.chart.avgCpu', { value: `${(cpuLast.reduce((sum, value) => sum + value, 0) / cpuLast.length).toFixed(1)}%` })
      : '-'
    const memSum = memLast.length
      ? t('monitor.chart.totalMemory', { value: convertBytesToReadable(memLast.reduce((sum, value) => sum + value, 0)) })
      : '-'
    containerStale.value = {
      avgCpu,
      memSum,
      lastSampleAt: data.freshness?.collected_at || 0,
    }
  }
  catch {
    containerStale.value = { avgCpu: '-', memSum: '-', lastSampleAt: 0 }
  }
}

const staleActive = computed(() => cpuFreshness.value.stale || memFreshness.value.stale || diskFreshness.value.stale)

const staleLastSampleAt = computed(() => Math.max(
  cpuFreshness.value.collected_at,
  memFreshness.value.collected_at,
  diskFreshness.value.collected_at,
  diskSpaceLatestAt.value,
  netTimestamp.value,
  netConnTimestamp.value,
  containerStale.value.lastSampleAt,
))

const staleKpis = computed<StaleKpi[]>(() => {
  const cores = cpuCores.value > 0 ? t('monitor.chart.coresPrefix', { cores: cpuCores.value }) : ''
  return [
    {
      key: 'cpu',
      label: t('monitor.chart.cpuUsage'),
      value: cpuPercent.value,
      note: `${cores}${t('monitor.chart.sampledAt', { time: formatSampleClock(cpuTimestamp.value) })}`,
      lastSampleAt: cpuTimestamp.value,
    },
    {
      key: 'memory',
      label: t('monitor.chart.memUsage'),
      value: memInfo.value.percent,
      note: `${memInfo.value.used} / ${memInfo.value.total} · ${t('monitor.chart.sampledBeforeOutage')}`,
      lastSampleAt: memInfo.value.timestamp,
    },
    {
      key: 'disk',
      label: t('monitor.chart.diskUsage'),
      value: diskMaxPercent.value,
      note: t('monitor.chart.staleNoThreshold', { device: diskPeakDevice.value }),
      lastSampleAt: diskTimestamp.value || diskFreshness.value.collected_at,
    },
    {
      key: 'network',
      label: t('monitor.chart.networkTraffic'),
      value: t('monitor.chart.rx', { value: netInfo.value[0]?.read ?? '-' }),
      note: t('monitor.chart.staleNetIO', { iface: netInfo.value[0]?.ethernet ?? '-' }),
      lastSampleAt: netTimestamp.value,
    },
    {
      key: 'net_conn',
      label: t('monitor.chart.tcpConnections'),
      value: netConnInfo.value ? `${netConnInfo.value.total}` : t('monitor.chart.notCollected'),
      note: netConnInfo.value ? `ESTABLISHED ${netConnInfo.value.established} · TIME_WAIT ${netConnInfo.value.timeWait}` : t('monitor.chart.legacyAgentNote'),
      lastSampleAt: netConnTimestamp.value,
    },
  ]
})

const staleRows = computed<StaleDetailRow[]>(() => {
  const rows: StaleDetailRow[] = [
    { key: 'cpu', label: t('monitor.chart.cpuUsage'), value: cpuPercent.value, lastSampleAt: cpuTimestamp.value },
    { key: 'memory', label: t('monitor.chart.memUsage'), value: memInfo.value.percent, lastSampleAt: memInfo.value.timestamp },
    { key: 'disk_io', label: t('monitor.chart.diskIO'), value: t('monitor.chart.readWrite', { read: diskIo.value.read, write: diskIo.value.write }), lastSampleAt: diskTimestamp.value || diskFreshness.value.collected_at },
    { key: 'net', label: t('monitor.chart.networkTraffic'), value: t('monitor.chart.rxTx', { receive: netInfo.value[0]?.read ?? '-', send: netInfo.value[0]?.write ?? '-' }), lastSampleAt: netTimestamp.value },
    { key: 'net_conn', label: t('monitor.chart.tcpConnections'), value: netConnInfo.value ? t('monitor.chart.connectionsStale', { total: netConnInfo.value.total, established: netConnInfo.value.established }) : t('monitor.chart.notCollected'), lastSampleAt: netConnTimestamp.value },
  ]
  if (containerStale.value.avgCpu !== '-')
    rows.push({ key: 'container_cpu', label: t('monitor.chart.containerCpuUsage'), value: containerStale.value.avgCpu, lastSampleAt: containerStale.value.lastSampleAt })
  if (containerStale.value.memSum !== '-')
    rows.push({ key: 'container_mem', label: t('monitor.chart.containerMemUsage'), value: containerStale.value.memSum, lastSampleAt: containerStale.value.lastSampleAt })
  rows.push({ key: 'disk_usage', label: t('monitor.chart.diskUsage'), value: `${diskPeakDevice.value} ${diskMaxPercent.value}`, lastSampleAt: diskTimestamp.value || diskFreshness.value.collected_at })
  return rows
})

async function refreshAll(): Promise<void> {
  const refreshID = ++latestRefreshID
  if (!currentAgent.value)
    return
  const endTime = dayjs().unix()
  const param: MonitorTimeRange = {
    start_time: endTime - timeDensity.value,
    end_time: endTime,
    ...agentParams.value,
  }
  applyMonitorTimeRange(cpuOption, param)
  applyMonitorTimeRange(memOption, param)
  applyMonitorTimeRange(diskOption, param)
  applyMonitorTimeRange(diskSpaceOption, param)
  applyMonitorTimeRange(netOption, param)
  applyMonitorTimeRange(netConnOption, param)
  await Promise.allSettled([
    renderCPUPercent(refreshID),
    renderCPU(param, refreshID),
    renderMemInfo(refreshID),
    renderMem(param, refreshID),
    renderDiskInfo(refreshID),
    renderDisk(param, refreshID),
    renderNet(param, refreshID),
    renderNetConn(param, refreshID),
  ])
  // 过期态需要容器侧最后采样值（明细表的两行），正常态不额外请求。
  if (isLatestRefresh(refreshID)) {
    if (staleActive.value)
      await renderContainerStale(param, refreshID)
    else
      containerStale.value = { avgCpu: '-', memSum: '-', lastSampleAt: 0 }
  }
  lastUpdated.value = Date.now()
}

async function refreshAgents() {
  await loadAgents()
  await refreshAll()
}

const timer = ref()
onMounted(async () => {
  await ensureSelectedAgent()
  void refreshAll()
  timer.value = setInterval(() => void refreshAll(), 10000)
})
onUnmounted(() => {
  clearInterval(timer.value)
})
</script>

<template>
    <!-- Host Section -->
    <div class="am-section host-monitor">
        <div class="am-section-header">
            <div class="am-section-title-group">
                <span class="am-section-title">{{ t('menu.hostMonitor') }}</span>
                <AgentSelect width="180px" />
            </div>
            <MonitorContextBar v-model:density="timeDensity" :density-options="options" :last-updated="lastUpdated" :stale="staleActive" />
        </div>

        <AgentEmptyState v-if="isAgentEmpty" @refresh="refreshAgents" />
        <MonitorStalePanel
            v-else-if="staleActive"
            :last-sample-at="staleLastSampleAt"
            :kpis="staleKpis"
            :rows="staleRows"
        />
        <div v-else class="am-chart-grid">
            <div class="am-chart-row">
                <div class="am-chart-card">
                    <div class="am-chart-card-header">
                        <span class="am-chart-card-icon am-chart-card-icon--primary">
                            <IconCpu />
                        </span>
                        <div class="am-chart-card-title-group">
                            <span class="am-chart-card-title">{{ t('monitor.chart.cpuUsage') }}</span>
                            <span class="am-chart-card-percent accent-primary">{{ cpuMetric }}</span>
                        </div>
                        <DataStaleTag :stale="cpuStale" :timestamp="cpuTimestamp" />
                    </div>
                    <div class="am-chart-area">
                        <echarts :option="cpuOption" />
                    </div>
                </div>
                <div class="am-chart-card">
                    <div class="am-chart-card-header">
                        <span class="am-chart-card-icon am-chart-card-icon--warning">
                            <IconMemoryStick />
                        </span>
                        <div class="am-chart-card-title-group">
                            <span class="am-chart-card-title">{{ t('monitor.chart.memUsage') }}</span>
                            <span class="am-chart-card-percent accent-warning">{{ memMetric }}</span>
                        </div>
                        <DataStaleTag :stale="memInfo.stale" :timestamp="memInfo.timestamp" />
                    </div>
                    <div class="am-chart-area">
                        <echarts :option="memOption" />
                    </div>
                </div>
            </div>
            <div class="am-chart-row">
                <div class="am-chart-card">
                    <div class="am-chart-card-header">
                        <span class="am-chart-card-icon am-chart-card-icon--success">
                            <IconHardDrive />
                        </span>
                        <div class="am-chart-card-title-group">
                            <span class="am-chart-card-title">{{ t('monitor.chart.diskIO') }}</span>
                            <span class="am-chart-card-percent accent-success">{{ diskMetric }}</span>
                        </div>
                        <DataStaleTag :stale="diskStale" :timestamp="diskTimestamp" />
                    </div>
                    <div class="am-chart-area">
                        <echarts :option="diskOption" />
                    </div>
                </div>
                <div class="am-chart-card">
                    <div class="am-chart-card-header">
                        <span class="am-chart-card-icon am-chart-card-icon--network">
                            <IconNetwork />
                        </span>
                        <div class="am-chart-card-title-group">
                            <span class="am-chart-card-title">{{ t('monitor.chart.networkTraffic') }}</span>
                            <span class="am-chart-card-percent accent-chart-3">{{ netMetric }}</span>
                        </div>
                        <DataStaleTag :stale="staleActive" :timestamp="netTimestamp" />
                    </div>
                    <div class="am-chart-area">
                        <echarts :option="netOption" />
                    </div>
                </div>
            </div>
            <div class="am-chart-row">
                <!-- §7.1 磁盘容量卡与网络连接数卡同占第 3 行：两张卡都是「看趋势是否越界」的判据，
                     半宽足够表达斜率，合并成一行后与上方两张卡的行宽节奏一致，不留空白。 -->
                <div class="am-chart-card">
                    <div class="am-chart-card-header">
                        <span class="am-chart-card-icon am-chart-card-icon--warning">
                            <IconDatabase />
                        </span>
                        <div class="am-chart-card-title-group">
                            <span class="am-chart-card-title">{{ t('monitor.chart.diskCapacity') }}</span>
                            <span class="am-chart-card-percent accent-warning">{{ diskSpaceMetric }}</span>
                        </div>
                        <DataStaleTag :stale="diskStale" :timestamp="diskTimestamp" />
                    </div>
                    <div class="am-chart-area">
                        <echarts :option="diskSpaceOption" />
                    </div>
                </div>
                <div class="am-chart-card">
                    <div class="am-chart-card-header">
                        <span class="am-chart-card-icon am-chart-card-icon--network">
                            <IconCable />
                        </span>
                        <div class="am-chart-card-title-group">
                            <span class="am-chart-card-title">{{ t('monitor.chart.netConnections') }}</span>
                            <span class="am-chart-card-percent accent-chart-3">{{ netConnMetric }}</span>
                        </div>
                        <DataStaleTag :stale="netConnStale" :timestamp="netConnTimestamp" />
                    </div>
                    <div class="am-chart-area">
                        <echarts :option="netConnOption" />
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped lang="scss">
// 主机监控的高度约束已统一在全局 styles/element.scss 的 .am-chart-area 中，
// 此处仅保留局部强调色样式，避免重复覆盖 row/area 高度。

.accent-primary {
  color: var(--am-accent-primary);
}
.accent-warning {
  color: var(--am-accent-warning);
}
.accent-success {
  color: var(--am-accent-success);
}

.accent-chart-3 {
  color: var(--am-chart-3);
}
</style>
