<script setup lang="ts">
import { queryImages, queryNetworks, updateContainer } from '@/api/container'
import DialogHeader from '@/components/DialogHeader/index.vue'
import { error, success } from '@/components/Message/message'
import { useBackendLabel } from '@/composables/useBackendLabel'
import { extractBackendError } from '@/utils/backendError'
import type { Container, Image, Network } from '@/interface/container'
import {
  containerToForm,
  restartPolicyOptions,
  serializeContainerUpdate,
} from '@/views/container/container/containerForm'
import type { FormInstance, FormRules } from 'element-plus'
import { useI18n } from 'vue-i18n'
import IconPackagePlus from '~icons/lucide/package-plus'

const props = defineProps<{
  visible: boolean
  title?: string
  container: Container
  update?: () => void | Promise<void>
}>()

const emit = defineEmits<{
  'update:visible': [visible: boolean]
  'close': []
}>()

const drawerVisible = computed({
  get: () => props.visible,
  set: (visible: boolean) => {
    emit('update:visible', visible)
    if (!visible)
      emit('close')
  },
})

const { t } = useI18n()
const backendLabel = useBackendLabel()
const formRef = ref<FormInstance>()
const form = reactive(containerToForm(props.container))
const networks = ref<Network[]>([])
const images = ref<Image[]>([])
const loading = shallowRef(false)

const rules: FormRules = {
  containerName: [{ required: true, message: t('container.containerNameRequired'), trigger: 'blur' }],
  imageName: [{ required: true, message: t('container.imageNameRequired'), trigger: 'blur' }],
}

async function submit() {
  const valid = await formRef.value?.validate().catch(() => false)
  if (!valid) {
    error(t('container.formInvalid'))
    return
  }

  loading.value = true
  try {
    await updateContainer(serializeContainerUpdate(props.container.id, form))
    success(t('container.containerUpdateSuccess'))
    drawerVisible.value = false
    await props.update?.()
  }
  catch (cause) {
    error(backendLabel(extractBackendError(cause)))
  }
  finally {
    loading.value = false
  }
}

onMounted(async () => {
  const [networkReply, imageReply] = await Promise.all([
    queryNetworks({ page: 1, size: 100 }),
    queryImages({ page: 1, size: 100 }),
  ])
  networks.value = networkReply.data.data ?? []
  images.value = imageReply.data.data ?? []
})
</script>

<template>
    <el-drawer v-model="drawerVisible" :title="t(props.title ?? 'container.editContainer')" size="480px" destroy-on-close>
        <template #header>
            <DialogHeader :title="t(props.title ?? 'container.editContainer')" :icon="IconPackagePlus" />
        </template>
        <el-form ref="formRef" class="container-form" :model="form" :rules="rules" label-position="top">
            <el-form-item :label="t('container.containerName')" prop="containerName">
                <el-input v-model="form.containerName" />
            </el-form-item>
            <el-form-item :label="t('container.imageName')" prop="imageName">
                <el-select v-model="form.imageName" filterable allow-create default-first-option :placeholder="t('container.containerCreateImagePlaceholder')">
                    <el-option
                        v-for="item in images"
                        :key="item.id"
                        :label="`${item.name}:${item.tag}`"
                        :value="`${item.name}:${item.tag}`"
                    />
                </el-select>
            </el-form-item>
            <el-form-item :label="t('container.networkName')">
                <el-select v-model="form.networkName" filterable clearable :placeholder="t('container.keepCurrentNetwork')">
                    <el-option v-for="item in networks" :key="item.id" :label="item.name" :value="item.name" />
                </el-select>
            </el-form-item>
            <el-form-item :label="t('container.containerPort')">
                <el-input v-model="form.ports" type="textarea" :rows="2" :placeholder="t('container.lineByLinePorts')" />
            </el-form-item>
            <el-form-item :label="t('container.restartPolicy')">
                <el-select v-model="form.restartPolicy">
                    <el-option v-for="policy in restartPolicyOptions" :key="policy" :label="policy" :value="policy" />
                </el-select>
            </el-form-item>
            <el-form-item :label="t('container.environment')">
                <el-input v-model="form.environments" type="textarea" :rows="3" :placeholder="t('container.lineByLineEnv')" />
            </el-form-item>
            <el-form-item :label="t('container.volume')">
                <el-input v-model="form.volumes" type="textarea" :rows="3" :placeholder="t('container.lineByLineVolume')" />
            </el-form-item>
            <el-form-item :label="t('container.tag')">
                <el-input v-model="form.labels" type="textarea" :rows="3" :placeholder="t('container.lineByLineLabels')" />
            </el-form-item>
        </el-form>
        <template #footer>
            <el-button @click="drawerVisible = false">
                {{ t('container.cancel') }}
            </el-button>
            <el-button :loading="loading" type="primary" @click="submit">
                {{ t('container.saveChanges') }}
            </el-button>
        </template>
    </el-drawer>
</template>

<style scoped lang="scss">
.container-form {
  padding-bottom: var(--am-spacing-lg);
}
</style>
