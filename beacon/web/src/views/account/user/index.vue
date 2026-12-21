<script setup lang="ts">
import { queryUser } from '@/api/account'
import type { User } from '@/interface/account'
import type { TableInstance } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { useBackendLabel } from '@/composables/useBackendLabel'

import useCommandComponent from '@/hooks/useCommandComponent.ts'
import AddUser from '@/views/account/user/components/AddUser.vue'
import DeleteUser from '@/views/account/user/components/DeleteUser.vue'
import EditUser from '@/views/account/user/components/EditUser.vue'

import { useTable } from '@/hooks/useTable.ts'

const props = defineProps<{ createTicket?: number }>()

const { t } = useI18n()
const backendLabel = useBackendLabel()
const tableRef = ref<TableInstance>()
const tableSelection = ref<User[]>([])

const selectable = (row: User) => !['1', '2'].includes(row.id)

function handleSelectionChange(val: User[]) {
  tableSelection.value = val
}

const { tableData, pageable, loading, search, handleCurrentChange, handleSizeChange } = useTable(queryUser)

onMounted(async () => {
  await search()
})

// 用户禁止操作
function enableEdit(user: any) {
  return user.username === 'admin'
}

const addUser = useCommandComponent(AddUser)
const deleteUser = useCommandComponent(DeleteUser)
const editUser = useCommandComponent(EditUser)

function openCreate() {
  addUser({ title: 'account.newAccount', update: search })
}

// 工具栏的新建按钮在设置工作区外层，通过票据触发同一弹层。
watch(() => props.createTicket, (ticket) => {
  if (ticket)
    openCreate()
})
</script>

<template>
    <div class="am-setting-list">
        <el-table
            ref="tableRef"
            v-loading="loading"
            :data="tableData as User[]"
            :header-cell-style="{ height: '44px', fontSize: '13px', fontWeight: '600', color: 'var(--am-foreground-primary)', background: 'var(--am-surface-secondary)' }"
            max-height="360px"
            border
            @selection-change="handleSelectionChange"
        >
            <el-table-column type="selection" :selectable="selectable" width="44" />
            <el-table-column prop="username" :label="t('account.userName')" width="160" class-name="am-cell-strong" />
            <el-table-column prop="role" :label="t('account.role')" min-width="260">
                <template #default="scope">
                    <div v-if="scope.row.roles?.length" class="am-user-roles">
                        <el-tag v-for="(item, index) in scope.row.roles" :key="index">
                            {{ backendLabel(item.name) }}
                        </el-tag>
                    </div>
                    <span v-else class="am-cell-muted">—</span>
                </template>
            </el-table-column>
            <el-table-column prop="status" :label="t('account.status')" width="120" sortable>
                <template #default="scope">
                    <el-tag v-if="scope.row.status === 1" type="success">
                        {{ t('account.statusEnabled') }}
                    </el-tag>
                    <el-tag v-else type="danger">
                        {{ t('account.statusDisabled') }}
                    </el-tag>
                </template>
            </el-table-column>
            <el-table-column prop="created_at" :label="t('account.createTime')" width="200" sortable class-name="am-cell-mono" />
            <el-table-column :label="t('account.operate')" width="220" fixed="right">
                <template #default="scope">
                    <el-button type="primary" size="small" text :disabled="enableEdit(scope.row as any)" @click="editUser({ title: 'account.editAccount', entity: scope.row as any, update: search })">
                        <svg-icon icon-class="edit" />
                        {{ t('account.edit') }}
                    </el-button>
                    <el-button type="danger" size="small" text :disabled="enableEdit(scope.row as any)" @click="deleteUser({ title: 'account.deleteAccount', ids: [(scope.row as any).id], update: search })">
                        <svg-icon icon-class="delete" />
                        {{ t('account.delete') }}
                    </el-button>
                </template>
            </el-table-column>
        </el-table>
        <div class="am-setting-list__pagination">
            <el-pagination
                v-model:current-page="pageable.page"
                :page-size="pageable.size"
                layout="total, sizes, prev, pager, next"
                :page-sizes="pageable.options"
                :total="pageable.total"
                @size-change="handleSizeChange"
                @current-change="handleCurrentChange"
            />
        </div>
    </div>
</template>

<style scoped lang="scss">
:deep(.am-cell-strong .cell) {
  color: var(--am-foreground-primary);
  font-weight: 500;
}

:deep(.am-cell-mono .cell) {
  font-family: var(--am-font-mono), 'SFMono-Regular', Consolas, monospace;
  font-variant-numeric: tabular-nums;
}

.am-cell-muted {
  color: var(--am-foreground-muted);
}

.am-user-roles {
  display: flex;
  flex-wrap: wrap;
  gap: var(--am-spacing-xs);
}
</style>
