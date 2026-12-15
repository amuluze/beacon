<script setup lang="ts">
import { queryResource } from '@/api/account'
import { useTable } from '@/hooks/useTable.ts'
import type { TableInstance } from 'element-plus'
import { useI18n } from 'vue-i18n'

const tableRef = ref<TableInstance>()
const { tableData, loading, search } = useTable(queryResource, {}, false)

onMounted(async () => {
  await search()
})
const { t } = useI18n()
</script>

<template>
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
                <el-table-column prop="name" label="接口名称" width="180" />
                <el-table-column prop="path" label="URL" width="420">
                    <template #default="scope">
                        <span class="am-api-path">{{ scope.row.path }}</span>
                    </template>
                </el-table-column>
                <el-table-column prop="method" label="请求方式" width="120" sortable>
                    <template #default="scope">
                        <span class="am-api-method">{{ scope.row.method }}</span>
                    </template>
                </el-table-column>
                <el-table-column prop="status" label="状态" width="140" sortable>
                    <template #default="scope">
                        <el-tag v-if="scope.row.status === 1" type="success">
                            {{ t('account.enable') }}
                        </el-tag>
                        <el-tag v-else type="danger">
                            {{ t('account.disable') }}
                        </el-tag>
                    </template>
                </el-table-column>
            </el-table>
        </div>
    </div>
</template>

<style scoped lang="scss">
.am-api-path {
  display: inline-block;
  padding: 2px 8px;
  color: var(--am-foreground-secondary);
  background: var(--am-surface-inset);
  border: 1px solid var(--am-border-primary);
  border-radius: var(--am-radius-sm);
  font-family: var(--am-font-mono);
  font-size: var(--am-font-sm);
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
