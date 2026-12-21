<script setup lang="ts">
import type { UploadFile, UploadInstance, UploadRawFile } from 'element-plus'
import { success } from '@/components/Message/message.ts'
import DialogHeader from '@/components/DialogHeader/index.vue'
import useStore from '@/store'
import { getCSRFHeaders } from '@/utils/csrf'
import { useI18n } from 'vue-i18n'
import IconUpload from '~icons/lucide/upload'

const props = defineProps<{
  visible: boolean
  id: string
  title?: string
  update?: () => void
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

// 导入镜像：先选择文件，再由弹层底部的「导入」触发上传（稿面 Import Image Modal）。
const { t } = useI18n()
const store = useStore()
const uploadRef = ref<UploadInstance>()
const selectedFile = ref<UploadFile | null>(null)
const imageImportLoading = ref(false)
const uploadHeaders = shallowRef<Record<string, string>>({})

function refreshUploadHeaders(): boolean {
  const headers: Record<string, string> = { ...getCSRFHeaders() }
  if (store.agent.selectedAgentID) {
    headers['X-Agent-ID'] = store.agent.selectedAgentID
  }
  uploadHeaders.value = headers
  return true
}

watch(() => store.agent.selectedAgentID, refreshUploadHeaders, { immediate: true })

function onFileChange(file: UploadFile) {
  selectedFile.value = file
}

function onFileRemove() {
  selectedFile.value = null
}

function handleExceed(files: File[]) {
  uploadRef.value?.clearFiles()
  const raw = files[0] as UploadRawFile | undefined
  if (raw)
    uploadRef.value?.handleStart(raw)
  else
    selectedFile.value = null
}

function submitImport() {
  if (!selectedFile.value || imageImportLoading.value)
    return
  imageImportLoading.value = true
  refreshUploadHeaders()
  uploadRef.value?.submit()
}

function onSuccess() {
  success(t('image.importSuccess'))
  imageImportLoading.value = false
  selectedFile.value = null
  dialogVisible.value = false
  props.update && props.update()
}

function onError() {
  imageImportLoading.value = false
}
</script>

<template>
    <el-dialog v-model="dialogVisible" :title="t(props.title as string)" width="480px">
        <template #header>
            <DialogHeader :title="t(props.title as string)" :icon="IconUpload" />
        </template>
        <div class="am-image-import">
            <p class="am-image-import__desc">
                {{ t('image.importDesc') }}
            </p>
            <el-upload
                ref="uploadRef"
                action="/api/v1/container/image_import"
                :headers="uploadHeaders"
                :before-upload="refreshUploadHeaders"

                :limit="1"
                :auto-upload="false"

                multiple with-credentials drag
                :on-change="onFileChange"
                :on-remove="onFileRemove"
                :on-exceed="handleExceed"
                :on-success="onSuccess"
                :on-error="onError"
            >
                <svg-icon icon-class="upload" />
                <div class="el-upload__text">
                    {{ t('image.imageImportDrop') }}
                </div>
                <div class="am-image-import__hint">
                    {{ t('image.imageImportTip') }}
                </div>
            </el-upload>
            <p class="am-image-import__note">
                {{ t('image.importNote') }}
            </p>
        </div>
        <template #footer>
            <el-button @click="dialogVisible = false">
                {{ t('common.cancel') }}
            </el-button>
            <el-button type="primary" :disabled="!selectedFile" :loading="imageImportLoading" @click="submitImport">
                {{ t('image.importImage') }}
            </el-button>
        </template>
    </el-dialog>
</template>

<style scoped lang="scss">
.am-image-import {
  display: flex;
  flex-direction: column;
  gap: var(--am-spacing-md);
}

.am-image-import__desc,
.am-image-import__note {
  margin: 0;
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-sm);
  line-height: 1.55;
}

.am-image-import__note {
  color: var(--am-foreground-muted);
}

.am-image-import :deep(.el-upload) {
  width: 100%;
}

.am-image-import :deep(.el-upload-dragger) {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: var(--am-spacing-sm);
  width: 100%;
  height: 168px;
  padding: var(--am-spacing-md);
  background: var(--am-surface-secondary);
  border: 1px solid var(--am-border-primary);
  border-radius: var(--am-radius-sm);
}

.am-image-import :deep(.el-upload-dragger .svg-icon) {
  color: var(--am-foreground-muted);
  font-size: 24px;
}

.am-image-import :deep(.el-upload__text) {
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-sm);
}

.am-image-import__hint {
  color: var(--am-foreground-muted);
  font-size: var(--am-font-xs);
}
</style>
