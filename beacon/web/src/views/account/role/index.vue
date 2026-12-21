<script setup lang="ts">
import { queryRole } from '@/api/account'
import type { Resource, Role } from '@/interface/account'
import type { TableInstance } from 'element-plus'
import useCommandComponent from '@/hooks/useCommandComponent.ts'
import { useTable } from '@/hooks/useTable.ts'
import CreateRole from '@/views/account/role/components/CreateRole.vue'
import { useI18n } from 'vue-i18n'
import { useBackendLabel } from '@/composables/useBackendLabel'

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

// 权限树按需挂到行数据上，模板里不再重复分组；默认折叠，展开状态按角色独立维护。
const roleRows = computed(() => (tableData.value as Role[]).map((row) => {
  const resources = row.resources ?? []
  const permissionTree = generateTree(resources)
  return {
    ...row,
    permissionTree,
    permissionCount: resources.length,
    groupCount: permissionTree.length,
  }
}))

const expandedRoleIds = ref<Set<string>>(new Set())

function isRoleExpanded(id: string) {
  return expandedRoleIds.value.has(id)
}

function toggleRolePermissions(id: string) {
  const next = new Set(expandedRoleIds.value)
  if (next.has(id))
    next.delete(id)
  else
    next.add(id)
  expandedRoleIds.value = next
}

onMounted(async () => {
  await search()
})
const { t } = useI18n()
const backendLabel = useBackendLabel()

const createRole = useCommandComponent(CreateRole)

// 工具栏的「新建角色」按钮在设置工作区外层，通过票据触发同一个弹层。
watch(() => props.createTicket, (ticket) => {
  if (ticket)
    createRole({ title: t('account.roleCreateTitle'), update: search })
})
</script>

<template>
    <!-- 表格主体 -->
    <div class="am-setting-list">
        <el-table
            ref="tableRef"
            v-loading="loading"
            :data="roleRows"
            max-height="360px"
            :header-cell-style="{ height: '44px', fontSize: '13px', fontWeight: '600', color: 'var(--am-foreground-primary)', background: 'var(--am-surface-secondary)' }"
            border
        >
            <el-table-column prop="name" :label="t('account.roleName')" width="160" class-name="am-cell-strong">
                <template #default="scope">
                    {{ backendLabel(scope.row.name) }}
                </template>
            </el-table-column>
            <el-table-column prop="resource_ids" :label="t('account.permission')" min-width="520">
                <template #default="scope">
                    <div class="am-role-permission">
                        <div class="am-role-permission__bar">
                            <span class="am-role-permission__summary">
                                {{ scope.row.permissionCount
                                    ? t('account.rolePermissionSummary', { groups: scope.row.groupCount, total: scope.row.permissionCount })
                                    : t('account.rolePermissionNone') }}
                            </span>
                            <button
                                v-if="scope.row.permissionCount"
                                type="button"
                                class="am-role-permission__toggle"
                                :aria-expanded="isRoleExpanded(scope.row.id)"
                                @click="toggleRolePermissions(scope.row.id)"
                            >
                                <span
                                    class="am-role-permission__chevron"
                                    :class="{ 'am-role-permission__chevron--expanded': isRoleExpanded(scope.row.id) }"
                                />
                                {{ isRoleExpanded(scope.row.id) ? t('account.rolePermissionCollapse') : t('account.rolePermissionExpand') }}
                            </button>
                        </div>
                        <el-tree
                            v-if="isRoleExpanded(scope.row.id) && scope.row.permissionCount"
                            class="am-role-tree"
                            :data="scope.row.permissionTree"
                            :props="defaultProps"
                            default-expand-all
                            :expand-on-click-node="false"
                        >
                            <template #default="{ data }">
                                <span :class="data.children ? 'am-role-tree__group' : 'am-role-tree__item'">
                                    {{ data.children ? backendLabel(data.label) : `· ${backendLabel(data.label)}` }}
                                </span>
                            </template>
                        </el-tree>
                    </div>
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
            <el-table-column prop="created_at" :label="t('account.createTime')" width="200" sortable class-name="am-cell-mono" />
        </el-table>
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

:deep(.el-table td.el-table__cell) {
  vertical-align: top;
}

.am-role-permission {
  display: flex;
  flex-direction: column;
  gap: var(--am-spacing-xs);
  padding: 2px 0;
}

.am-role-permission__bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--am-spacing-sm);
  min-height: 24px;
}

.am-role-permission__summary {
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-xs);
  line-height: 24px;
}

.am-role-permission__toggle {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
  gap: 5px;
  padding: 2px 6px;
  color: var(--am-accent-primary);
  background: transparent;
  border: 0;
  border-radius: var(--am-radius-xs);
  font-size: var(--am-font-xs);
  font-weight: 500;
  line-height: 20px;
  cursor: pointer;

  &:hover {
    color: var(--am-accent-primary-hover);
    background: var(--am-accent-primary-soft);
  }

  &:focus-visible {
    outline: 2px solid var(--am-accent-primary);
    outline-offset: 1px;
  }
}

.am-role-permission__chevron {
  width: 6px;
  height: 6px;
  border-right: 1.5px solid currentColor;
  border-bottom: 1.5px solid currentColor;
  transform: rotate(45deg) translateY(-1px);
  transition: transform 0.15s ease;

  &--expanded {
    transform: rotate(-135deg) translateY(-1px);
  }
}

.am-role-tree {
  padding: 4px 0 2px;
  border-top: 1px solid var(--am-border-subtle);
}

:deep(.am-role-tree .el-tree-node__content) {
  height: 24px;
}

.am-role-tree__group {
  color: var(--am-foreground-primary);
  font-size: var(--am-font-xs);
  font-weight: 500;
  line-height: 24px;
}

.am-role-tree__item {
  color: var(--am-foreground-secondary);
  font-size: var(--am-font-xs);
  line-height: 24px;
}
</style>
