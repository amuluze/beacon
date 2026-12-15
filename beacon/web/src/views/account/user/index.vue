<script setup lang="ts">
import { queryUser } from '@/api/account'
import type { User } from '@/interface/account'
import type { TableInstance } from 'element-plus'

import useCommandComponent from '@/hooks/useCommandComponent.ts'
import AddUser from '@/views/account/user/components/AddUser.vue'
import DeleteUser from '@/views/account/user/components/DeleteUser.vue'
import EditUser from '@/views/account/user/components/EditUser.vue'

import { useTable } from '@/hooks/useTable.ts'

const props = defineProps<{ createTicket?: number }>()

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
    <div class="am-container">
        <div class="am-table">
            <el-table
                ref="tableRef"
                v-loading="loading"
                :data="tableData as User[]"
                :header-cell-style="{ height: '44px', fontSize: '11px', fontWeight: '500', color: 'var(--am-foreground-secondary)', background: 'var(--am-surface-secondary)' }"
                height="100%"
                border
                @selection-change="handleSelectionChange"
            >
                <el-table-column type="selection" :selectable="selectable" width="50" />
                <el-table-column prop="username" label="用户名" width="160" align="center" class-name="am-cell-strong" />
                <el-table-column prop="role" label="角色" width="260" align="center">
                    <template #default="scope">
                        <el-tag v-for="(item, index) in scope.row.roles" :key="index">
                            {{ item.name }}
                        </el-tag>
                    </template>
                </el-table-column>
                <el-table-column prop="status" label="状态" width="120" align="center" sortable>
                    <template #default="scope">
                        <el-tag v-if="scope.row.status === 1" type="success">
                            正常
                        </el-tag>
                        <el-tag v-else type="danger">
                            禁用
                        </el-tag>
                    </template>
                </el-table-column>
                <el-table-column prop="created_at" label="创建时间" width="200" align="center" sortable />
                <el-table-column label="操作" width="220" fixed="right" align="center">
                    <template #default="scope">
                        <el-button type="primary" size="small" text :disabled="enableEdit(scope.row as any)" @click="editUser({ title: 'account.editAccount', entity: scope.row as any, update: search })">
                            <svg-icon icon-class="edit" />
                            编辑
                        </el-button>
                        <el-button type="danger" size="small" text :disabled="enableEdit(scope.row as any)" @click="deleteUser({ title: 'account.deleteAccount', ids: [(scope.row as any).id], update: search })">
                            <svg-icon icon-class="delete" />
                            删除
                        </el-button>
                    </template>
                </el-table-column>
            </el-table>
        </div>
        <div class="am-pagination">
            <el-pagination
                v-model:current-page="pageable.page"
                :page-size="pageable.size"
                layout="total, sizes, prev, pager, next, jumper"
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
</style>
