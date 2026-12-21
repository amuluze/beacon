<script setup lang="ts">
import { queryAudit } from '@/api/audit'
import { useBackendLabel } from '@/composables/useBackendLabel'
import type { Audit } from '@/interface/audit'

// 审计页展示一条合并时间线：既包含 Agent 系统记录，也包含登录、用户、
// 网络、镜像与设置变更等操作员记录。后端 type 留空即返回两类记录。
const rows = ref<Audit[]>([])
const loading = shallowRef(false)
const page = shallowRef(1)
const size = shallowRef(10)
const total = shallowRef(0)
const backendLabel = useBackendLabel()

async function loadAudit() {
  loading.value = true
  try {
    const { data } = await queryAudit({
      page: page.value,
      size: size.value,
    })
    rows.value = data.data ?? []
    total.value = data.total
  }
  finally {
    loading.value = false
  }
}

async function handleSizeChange(value: number) {
  size.value = value
  page.value = 1
  await loadAudit()
}

async function handlePageChange(value: number) {
  page.value = value
  await loadAudit()
}

onMounted(loadAudit)
</script>

<template>
    <div class="am-setting-list am-audit-list">
        <div class="am-audit-list__table">
            <el-table
                v-loading="loading"
                :data="rows"
                :header-cell-style="{ height: '44px', fontSize: '13px', fontWeight: '600', color: 'var(--am-foreground-primary)', background: 'var(--am-surface-secondary)' }"
                height="100%"
                border
            >
                <el-table-column prop="id" label="ID" width="120" />
                <el-table-column prop="username" :label="$t('audit.username')" width="180" />
                <el-table-column prop="agent_id" :label="$t('audit.agentID')" width="180" show-overflow-tooltip />
                <el-table-column prop="operate" :label="$t('audit.operate')" min-width="280" show-overflow-tooltip>
                    <template #default="scope">
                        {{ backendLabel(scope.row.operate) }}
                    </template>
                </el-table-column>
                <el-table-column prop="created" :label="$t('audit.operateTime')" width="220" />
            </el-table>
        </div>
        <div class="am-setting-list__pagination">
            <el-pagination
                v-model:current-page="page"
                :page-size="size"
                :page-sizes="[10, 20, 50, 100]"
                :total="total"
                layout="total, sizes, prev, pager, next"
                @size-change="handleSizeChange"
                @current-change="handlePageChange"
            />
        </div>
    </div>
</template>

<style scoped lang="scss">
// 审计列表撑满工作区剩余高度：表格随视口伸缩、分页贴底，避免列表下方留出大片空白。
.am-audit-list {
  flex: 1;
  min-height: 0;
}

.am-audit-list__table {
  flex: 1;
  min-height: 360px;
  overflow: hidden;
}

.am-audit-list__table :deep(.el-table) {
  height: 100%;
}
</style>
