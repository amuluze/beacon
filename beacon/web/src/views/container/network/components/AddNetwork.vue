<script setup lang="ts">
import type { FormInstance, FormRules } from 'element-plus'
import type { NetworkCreateArgs } from '@/interface/container.ts'
import { createNetwork } from '@/api/container'
import DialogHeader from '@/components/DialogHeader/index.vue'
import { error, success } from '@/components/Message/message.ts'
import { useI18n } from 'vue-i18n'
import IconNetwork from '~icons/lucide/network'

const props = defineProps<{
  visible: boolean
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
  set(visible: boolean) {
    emits('update:visible', visible)
    if (!visible) {
      emits('close')
    }
  },
})

// 创建网络
const networkCreateRef = ref<FormInstance>()

const networkCreateMode = reactive<RuleForm>({
  networkName: '',
  networkMode: 'bridge',
  networkSubnet: '',
  networkGateway: '',
  networkLabels: '',
})

interface RuleForm {
  networkName: string
  networkMode: string
  networkSubnet: string
  networkGateway: string
  networkLabels: string
}

const { t } = useI18n()

const rules = computed<FormRules<RuleForm>>(() => ({
  networkName: [{ required: true, message: t('network.networkNameRequired'), trigger: 'blur' }],
  networkMode: [{ required: true, message: t('network.networkModeRequired'), trigger: 'blur' }],
  networkSubnet: [{ required: true, message: t('network.networkSubnetRequired'), trigger: 'blur' }],
  networkGateway: [{ required: true, message: t('network.networkGatewayRequired'), trigger: 'blur' }],
}))

const networkOptions = [
  {
    value: 'bridge',
    label: 'bridge',
  },
  {
    value: 'host',
    label: 'host',
  },
]

const createNetworkLoading = ref(false)
async function confirmCreateNetwork(formEl: FormInstance | undefined) {
  if (!formEl)
    return
  await formEl?.validate((valid) => {
    if (!valid) {
      error(t('network.formInvalid'))
    }
    else {
      createNetworkLoading.value = true
      const labels: Record<string, string> = {}
      const labelsArr = networkCreateMode.networkLabels.split('\n')
      labelsArr.forEach((label) => {
        const [key, value] = label.split('=')
        if (key?.trim())
          labels[key.trim()] = value?.trim() ?? ''
      })
      const params: NetworkCreateArgs = {
        name: networkCreateMode.networkName,
        driver: networkCreateMode.networkMode,
        subnet: networkCreateMode.networkSubnet,
        gateway: networkCreateMode.networkGateway,
        labels,
      }
      createNetwork(params)
        .then(() => {
          createNetworkLoading.value = false
          dialogVisible.value = false
          success(t('network.createSuccess'))
          props.update && props.update()
        })
        .catch((err) => {
          error(err)
          createNetworkLoading.value = false
        })
    }
  })
}
</script>

<template>
    <el-dialog v-model="dialogVisible" :title="t(props.title as string)" width="480px">
        <template #header>
            <DialogHeader :title="t(props.title as string)" :icon="IconNetwork" />
        </template>
        <div class="am-network-create__content">
            <el-form ref="networkCreateRef" :model="networkCreateMode" :rules="rules" label-position="top">
                <el-form-item :label="t('network.networkName')" prop="networkName">
                    <el-input v-model="networkCreateMode.networkName" :placeholder="t('network.networkPlaceholder')" />
                </el-form-item>
                <el-form-item :label="t('network.networkMode')" prop="networkMode">
                    <el-select v-model="networkCreateMode.networkMode" style="width: 240px" :placeholder="t('network.networkModePlaceholder')">
                        <el-option v-for="item in networkOptions" :key="item.value" :label="item.label" :value="item.value" />
                    </el-select>
                </el-form-item>
                <el-form-item :label="t('network.subNetwork')" prop="networkSubnet">
                    <el-input v-model="networkCreateMode.networkSubnet" placeholder="172.16.10.0/24" />
                </el-form-item>
                <el-form-item :label="t('network.networkGateway')" prop="networkGateway">
                    <el-input v-model="networkCreateMode.networkGateway" placeholder="172.16.10.1" />
                </el-form-item>
                <el-form-item :label="t('network.networkTag')" prop="networkLabels">
                    <el-input v-model="networkCreateMode.networkLabels" type="textarea" :rows="4" :placeholder="t('network.networkLabelPlaceholder')" />
                </el-form-item>
            </el-form>
            <p class="am-network-create__desc">
                {{ t('network.newNetworkDesc') }}
            </p>
        </div>
        <template #footer>
            <el-button @click="dialogVisible = false">
                {{ t('network.cancel') }}
            </el-button>
            <el-button v-loading="createNetworkLoading" type="primary" @click="confirmCreateNetwork(networkCreateRef)">
                {{ t('network.confirm') }}
            </el-button>
        </template>
    </el-dialog>
</template>

<style scoped lang="scss">
.am-network-create__desc {
  margin: var(--am-spacing-sm) 0 0;
  color: var(--am-foreground-muted);
  font-size: var(--am-font-sm);
  line-height: 1.55;
}
</style>
