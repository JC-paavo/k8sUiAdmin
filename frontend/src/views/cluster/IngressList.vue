<template>
  <div class="resource-list-page">
    <div v-if="!hasReadPermission" class="no-permission">
      <el-icon name="Lock" size="64" color="#909399" />
      <p>您没有权限访问该集群</p>
    </div>
    
    <div v-else class="page-container">
      <div class="page-header-hero">
        <div class="header-content">
          <div class="header-title-section">
            <el-button @click="goBack" class="back-btn">
              <el-icon><ArrowLeft /></el-icon>
              <span>返回</span>
            </el-button>
            <div class="resource-icon">
              <IconIngress :size="48" />
            </div>
            <div class="title-text">
              <h1>Ingress 资源管理</h1>
              <div class="cluster-info">
                <el-icon><Location /></el-icon>
                <span>{{ clusterName || '加载中...' }}</span>
                <el-tag size="small" :type="cluster?.status === 'connected' ? 'success' : 'warning'">
                  {{ cluster?.status === 'connected' ? '已连接' : '连接中' }}
                </el-tag>
                <el-tag size="small" :type="isLegacyIngress ? 'warning' : 'success'">
                  {{ ingressApiVersion }}
                </el-tag>
              </div>
            </div>
          </div>
          <div class="header-stats">
            <div class="stat-card">
              <div class="stat-value">{{ resources.length }}</div>
              <div class="stat-label">Ingress 总数</div>
            </div>
          </div>
        </div>
      </div>
      
      <div class="toolbar-section">
        <div class="toolbar-left">
          <el-select 
            v-model="selectedNamespace" 
            placeholder="选择或输入命名空间"
            class="namespace-select"
            filterable
            allow-create
            default-first-option
            clearable
            @change="handleNamespaceChange"
          >
            <el-option label="所有命名空间" value="" />
            <el-option 
              v-for="ns in namespaces" 
              :key="ns.name || ns.metadata?.name" 
              :label="ns.name || ns.metadata?.name" 
              :value="ns.name || ns.metadata?.name" 
            />
          </el-select>
          
          <el-input
            v-model="searchQuery"
            placeholder="搜索 Ingress 名称..."
            class="search-input"
            clearable
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </div>
        
        <div class="toolbar-right">
          <el-button 
            type="primary" 
            @click="showCreateModal = true" 
            v-if="hasWritePermission"
            class="create-btn"
          >
            <el-icon><Plus /></el-icon>
            创建 Ingress
          </el-button>
          <el-button @click="handleRefresh" class="refresh-btn">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </div>
      
      <div class="resource-table-container">
        <el-table 
          :data="paginatedResources" 
          border 
          stripe
          class="resource-table"
          :header-cell-style="{ background: 'var(--bg-secondary)', color: 'var(--text-primary)', textAlign: 'center' }"
        >
          <el-table-column prop="metadata.name" label="名称" min-width="200">
            <template #default="scope">
              <span class="clickable-name" @click="viewResource(scope.row)">
                <el-icon class="resource-icon-small"><Globe /></el-icon>
                {{ scope.row.metadata.name }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="metadata.namespace" label="命名空间" width="150" />
          <el-table-column label="主机" min-width="250">
            <template #default="scope">{{ formatHosts(scope.row.spec.rules) }}</template>
          </el-table-column>
          <el-table-column prop="metadata.creationTimestamp" label="创建时间" width="180">
            <template #default="scope">
              {{ formatTime(scope.row.metadata.creationTimestamp) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right" :cell-style="{ textAlign: 'center' }">
            <template #default="scope">
              <div class="action-buttons">
                <el-button size="small" @click="handleEdit(scope.row)" v-if="hasWritePermission" class="action-btn edit-btn">
                  <el-icon><Edit /></el-icon>
                  编辑
                </el-button>
                <el-button size="small" danger @click="handleDelete(scope.row)" v-if="hasWritePermission" class="action-btn delete-btn">
                  <el-icon><Delete /></el-icon>
                  删除
                </el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
        
        <div class="pagination-container" v-if="filteredResources.length > 0">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="filteredResources.length"
            layout="total, sizes, prev, pager, next, jumper"
            class="custom-pagination"
          />
        </div>
        
        <div v-if="filteredResources.length === 0" class="empty-state">
          <el-icon :size="80" color="var(--text-tertiary)"><DocumentDelete /></el-icon>
          <h3>暂无 Ingress</h3>
          <p v-if="searchQuery">未找到匹配 "{{ searchQuery }}" 的 Ingress</p>
          <p v-else>该命名空间下暂无 Ingress 资源</p>
          <el-button 
            type="primary" 
            @click="showCreateModal = true" 
            v-if="hasWritePermission && !searchQuery"
          >
            创建第一个 Ingress
          </el-button>
        </div>
      </div>
    </div>
    
    <el-dialog title="创建 Ingress (YAML)" v-model="showCreateModal" width="900px" :close-on-click-modal="false">
      <div class="yaml-editor-container">
        <el-input
          v-model="createYaml"
          type="textarea"
          :rows="25"
          :placeholder="createPlaceholder"
          class="yaml-editor"
        />
      </div>
      <template #footer>
        <el-button @click="showCreateModal = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="loadingYaml">创建</el-button>
      </template>
    </el-dialog>
    
    <el-dialog title="编辑 Ingress (YAML)" v-model="showEditModal" width="900px" :close-on-click-modal="false">
      <div class="yaml-editor-container">
        <el-input
          v-model="editYaml"
          type="textarea"
          :rows="25"
          class="yaml-editor"
          placeholder="请输入 YAML 内容"
        />
      </div>
      <template #footer>
        <el-button @click="showEditModal = false">取消</el-button>
        <el-button type="primary" @click="handleUpdate" :loading="updatingYaml">保存</el-button>
      </template>
    </el-dialog>
    

  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import IconIngress from '@/assets/icons/IconIngress.vue'
import { k8sAPI, authAPI, clusterAPI } from '@/utils/api'
import { checkResourcePermission } from '@/utils/permissions'
import jsYaml from 'js-yaml'

const route = useRoute()
const router = useRouter()

const resources = ref([])
const namespaces = ref([])
const selectedNamespace = ref('default')
const showCreateModal = ref(false)
const showEditModal = ref(false)
const currentResource = ref(null)
const searchQuery = ref('')
const currentPage = ref(1)
const pageSize = ref(20)
const cluster = ref(null)
const createYaml = ref('')
const editYaml = ref('')
const loadingYaml = ref(false)
const updatingYaml = ref(false)

const clusterId = computed(() => route.params.id)
const clusterName = ref('')

const hasReadPermission = ref(false)
const hasWritePermission = ref(false)

// Ingress API 版本兼容：K8s < 1.19 使用 extensions/v1beta1（与后端 ParseIngressAPIVersion 规则一致）
const isLegacyIngress = computed(() => {
  const version = cluster.value?.version || ''
  const match = version.match(/^v?(\d+)\.(\d+)/)
  if (!match) return false
  return parseInt(match[2]) < 19
})

const ingressApiVersion = computed(() => (isLegacyIngress.value ? 'extensions/v1beta1' : 'networking.k8s.io/v1'))

const v1YamlTemplate = `apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: my-ingress
  namespace: default
spec:
  rules:
  - host: myapp.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: my-service
            port:
              number: 80`

const legacyYamlTemplate = `apiVersion: extensions/v1beta1
kind: Ingress
metadata:
  name: my-ingress
  namespace: default
spec:
  rules:
  - host: myapp.example.com
    http:
      paths:
      - path: /
        backend:
          serviceName: my-service
          servicePort: 80`

const createPlaceholder = computed(() => (isLegacyIngress.value ? legacyYamlTemplate : v1YamlTemplate))

// 打开创建弹窗时按集群版本预填对应风格的 YAML 模板
watch(showCreateModal, (open) => {
  if (open && !createYaml.value.trim()) {
    createYaml.value = isLegacyIngress.value ? legacyYamlTemplate : v1YamlTemplate
  }
})

const filteredResources = computed(() => {
  if (!searchQuery.value) {
    return resources.value
  }
  const query = searchQuery.value.toLowerCase()
  return resources.value.filter(resource => 
    resource.metadata?.name?.toLowerCase().includes(query)
  )
})

const paginatedResources = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return filteredResources.value.slice(start, end)
})

const checkPermissions = async () => {
  let id = clusterId.value
  if (!id) return
  
  id = Number(id)
  if (isNaN(id) || id <= 0) return
  
  // 合并内置权限与自定义资源级权限（自定义 write 包含 read）
  const { hasRead, hasWrite } = await checkResourcePermission(id, 'ingresses')
  hasReadPermission.value = hasRead
  hasWritePermission.value = hasWrite
}

const formatHosts = (rules) => {
  if (!rules) return '-'
  return rules.map(r => r.host).join(', ')
}

const formatTime = (timestamp) => {
  if (!timestamp) return '-'
  const date = new Date(timestamp)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

const goBack = () => {
  router.push(`/clusters/${clusterId.value}`)
}

const viewResource = (resource) => {
  const id = clusterId.value
  if (!id) {
    ElMessage.error('集群ID无效')
    return
  }
  const namespace = resource.metadata.namespace
  const name = resource.metadata.name
  router.push(`/clusters/${id}/ingresses/${namespace}/${name}`)
}

const handleEdit = async (resource) => {
  currentResource.value = resource
  try {
    const id = clusterId.value
    const response = await k8sAPI.getIngress(id, resource.metadata.namespace, resource.metadata.name)
    try {
      editYaml.value = jsYaml.dump(response.data)
    } catch {
      editYaml.value = JSON.stringify(response.data, null, 2)
    }
    showEditModal.value = true
  } catch (error) {
    ElMessage.error('获取资源信息失败')
  }
}

const handleUpdate = async () => {
  if (!editYaml.value.trim()) {
    ElMessage.error('请输入 YAML 内容')
    return
  }
  
  updatingYaml.value = true
  try {
    const updatedResource = jsYaml.load(editYaml.value)
    const id = clusterId.value
    await k8sAPI.updateIngress(id, currentResource.value.metadata.namespace, currentResource.value.metadata.name, updatedResource)
    showEditModal.value = false
    await fetchResources()
    ElMessage.success('更新成功')
  } catch (error) {
    ElMessage.error(error.response?.data?.error || error.message || '更新失败')
  } finally {
    updatingYaml.value = false
  }
}



const handleDelete = async (resource) => {
  const id = clusterId.value
  if (!id) {
    ElMessage.error('集群ID无效')
    return
  }
  
  try {
    await ElMessageBox.confirm(
      `确定要删除 Ingress ${resource.metadata.name} 吗？`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await k8sAPI.deleteIngress(
      id, 
      resource.metadata.namespace, 
      resource.metadata.name
    )
    
    await fetchResources()
    ElMessage.success('删除成功')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const handleCreate = async () => {
  const id = clusterId.value
  if (!id) {
    ElMessage.error('集群ID无效')
    return
  }
  
  if (!createYaml.value.trim()) {
    ElMessage.error('请输入 YAML 内容')
    return
  }
  
  loadingYaml.value = true
  try {
    const ingress = jsYaml.load(createYaml.value)
    
    await k8sAPI.createIngress(id, ingress)
    showCreateModal.value = false
    createYaml.value = ''
    await fetchResources()
    ElMessage.success('创建成功')
  } catch (error) {
    ElMessage.error(error.response?.data?.error || error.message || '创建失败')
  } finally {
    loadingYaml.value = false
  }
}

const fetchNamespaces = async () => {
  const id = clusterId.value
  if (!id) return
  
  try {
    const response = await k8sAPI.listNamespaces(id)
    namespaces.value = response.data
  } catch (error) {
    console.error('Failed to fetch namespaces:', error)
  }
}

const fetchResources = async () => {
  const id = clusterId.value
  if (!id) return
  
  try {
    const response = await k8sAPI.listIngresses(id, selectedNamespace.value)
    resources.value = response.data
  } catch (error) {
    console.error('Failed to fetch ingresses:', error)
    ElMessage.error('获取资源失败')
  }
}

const handleRefresh = async () => {
  await fetchResources()
  await fetchNamespaces()
  ElMessage.success('刷新成功')
}

const handleNamespaceChange = () => {
  currentPage.value = 1
  fetchResources()
}

watch(selectedNamespace, () => {
  currentPage.value = 1
  fetchResources()
})

watch(searchQuery, () => {
  currentPage.value = 1
})

onMounted(async () => {
  console.log('IngressList onMounted, route.params:', route.params)
  
  const id = clusterId.value
  if (!id) {
    ElMessage.error('集群ID无效')
    router.push('/clusters')
    return
  }
  
  try {
    const response = await clusterAPI.get(id)
    cluster.value = response.data
    clusterName.value = response.data.alias || response.data.name
  } catch (error) {
    console.error('获取集群信息失败:', error)
  }
  
  await checkPermissions()
  if (hasReadPermission.value) {
    fetchNamespaces()
    fetchResources()
  }
})
</script>

<style scoped>
.resource-list-page {
  max-width: 1400px;
  margin: 0 auto;
  padding: 32px;
}

.page-container {
  animation: fadeIn 0.5s ease;
}

.page-header-hero {
  background: linear-gradient(135deg, #42e695 0%, #3bb2b8 100%);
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

.back-btn {
  background: rgba(255, 255, 255, 0.8);
  border: 2px solid rgba(0, 0, 0, 0.2);
  color: black;
  width: auto;
  height: 48px;
  border-radius: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s ease;
  gap: 8px;
  padding: 0 16px;
  font-weight: 500;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.back-btn:hover {
  background: rgba(255, 255, 255, 1);
  transform: translateY(-2px);
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.2);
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

.cluster-info {
  display: flex;
  align-items: center;
  gap: 12px;
  color: rgba(255, 255, 255, 0.9);
  font-size: 14px;
}

.header-stats {
  display: flex;
  gap: 16px;
}

.stat-card {
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(10px);
  border-radius: 16px;
  padding: 20px 32px;
  text-align: center;
  border: 1px solid rgba(255, 255, 255, 0.2);
  transition: all 0.3s ease;
}

.stat-card:hover {
  background: rgba(255, 255, 255, 0.25);
  transform: translateY(-2px);
}

.stat-value {
  font-size: 32px;
  font-weight: 700;
  color: white;
  line-height: 1;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 13px;
  color: rgba(255, 255, 255, 0.8);
  text-transform: uppercase;
  letter-spacing: 1px;
}

.toolbar-section {
  background: var(--bg-card);
  border: 1px solid var(--border-color);
  border-radius: 16px;
  padding: 20px;
  margin-bottom: 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.toolbar-left {
  display: flex;
  gap: 12px;
  flex: 1;
}

.namespace-select {
  width: 250px;
}

.search-input {
  flex: 1;
  max-width: 400px;
}

.toolbar-right {
  display: flex;
  gap: 12px;
}

.create-btn {
  background: linear-gradient(135deg, #42e695, #3bb2b8);
  border: none;
  box-shadow: 0 4px 12px rgba(66, 230, 149, 0.3);
}

.create-btn:hover {
  box-shadow: 0 6px 16px rgba(66, 230, 149, 0.4);
  transform: translateY(-1px);
}

.refresh-btn {
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  color: var(--text-secondary);
}

.resource-table-container {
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

.resource-name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 500;
  color: var(--text-primary);
}

.clickable-name {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  color: var(--text-primary);
  font-weight: 500;
  transition: all 0.2s ease;
}

.clickable-name:hover {
  color: #42e695;
  text-decoration: underline;
}

.resource-icon-small {
  color: #42e695;
  font-size: 18px;
}

.action-buttons {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.action-btn {
  border-radius: 8px;
  font-size: 12px;
  padding: 4px 8px;
}

.edit-btn {
  background: linear-gradient(135deg, #409eff, #337ecc);
  border: none;
  color: white;
}

.edit-btn:hover {
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.4);
}

.delete-btn {
  background: linear-gradient(135deg, #f56c6c, #e04040);
  border: none;
  color: white;
}

.delete-btn:hover {
  box-shadow: 0 4px 12px rgba(239, 68, 68, 0.4);
}

.pagination-container {
  padding: 20px;
  border-top: 1px solid var(--border-color);
  display: flex;
  justify-content: flex-end;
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



.no-permission {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 80px 20px;
  color: var(--text-tertiary);
}

.yaml-editor-container {
  border: 1px solid var(--border-color);
  border-radius: 8px;
  overflow: hidden;
}

.yaml-editor :deep(textarea) {
  font-family: 'Courier New', monospace;
  font-size: 13px;
  background: #1e1e1e;
  color: #c9d1d9;
  border: none;
  padding: 16px;
}
</style>
