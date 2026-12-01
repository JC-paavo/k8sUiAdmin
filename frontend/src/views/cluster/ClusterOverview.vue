<template>
  <div class="cluster-overview-page">
    <div v-if="cluster" class="page-content">
      <div class="page-header">
        <div>
          <h1>{{ cluster.alias || cluster.name }}</h1>
          <p>{{ cluster.server }}</p>
        </div>
        <div class="header-actions">
          <span class="status-badge" :class="cluster.status">
            {{ getStatusText(cluster.status) }}
          </span>
          <el-button size="small" @click="refreshStatus">刷新状态</el-button>
        </div>
      </div>
      
      <el-tabs v-model="activeTab" class="cluster-tabs">
        <el-tab-pane label="基本信息" name="basic">
        <div class="info-section">
          <h3>基本信息</h3>
          <div class="info-grid">
            <div class="info-item">
              <label>集群名称</label>
              <span>{{ cluster.name }}</span>
            </div>
            <div class="info-item">
              <label>集群别名</label>
              <span>{{ cluster.alias || '-' }}</span>
            </div>
            <div class="info-item">
              <label>API Server</label>
              <span>{{ cluster.server }}</span>
            </div>
            <div class="info-item">
              <label>Kubernetes 版本</label>
              <span>{{ cluster.version || '未知' }}</span>
            </div>
            <div class="info-item full">
              <label>描述</label>
              <span>{{ cluster.description || '-' }}</span>
            </div>
          </div>
        </div>

        </el-tab-pane>

        <el-tab-pane label="证书信息" name="certificates">
        <div class="info-section">
          <div class="section-header">
            <h3>证书信息</h3>
            <div class="section-actions">
              <el-button size="small" @click="fetchCertificates" :loading="certLoading">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
            </div>
          </div>
          <el-table
            :data="certificates"
            v-loading="certLoading"
            border
            stripe
            class="cert-table"
            :header-cell-style="{ background: 'var(--bg-secondary)', color: 'var(--text-primary)', textAlign: 'center' }"
          >
            <el-table-column prop="name" label="证书名称" min-width="180" />
            <el-table-column label="到期时间" width="200" align="center">
              <template #default="scope">{{ scope.row.error ? '-' : formatCertTime(scope.row.not_after) }}</template>
            </el-table-column>
            <el-table-column label="剩余天数" width="130" align="center">
              <template #default="scope">{{ scope.row.error ? '-' : formatDaysRemaining(scope.row) }}</template>
            </el-table-column>
            <el-table-column label="状态" width="120" align="center">
              <template #default="scope">
                <el-tooltip :disabled="!scope.row.error" :content="scope.row.error" placement="top">
                  <el-tag size="small" :type="getCertStatusType(scope.row)">
                    {{ getCertStatusText(scope.row) }}
                  </el-tag>
                </el-tooltip>
              </template>
            </el-table-column>
          </el-table>
        </div>

        </el-tab-pane>

        <el-tab-pane label="节点列表" name="nodes">
        <div class="info-section">
          <div class="section-header">
            <h3>节点列表</h3>
            <div class="section-actions">
              <el-button size="small" @click="fetchNodeList" :loading="nodeLoading">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
            </div>
          </div>
          <el-table
            :data="nodeList"
            v-loading="nodeLoading"
            border
            stripe
            class="node-table"
            :header-cell-style="{ background: 'var(--bg-secondary)', color: 'var(--text-primary)', textAlign: 'center' }"
          >
            <el-table-column prop="name" label="节点名称" min-width="200" />
            <el-table-column prop="ip" label="IP" width="160" align="center">
              <template #default="scope">
                <code>{{ scope.row.ip || '-' }}</code>
              </template>
            </el-table-column>
            <el-table-column label="状态" width="120" align="center">
              <template #default="scope">
                <el-tag :type="scope.row.status === 'Ready' ? 'success' : 'danger'" size="small">
                  {{ scope.row.status }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="CPU 使用率" min-width="200">
              <template #default="scope">
                <div class="usage-cell">
                  <el-progress
                    :percentage="Math.round(scope.row.actual_cpu_percent || scope.row.cpu_percent || 0)"
                    :color="getProgressColor(scope.row.actual_cpu_percent || scope.row.cpu_percent || 0)"
                    :stroke-width="8"
                  />
                  <span class="usage-text">{{ (scope.row.actual_cpu_percent || scope.row.cpu_percent || 0).toFixed(1) }}%</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="内存使用率" min-width="200">
              <template #default="scope">
                <div class="usage-cell">
                  <el-progress
                    :percentage="Math.round(scope.row.actual_memory_percent || scope.row.memory_percent || 0)"
                    :color="getProgressColor(scope.row.actual_memory_percent || scope.row.memory_percent || 0)"
                    :stroke-width="8"
                  />
                  <span class="usage-text">{{ (scope.row.actual_memory_percent || scope.row.memory_percent || 0).toFixed(1) }}%</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="CPU" width="160" align="center">
              <template #default="scope">
                <span class="resource-detail">
                  {{ (scope.row.actual_cpu_cores || scope.row.cpu_cores || 0).toFixed(2) }} / {{ (scope.row.cpu_capacity || 0).toFixed(1) }} 核
                </span>
              </template>
            </el-table-column>
            <el-table-column label="内存" width="200" align="center">
              <template #default="scope">
                <span class="resource-detail">
                  {{ (scope.row.actual_memory_mi || scope.row.memory_mi || 0).toFixed(0) }} / {{ (scope.row.memory_capacity_mi || 0).toFixed(0) }} Mi
                </span>
              </template>
            </el-table-column>
            <el-table-column label="kubelet 证书到期" width="180" align="center">
              <template #default="scope">
                <el-tooltip v-if="!scope.row.kubelet_cert_not_after" content="节点不可达或探测失败" placement="top">
                  <span>-</span>
                </el-tooltip>
                <span v-else class="cert-expiry" :class="getCertExpiryClass(scope.row.kubelet_cert_not_after)">
                  {{ formatCertTime(scope.row.kubelet_cert_not_after) }}
                </span>
              </template>
            </el-table-column>
          </el-table>
          <div class="pagination-container" v-if="nodeTotal > 0">
            <el-pagination
              v-model:current-page="nodePage"
              v-model:page-size="nodePageSize"
              :page-sizes="[10, 20, 50, 100]"
              :total="nodeTotal"
              layout="total, sizes, prev, pager, next, jumper"
              class="custom-pagination"
              @size-change="fetchNodeList"
              @current-change="fetchNodeList"
            />
          </div>
        </div>

        </el-tab-pane>

        <el-tab-pane v-if="isAdmin" label="用户权限" name="permissions">
        <div class="info-section">
          <h3>用户权限</h3>
          <div class="permissions-header">
            <span>已授权用户</span>
            <el-button size="small" type="primary" @click="showPermissionModal = true">添加权限</el-button>
          </div>
          <div class="permissions-list">
            <div 
              v-for="permGroup in permissionsByUser" 
              :key="permGroup.userId"
              class="permission-item"
            >
              <div class="perm-info">
                <span class="username">{{ permGroup.username }}</span>
                <!-- 内置权限（resource_type='*'：只读/完全权限） -->
                <span v-if="permGroup.builtin" class="perm-badge" :class="permGroup.builtin.permission">
                  {{ permGroup.builtin.permission === 'write' ? '完全权限' : '只读权限' }}
                </span>
                <!-- 自定义资源级权限 chips（资源类型 · 只读/读写） -->
                <span
                  v-for="custom in permGroup.custom"
                  :key="custom.id"
                  class="custom-perm-chip"
                >
                  {{ RESOURCE_TYPE_MAP[custom.resource_type] || custom.resource_type }} · {{ PERMISSION_LEVEL_LABELS[custom.permission] || custom.permission }}
                  <el-icon class="chip-close" @click="removeCustomPermission(custom)"><Close /></el-icon>
                </span>
              </div>
              <el-button 
                v-if="permGroup.builtin"
                size="small" 
                @click="removePermission(permGroup.userId)" 
                danger
              >移除</el-button>
            </div>
          </div>
          <div v-if="permissions.length === 0" class="empty-permissions">
            <p>暂无授权用户</p>
          </div>
        </div>
        </el-tab-pane>
      </el-tabs>
    </div>
    
    <div v-else class="loading-state">
      <el-loading text="加载中..." />
    </div>
    
    <el-dialog title="添加用户权限" v-model="showPermissionModal" width="480px" @open="onPermDialogOpen">
      <el-form ref="permFormRef" :model="permissionForm" :rules="permissionRules" label-width="80px">
        <el-form-item label="用户" prop="userId">
          <el-select v-model="permissionForm.userId" placeholder="请选择用户" filterable>
            <el-option 
              v-for="user in availableUsers" 
              :key="user.id" 
              :label="user.username" 
              :value="user.id" 
            />
          </el-select>
        </el-form-item>
        <el-form-item label="权限类型" prop="permType">
          <el-radio-group v-model="permissionForm.permType">
            <el-radio value="builtin">内置权限</el-radio>
            <el-radio value="custom">自定义权限</el-radio>
          </el-radio-group>
        </el-form-item>
        <!-- 内置权限：只读 / 完全权限（全资源生效） -->
        <el-form-item v-if="permissionForm.permType === 'builtin'" label="权限" prop="permission">
          <el-select v-model="permissionForm.permission" placeholder="请选择权限">
            <el-option label="只读" value="read" />
            <el-option label="完全权限" value="write" />
          </el-select>
        </el-form-item>
        <!-- 自定义权限：具体资源类型（可多选）+ 只读/读写 -->
        <template v-else>
          <el-form-item label="资源类型" prop="resourceTypes">
            <el-select
              v-model="permissionForm.resourceTypes"
              placeholder="请选择资源类型（可多选）"
              multiple
              collapse-tags
              collapse-tags-tooltip
              filterable
            >
              <el-option 
                v-for="rt in RESOURCE_TYPES" 
                :key="rt.value" 
                :label="rt.label" 
                :value="rt.value" 
              />
            </el-select>
          </el-form-item>
          <el-form-item label="权限" prop="permission">
            <el-select v-model="permissionForm.permission" placeholder="请选择权限">
              <el-option label="只读" value="read" />
              <el-option label="读写" value="write" />
            </el-select>
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="showPermissionModal = false">取消</el-button>
        <el-button type="primary" :loading="permSubmitting" @click="handleAddPermission">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { clusterAPI, userAPI, k8sAPI } from '@/utils/api'
import { RESOURCE_TYPES, RESOURCE_TYPE_MAP, PERMISSION_LEVEL_LABELS } from '@/constants/resourceTypes'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const cluster = ref(null)
const activeTab = ref('basic') // 概览页 Tab：基本信息/证书信息/节点列表/用户权限
const permissions = ref([])
const availableUsers = ref([])
const showPermissionModal = ref(false)
const loading = ref(false)
const permSubmitting = ref(false)
const permFormRef = ref(null)

const nodeList = ref([])
const nodeTotal = ref(0)
const nodePage = ref(1)
const nodePageSize = ref(10)
const nodeLoading = ref(false)

const permissionForm = reactive({
  userId: '',
  permType: 'builtin', // builtin = 内置权限（只读/完全权限）；custom = 自定义资源级权限
  permission: 'read',
  resourceTypes: [] // 自定义权限选中的资源类型（可多选）
})

const permissionRules = {
  userId: [{ required: true, message: '请选择用户', trigger: 'blur' }],
  permission: [{ required: true, message: '请选择权限', trigger: 'blur' }]
}

const isAdmin = computed(() => authStore.user.value?.role === 'admin')

// 权限记录按用户分组：内置权限（resource_type='*'）单条展示 + 自定义资源权限 chips 列表
const permissionsByUser = computed(() => {
  const groups = new Map()
  for (const perm of permissions.value) {
    if (!groups.has(perm.user_id)) {
      groups.set(perm.user_id, {
        userId: perm.user_id,
        username: perm.user?.username || `用户 ${perm.user_id}`,
        builtin: null,
        custom: []
      })
    }
    const group = groups.get(perm.user_id)
    if (perm.resource_type === '*') {
      group.builtin = perm
    } else {
      group.custom.push(perm)
    }
  }
  return Array.from(groups.values())
})

const getStatusText = (status) => {
  const texts = {
    connected: '已连接',
    pending: '待连接',
    error: '连接失败'
  }
  return texts[status] || status
}

const fetchCluster = async () => {
  let clusterId = route.params.id
  
  // 强制类型转换，确保 ID 是有效的数字
  if (clusterId) {
    clusterId = Number(clusterId)
    if (isNaN(clusterId) || clusterId <= 0) {
      console.error('集群ID无效:', route.params.id, '转换后:', clusterId)
      ElMessage.error('集群ID无效')
      return
    }
  }
  
  if (!clusterId) {
    console.error('集群ID为空')
    ElMessage.error('集群ID无效')
    return
  }
  
  loading.value = true
  try {
    const response = await clusterAPI.get(clusterId)
    cluster.value = response.data
  } catch (error) {
    console.error('获取集群信息失败:', error)
    ElMessage.error('获取集群信息失败')
  } finally {
    loading.value = false
  }
}

const fetchNodeList = async () => {
  let clusterId = route.params.id
  if (!clusterId) return
  clusterId = Number(clusterId)
  if (isNaN(clusterId) || clusterId <= 0) return

  nodeLoading.value = true
  try {
    const response = await k8sAPI.listNodes(clusterId, nodePage.value, nodePageSize.value)
    nodeList.value = response.data.items || []
    nodeTotal.value = response.data.total || 0
  } catch (error) {
    console.error('获取节点列表失败:', error)
    ElMessage.error('获取节点列表失败')
  } finally {
    nodeLoading.value = false
  }
}

const getProgressColor = (percent) => {
  if (percent >= 90) return '#f56c6c'
  if (percent >= 70) return '#e6a23c'
  return '#67c23a'
}

// ------------------------- 证书信息 -------------------------

const certificates = ref([])
const certLoading = ref(false)

// 预警阈值：剩余 ≤30 天橙色、过期红色（集群证书与 kubelet 证书统一）
const CERT_WARN_DAYS = 30

const fetchCertificates = async () => {
  let clusterId = route.params.id
  if (!clusterId) return
  clusterId = Number(clusterId)
  if (isNaN(clusterId) || clusterId <= 0) return

  certLoading.value = true
  try {
    const response = await clusterAPI.getCertificates(clusterId)
    certificates.value = response.data.certificates || []
  } catch (error) {
    console.error('获取证书信息失败:', error)
  } finally {
    certLoading.value = false
  }
}

const formatCertTime = (value) => {
  if (!value) return '-'
  return new Date(value).toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

const formatDaysRemaining = (cert) => {
  const days = cert.days_remaining
  if (days < 0) return `已过期 ${-days} 天`
  if (days === 0) return '今天到期'
  return `${days} 天`
}

const getCertStatusType = (cert) => {
  if (cert.error) return 'info'
  if (cert.expired || cert.days_remaining < 0) return 'danger'
  if (cert.days_remaining <= CERT_WARN_DAYS) return 'warning'
  return 'success'
}

const getCertStatusText = (cert) => {
  if (cert.error) return '获取失败'
  if (cert.days_remaining < 0) return '已过期'
  if (cert.days_remaining <= CERT_WARN_DAYS) return '即将过期'
  return '正常'
}

const getCertExpiryClass = (notAfter) => {
  const days = Math.floor((new Date(notAfter).getTime() - Date.now()) / 86400000)
  if (days < 0) return 'cert-expired'
  if (days <= CERT_WARN_DAYS) return 'cert-warning'
  return 'cert-ok'
}

const fetchPermissions = async () => {
  if (!isAdmin.value) return
  
  let clusterId = route.params.id
  if (!clusterId) return
  
  clusterId = Number(clusterId)
  if (isNaN(clusterId) || clusterId <= 0) return
  
  try {
    const response = await clusterAPI.getPermissions(clusterId)
    permissions.value = response.data
  } catch (error) {
    console.error('获取权限列表失败:', error)
  }
}

const fetchUsers = async () => {
  if (!isAdmin.value) return
  
  let clusterId = route.params.id
  if (!clusterId) return
  
  clusterId = Number(clusterId)
  if (isNaN(clusterId) || clusterId <= 0) return
  
  try {
    const response = await userAPI.list(1, 100)
    const adminId = authStore.user.value?.id
    availableUsers.value = response.data.list.filter(u => u.id !== adminId)
  } catch (error) {
    console.error('获取用户列表失败:', error)
  }
}

const handleAddPermission = async () => {
  const valid = await permFormRef.value?.validate().catch(() => false)
  if (!valid) return

  let clusterId = route.params.id
  if (!clusterId) {
    ElMessage.error('集群ID无效')
    return
  }
  
  clusterId = Number(clusterId)
  if (isNaN(clusterId) || clusterId <= 0) {
    ElMessage.error('集群ID无效')
    return
  }
  
  if (!permissionForm.userId) {
    ElMessage.error('请选择用户')
    return
  }
  
  // 自定义权限必须选择资源类型（支持多选）
  if (permissionForm.permType === 'custom' && permissionForm.resourceTypes.length === 0) {
    ElMessage.error('请选择资源类型')
    return
  }
  
  try {
    permSubmitting.value = true
    if (permissionForm.permType === 'builtin') {
      // 内置权限 resource_type 固定传 '*'（全资源生效）
      await clusterAPI.addPermission(clusterId, permissionForm.userId, permissionForm.permission, '*')
      ElMessage.success('权限添加成功')
    } else {
      // 自定义权限：多选资源类型逐条提交（后端按 user+cluster+resource_type 幂等 upsert）
      const failed = []
      for (const resourceType of permissionForm.resourceTypes) {
        try {
          await clusterAPI.addPermission(clusterId, permissionForm.userId, permissionForm.permission, resourceType)
        } catch (error) {
          const label = RESOURCE_TYPE_MAP[resourceType] || resourceType
          failed.push(`${label}（${error.response?.data?.error || '添加失败'}）`)
        }
      }
      if (failed.length > 0) {
        ElMessage.warning(`部分权限添加失败：${failed.join('、')}`)
      } else {
        ElMessage.success(`已添加 ${permissionForm.resourceTypes.length} 项权限`)
      }
    }
    showPermissionModal.value = false
    permissionForm.userId = ''
    permissionForm.permType = 'builtin'
    permissionForm.permission = 'read'
    permissionForm.resourceTypes = []
    await fetchPermissions()
  } catch (error) {
    ElMessage.error(error.response?.data?.error || '添加失败')
  } finally {
    permSubmitting.value = false
  }
}

const onPermDialogOpen = () => {
  fetchUsers()
}

// 移除自定义资源级权限（resource_type 为具体资源类型的记录）
const removeCustomPermission = async (perm) => {
  let clusterId = route.params.id
  if (!clusterId) {
    ElMessage.error('集群ID无效')
    return
  }
  
  clusterId = Number(clusterId)
  if (isNaN(clusterId) || clusterId <= 0) {
    ElMessage.error('集群ID无效')
    return
  }
  
  try {
    await ElMessageBox.confirm(
      `确定要移除该用户的 ${RESOURCE_TYPE_MAP[perm.resource_type] || perm.resource_type} ${PERMISSION_LEVEL_LABELS[perm.permission] || perm.permission} 权限吗？`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await clusterAPI.removePermission(clusterId, perm.user_id, perm.resource_type)
    ElMessage.success('权限已移除')
    await fetchPermissions()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('移除失败')
    }
  }
}

const removePermission = async (userId) => {
  let clusterId = route.params.id
  if (!clusterId) {
    ElMessage.error('集群ID无效')
    return
  }
  
  clusterId = Number(clusterId)
  if (isNaN(clusterId) || clusterId <= 0) {
    ElMessage.error('集群ID无效')
    return
  }
  
  try {
    await ElMessageBox.confirm(
      '确定要移除该用户的权限吗？',
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await clusterAPI.removePermission(clusterId, userId)
    ElMessage.success('权限已移除')
    await fetchPermissions()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('移除失败')
    }
  }
}

const refreshStatus = async () => {
  let clusterId = route.params.id
  
  if (clusterId) {
    clusterId = Number(clusterId)
    if (isNaN(clusterId) || clusterId <= 0) {
      ElMessage.error('集群ID无效')
      return
    }
  }
  
  if (!clusterId) {
    ElMessage.error('集群ID无效')
    return
  }
  
  try {
    await clusterAPI.refreshStatus(clusterId)
    await fetchCluster()
    ElMessage.success('状态已刷新')
  } catch (error) {
    ElMessage.error('刷新失败')
  }
}

// 监听路由参数变化
watch(
  () => route.params.id,
  (newId) => {
    if (newId && newId !== 'undefined' && newId !== '' && !Number.isNaN(Number(newId))) {
      fetchCluster()
      fetchPermissions()
      fetchUsers()
      fetchNodeList()
      fetchCertificates()
    }
  },
  { immediate: true }
)

 onMounted(() => {
  setTimeout(() => {
    const clusterId = route.params.id
    if (clusterId && clusterId !== 'undefined' && clusterId !== '' && !Number.isNaN(Number(clusterId))) {
      fetchCluster()
      fetchPermissions()
      fetchUsers()
      fetchNodeList()
      fetchCertificates()
    }
  }, 200)
})
</script>

<style scoped>
.cluster-overview-page {
  max-width: 1400px;
}

/* 概览页 Tab 容器：卡片化背景 */
.cluster-tabs {
  background: var(--bg-primary, white);
  border-radius: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  padding: 8px 24px 24px;
}

.cluster-tabs .el-tabs__header {
  margin-bottom: 20px;
}

.cluster-tabs .info-section {
  box-shadow: none;
  padding: 0;
  background: transparent;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
}

.page-header h1 {
  font-size: 24px;
  color: #303133;
  margin-bottom: 4px;
}

.page-header p {
  color: #909399;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.status-badge {
  padding: 4px 12px;
  border-radius: 20px;
  font-size: 13px;
  background: #f3f4f6;
  color: #64748b;
}

.status-badge.connected {
  background: #dcfce7;
  color: #16a34a;
}

.status-badge.error {
  background: #fee2e2;
  color: #dc2626;
}

.cluster-info {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.info-section {
  background: var(--bg-primary, white);
  padding: 24px;
  border-radius: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
}

.info-section h3 {
  font-size: 16px;
  color: #303133;
  margin-bottom: 16px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.section-header h3 {
  margin-bottom: 0;
}

.section-actions {
  display: flex;
  gap: 8px;
}

.node-table {
  width: 100%;
}

.usage-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.usage-cell .el-progress {
  flex: 1;
}

.usage-text {
  font-size: 12px;
  color: var(--text-secondary);
  white-space: nowrap;
  min-width: 50px;
  text-align: right;
}

.resource-detail {
  font-size: 12px;
  color: var(--text-secondary);
  font-family: 'Courier New', monospace;
}

.cert-table {
  width: 100%;
}

.cert-expiry {
  font-size: 12px;
  font-family: 'Courier New', monospace;
}

.cert-ok {
  color: var(--text-secondary);
}

.cert-warning {
  color: #e6a23c;
  font-weight: 600;
}

.cert-expired {
  color: #f56c6c;
  font-weight: 600;
}

.pagination-container {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

.custom-pagination {
  --el-pagination-hover-color: var(--primary-color);
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.info-item.full {
  grid-column: span 2;
}

.info-item label {
  font-size: 13px;
  color: #909399;
}

.info-item span {
  font-size: 14px;
  color: #303133;
}

.permissions-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.permissions-header span {
  font-size: 14px;
  color: #64748b;
}

.permissions-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.permission-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background: #f9fafb;
  border-radius: 8px;
}

.perm-info {
  display: flex;
  align-items: center;
  gap: 12px;
}

.username {
  font-size: 14px;
  color: #303133;
}

.perm-badge {
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  background: #e0e7ff;
  color: #6366f1;
}

.perm-badge.write {
  background: #dcfce7;
  color: #16a34a;
}

/* 自定义资源级权限 chip */
.custom-perm-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  background: #fef3c7;
  color: #b45309;
}

.custom-perm-chip .chip-close {
  cursor: pointer;
  font-size: 12px;
  border-radius: 2px;
}

.custom-perm-chip .chip-close:hover {
  color: #f56c6c;
}

.empty-permissions {
  padding: 20px;
  text-align: center;
  color: #909399;
}

.loading-state {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 400px;
}
</style>
