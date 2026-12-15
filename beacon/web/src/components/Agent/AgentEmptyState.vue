<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import IconServerOff from '~icons/lucide/server-off'
import InstallAgentDialog from '@/components/Agent/InstallAgentDialog.vue'

interface Props {
  title?: string
  description?: string
  minHeight?: string
  showRefresh?: boolean
  showInstall?: boolean
  refreshChip?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  minHeight: '320px',
  showRefresh: true,
  showInstall: true,
  refreshChip: false,
})

const emit = defineEmits<{
  refresh: []
}>()

const { t } = useI18n()
const emptyTitle = computed(() => props.title || t('agent.emptyTitle'))
const emptyDescription = computed(() => props.description || t('agent.emptyDescription'))
const installVisible = ref(false)
</script>

<template>
    <div class="agent-empty-state" :style="{ minHeight }">
        <div class="agent-empty-state__inner">
            <span class="agent-empty-state__icon">
                <IconServerOff />
            </span>
            <p class="agent-empty-state__title">
                {{ emptyTitle }}
            </p>
            <p class="agent-empty-state__description">
                {{ emptyDescription }}
            </p>
            <div class="agent-empty-state__actions">
                <el-button v-if="showInstall" type="primary" @click="installVisible = true">
                    <svg-icon icon-class="download" />
                    {{ t('agent.installAction') }}
                </el-button>
                <el-button v-if="showRefresh" :class="{ 'agent-empty-state__refresh--chip': refreshChip }" @click="emit('refresh')">
                    <svg-icon icon-class="update" />
                    {{ t('agent.refresh') }}
                </el-button>
            </div>
        </div>
        <InstallAgentDialog v-model:visible="installVisible" title="agent.installTitle" />
    </div>
</template>

<style scoped lang="scss">
.agent-empty-state__actions .agent-empty-state__refresh--chip {
  height: 32px;
  padding: 6px 14px;
  color: var(--am-foreground-secondary);
  background: var(--am-surface-inset);
  border: 1px solid var(--am-border-primary);
  border-radius: var(--am-radius-sm);
  font-size: var(--am-font-sm);
  font-weight: 600;
}

.agent-empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  padding: var(--am-spacing-xl);
  color: var(--am-foreground-secondary);
  background: var(--am-surface-card);
  border: 1px solid var(--am-border-subtle);
  border-radius: var(--am-radius-md);
  box-shadow: var(--am-shadow-subtle);
}

.agent-empty-state__inner {
  width: 100%;
  max-width: 480px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--am-spacing-sm);
  text-align: center;
}

.agent-empty-state__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--am-foreground-muted);

  /* §7.4 状态插图档：48 */
  svg {
    width: 48px;
    height: 48px;
  }
}

.agent-empty-state__title {
  margin: 0;
  color: var(--am-foreground-primary);
  font-size: var(--am-font-md);
  font-weight: 600;
}

.agent-empty-state__description {
  max-width: 480px;
  margin: 0;
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-sm);
  line-height: 1.5;
}

.agent-empty-state__actions {
  display: flex;
  align-items: center;
  gap: var(--am-spacing-sm);
}
.agent-empty-state__actions :deep(.el-button) {
  padding: 8px 16px;
  font-size: var(--am-font-md);
  font-weight: 600;
}
</style>
