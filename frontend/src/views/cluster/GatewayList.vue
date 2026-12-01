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
              <IconGateway :size="48" />
            </div>
            <div class="title-text">
              <h1>Gateway API 管理</h1>
              <div class="cluster-info">
                <el-icon><Location /></el-icon>
                <span>{{ clusterName || '加载中...' }}</span>
                <el-tag size="small" :type="cluster?.status === 'connected' ? 'success' : 'warning'">
                  {{ cluster?.status === 'connected' ? '已连接' : '连接中' }}
                </el-tag>
                <el-tag v-if="gatewayStatus?.available" size="small" type="success">
                  Gateway API 已安装
                </el-tag>
              </div>
            </div>
          </div>
          <div class="header-stats">
            <div class="stat-card">
              <div class="stat-value">{{ resources.length }}</div>
              <div class="stat-label">{{ resourceConfigs[activeResource].label }} 数量</div>
            </div>
          </div>
        </div>
      </div>

      <!-- 未安装 Gateway API：安装引导页 -->
      <div v-if="gatewayStatusChecked && !gatewayStatus?.available" class="not-installed-panel">
        <el-icon :size="72" color="var(--text-tertiary)"><Box /></el-icon>
        <h3>未检测到 Gateway API CRD</h3>
        <p>当前集群未安装 Gateway API CRD，无法管理 Gateway / HTTPRoute / ReferenceGrant 资源。</p>
        <p class="tip">老版本 Kubernetes（&lt; 1.19）不支持 Gateway API，请继续使用 Ingress 管理；新版本集群可执行以下命令安装：</p>
        <div class="install-command">
          <code>kubectl apply -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.1.0/standard-install.yaml</code>
          <el-button size="small" @click="copyInstallCommand">复制</el-button>
        </div>
        <p class="tip">
          详细文档：
          <el-link type="primary" href="https://gateway-api.sigs.k8s.io/" target="_blank">gateway-api.sigs.k8s.io</el-link>
        </p>
        <el-button type="primary" @click="fetchGatewayStatus" :loading="statusLoading">重新检测</el-button>
      </div>

      <!-- 已安装：三个资源类型 Tab -->
      <template v-else>
        <div class="toolbar-section">
          <el-tabs v-model="activeResource" class="resource-tabs" @tab-change="handleTabChange">
            <el-tab-pane label="Gateway" name="gateways" />
            <el-tab-pane label="HTTPRoute" name="httproutes" />
            <el-tab-pane label="ReferenceGrant" name="referencegrants" />
          </el-tabs>
          <div class="toolbar-main">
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
                :placeholder="`搜索 ${resourceConfigs[activeResource].label} 名称...`"
                class="search-input"
                clearable
              >
                <template #prefix>
                  <el-icon><Search /></el-icon>
                </template>
              </el-input>

              <el-tag size="small" type="info" class="version-tag">
                apiVersion: {{ apiVersionOf(activeResource) || '未知' }}
              </el-tag>
            </div>

            <div class="toolbar-right">
              <el-button
                type="primary"
                @click="openCreateModal"
                v-if="hasWritePermission"
                class="create-btn"
              >
                <el-icon><Plus /></el-icon>
                创建 {{ resourceConfigs[activeResource].label }}
              </el-button>
              <el-button @click="handleRefresh" class="refresh-btn">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
            </div>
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
                  <component :is="resourceConfigs[activeResource].icon" :size="16" class="route-icon-small" />
                  {{ scope.row.metadata.name }}
                </span>
              </template>
            </el-table-column>
            <el-table-column prop="metadata.namespace" label="命名空间" width="130" />

            <!-- Gateway 特色列 -->
            <template v-if="activeResource === 'gateways'">
              <el-table-column label="监听端口 / 协议" min-width="180">
                <template #default="scope">{{ formatListeners(scope.row.spec?.listeners) }}</template>
              </el-table-column>
              <el-table-column label="地址" min-width="200">
                <template #default="scope">{{ formatAddresses(scope.row.status?.addresses) }}</template>
              </el-table-column>
            </template>

            <!-- HTTPRoute 特色列 -->
            <template v-else-if="activeResource === 'httproutes'">
              <el-table-column label="挂载 Gateway" min-width="160">
                <template #default="scope">{{ formatParentRefs(scope.row.spec?.parentRefs) }}</template>
              </el-table-column>
              <el-table-column label="主机名" min-width="200">
                <template #default="scope">{{ formatList(scope.row.spec?.hostnames) }}</template>
              </el-table-column>
              <el-table-column label="规则数" width="90" align="center">
                <template #default="scope">{{ scope.row.spec?.rules?.length ?? 0 }}</template>
              </el-table-column>
            </template>

            <!-- ReferenceGrant 特色列 -->
            <template v-else>
              <el-table-column label="来源 (from)" min-width="200">
                <template #default="scope">{{ formatGrantFrom(scope.row.spec?.from) }}</template>
              </el-table-column>
              <el-table-column label="目标 (to)" min-width="200">
                <template #default="scope">{{ formatGrantTo(scope.row.spec?.to) }}</template>
              </el-table-column>
            </template>

            <el-table-column prop="metadata.creationTimestamp" label="创建时间" width="170">
              <template #default="scope">
                {{ formatTime(scope.row.metadata.creationTimestamp) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="230" fixed="right" :cell-style="{ textAlign: 'center' }">
              <template #default="scope">
                <div class="action-buttons">
                  <el-button size="small" @click="handleViewEvents(scope.row)" class="action-btn">
                    <el-icon><Bell /></el-icon>
                    事件
                  </el-button>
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
            <h3>暂无 {{ resourceConfigs[activeResource].label }}</h3>
            <p v-if="searchQuery">未找到匹配 "{{ searchQuery }}" 的资源</p>
            <p v-else-if="activeResource === 'referencegrants'">ReferenceGrant 用于授权跨命名空间引用（如 HTTPRoute 引用其他命名空间的 Service）</p>
            <p v-else>该命名空间下暂无 {{ resourceConfigs[activeResource].label }} 资源</p>
            <el-button
              type="primary"
              @click="openCreateModal"
              v-if="hasWritePermission && !searchQuery"
            >
              创建第一个 {{ resourceConfigs[activeResource].label }}
            </el-button>
          </div>
        </div>
      </template>
    </div>

    <el-dialog :title="`创建 ${resourceConfigs[activeResource].label} (YAML)`" v-model="showCreateModal" width="900px" :close-on-click-modal="false">
      <div class="yaml-editor-container">
        <el-input
          v-model="createYaml"
          type="textarea"
          :rows="25"
          class="yaml-editor"
        />
      </div>
      <template #footer>
        <el-button @click="showCreateModal = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="loadingYaml">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog :title="`编辑 ${resourceConfigs[activeResource].label} (YAML)`" v-model="showEditModal" width="900px" :close-on-click-modal="false">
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

    <el-dialog :title="`${eventResourceLabel} 事件`" v-model="showEventsModal" width="900px">
      <el-table
        :data="eventsList"
        v-loading="eventsLoading"
        border
        stripe
        max-height="420"
        :header-cell-style="{ background: 'var(--bg-secondary)', color: 'var(--text-primary)', textAlign: 'center' }"
      >
        <el-table-column prop="type" label="类型" width="100" align="center">
          <template #default="scope">
            <el-tag size="small" :type="scope.row.type === 'Normal' ? 'success' : 'warning'">
              {{ scope.row.type }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="reason" label="原因" width="140" />
        <el-table-column prop="message" label="消息" min-width="300" show-overflow-tooltip />
        <el-table-column prop="count" label="次数" width="70" align="center" />
        <el-table-column label="最后时间" width="170" align="center">
          <template #default="scope">{{ formatTime(scope.row.lastTimestamp || scope.row.eventTime) }}</template>
        </el-table-column>
      </el-table>
      <div v-if="!eventsLoading && eventsList.length === 0" class="empty-state">
        <p>暂无相关事件</p>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import IconGateway from '@/assets/icons/IconGateway.vue'
import IconHTTPRoute from '@/assets/icons/IconHTTPRoute.vue'
import IconReferenceGrant from '@/assets/icons/IconReferenceGrant.vue'
import { k8sAPI, authAPI, clusterAPI } from '@/utils/api'
import { checkResourcePermission } from '@/utils/permissions'
import jsYaml from 'js-yaml'

const route = useRoute()
const router = useRouter()

// ------------------------- 三类 Gateway API 资源配置 -------------------------
const resourceConfigs = {
  gateways: { label: 'Gateway', icon: IconGateway },
  httproutes: { label: 'HTTPRoute', icon: IconHTTPRoute },
  referencegrants: { label: 'ReferenceGrant', icon: IconReferenceGrant }
}

const activeResource = ref('gateways')
const gatewayStatus = ref(null)
const gatewayStatusChecked = ref(false)
const statusLoading = ref(false)

const resources = ref([])
const namespaces = ref([])
const selectedNamespace = ref('default')
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showEventsModal = ref(false)
const eventsList = ref([])
const eventsLoading = ref(false)
const eventResourceLabel = ref('')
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

// 各资源实际检测到的 apiVersion（discovery 探测结果）
const apiVersionOf = (resource) => gatewayStatus.value?.versions?.[resource] || ''

// ------------------------- YAML 模板（apiVersion 动态取检测版本）-------------------------
const getYamlTemplate = (resource) => {
  const gwV = apiVersionOf('gateways') || 'v1'
  const rgV = apiVersionOf('referencegrants') || 'v1beta1'
  if (resource === 'gateways') {
    return `apiVersion: gateway.networking.k8s.io/${gwV}
kind: Gateway
metadata:
  name: my-gateway
  namespace: default
spec:
  gatewayClassName: nginx
  listeners:
  - name: http
    port: 80
    protocol: HTTP
    allowedRoutes:
      namespaces:
        from: Same`
  }
  if (resource === 'httproutes') {
    return `apiVersion: gateway.networking.k8s.io/${gwV}
kind: HTTPRoute
metadata:
  name: my-route
  namespace: default
spec:
  parentRefs:
  - name: my-gateway
  hostnames:
  - myapp.example.com
  rules:
  - matches:
    - path:
        type: PathPrefix
        value: /
    backendRefs:
    - name: my-service
      port: 80`
  }
  return `apiVersion: gateway.networking.k8s.io/${rgV}
kind: ReferenceGrant
metadata:
  name: my-grant
  namespace: backend-ns
spec:
  from:
  - group: gateway.networking.k8s.io
    kind: HTTPRoute
    namespace: frontend-ns
  to:
  - group: ""
    kind: Service
    name: my-service`
}

// 打开创建弹窗时预填当前资源类型的 YAML 模板
const openCreateModal = () => {
  createYaml.value = getYamlTemplate(activeResource.value)
  showCreateModal.value = true
}

// ------------------------- 列表通用逻辑 -------------------------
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
  const { hasRead, hasWrite } = await checkResourcePermission(id, 'gatewayapi')
  hasReadPermission.value = hasRead
  hasWritePermission.value = hasWrite
}

// ------------------------- Gateway API 可用性检测 -------------------------
const fetchGatewayStatus = async () => {
  const id = clusterId.value
  if (!id) return

  statusLoading.value = true
  try {
    const response = await k8sAPI.getGatewayStatus(id)
    gatewayStatus.value = response.data
  } catch (error) {
    console.error('检测 Gateway API 失败:', error)
    gatewayStatus.value = { available: false, message: error.response?.data?.error || '检测失败' }
  } finally {
    gatewayStatusChecked.value = true
    statusLoading.value = false
  }
}

const copyInstallCommand = () => {
  navigator.clipboard?.writeText(
    'kubectl apply -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.1.0/standard-install.yaml'
  )
  ElMessage.success('安装命令已复制')
}

// ------------------------- 表格格式化 -------------------------
const formatListeners = (listeners) => {
  if (!listeners?.length) return '-'
  return listeners.map(l => `${l.port}/${l.protocol || 'TCP'}`).join(', ')
}

const formatAddresses = (addresses) => {
  if (!addresses?.length) return '-'
  return addresses.map(a => a.value).join(', ')
}

const formatParentRefs = (parentRefs) => {
  if (!parentRefs?.length) return '-'
  return parentRefs.map(p => p.name + (p.namespace ? `(${p.namespace})` : '')).join(', ')
}

const formatList = (items) => (items?.length ? items.join(', ') : '-')

const formatGrantFrom = (from) => {
  if (!from?.length) return '-'
  return from.map(f => `${f.namespace || '*'}:${f.kind}`).join(', ')
}

const formatGrantTo = (to) => {
  if (!to?.length) return '-'
  return to.map(t => `${t.group || 'core'}:${t.kind}${t.name ? `/${t.name}` : '/*'}`).join(', ')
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

// ------------------------- 页面交互 -------------------------
const goBack = () => {
  router.push(`/clusters/${clusterId.value}`)
}

const viewResource = (resource) => {
  const id = clusterId.value
  if (!id) {
    ElMessage.error('集群ID无效')
    return
  }
  // 复用通用详情路由（ResourceDetail.vue 支持 route.params.type）
  router.push(`/clusters/${id}/resources/${activeResource.value}/${resource.metadata.namespace}/${resource.metadata.name}`)
}

const handleEdit = async (resource) => {
  currentResource.value = resource
  try {
    const id = clusterId.value
    const response = await k8sAPI.getGatewayResource(id, activeResource.value, resource.metadata.namespace, resource.metadata.name)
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
    await k8sAPI.updateGatewayResource(
      id,
      activeResource.value,
      currentResource.value.metadata.namespace,
      currentResource.value.metadata.name,
      updatedResource
    )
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
      `确定要删除 ${resourceConfigs[activeResource.value].label} ${resource.metadata.name} 吗？`,
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await k8sAPI.deleteGatewayResource(
      id,
      activeResource.value,
      resource.metadata.namespace,
      resource.metadata.name
    )

    await fetchResources()
    ElMessage.success('删除成功')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.error || '删除失败')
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
    const obj = jsYaml.load(createYaml.value)
    await k8sAPI.createGatewayResource(id, activeResource.value, obj)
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

const handleViewEvents = async (resource) => {
  eventResourceLabel.value = `${resourceConfigs[activeResource.value].label} ${resource.metadata.name}`
  showEventsModal.value = true
  eventsLoading.value = true
  eventsList.value = []
  try {
    const id = clusterId.value
    const response = await k8sAPI.getGatewayResourceEvents(
      id,
      activeResource.value,
      resource.metadata.namespace,
      resource.metadata.name
    )
    eventsList.value = response.data || []
  } catch (error) {
    console.error('获取事件失败:', error)
    ElMessage.error('获取事件失败')
  } finally {
    eventsLoading.value = false
  }
}

// ------------------------- 数据获取 -------------------------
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
    const response = await k8sAPI.listGatewayResources(id, activeResource.value, selectedNamespace.value)
    resources.value = response.data
  } catch (error) {
    console.error('Failed to fetch gateway resources:', error)
    ElMessage.error('获取资源失败')
  }
}

const handleRefresh = async () => {
  await fetchGatewayStatus()
  await fetchResources()
  await fetchNamespaces()
  ElMessage.success('刷新成功')
}

const handleNamespaceChange = () => {
  currentPage.value = 1
  fetchResources()
}

const handleTabChange = () => {
  currentPage.value = 1
  searchQuery.value = ''
  fetchResources()
}

onMounted(async () => {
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
    // 先检测 Gateway API 可用性，已安装才拉取资源列表
    await fetchGatewayStatus()
    if (gatewayStatus.value?.available) {
      fetchNamespaces()
      fetchResources()
    }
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
  background: linear-gradient(135deg, #7b5cff 0%, #3bb2b8 100%);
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
  padding: 12px 20px 20px;
  margin-bottom: 20px;
}

.resource-tabs {
  margin-bottom: 12px;
}

.toolbar-main {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.toolbar-left {
  display: flex;
  gap: 12px;
  flex: 1;
  align-items: center;
}

.namespace-select {
  width: 250px;
}

.search-input {
  flex: 1;
  max-width: 400px;
}

.version-tag {
  white-space: nowrap;
}

.toolbar-right {
  display: flex;
  gap: 12px;
}

.create-btn {
  background: linear-gradient(135deg, #7b5cff, #3bb2b8);
  border: none;
  box-shadow: 0 4px 12px rgba(123, 92, 255, 0.3);
}

.create-btn:hover {
  box-shadow: 0 6px 16px rgba(123, 92, 255, 0.4);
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
  color: #7b5cff;
  text-decoration: underline;
}

.route-icon-small {
  color: #7b5cff;
  flex-shrink: 0;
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

.not-installed-panel {
  background: var(--bg-card);
  border: 1px dashed var(--border-color);
  border-radius: 16px;
  padding: 60px 32px;
  text-align: center;
  color: var(--text-secondary);
}

.not-installed-panel h3 {
  font-size: 20px;
  color: var(--text-primary);
  margin: 16px 0 8px;
}

.not-installed-panel .tip {
  color: var(--text-tertiary);
  font-size: 13px;
  margin: 8px 0;
}

.install-command {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
  margin: 16px auto;
  max-width: 900px;
}

.install-command code {
  flex: 1;
  text-align: left;
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: 8px;
  padding: 10px 14px;
  font-family: 'Courier New', monospace;
  font-size: 12px;
  color: var(--text-primary);
  overflow-x: auto;
  white-space: nowrap;
}

.not-installed-panel .el-button {
  margin-top: 12px;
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
