<script setup lang="ts">
import type { EChartsOption } from '@/components/Echarts/echarts.ts'
import AgentEmptyState from '@/components/Agent/AgentEmptyState.vue'
import MonitorContextBar from '@/components/Agent/MonitorContextBar.vue'
import AgentSelect from '@/layout/navbar/AgentSelect.vue'
import { containerCpuOption, containerMemOption } from '@/config/echarts.ts'
import type { Usage } from '@/interface/host.ts'
import { dayjs } from 'element-plus'
import { queryContainersUsage } from '@/api/container'
import { cloneDeep, set } from 'lodash-es'
import { useAgentSelection } from '@/hooks/useAgentSelection'
import { useI18n } from 'vue-i18n'
import IconCpu from '~icons/lucide/cpu'
import IconMemoryStick from '~icons/lucide/memory-stick'
import { applyMonitorTimeRange, toMonitorSeriesPoint } from '@/utils/monitorChart'
import type { MonitorTimeRange } from '@/utils/monitorChart'
import { resolveChartPalette, resolveChartTokenValue, withChartAxisText } from '@/utils/chartTokens'

// Agent switcher
const { selectedAgentID: currentAgent, isAgentEmpty, agentParams, ensureSelectedAgent, loadAgents } = useAgentSelection({ immediate: false })
const { t, locale } = useI18n()
watch(currentAgent, () => {
  resetSeriesVisibility()
  void render()
})
watch(locale, () => {
  void render()
})

// Time density
const timeDensity = ref(600)
const lastUpdated = ref(0)
const containerFreshness = ref<{ stale: boolean }>({ stale: false })
const options = computed(() => [
  { value: 300, label: t('monitor.densityMinutes', { count: 5 }) },
  { value: 600, label: t('monitor.densityMinutes', { count: 10 }) },
  { value: 1800, label: t('monitor.densityMinutes', { count: 30 }) },
  { value: 3600, label: t('monitor.densityHours', { count: 1 }) },
  { value: 43200, label: t('monitor.densityHours', { count: 12 }) },
  { value: 86400, label: t('monitor.densityHours', { count: 24 }) },
])
watch(timeDensity, () => {
  void render()
})

// Charts
const cpuOption = reactive<EChartsOption>(withChartAxisText(cloneDeep(containerCpuOption)))
const memOption = reactive<EChartsOption>(withChartAxisText(cloneDeep(containerMemOption)))

// §7.2 容器指标以「容器名 + 百分比」chip 列表呈现
const containerCpuMetrics = ref<{ name: string, percent: number }[]>([])
const containerMemMetrics = ref<{ name: string, percent: number }[]>([])
// 图例 chip 是显隐开关：只记录被用户隐藏的容器，默认全部可见。
type HiddenContainers = Record<string, true>
const hiddenCpuContainers = ref<HiddenContainers>({})
const hiddenMemContainers = ref<HiddenContainers>({})

function toggleHiddenContainer(hidden: HiddenContainers, name: string): HiddenContainers {
  const next = { ...hidden }
  if (next[name])
    delete next[name]
  else
    next[name] = true
  return next
}

function visibleSeriesSelection(hidden: HiddenContainers, names: string[]): Record<string, boolean> {
  return Object.fromEntries(names.map(name => [name, !hidden[name]]))
}

function retainHiddenContainers(hidden: HiddenContainers, names: string[]): HiddenContainers {
  return Object.fromEntries(names.filter(name => hidden[name]).map(name => [name, true]))
}

function resetSeriesVisibility(): void {
  hiddenCpuContainers.value = {}
  hiddenMemContainers.value = {}
  set(cpuOption, 'legend.selected', {})
  set(memOption, 'legend.selected', {})
}

function toggleCpuSeries(name: string): void {
  hiddenCpuContainers.value = toggleHiddenContainer(hiddenCpuContainers.value, name)
  set(cpuOption, 'legend.selected', visibleSeriesSelection(hiddenCpuContainers.value, containerCpuMetrics.value.map(item => item.name)))
}

function toggleMemSeries(name: string): void {
  hiddenMemContainers.value = toggleHiddenContainer(hiddenMemContainers.value, name)
  set(memOption, 'legend.selected', visibleSeriesSelection(hiddenMemContainers.value, containerMemMetrics.value.map(item => item.name)))
}

// §5.1 图表序列色取自 chart-1..chart-6 token，不写死色值
const containerPalette = ref<string[]>([])

let latestRenderID = 0

function clearCharts(): void {
  containerCpuMetrics.value = []
  containerMemMetrics.value = []
  containerPalette.value = []
  set(cpuOption, 'series', [])
  set(memOption, 'series', [])
  resetSeriesVisibility()
}

async function render() {
  const renderID = ++latestRenderID
  set(cpuOption, 'title.text', t('monitor.chart.cpu'))
  set(memOption, 'title.text', t('monitor.chart.memory'))
  if (!currentAgent.value)
    return
  const endTime = dayjs().unix()
  const param: MonitorTimeRange = { start_time: endTime - timeDensity.value, end_time: endTime, ...agentParams.value }
  applyMonitorTimeRange(cpuOption, param)
  applyMonitorTimeRange(memOption, param)
  const { data } = await queryContainersUsage(param as any)
  if (renderID !== latestRenderID)
    return
  // 容器分组同样按 freshness 判断过期：过期时上下文条不得继续表达「实时」。
  containerFreshness.value = { stale: Boolean(data.freshness?.stale) }
  if (!data.names || data.names.length === 0) {
    clearCharts()
    return
  }

  const cpuData = new Map<string, Usage[]>(Object.entries(data.cpu_usage))
  const memData = new Map<string, Usage[]>(Object.entries(data.mem_usage))
  // §7.2 chip 百分比取 0–100 使用率序列，mem_usage 的字节数只用于纵轴刻度
  const memPercentData = new Map<string, Usage[]>(Object.entries(data.mem_percent || {}))
  const containerPaletteColors = resolveChartPalette()
  containerPalette.value = containerPaletteColors
  // §7.2 图内名取主前景色 token（含暗色主题）
  const titleColor = resolveChartTokenValue('--am-foreground-primary')
  set(cpuOption, 'title.textStyle.color', titleColor)
  set(memOption, 'title.textStyle.color', titleColor)

  // 容器名 chip 上的百分比取各容器最新采样值
  function lastPercent(series: Usage[] | undefined): number {
    const last = series?.[series.length - 1]
    return last ? Number(last.value.toFixed(1)) : 0
  }
  containerCpuMetrics.value = data.names.map(name => ({ name, percent: lastPercent(cpuData.get(name)) }))
  containerMemMetrics.value = data.names.map(name => ({ name, percent: lastPercent(memPercentData.get(name)) }))
  // 容器消失后不再保留其隐藏状态；同名容器重新出现时默认可见。
  hiddenCpuContainers.value = retainHiddenContainers(hiddenCpuContainers.value, data.names)
  hiddenMemContainers.value = retainHiddenContainers(hiddenMemContainers.value, data.names)

  // Series
  const cpuSeries: any[] = []
  data.names.forEach((name: string, i: number) => {
    const values = cpuData.get(name)
    if (values) {
      cpuSeries.push({
        name,
        data: values.map(item => toMonitorSeriesPoint(item.timestamp, Number(item.value.toFixed(1)))),
        type: 'line',
        smooth: true,
        showSymbol: false,
        lineStyle: { width: 1.5, color: containerPaletteColors[i % containerPaletteColors.length] },
        itemStyle: { color: containerPaletteColors[i % containerPaletteColors.length] },
      })
    }
  })
  set(cpuOption, 'series', cpuSeries)
  set(cpuOption, 'legend.selected', visibleSeriesSelection(hiddenCpuContainers.value, data.names))

  const memSeries: any[] = []
  data.names.forEach((name: string, i: number) => {
    const values = memData.get(name)
    if (values) {
      memSeries.push({
        name,
        data: values.map(item => toMonitorSeriesPoint(item.timestamp, Number(item.value.toFixed(1)))),
        type: 'line',
        smooth: true,
        showSymbol: false,
        lineStyle: { width: 1.5, color: containerPaletteColors[i % containerPaletteColors.length] },
        itemStyle: { color: containerPaletteColors[i % containerPaletteColors.length] },
      })
    }
  })
  set(memOption, 'series', memSeries)
  set(memOption, 'legend.selected', visibleSeriesSelection(hiddenMemContainers.value, data.names))
  lastUpdated.value = Date.now()
}

async function refreshAgents() {
  await loadAgents()
  await render()
}

const timer = ref()
onMounted(async () => {
  await ensureSelectedAgent()
  void render()
  timer.value = setInterval(() => void render(), 10000)
})
onUnmounted(() => {
  clearInterval(timer.value)
})
</script>

<template>
    <div class="am-section">
        <div class="am-section-header">
            <div class="am-section-title-group">
                <span class="am-section-title">{{ t('menu.containerMonitor') }}</span>
                <AgentSelect width="180px" />
            </div>
            <MonitorContextBar v-model:density="timeDensity" :density-options="options" :last-updated="lastUpdated" :stale="containerFreshness.stale" />
        </div>

        <AgentEmptyState v-if="isAgentEmpty" @refresh="refreshAgents" />
        <div v-else class="am-chart-grid">
            <div class="am-chart-row">
                <div class="am-chart-card">
                    <div class="am-chart-card-header">
                        <span class="am-chart-card-icon am-chart-card-icon--primary">
                            <IconCpu />
                        </span>
                        <span class="am-chart-card-title">{{ t('monitor.chart.cpuUsage') }}</span>
                    </div>
                    <div class="am-chart-card-legend am-chart-card-legend--scrollable" role="group" :aria-label="t('monitor.chart.cpuContainerLegend')">
                        <button
                            v-for="(item, i) in containerCpuMetrics"
                            :key="item.name"
                            type="button"
                            class="am-legend-item"
                            :class="{ 'am-legend-item--inactive': hiddenCpuContainers[item.name] }"
                            :aria-pressed="!hiddenCpuContainers[item.name]"
                            :title="item.name"
                            @click="toggleCpuSeries(item.name)"
                        >
                            <span class="am-legend-dot" :style="{ background: containerPalette[i % containerPalette.length] }" />
                            <span class="am-legend-label">{{ item.name }}</span>
                            <span class="am-legend-value">{{ item.percent }}%</span>
                        </button>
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
                        <span class="am-chart-card-title">{{ t('monitor.chart.memUsage') }}</span>
                    </div>
                    <div class="am-chart-card-legend am-chart-card-legend--scrollable" role="group" :aria-label="t('monitor.chart.memContainerLegend')">
                        <button
                            v-for="(item, i) in containerMemMetrics"
                            :key="item.name"
                            type="button"
                            class="am-legend-item"
                            :class="{ 'am-legend-item--inactive': hiddenMemContainers[item.name] }"
                            :aria-pressed="!hiddenMemContainers[item.name]"
                            :title="item.name"
                            @click="toggleMemSeries(item.name)"
                        >
                            <span class="am-legend-dot" :style="{ background: containerPalette[i % containerPalette.length] }" />
                            <span class="am-legend-label">{{ item.name }}</span>
                            <span class="am-legend-value">{{ item.percent }}%</span>
                        </button>
                    </div>
                    <div class="am-chart-area">
                        <echarts :option="memOption" />
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped lang="scss">
.am-chart-card-legend {
  display: flex;
  flex-wrap: wrap;
  align-content: flex-start;
  gap: var(--am-spacing-xs) var(--am-spacing-md);
  min-width: 0;
}

.am-chart-card-legend--scrollable {
  max-height: 72px;
  overflow-x: hidden;
  overflow-y: auto;
  padding-right: var(--am-spacing-xs);
  scrollbar-gutter: stable;
}

.am-legend-item {
  min-width: 0;
  max-width: 180px;
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 0;
  border: 0;
  appearance: none;
  background: transparent;
  color: inherit;
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.am-legend-item:hover .am-legend-label {
  color: var(--am-foreground-primary);
}

.am-legend-item:focus-visible {
  outline: 2px solid var(--am-accent-primary);
  outline-offset: -2px;
  border-radius: var(--am-radius-xs);
}

.am-legend-item--inactive {
  opacity: 0.45;
}

.am-legend-dot {
  flex: 0 0 auto;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  display: inline-block;
}
.am-legend-value {
  color: var(--am-foreground-secondary);
  font-family: 'Geist Mono', 'SFMono-Regular', Consolas, monospace;
  font-size: var(--am-font-xs);
}
.am-legend-label {
  min-width: 0;
  overflow: hidden;
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-xs);
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
