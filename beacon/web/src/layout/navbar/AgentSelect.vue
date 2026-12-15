<script setup lang="ts">
import { isCommunity } from '@/config/edition'
import { useAgentSelection } from '@/hooks/useAgentSelection'
import { useI18n } from 'vue-i18n'
import IconServer from '~icons/lucide/server'

// 顶栏使用 220px 宽，工作区分组内的上下文条使用紧凑宽度。
const props = withDefaults(defineProps<{ width?: string }>(), {
  width: '220px',
})
const { agentList, selectedAgentID, loading, isAgentEmpty } = useAgentSelection({ immediate: false })
const { t } = useI18n()
</script>

<template>
    <el-select
        v-if="!isCommunity"
        v-model="selectedAgentID"
        class="agent-select"
        :loading="loading"
        :disabled="isAgentEmpty"
        size="small"
        :style="{ width: props.width }"
        :placeholder="t('agent.selectAgent')"
        :no-data-text="t('agent.noData')"
        filterable
    >
        <template #prefix>
            <IconServer class="am-agent-select__prefix" aria-hidden="true" />
        </template>
        <el-option
            v-for="item in agentList"
            :key="item.agent_id"
            :label="item.hostname || item.agent_id"
            :value="item.agent_id"
        >
            <span>{{ item.hostname || item.agent_id }}</span>
            <span style="float: right; color: var(--el-text-color-secondary); font-size: 12px">{{ item.status || item.version }}</span>
        </el-option>
    </el-select>
</template>

<style scoped>
.am-agent-select__prefix {
  width: 14px;
  height: 14px;
  color: var(--am-foreground-secondary);
}
.agent-select :deep(.el-select__wrapper) {
  padding: 0 10px;
  font-size: var(--am-font-sm);
}

/* 稿面下拉箭头为 12px chevron（foreground-placeholder），Element 默认三角 caret 不符。 */
.agent-select :deep(.el-select__caret) {
  display: none;
}

.agent-select :deep(.el-select__suffix)::after {
  width: 12px;
  height: 12px;
  background-color: var(--am-foreground-placeholder);
  -webkit-mask: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='black' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E")
    center / contain no-repeat;
  mask: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='black' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'%3E%3Cpath d='m6 9 6 6 6-6'/%3E%3C/svg%3E")
    center / contain no-repeat;
  content: '';
}
</style>
