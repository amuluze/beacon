<script setup lang="ts">
import type { UserDeleteArgs } from '@/interface/account.ts'
import { deleteUser } from '@/api/account'
import ConfirmDialog from '@/components/ConfirmDialog/index.vue'

const props = defineProps<{
  visible: boolean
  ids: string[]
  title?: string
  update?: () => void | Promise<void>
}>()

const emits = defineEmits<{
  (e: 'update:visible', visible: boolean): void
  (e: 'close'): void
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

const dialogRef = ref<InstanceType<typeof ConfirmDialog> | null>(null)

// 删除用户属危险操作：统一走 ConfirmDialog 的 danger 确认键（§11.2、稿面 Confirm Delete Dialog）。
async function confirmDelete() {
  const params: UserDeleteArgs = {
    ids: props.ids,
  }
  await deleteUser(params)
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
        message="account.deleteAccountConfirm"
        confirmation
        :confirm-action="confirmDelete"
        @resolved="handleResolved"
    />
</template>
