<script setup lang="ts">
import { getInstallToken } from '@/api/host'
import { success } from '@/components/Message/message'
import { isCommunity } from '@/config/edition'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  visible: boolean
  title?: string
}>()

const emits = defineEmits<{
  (e: 'update:visible', visible: boolean): void
  (e: 'close'): void
}>()

const { t } = useI18n()

const dialogVisible = computed<boolean>({
  get() {
    return props.visible
  },
  set(visible: boolean) {
    emits('update:visible', visible)
    if (!visible)
      emits('close')
  },
})

const loading = shallowRef(false)
const token = ref('')
const caFingerprint = ref('')
const expiresAt = ref(0)
const node = ref('node-01')
const nodeRegex = /^[A-Z0-9][\w.-]*$/i
const nodeError = ref('')
const installNode = computed(() => (nodeRegex.test(node.value) ? node.value : 'node-01'))

const origin = window.location.origin

const curlCommand = computed(() => {
  const safeNode = installNode.value
  const tk = token.value || '<your-install-token>'
  const installURL = `${origin}/api/v1/host/install?node=${safeNode}`

  if (!caFingerprint.value) {
    return `curl -fsSL '${installURL}' | sudo bash -s -- --token=${tk}`
  }

  const caURL = `${origin}/api/v1/host/install/ca`
  return `CA=$(mktemp) &&
curl -fsSLk '${caURL}' -o "$CA" &&
echo "${caFingerprint.value}  $CA" | sha256sum -c - &&
( curl -fsSL --cacert "$CA" '${installURL}' 2>/dev/null || curl -fsSL '${installURL}' ) > /tmp/beacon-agent-install.sh &&
test -s /tmp/beacon-agent-install.sh &&
sudo bash /tmp/beacon-agent-install.sh --token=${tk} --ca-file="$CA" &&
rm -f "$CA" /tmp/beacon-agent-install.sh`
})

const tips = computed(() => [
  t('agent.installTipRoot'),
  t('agent.installTipArch'),
  t('agent.installTipService'),
  ...(caFingerprint.value ? [t('agent.installTipCa')] : []),
])

function validateNode() {
  nodeError.value = node.value && !nodeRegex.test(node.value)
    ? t('agent.installNodeInvalid')
    : ''
}

async function loadToken() {
  loading.value = true
  try {
    // 令牌绑定当前 node；修改 node 后必须重新申请，否则 config/certs 会被拒绝。
    const { data } = await getInstallToken(installNode.value)
    token.value = data?.token ?? ''
    caFingerprint.value = data?.ca_fingerprint ?? ''
    expiresAt.value = data?.expires_at ?? 0
  }
  finally {
    loading.value = false
  }
}

async function onNodeChange() {
  try {
    await loadToken()
  }
  catch {
    // 错误已由请求层提示；保留原令牌，用户可重试。
  }
}

async function copyCommand() {
  // 以当前 node 重新申请令牌，避免用户修改节点后复制到旧节点的令牌。
  try {
    await loadToken()
  }
  catch {
    return
  }
  const text = curlCommand.value
  if (!text)
    return
  try {
    await navigator.clipboard.writeText(text)
    success(t('agent.installCopied'))
  }
  catch {
    // 剪贴板不可用时静默忽略
  }
}

onMounted(loadToken)
</script>

<template>
    <el-dialog v-model="dialogVisible" :title="t(props.title as string)" width="560px">
        <div v-loading="loading" class="am-install-agent">
            <p class="am-install-agent__desc">
                {{ t('agent.installDesc') }}
            </p>
            <p v-if="isCommunity" class="am-install-agent__edition-note">
                {{ t('agent.installCommunityNote') }}
            </p>
            <el-form label-position="top">
                <el-form-item :label="t('agent.installServerLabel')">
                    <el-input :model-value="origin" readonly />
                </el-form-item>
                <el-form-item :label="t('agent.installNodeLabel')" :error="nodeError">
                    <el-input v-model="node" :placeholder="t('agent.installNodePlaceholder')" @input="validateNode" @change="onNodeChange" />
                </el-form-item>
                <el-form-item :label="t('agent.installTokenLabel')">
                    <el-input v-model="token" type="password" readonly show-password />
                </el-form-item>
            </el-form>
            <div class="am-install-agent__code">
                <div class="am-install-agent__code-head">
                    <span>{{ t('agent.installCommandLabel') }}</span>
                    <el-button text size="small" @click="copyCommand">
                        {{ t('agent.installCopy') }}
                    </el-button>
                </div>
                <pre class="am-install-agent__code-body">{{ curlCommand }}</pre>
                <p v-if="expiresAt" class="am-install-agent__token-note">
                    {{ t('agent.installTipTokenTtl') }}
                </p>
            </div>
            <ul class="am-install-agent__tips">
                <li v-for="tip in tips" :key="tip">
                    <svg-icon icon-class="done" />
                    <span>{{ tip }}</span>
                </li>
            </ul>
        </div>
        <template #footer>
            <el-button @click="dialogVisible = false">
                {{ t('common.close') }}
            </el-button>
        </template>
    </el-dialog>
</template>

<style scoped lang="scss">
@include b(install-agent) {
  &__desc {
    margin: 0 0 16px;
    font-size: 13px;
    line-height: 1.6;
    color: var(--am-foreground-secondary);
  }

  &__edition-note {
    margin: -8px 0 16px;
    padding: 10px 12px;
    font-size: 12px;
    line-height: 1.6;
    color: var(--am-foreground-secondary);
    background: var(--am-surface-secondary);
    border: 1px solid var(--am-border-subtle);
    border-radius: var(--am-radius-sm);
  }

  &__code {
    margin-top: 16px;
    overflow: hidden;
    background: var(--am-surface-secondary);
    border: 1px solid var(--am-border-subtle);
    border-radius: var(--am-radius-sm);
  }

  &__code-head {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: var(--am-spacing-sm);
    padding: var(--am-spacing-xs) 10px;

    span {
      font-size: var(--am-font-xs);
      font-weight: 600;
      color: var(--am-foreground-secondary);
    }

    :deep(.el-button) {
      height: 22px;
      padding: 0 10px;
      color: var(--am-accent-primary);
      border: 1px solid var(--am-border-primary);
      border-radius: var(--am-radius-sm);
      font-size: var(--am-font-xs);
      font-weight: 500;
    }
  }

  &__code-body {
    margin: 0;
    padding: var(--am-spacing-md);
    font-family: 'Geist Mono', 'SFMono-Regular', Consolas, monospace;
    font-size: var(--am-font-sm);
    line-height: 1.6;
    color: var(--am-foreground-secondary);
    white-space: pre-wrap;
    word-break: break-all;
  }

  &__token-note {
    margin: 0;
    padding: 0 var(--am-spacing-md) var(--am-spacing-md);
    color: var(--am-foreground-muted);
    font-size: var(--am-font-xs);
    line-height: 1.5;
  }

  &__tips {
    display: flex;
    flex-direction: column;
    gap: var(--am-spacing-sm);
    margin: var(--am-spacing-md) 0 0;
    padding: var(--am-spacing-md);
    list-style: none;
    background: var(--am-accent-primary-soft);
    border-radius: var(--am-radius-sm);

    li {
      display: flex;
      align-items: flex-start;
      gap: var(--am-spacing-sm);
      color: var(--am-foreground-secondary);
      font-size: var(--am-font-xs);
      line-height: 1.5;
    }

    :deep(.svg-icon) {
      flex: 0 0 auto;
      margin-top: 1px;
      color: var(--am-accent-primary);
      font-size: 14px;
    }
  }
}
</style>
