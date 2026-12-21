<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import IconTriangleAlert from '~icons/lucide/triangle-alert'
import { formatMonitorAge, formatSampleClock, formatSampleTime } from '@/utils/monitorStale'

// 稿面 `Monitor · 数据过期`（beacon/web/DESIGN.md §7.5）：警示条 + KPI 大数字 + 采样明细。
// 过期是独立态而非错误态：保留最后采样值，只标注过期，并明示恢复后自动续传。
export interface StaleKpi {
  key: string
  label: string
  value: string
  note: string
  lastSampleAt: number
}

export interface StaleDetailRow {
  key: string
  label: string
  value: string
  lastSampleAt: number
}

const props = defineProps<{
  lastSampleAt: number
  kpis: StaleKpi[]
  rows: StaleDetailRow[]
}>()

const { t } = useI18n()
const interrupted = computed(() => formatMonitorAge(Math.floor(Date.now() / 1000) - props.lastSampleAt, t))
const lastSampleText = computed(() => formatSampleTime(props.lastSampleAt))

function rowAge(lastSampleAt: number): string {
  if (!lastSampleAt)
    return '-'
  return formatMonitorAge(Math.floor(Date.now() / 1000) - lastSampleAt, t)
}
</script>

<template>
    <div class="am-stale">
        <div class="am-stale__banner" role="status">
            <IconTriangleAlert class="am-stale__banner-icon" aria-hidden="true" />
            <span class="am-stale__banner-title">{{ t('monitor.stalePanel.interrupted', { duration: interrupted }) }}</span>
            <span class="am-stale__banner-sep" aria-hidden="true">·</span>
            <span class="am-stale__banner-time">{{ t('monitor.stalePanel.lastSample', { time: lastSampleText }) }}</span>
            <span class="am-stale__banner-hint">{{ t('monitor.stalePanel.autoResumeHint') }}</span>
        </div>

        <div class="am-stale__kpis">
            <section v-for="item in kpis" :key="item.key" class="am-stale__kpi">
                <div class="am-stale__kpi-head">
                    <span class="am-stale__kpi-label">{{ item.label }}</span>
                    <span class="am-stale__kpi-badge">{{ t('monitor.stalePanel.expired') }}</span>
                    <span class="am-stale__kpi-spacer" />
                    <span class="am-stale__kpi-sampled">{{ t('monitor.stalePanel.lastSampleClock', { time: formatSampleClock(item.lastSampleAt) }) }}</span>
                </div>
                <p class="am-stale__kpi-value">
                    {{ item.value }}
                </p>
                <p class="am-stale__kpi-note">
                    {{ item.note }}
                </p>
            </section>
        </div>

        <section class="am-stale__detail">
            <header class="am-stale__detail-head">
                <span class="am-stale__detail-title">{{ t('monitor.stalePanel.detailTitle') }}</span>
                <span class="am-stale__detail-summary">{{ t('monitor.stalePanel.detailSummary', { count: rows.length }) }}</span>
            </header>
            <div class="am-stale__table">
                <div class="am-stale__row am-stale__row--header">
                    <span>{{ t('monitor.stalePanel.metric') }}</span>
                    <span class="am-stale__cell-value">{{ t('monitor.stalePanel.lastValue') }}</span>
                    <span class="am-stale__cell-age">{{ t('monitor.stalePanel.staleDuration') }}</span>
                    <span class="am-stale__cell-status">{{ t('monitor.stalePanel.status') }}</span>
                </div>
                <div v-for="row in rows" :key="row.key" class="am-stale__row">
                    <span class="am-stale__cell-label">{{ row.label }}</span>
                    <span class="am-stale__cell-value">{{ row.value }}</span>
                    <span class="am-stale__cell-age">{{ rowAge(row.lastSampleAt) }}</span>
                    <span class="am-stale__cell-status">{{ t('monitor.stalePanel.waitingAgent') }}</span>
                </div>
            </div>
        </section>
    </div>
</template>

<style scoped lang="scss">
.am-stale {
  display: flex;
  flex-direction: column;
  gap: var(--am-spacing-md);
}

.am-stale__banner {
  display: flex;
  align-items: center;
  gap: var(--am-spacing-sm);
  padding: 12px 16px;
  color: var(--am-accent-warning);
  font-size: var(--am-font-sm);
  background: var(--am-accent-warning-soft);
  border-radius: var(--am-radius-sm);
}

.am-stale__banner-icon {
  flex: 0 0 auto;
  width: 16px;
  height: 16px;
}

.am-stale__banner-title {
  font-weight: 600;
}

.am-stale__banner-sep {
  color: var(--am-foreground-secondary);
}

.am-stale__banner-time {
  color: var(--am-foreground-secondary);
  font-family: var(--am-font-mono), 'SFMono-Regular', Consolas, monospace;
  font-size: var(--am-font-xs);
}

.am-stale__banner-hint {
  color: var(--am-foreground-muted);
  font-size: var(--am-font-xs);
}

.am-stale__kpis {
  display: grid;
  // KPI 数量随采集面增长（当前 5 张：CPU / 内存 / 磁盘 / 网络 / TCP 连接数）。
  // auto-fit 按可用宽度决定列数；宽度不足 5 列时最后一张会换行并可能留白，
  // 但比固定 4 列更适合 KPI 数量变化。min() 避免容器窄于 180px 时横向溢出。
  grid-template-columns: repeat(auto-fit, minmax(min(180px, 100%), 1fr));
  gap: var(--am-spacing-md);
}

.am-stale__kpi {
  display: flex;
  flex-direction: column;
  gap: var(--am-spacing-sm);
  padding: var(--am-spacing-lg);
  background: var(--am-surface-card);
  border: 1px solid var(--am-border-subtle);
  border-radius: var(--am-radius-md);
}

.am-stale__kpi-head {
  display: flex;
  align-items: center;
  gap: var(--am-spacing-sm);
}

.am-stale__kpi-label {
  color: var(--am-foreground-primary);
  font-size: var(--am-font-sm);
  font-weight: 600;
}

.am-stale__kpi-badge {
  padding: 2px 8px;
  color: var(--am-accent-warning);
  font-size: var(--am-font-xs);
  font-weight: 600;
  background: var(--am-accent-warning-soft);
  border-radius: var(--am-radius-xs);
}

.am-stale__kpi-spacer {
  flex: 1;
}

.am-stale__kpi-sampled {
  color: var(--am-foreground-muted);
  font-family: var(--am-font-mono), 'SFMono-Regular', Consolas, monospace;
  font-size: var(--am-font-xs);
}

.am-stale__kpi-value {
  margin: 0;
  color: var(--am-foreground-primary);
  font-family: var(--am-font-mono), 'SFMono-Regular', Consolas, monospace;
  font-size: var(--am-font-2xl);
  font-weight: 700;
  line-height: 1.2;
}

.am-stale__kpi-note {
  margin: 0;
  color: var(--am-foreground-muted);
  font-size: var(--am-font-xs);
  line-height: 1.5;
}

.am-stale__detail {
  display: flex;
  flex-direction: column;
  background: var(--am-surface-card);
  border: 1px solid var(--am-border-subtle);
  border-radius: var(--am-radius-md);
}

.am-stale__detail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
}

.am-stale__detail-title {
  color: var(--am-foreground-primary);
  font-size: var(--am-font-md);
  font-weight: 600;
}

.am-stale__detail-summary {
  color: var(--am-foreground-muted);
  font-size: var(--am-font-xs);
}

.am-stale__table {
  display: flex;
  flex-direction: column;
}

.am-stale__row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 150px 120px 180px;
  gap: var(--am-spacing-md);
  align-items: center;
  padding: 10px 16px;
  background: var(--am-surface-primary);
  border-bottom: 1px solid var(--am-border-subtle);
  font-size: var(--am-font-sm);

  &:last-child {
    border-bottom: 0;
  }
}

.am-stale__row--header {
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-xs);
  font-weight: 500;
  background: var(--am-surface-secondary);
}

.am-stale__cell-label {
  color: var(--am-foreground-primary);
}

.am-stale__cell-value {
  color: var(--am-foreground-secondary);
  font-family: var(--am-font-mono), 'SFMono-Regular', Consolas, monospace;
  font-size: var(--am-font-xs);
}

.am-stale__cell-age {
  color: var(--am-accent-warning);
  font-size: var(--am-font-xs);
  font-weight: 600;
}

.am-stale__cell-status {
  color: var(--am-foreground-muted);
  font-size: var(--am-font-xs);
}
</style>
