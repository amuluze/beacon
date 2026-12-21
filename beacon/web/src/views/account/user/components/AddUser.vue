<script setup lang="ts">
import { createUser, queryRole } from '@/api/account'
import DialogHeader from '@/components/DialogHeader/index.vue'
import type { FormInstance, FormRules } from 'element-plus'
import type { Role } from '@/interface/account.ts'
import { useI18n } from 'vue-i18n'
import { useBackendLabel } from '@/composables/useBackendLabel'
import IconUser from '~icons/lucide/user'

const props = defineProps<{
  visible: boolean
  title?: string
  update?: () => void
}>()

const emits = defineEmits<{
  (e: 'update:visible', visible: boolean): void
  (e: 'close'): void
}>()

const drawerVisible = computed<boolean>({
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

// 用户创建
const roleData = ref<Role[]>([])
async function roleQuery() {
  const { data } = await queryRole()
  roleData.value = data.data
}
onMounted(() => {
  roleQuery()
})

const userCreateRef = ref<FormInstance>()
interface RuleForm {
  username: string
  password: string
  remark: string
  role_ids: string[]
  status: string
}

const userCreateMode = ref<RuleForm>({
  username: '',
  password: '',
  remark: '',
  role_ids: [],
  status: '1',
})

const { t } = useI18n()
const backendLabel = useBackendLabel()

const rules = reactive<FormRules<RuleForm>>({
  username: [
    { required: true, message: t('account.inputUserName'), trigger: 'blur' },
    { pattern: /^[a-z0-9]+$/i, message: t('account.usernameAlphanum'), trigger: 'blur' },
  ],
  password: [{ required: true, message: t('account.inputPassword'), trigger: 'blur' }],
  role_ids: [{ required: true, message: t('account.roleRequired'), trigger: 'blur' }],
})

const userCreateLoading = ref(false)
async function confirmUserCreate(formEl: FormInstance | undefined) {
  if (!formEl)
    return
  await formEl.validate((valid) => {
    if (valid) {
      userCreateLoading.value = true
      const params = {
        username: userCreateMode.value.username,
        password: userCreateMode.value.password,
        remark: userCreateMode.value.remark,
        role_ids: userCreateMode.value.role_ids,
        status: Number(userCreateMode.value.status),
      }
      createUser(params).finally(() => {
        userCreateLoading.value = false
        drawerVisible.value = false
        props.update && props.update()
      })
    }
  })
}
</script>

<template>
    <el-drawer v-model="drawerVisible" class="am-user-drawer" :title="t('account.createUser')" size="720px">
        <template #header>
            <DialogHeader :title="t('account.createUser')" :icon="IconUser" />
        </template>
        <p class="am-user-drawer__desc">
            {{ t('account.userCreateDesc') }}
        </p>
        <el-form ref="userCreateRef" :model="userCreateMode" :rules="rules" label-position="top">
            <el-form-item :label="t('account.userName')" prop="username">
                <el-input v-model="userCreateMode.username" :placeholder="t('account.inputUserName')" />
            </el-form-item>
            <el-form-item :label="t('account.password')" prop="password">
                <el-input v-model="userCreateMode.password" :placeholder="t('account.inputPassword')" />
            </el-form-item>
            <el-form-item :label="t('account.roleName')" prop="role_ids">
                <el-select v-model="userCreateMode.role_ids" multiple :placeholder="t('account.selectRole')">
                    <el-option
                        v-for="item in roleData"
                        :key="item.id"
                        :label="backendLabel(item.name)"
                        :value="item.id"
                    />
                </el-select>
            </el-form-item>
            <el-form-item :label="t('account.remark')" prop="remark">
                <el-input v-model="userCreateMode.remark" :placeholder="t('account.inputRemark')" />
            </el-form-item>
            <el-form-item :label="t('account.status')" prop="status">
                <el-select v-model="userCreateMode.status" class="am-user-drawer__status">
                    <el-option :label="t('account.enable')" value="1" />
                    <el-option :label="t('account.disable')" value="2" />
                </el-select>
            </el-form-item>
        </el-form>

        <template #footer>
            <span>
                <el-button @click="drawerVisible = false">{{ t('account.cancel') }}</el-button>
                <el-button type="primary" @click="confirmUserCreate(userCreateRef)"> {{ t('account.confirm') }}</el-button>
            </span>
        </template>
    </el-drawer>
</template>

<style scoped lang="scss">
.am-user-drawer__desc {
  margin: 0 0 var(--am-spacing-md);
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-sm);
  line-height: 1.55;
}

.am-user-drawer__status {
  width: 100%;
}
</style>
