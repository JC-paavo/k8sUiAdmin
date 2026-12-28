<template>
  <div class="audit-logs-page">
    <div class="page-container">
      <!-- 页面头部 -->
      <div class="page-header-hero">
        <div class="header-content">
          <div class="header-title-section">
            <div class="resource-icon">
              <el-icon :size="40"><Tickets /></el-icon>
            </div>
            <div class="title-text">
              <h1>审计记录</h1>
              <div class="subtitle">记录平台内所有更新、删除、创建等变更操作</div>
            </div>
          </div>
          <div class="header-actions">
            <el-button type="primary" @click="handleExport" :loading="exporting" class="export-btn">
              <el-icon><Download /></el-icon>
              导出记录
            </el-button>
          </div>
        </div>
      </div>

      <!-- 筛选工具栏 -->
      <div class="toolbar-section">
        <div class="toolbar-left">
          <el-select v-model="filterClusterId" placeholder="全部集群" clearable class="filter-item" @change="fetchLogs">
            <el-option label="全部集群" value="" />
            <el-option
              v-for="cluster in clusters"
              :key="cluster.id"
              :label="cluster.alias || cluster.name"
              :value="cluster.id"
            />
          </el-select>

          <el-select v-model="filterAction" placeholder="全部动作" clearable class="filter-item" @change="fetchLogs">
            <el-option label="全部动作" value="" />
            <el-option label="创建" value="create" />
            <el-option label="更新" value="update" />
            <el-option label="删除" value="delete" />
          </el-select>

          <el-select v-model="filterResource" placeholder="全部资源类型" clearable filterable class="filter-item" @change="fetchLogs">
            <el-option label="全部资源类型" value="" />
            <el-option
              v-for="rt in resourceTypes"
              :key="rt.value"
              :label="rt.label"
              :value="rt.value"
            />
          </el-select>

          <el-date-picker
            v-model="timeRange"
            type="datetimerange"
            value-format="YYYY-MM-DD HH:mm:ss"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            class="time-range-picker"
            clearable
            @change="fetchLogs"
          />

          <el-input
            v-model="keyword"
            placeholder="搜索用户 / 资源名称..."
            class="keyword-input"
            clearable
            @keyup.enter="fetchLogs"
            @clear="fetchLogs"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>

          <el-button @click="fetchLogs" class="search-btn">
            <el-icon><Search /></el-icon>
            查询
          </el-button>
        </div>
      </div>

      <!-- 审计日志表格 -->
      <div class="table-container">
        <el-table
          :data="logs"
          v-loading="loading"
          border
          stripe
          class="audit-table"
          @selection-change="handleSelectionChange"
          :header-cell-style="{ background: 'var(--bg-secondary)', color: 'var(--text-primary)', textAlign: 'center' }"
        >
          <el-table-column type="selection" width="45" align="center" />
          <el-table-column prop="created_at" label="时间" width="170" align="center">
            <template #default="scope">
              <span class="time-text">{{ scope.row.created_at || '-' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="用户" width="130">
            <template #default="scope">
              <span class="user-text">
                <el-icon class="user-icon"><User /></el-icon>
                {{ scope.row.username || scope.row.user?.username || `用户#${scope.row.user_id}` }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="集群" width="140">
            <template #default="scope">
              <span v-if="scope.row.cluster">{{ scope.row.cluster.alias || scope.row.cluster.name }}</span>
              <span v-else-if="scope.row.cluster_id" class="cluster-fallback">集群#{{ scope.row.cluster_id }}</span>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column label="资源类型" width="150" align="center">
            <template #default="scope">
              <el-tag size="small" effect="plain">{{ formatResource(scope.row.resource) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="动作" width="110" align="center">
            <template #default="scope">
              <el-tag size="small" :type="actionTagType(scope.row.action)">
                {{ actionText(scope.row.action) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="resource_name" label="资源名称" min-width="160">
            <template #default="scope">
              {{ scope.row.resource_name || '-' }}
            </template>
          </el-table-column>
          <el-table-column prop="namespace" label="命名空间" width="130" align="center">
            <template #default="scope">
              {{ scope.row.namespace || '-' }}
            </template>
          </el-table-column>
          <el-table-column label="详情" min-width="180">
            <template #default="scope">
              <el-tooltip
                :disabled="!formatDetails(scope.row.details)"
                :content="formatDetails(scope.row.details)"
                placement="top"
              >
                <span class="details-text">{{ formatDetails(scope.row.details) || '-' }}</span>
              </el-tooltip>
            </template>
          </el-table-column>
        </el-table>

        <!-- 分页 -->
        <div class="pagination-container" v-if="total > 0">
          <el-pagination
            v-model:current-page="page"
            v-model:page-size="pageSize"
            :page-sizes="[20, 50, 100]"
            :total="total"
            layout="total, sizes, prev, pager, next, jumper"
            class="custom-pagination"
            @size-change="fetchLogs"
            @current-change="fetchLogs"
          />
        </div>

        <!-- 空状态 -->
        <div v-if="!loading && total === 0" class="empty-state">
          <el-icon :size="80" color="var(--text-tertiary)"><DocumentDelete /></el-icon>
          <h3>暂无审计记录</h3>
          <p>执行集群资源的创建、更新、删除操作后将自动记录</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Tickets, Download, Search, User, DocumentDelete } from '@element-plus/icons-vue'
import { auditAPI, clusterAPI } from '@/utils/api'

const logs = ref([])
const clusters = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const exporting = ref(false)

// 筛选条件
const filterClusterId = ref('')
const filterAction = ref('')
const filterResource = ref('')
const keyword = ref('')
const timeRange = ref(null) // 时间范围 [start_time, end_time]

// 勾选记录（用于勾选导出）
const selectedRows = ref([])

const handleSelectionChange = (rows) => {
  selectedRows.value = rows
}

// 常见资源类型选项（与审计中间件 resource 字段对应）
const resourceTypes = [
  { value: 'clusters', label: '集群' },
  { value: 'users', label: '用户' },
  { value: 'deployments', label: 'Deployment' },
  { value: 'statefulsets', label: 'StatefulSet' },
  { value: 'daemonsets', label: 'DaemonSet' },
  { value: 'jobs', label: 'Job' },
  { value: 'cronjobs', label: 'CronJob' },
  { value: 'pods', label: 'Pod' },
  { value: 'services', label: 'Service' },
  { value: 'ingresses', label: 'Ingress' },
  { value: 'configmaps', label: 'ConfigMap' },
  { value: 'secrets', label: 'Secret' },
  { value: 'persistentvolumeclaims', label: 'PVC' },
  { value: 'persistentvolumes', label: 'PV' },
  { value: 'storageclasses', label: 'StorageClass' },
  { value: 'serviceaccounts', label: 'ServiceAccount' },
  { value: 'roles', label: 'Role' },
  { value: 'clusterroles', label: 'ClusterRole' },
  { value: 'rolebindings', label: 'RoleBinding' },
  { value: 'clusterrolebindings', label: 'ClusterRoleBinding' },
  { value: 'resourcequotas', label: 'ResourceQuota' },
  { value: 'limitranges', label: 'LimitRange' }
]

// 获取审计日志列表
const fetchLogs = async () => {
  loading.value = true
  try {
    const params = {
      page: page.value,
      pageSize: pageSize.value
    }
    if (filterClusterId.value) params.cluster_id = filterClusterId.value
    if (filterAction.value) params.action = filterAction.value
    if (filterResource.value) params.resource = filterResource.value
    if (keyword.value) params.keyword = keyword.value
    if (timeRange.value && timeRange.value[0]) {
      params.start_time = timeRange.value[0]
      params.end_time = timeRange.value[1]
    }

    const response = await auditAPI.list(params)
    logs.value = response.data.items || []
    total.value = response.data.total || 0
  } catch (error) {
    console.error('获取审计日志失败:', error)
    ElMessage.error('获取审计日志失败')
  } finally {
    loading.value = false
  }
}

// 导出审计记录为 CSV（Blob 下载）
// 导出范围优先级：勾选记录 > 当前筛选条件 > 全部（无任何筛选时需二次确认）
const handleExport = async () => {
  try {
    const params = {}
    let scopeText = ''

    if (selectedRows.value.length > 0) {
      // 勾选记录导出：仅导出选中行（后端按 ids 过滤）
      params.ids = selectedRows.value.map(row => row.id).join(',')
      scopeText = `选中的 ${selectedRows.value.length} 条记录`
    } else {
      if (filterClusterId.value) params.cluster_id = filterClusterId.value
      if (filterAction.value) params.action = filterAction.value
      if (filterResource.value) params.resource = filterResource.value
      if (keyword.value) params.keyword = keyword.value
      if (timeRange.value && timeRange.value[0]) {
        params.start_time = timeRange.value[0]
        params.end_time = timeRange.value[1]
      }

      // 全部导出（无任何筛选条件）需要用户确认
      const hasFilter = params.cluster_id || params.action || params.resource || params.keyword || params.start_time
      if (!hasFilter) {
        await ElMessageBox.confirm(
          `将导出全部审计记录（共 ${total.value} 条），是否继续？`,
          '导出确认',
          { type: 'warning', confirmButtonText: '继续导出', cancelButtonText: '取消' }
        )
        scopeText = '全部记录'
      } else {
        scopeText = '筛选结果'
      }
    }

    exporting.value = true
    const response = await auditAPI.export(params)
    // 生成下载链接并触发下载
    const blob = new Blob([response.data], { type: 'text/csv;charset=utf-8' })
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = response.headers['content-disposition']?.match(/filename="?([^";]+)"?/)?.[1] || 'audit_logs.csv'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
    ElMessage.success(`导出成功（${scopeText}）`)
  } catch (error) {
    // 用户取消确认弹窗不视为错误
    if (error === 'cancel') return
    console.error('导出审计记录失败:', error)
    ElMessage.error('导出失败')
  } finally {
    exporting.value = false
  }
}

// 动作文案与标签颜色
const actionText = (action) => {
  if (!action) return '-'
  if (action.startsWith('create')) return '创建'
  if (action.startsWith('update')) return '更新'
  if (action.startsWith('delete')) return '删除'
  return action
}

const actionTagType = (action) => {
  if (!action) return 'info'
  if (action.startsWith('create')) return 'success'
  if (action.startsWith('update')) return 'warning'
  if (action.startsWith('delete')) return 'danger'
  return 'info'
}

// 资源类型展示（cluster-resource-usage 等聚合端点转为易读文案）
const formatResource = (resource) => {
  if (!resource) return '-'
  const labels = {
    'cluster-resource-usage': '资源使用率',
    'cluster-permissions': '集群权限'
  }
  return labels[resource] || resource
}

// 详情摘要（details 为 JSON 字符串，提取辅助说明）
const formatDetails = (details) => {
  if (!details) return ''
  try {
    const parsed = typeof details === 'string' ? JSON.parse(details) : details
    return parsed.description || parsed.detail || ''
  } catch {
    return details
  }
}

onMounted(async () => {
  fetchLogs()
  // 加载集群列表用于筛选下拉
  try {
    const response = await clusterAPI.list()
    clusters.value = response.data || []
  } catch (error) {
    console.error('获取集群列表失败:', error)
  }
})
</script>

<style scoped>
.audit-logs-page {
  max-width: 1400px;
  margin: 0 auto;
  padding: 32px;
}

.page-container {
  animation: fadeIn 0.5s ease;
}

.page-header-hero {
  background: linear-gradient(135deg, #00b2a9 0%, #008f88 100%);
  border-radius: 16px;
  padding: 32px;
  margin-bottom: 24px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.3);
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-title-section {
  display: flex;
  align-items: center;
  gap: 20px;
}

.resource-icon {
  width: 80px;
  height: 80px;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  backdrop-filter: blur(10px);
}

.title-text h1 {
  color: white;
  font-size: 28px;
  font-weight: 700;
  margin-bottom: 8px;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
}

.subtitle {
  color: rgba(255, 255, 255, 0.9);
  font-size: 14px;
}

.export-btn {
  background: rgba(255, 255, 255, 0.9);
  border: none;
  color: #008f88;
  font-weight: 600;
}

.export-btn:hover {
  background: white;
  transform: translateY(-1px);
}

.toolbar-section {
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 16px;
  padding: 20px;
  margin-bottom: 20px;
}

.toolbar-left {
  display: flex;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
}

.filter-item {
  width: 180px;
}

.keyword-input {
  flex: 1;
  max-width: 320px;
}

.time-range-picker {
  max-width: 360px;
}

.search-btn {
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  color: var(--text-secondary);
}

.table-container {
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 16px;
  overflow: hidden;
  animation: slideUp 0.5s ease;
}

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.time-text {
  font-family: 'Courier New', monospace;
  font-size: 12px;
}

.user-text {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 500;
}

.user-icon {
  color: #00b2a9;
}

.cluster-fallback {
  color: var(--text-tertiary);
  font-size: 12px;
}

.details-text {
  font-size: 12px;
  color: var(--text-secondary);
  display: inline-block;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pagination-container {
  padding: 24px 0;
  display: flex;
  justify-content: center;
}

.empty-state {
  padding: 80px 20px;
  text-align: center;
}

.empty-state .el-icon {
  font-size: 80px;
  color: var(--text-tertiary);
  margin-bottom: 24px;
  opacity: 0.5;
}

.empty-state h3 {
  font-size: 20px;
  color: var(--text-primary);
  margin-bottom: 12px;
}
</style>
