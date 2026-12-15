<script setup lang="ts">
import { queryRole } from '@/api/account'
import type { Resource } from '@/interface/account'
import type { TableInstance } from 'element-plus'
import useCommandComponent from '@/hooks/useCommandComponent.ts'
import { useTable } from '@/hooks/useTable.ts'
import CreateRole from '@/views/account/role/components/CreateRole.vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ createTicket?: number }>()

const tableRef = ref<TableInstance>()
const defaultProps = {
  children: 'children',
  label: 'label',
  id: 'id',
}

interface Tree {
  id: string
  label: string
  children?: Tree[]
}

// 按接口路径的资源段分组（与 CreateRole 权限清单同一规则），组头 + 组内接口项。
function resourceGroup(path: string) {
  return path.split('/').filter(Boolean)[2] || 'other'
}

function generateTree(data: Resource[]): Tree[] {
  const groups = new Map<string, Tree[]>()
  data.forEach((item) => {
    const key = resourceGroup(item.path)
    const list = groups.get(key) ?? []
    list.push({ id: item.id, label: item.name })
    groups.set(key, list)
  })
  return [...groups.entries()].map(([name, children]) => ({
    id: `group-${name}`,
    label: name,
    children,
  }))
}

const { tableData, loading, search } = useTable(queryRole, {}, false)

onMounted(async () => {
  await search()
})
const { t } = useI18n()

const createRole = useCommandComponent(CreateRole)

// 工具栏的「新建角色」按钮在设置工作区外层，通过票据触发同一个弹层。
watch(() => props.createTicket, (ticket) => {
  if (ticket)
    createRole({ title: t('account.roleCreateTitle'), update: search })
})
</script>

<template>
    <!-- 表格主体 -->
    <div class="am-container">
        <div class="am-table">
            <el-table
                ref="tableRef"
                v-loading="loading"
                :data="tableData"
                height="100%"
                :header-cell-style="{ height: '44px', fontSize: '11px', fontWeight: '500', color: 'var(--am-foreground-secondary)', background: 'var(--am-surface-secondary)' }"
                border
            >
                <el-table-column prop="name" label="角色名" width="160" align="center" class-name="am-cell-strong" />
                <el-table-column prop="resource_ids" label="权限" width="520" align="center">
                    <template #default="scope">
                        <el-tree :data="generateTree(scope.row.resources)" :props="defaultProps" default-expand-all :expand-on-click-node="false">
                            <template #default="{ data }">
                                <span :class="data.children ? 'am-role-tree__group' : 'am-role-tree__item'">
                                    {{ data.children ? data.label : `· ${data.label}` }}
                                </span>
                            </template>
                        </el-tree>
                    </template>
                </el-table-column>
                <el-table-column prop="status" label="状态" width="140" align="center" sortable>
                    <template #default="scope">
                        <el-tag v-if="scope.row.status === 1" type="success">
                            {{ t('account.enable') }}
                        </el-tag>
                        <el-tag v-else type="danger">
                            {{ t('account.disable') }}
                        </el-tag>
                    </template>
                </el-table-column>
                <el-table-column prop="created_at" label="创建时间" width="200" align="center" sortable />
            </el-table>
        </div>
    </div>
</template>

<style scoped lang="scss">
:deep(.am-cell-strong .cell) {
  color: var(--am-foreground-primary);
  font-weight: 500;
}

.am-role-tree__group {
  color: var(--am-foreground-primary);
  font-size: var(--am-font-xs);
  font-weight: 500;
}

.am-role-tree__item {
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-xs);
}
</style>
