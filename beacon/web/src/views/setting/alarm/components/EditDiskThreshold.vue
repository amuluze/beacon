<script setup lang="ts">
import { updateAlarmThreshold } from '@/api/alarm'
import DialogHeader from '@/components/DialogHeader/index.vue'
import { success } from '@/components/Message/message.ts'
import type { AlarmThreshold } from '@/interface/alarm.ts'
import { useI18n } from 'vue-i18n'
import IconGauge from '~icons/lucide/gauge'

const props = defineProps<{
  visible: boolean
  title?: string
  threshold: AlarmThreshold
  update?: () => void | Promise<void>
}>()

const emit = defineEmits<{
  'update:visible': [visible: boolean]
  'close': []
}>()

const dialogVisible = computed({
  get: () => props.visible,
  set: (visible: boolean) => {
    emit('update:visible', visible)
    if (!visible)
      emit('close')
  },
})
const originalThreshold = props.threshold.threshold
const form = reactive<AlarmThreshold>({ ...props.threshold, type: 'disk' })
const loading = shallowRef(false)
// 与 CPU/内存一致：磁盘告警同样按「连续时长 + 阈值」判定（monitoring-platform I013）。
const durationOptions = Array.from({ length: 9 }, (_, index) => index + 2)
const { t } = useI18n()

async function submit() {
  loading.value = true
  try {
    await updateAlarmThreshold({ ...form, threshold: Number(form.threshold) })
    success(t('setting.thresholdUpdated'))
    dialogVisible.value = false
    await props.update?.()
  }
  catch {
    // 请求拦截器负责展示服务端错误；保留弹窗和本地输入供用户重试。
  }
  finally {
    loading.value = false
  }
}
</script>

<template>
    <el-dialog v-model="dialogVisible" width="480px" :title="t(props.title ?? 'setting.diskAlarmThreshold')">
        <template #header>
            <DialogHeader :title="t(props.title ?? 'setting.diskAlarmThreshold')" :icon="IconGauge" />
        </template>
        <div class="am-threshold">
            <div class="am-threshold__panel">
                <div class="am-threshold__row">
                    <span>{{ t('setting.diskUsage') }}</span>
                    <el-select v-model="form.duration" size="small" class="am-threshold__duration">
                        <el-option v-for="duration in durationOptions" :key="duration" :value="duration" :label="t('setting.durationMinutes', { count: duration })" />
                    </el-select>
                    <span>{{ t('setting.over') }}</span>
                    <el-input v-model="form.threshold" size="small" class="am-threshold__value">
                        <template #suffix>
                            %
                        </template>
                    </el-input>
                </div>
                <p class="am-threshold__hint">
                    {{ t('setting.alarmThresholdSettingTips') }}
                </p>
            </div>
            <div class="am-threshold__current">
                <span class="am-threshold__label">{{ t('setting.currentThreshold') }}</span>
                <span class="am-threshold__field">{{ originalThreshold }}%</span>
                <p class="am-threshold__note">
                    {{ t('setting.diskThresholdApplyHint') }}
                </p>
            </div>
        </div>
        <template #footer>
            <el-button @click="dialogVisible = false">
                {{ t('setting.cancel') }}
            </el-button>
            <el-button :loading="loading" type="primary" @click="submit">
                {{ t('setting.confirm') }}
            </el-button>
        </template>
    </el-dialog>
</template>

<style scoped lang="scss">
.am-threshold {
  display: flex;
  flex-direction: column;
  gap: var(--am-spacing-md);
}

.am-threshold__panel {
  display: flex;
  flex-direction: column;
  gap: var(--am-spacing-md);
  padding: var(--am-spacing-md);
  background: var(--am-surface-secondary);
  border-radius: var(--am-radius-sm);
}

.am-threshold__row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--am-spacing-sm);
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-sm);
}

.am-threshold__duration {
  width: 96px;
}

.am-threshold__value {
  width: 92px;
}

.am-threshold__value :deep(.el-input__wrapper) {
  min-height: 32px;
}

.am-threshold__hint,
.am-threshold__note {
  margin: 0;
  color: var(--am-foreground-muted);
  line-height: 1.55;
}

.am-threshold__hint {
  font-size: var(--am-font-xs);
}

.am-threshold__note {
  font-size: var(--am-font-sm);
}

.am-threshold__current {
  display: flex;
  flex-direction: column;
  gap: var(--am-spacing-xs);
}

.am-threshold__label {
  color: var(--am-foreground-muted);
  font-size: var(--am-font-sm);
  font-weight: 500;
}

.am-threshold__field {
  display: flex;
  align-items: center;
  height: 36px;
  padding: 0 12px;
  color: var(--am-foreground-primary);
  background: var(--am-surface-inset);
  border: 1px solid var(--am-border-primary);
  border-radius: var(--am-radius-sm);
  font-size: var(--am-font-sm);
}
</style>
