<script setup lang="ts">
import { queryResource, updateResourceStatus } from '@/api/account'
import { success } from '@/components/Message/message.ts'
import { useTable } from '@/hooks/useTable.ts'
import type { Resource } from '@/interface/account'
import type { TableInstance } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useBackendLabel } from '@/composables/useBackendLabel'

const tableRef = ref<TableInstance>()
const { tableData, loading, search } = useTable(queryResource, {}, false)
const { t } = useI18n()
const backendLabel = useBackendLabel()
const updatingId = ref('')

async function toggleStatus(resource: Resource) {
  if (updatingId.value)
    return
  const nextStatus = resource.status === 1 ? 2 : 1
  updatingId.value = resource.id
  try {
    await updateResourceStatus({ id: resource.id, status: nextStatus })
    success(t(nextStatus === 1 ? 'account.resourceEnableSuccess' : 'account.resourceDisableSuccess'))
    await search()
  }
  catch {
    // 失败提示由全局响应拦截器统一给出，保留当前行状态等待重试。
  }
  finally {
    updatingId.value = ''
  }
}

onMounted(async () => {
  await search()
})
</script>

<template>
    <div class="am-setting-list am-api-list">
        <el-table
            ref="tableRef"
            v-loading="loading"
            :data="tableData"
            height="100%"
            :header-cell-style="{ height: '44px', fontSize: '13px', fontWeight: '600', color: 'var(--am-foreground-primary)', background: 'var(--am-surface-secondary)' }"
            border
        >
            <el-table-column prop="name" :label="t('account.interfaceName')" width="180" show-overflow-tooltip>
                <template #default="scope">
                    {{ backendLabel(scope.row.name) }}
                </template>
            </el-table-column>
            <el-table-column prop="path" label="URL" min-width="420" show-overflow-tooltip>
                <template #default="scope">
                    <span class="am-api-path">{{ scope.row.path }}</span>
                </template>
            </el-table-column>
            <el-table-column prop="method" :label="t('account.method')" width="140" sortable>
                <template #default="scope">
                    <span class="am-api-method">{{ scope.row.method }}</span>
                </template>
            </el-table-column>
            <el-table-column prop="status" :label="t('account.status')" width="140" sortable>
                <template #default="scope">
                    <el-tag v-if="scope.row.status === 1" type="success">
                        {{ t('account.enable') }}
                    </el-tag>
                    <el-tag v-else type="danger">
                        {{ t('account.disable') }}
                    </el-tag>
                </template>
            </el-table-column>
            <el-table-column :label="t('account.operate')" width="140" fixed="right">
                <template #default="scope">
                    <el-button
                        size="small"
                        text
                        :type="scope.row.status === 1 ? 'danger' : 'primary'"
                        :loading="updatingId === scope.row.id"
                        :disabled="!!updatingId && updatingId !== scope.row.id"
                        @click="toggleStatus(scope.row as Resource)"
                    >
                        <svg-icon v-if="updatingId !== scope.row.id" :icon-class="scope.row.status === 1 ? 'lock' : 'done'" />
                        {{ scope.row.status === 1 ? t('account.disable') : t('account.enable') }}
                    </el-button>
                </template>
            </el-table-column>
        </el-table>
    </div>
</template>

<style scoped lang="scss">
// 接口管理不设分页：表格按内容区剩余高度撑满，避免列表下方留出大片空白。
.am-api-list {
  flex: 1;
  min-height: 360px;
}

.am-api-path {
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  padding: 2px 8px;
  color: var(--am-foreground-secondary);
  background: var(--am-surface-inset);
  border: 1px solid var(--am-border-primary);
  border-radius: var(--am-radius-sm);
  font-family: var(--am-font-mono), 'SFMono-Regular', Consolas, monospace;
  font-size: var(--am-font-sm);
  text-overflow: ellipsis;
  vertical-align: middle;
  white-space: nowrap;
}

.am-api-method {
  display: inline-block;
  padding: 6px 12px;
  color: var(--am-accent-primary);
  background: var(--am-accent-primary-soft);
  border-radius: var(--am-radius-xs);
  font-size: var(--am-font-xs);
  font-weight: 600;
  line-height: 1;
}
</style>
