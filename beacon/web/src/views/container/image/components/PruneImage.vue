<!--
    PruneImage — 复用共享 ConfirmDialog，按稿面补齐说明、目标节点、影响范围与不可恢复提示。
-->
<script setup lang="ts">
import { pruneImages } from '@/api/container'
import ConfirmDialog from '@/components/ConfirmDialog/index.vue'
import useStore from '@/store'
import { useI18n } from 'vue-i18n'
import IconDelete from '~icons/lucide/trash-2'

const props = defineProps<{
  visible: boolean
  id?: string
  title?: string
  update?: () => void
}>()

const emits = defineEmits<{
  (e: 'update:visible', visible: boolean): void
  (e: 'close'): void
}>()

const store = useStore()
const { t } = useI18n()
const dialogRef = ref<InstanceType<typeof ConfirmDialog> | null>(null)

const dialogVisible = computed<boolean>({
  get() {
    return props.visible
  },
  set(visible) {
    emits('update:visible', visible)
    if (!visible)
      emits('close')
  },
})

const targetNode = computed(() => {
  const agent = store.agent.list.find(item => item.agent_id === store.agent.selectedAgentID)
  return agent?.hostname || store.agent.selectedAgentID || '-'
})

async function confirmPrune() {
  await pruneImages()
}

async function handleResolved() {
  dialogRef.value?.close()
  await props.update?.()
}
</script>

<template>
    <ConfirmDialog
        ref="dialogRef"
        v-model:visible="dialogVisible"
        :title="props.title"
        i18n-prefix="image"
        :badge="IconDelete"
        confirmation
        confirm-type="primary"
        :confirm-action="confirmPrune"
        @resolved="handleResolved"
    >
        <div class="am-prune">
            <p class="am-prune__desc">
                {{ t('image.pruneDesc') }}
            </p>
            <div class="am-prune__row">
                <span class="am-prune__label">{{ t('image.pruneTarget') }}</span>
                <span class="am-prune__field">{{ targetNode }}</span>
            </div>
            <div class="am-prune__row">
                <span class="am-prune__label">{{ t('image.pruneScope') }}</span>
                <span class="am-prune__field">{{ t('image.pruneScopeValue') }}</span>
            </div>
            <p class="am-prune__note">
                {{ t('image.pruneNote') }}
            </p>
        </div>
    </ConfirmDialog>
</template>

<style scoped lang="scss">
.am-prune {
  display: flex;
  flex-direction: column;
  gap: var(--am-spacing-md);
}

.am-prune__desc,
.am-prune__note {
  margin: 0;
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-sm);
  line-height: 1.55;
}

.am-prune__note {
  color: var(--am-foreground-muted);
  font-size: var(--am-font-xs);
}

.am-prune__row {
  display: flex;
  align-items: center;
  gap: var(--am-spacing-sm);
}

.am-prune__label {
  flex: 0 0 88px;
  color: var(--am-foreground-muted);
  font-size: var(--am-font-sm);
}

.am-prune__field {
  display: flex;
  flex: 1;
  min-width: 0;
  align-items: center;
  height: 36px;
  padding: 0 12px;
  overflow: hidden;
  color: var(--am-foreground-primary);
  background: var(--am-surface-inset);
  border: 1px solid var(--am-border-primary);
  border-radius: var(--am-radius-sm);
  font-size: var(--am-font-sm);
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
