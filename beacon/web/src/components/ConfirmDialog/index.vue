<!--
    Generic confirmation dialog used to ask the user before invoking a
    single-pass destructive or operational action.

    Pattern extracted from:
      - container/container/components/{Start,Stop,Restart,Delete}Container.vue
      - container/network/components/DeleteNetwork.vue
      - container/image/components/DeleteImage.vue
      - container/image/components/PruneImage.vue

    Each of those previously reimplemented the same v-model, loading flag,
    and footer button row.
-->
<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import DialogHeader from '@/components/DialogHeader/index.vue'
import type { Component } from 'vue'

const props = withDefaults(defineProps<{
  visible: boolean
  title?: string
  // Optional header badge icon (draft `Prune Image Modal` carries a `delete` badge).
  badge?: Component
  // The text shown in the dialog body. May be a key into vue-i18n.
  message?: string
  // Optional interpolation params for the message key (e.g. selected count).
  params?: Record<string, string | number>
  // i18n locale key prefix for cancel/confirm labels, e.g. 'container' or 'network'.
  // Falls back to 'common' if unset.
  i18nPrefix?: string
  // If true, only renders the footer confirm button as a primary action
  // (used for risky confirmations on Start / Stop / Restart).
  confirmation?: boolean
  // Footer confirm button color; risky actions keep danger, prune-style actions use primary.
  confirmType?: 'danger' | 'primary'
  // Width override for the dialog (defaults to the 480 ladder rung from beacon/web/DESIGN.md §11.1).
  width?: string
  // Imperative callers may hand the async action to the dialog so it can own
  // the loading state and keep the dialog open when the action rejects.
  confirmAction?: () => Promise<unknown> | unknown
}>(), {
  confirmation: false,
  confirmType: 'danger',
  width: '480px',
  i18nPrefix: 'common',
})

const emits = defineEmits<{
  (e: 'update:visible', visible: boolean): void
  (e: 'close'): void
  (e: 'confirm'): void
  (e: 'resolved'): void
  (e: 'failed'): void
}>()

const dialogVisible = computed<boolean>({
  get() {
    return props.visible
  },
  set(visible) {
    emits('update:visible', visible)
    if (!visible) {
      emits('close')
    }
  },
})

const loading = ref(false)
async function onConfirm() {
  if (loading.value)
    return
  if (!props.confirmAction) {
    emits('confirm')
    return
  }

  loading.value = true
  try {
    await props.confirmAction()
    emits('resolved')
  }
  catch {
    // 失败时保留弹窗与本地输入；错误提示由全局请求拦截器统一给出。
    emits('failed')
  }
  finally {
    loading.value = false
  }
}

const { t } = useI18n()

const cancelLabel = computed(() => t(`${props.i18nPrefix}.cancel`))
const confirmLabel = computed(() => t(`${props.i18nPrefix}.confirm`))
const messageText = computed(() => (props.message ? t(props.message, props.params ?? {}) : ''))

// Expose a way for callers to dismiss the dialog after their async action resolves.
defineExpose({
  close() {
    dialogVisible.value = false
  },
  confirm() {
    onConfirm()
  },
})
</script>

<template>
    <el-dialog
        v-model="dialogVisible"
        :title="title ? t(title) : ''"
        :width="width"
        draggable
    >
        <template v-if="badge" #header>
            <DialogHeader :title="title ? t(title) : ''" :icon="badge" />
        </template>
        <span>{{ messageText }}</span>
        <slot />
        <template #footer>
            <span class="dialog-footer">
                <el-button :disabled="loading" @click="dialogVisible = false">
                    {{ cancelLabel }}
                </el-button>
                <el-button v-if="confirmation" :type="confirmType" :loading="loading" @click="onConfirm">
                    {{ confirmLabel }}
                </el-button>
            </span>
        </template>
    </el-dialog>
</template>

<style scoped lang="scss">
</style>
