<template>
  <div class="cluster-shell">
    <!-- 左侧二级侧边栏 -->
    <aside class="cluster-sidebar">
      <div class="sidebar-header">
        <el-button class="back-btn" @click="goBack">
          <el-icon><ArrowLeft /></el-icon>
          返回集群列表
        </el-button>
        <div class="cluster-title" v-if="cluster">
          <div class="cluster-name" :title="cluster.alias || cluster.name">
            {{ cluster.alias || cluster.name }}
          </div>
          <el-tag size="small" :type="cluster.status === 'connected' ? 'success' : (cluster.status === 'error' ? 'danger' : 'warning')">
            {{ getStatusText(cluster.status) }}
          </el-tag>
          <span class="cluster-version" v-if="cluster.version">v{{ cluster.version }}</span>
        </div>
        <div class="cluster-title" v-else>
          <div class="cluster-name">集群详情</div>
        </div>
      </div>

      <el-scrollbar class="sidebar-menu-wrap">
        <el-menu :default-active="activeMenu" router class="sidebar-menu">
          <el-menu-item :index="overviewPath">
            <IconCluster :size="16" />
            <span>集群概览</span>
          </el-menu-item>

          <el-menu-item-group
            v-for="group in visibleMenuGroups"
            :key="group.title"
            :title="group.title"
          >
            <el-menu-item v-for="item in group.items" :key="item.path" :index="resolveItemPath(item.path)">
              <component :is="item.icon" :size="16" />
              <span>{{ item.label }}</span>
            </el-menu-item>
          </el-menu-item-group>
        </el-menu>
      </el-scrollbar>
    </aside>

    <!-- 右侧内容区：各资源管理页面 -->
    <main class="cluster-content">
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft } from '@element-plus/icons-vue'
import { clusterAPI, authAPI } from '@/utils/api'
import { k8sIcons } from '@/assets/icons/index.js'
import IconCluster from '@/assets/icons/IconCluster.vue'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const cluster = ref(null)

// 当前用户在该集群的权限信息（has_read/has_write 内置权限 + custom_permissions 自定义资源权限）
const permInfo = ref(null)

// 侧边栏菜单分组（与路由 path 一致）
const menuGroups = [
  {
    title: '工作负载',
    items: [
      { path: 'pods', label: 'Pods', icon: k8sIcons.pods },
      { path: 'deployments', label: 'Deployments', icon: k8sIcons.deployments },
      { path: 'statefulsets', label: 'StatefulSets', icon: k8sIcons.statefulsets },
      { path: 'daemonsets', label: 'DaemonSets', icon: k8sIcons.daemonsets },
      { path: 'jobs', label: 'Jobs', icon: k8sIcons.jobs },
      { path: 'cronjobs', label: 'CronJobs', icon: k8sIcons.cronjobs }
    ]
  },
  {
    title: '网络与流量',
    items: [
      { path: 'services', label: 'Services', icon: k8sIcons.services },
      { path: 'ingresses', label: 'Ingresses', icon: k8sIcons.ingresses },
      { path: 'gatewayapi', label: 'Gateway API', icon: k8sIcons.gateways }
    ]
  },
  {
    title: '配置管理',
    items: [
      { path: 'configmaps', label: 'ConfigMaps', icon: k8sIcons.configmaps },
      { path: 'secrets', label: 'Secrets', icon: k8sIcons.secrets }
    ]
  },
  {
    title: '存储',
    items: [
      { path: 'persistentvolumeclaims', label: 'PVC', icon: k8sIcons.persistentvolumeclaims },
      { path: 'persistentvolumes', label: 'PV', icon: k8sIcons.persistentvolumes },
      { path: 'storageclasses', label: 'StorageClass', icon: k8sIcons.storageclasses }
    ]
  },
  {
    title: '配额与账号',
    items: [
      { path: 'resourcequotas', label: 'ResourceQuota', icon: k8sIcons.resourcequotas },
      { path: 'limitranges', label: 'LimitRange', icon: k8sIcons.limitranges },
      { path: 'serviceaccounts', label: 'ServiceAccount', icon: k8sIcons.serviceaccounts }
    ]
  },
  {
    title: '权限与访问',
    items: [
      { path: 'roles', label: 'Roles', icon: k8sIcons.roles },
      { path: 'clusterroles', label: 'ClusterRoles', icon: k8sIcons.clusterroles },
      { path: 'rolebindings', label: 'RoleBindings', icon: k8sIcons.rolebindings },
      { path: 'clusterrolebindings', label: 'ClusterRoleBindings', icon: k8sIcons.clusterrolebindings }
    ]
  }
]

const clusterBase = computed(() => `/clusters/${route.params.id}`)
const overviewPath = computed(() => clusterBase.value)

// 菜单项完整路由路径（el-menu router 模式必须用绝对路径，相对路径会被解析到父目录导致跳转失败）
const resolveItemPath = (sub) => `${overviewPath.value}/${sub}`

// 可见菜单分组：管理员或持有内置权限（只读/完全权限）的用户显示全部；
// 仅持有自定义资源权限的用户按授权资源类型过滤，空分组隐藏（集群概览始终显示）
const visibleMenuGroups = computed(() => {
  if (!permInfo.value) return menuGroups
  if (permInfo.value.has_write || permInfo.value.has_read) return menuGroups
  const allowed = new Set((permInfo.value.custom_permissions || []).map(p => p.resource_type))
  return menuGroups
    .map(group => ({
      ...group,
      items: group.items.filter(item => allowed.has(item.path))
    }))
    .filter(group => group.items.length > 0)
})

// 获取当前用户在该集群的权限信息（用于菜单过滤）
const fetchPermissionInfo = async () => {
  let clusterId = route.params.id
  if (!clusterId) return
  clusterId = Number(clusterId)
  if (isNaN(clusterId) || clusterId <= 0) return

  // 管理员全量可见，无需请求
  if (authStore.user.value?.role === 'admin') {
    permInfo.value = { has_read: true, has_write: true, custom_permissions: [] }
    return
  }

  try {
    const response = await authAPI.checkClusterPermission(clusterId)
    permInfo.value = {
      has_read: response.data?.has_read || false,
      has_write: response.data?.has_write || false,
      custom_permissions: response.data?.custom_permissions || []
    }
  } catch (error) {
    console.error('获取集群权限失败:', error)
    permInfo.value = { has_read: false, has_write: false, custom_permissions: [] }
  }
}

// 根据当前路由计算菜单高亮（列表页与详情页统一高亮到对应资源项）
const activeMenu = computed(() => {
  const base = clusterBase.value
  const rest = route.path.slice(base.length)
  const segs = rest.split('/').filter(Boolean)
  // /clusters/:id → 概览
  if (segs.length === 0) return base
  // 通用详情路由 /clusters/:id/resources/:type/... → 高亮对应资源
  if (segs[0] === 'resources') {
    if (segs[1] && menuGroups.some(g => g.items.some(i => i.path === segs[1]))) {
      return `${base}/${segs[1]}`
    }
    return base
  }
  // 命名详情路由 /clusters/:id/deployments/:ns/:name → 高亮列表项
  if (menuGroups.some(g => g.items.some(i => i.path === segs[0]))) {
    return `${base}/${segs[0]}`
  }
  return base
})

const getStatusText = (status) => {
  const texts = {
    connected: '已连接',
    pending: '待连接',
    error: '连接失败'
  }
  return texts[status] || status
}

const goBack = () => {
  router.push('/clusters')
}

// 获取集群基础信息（仅侧边栏展示用）
const fetchCluster = async () => {
  let clusterId = route.params.id
  if (!clusterId) return
  clusterId = Number(clusterId)
  if (isNaN(clusterId) || clusterId <= 0) return

  try {
    const response = await clusterAPI.get(clusterId)
    cluster.value = response.data
  } catch (error) {
    console.error('获取集群信息失败:', error)
    ElMessage.error('获取集群信息失败')
  }
}

// 切换集群时重新加载（集群信息 + 用户权限信息）
watch(
  () => route.params.id,
  (newId) => {
    if (newId && newId !== 'undefined' && newId !== '' && !Number.isNaN(Number(newId))) {
      fetchCluster()
      fetchPermissionInfo()
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.cluster-shell {
  display: flex;
  gap: 12px;
  min-height: 100%;
  align-items: stretch;
}

.cluster-sidebar {
  width: 220px;
  flex-shrink: 0;
  background: var(--bg-primary, #fff);
  border-radius: 10px;
  box-shadow: 0 1px 6px rgba(0, 0, 0, 0.06);
  padding: 12px;
  display: flex;
  flex-direction: column;
  /* 满高贴齐内容区，消除漂浮卡片带来的上下留白 */
  height: calc(100vh - 32px);
  position: sticky;
  top: 16px;
  overflow: hidden;
}

.sidebar-header {
  padding: 4px 8px 12px;
  border-bottom: 1px solid var(--border-color, #e4e7ed);
  margin-bottom: 8px;
}

.back-btn {
  /* 返回按钮：整体胶囊形、主题色渐变，醒目但不突兀 */
  width: 100%;
  height: 38px;
  margin-bottom: 12px;
  padding: 0 14px;
  border-radius: 19px;
  border: 1px solid rgba(64, 158, 255, 0.35);
  background: linear-gradient(135deg, rgba(79, 148, 255, 0.12), rgba(64, 158, 255, 0.2));
  color: var(--el-color-primary, #409eff);
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.5px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  transition: all 0.25s ease;
}

.back-btn:hover {
  background: var(--el-color-primary, #409eff);
  border-color: var(--el-color-primary, #409eff);
  color: #fff;
  box-shadow: 0 3px 10px rgba(64, 158, 255, 0.35);
  transform: translateY(-1px);
}

.cluster-title {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.cluster-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary, #303133);
  max-width: 130px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cluster-version {
  font-size: 12px;
  color: var(--text-secondary, #909399);
  font-family: 'Courier New', monospace;
}

.sidebar-menu-wrap {
  flex: 1;
}

.sidebar-menu {
  border-right: none;
  background: transparent;
}

.sidebar-menu :deep(.el-menu-item) {
  height: 36px;
  line-height: 36px;
  border-radius: 8px;
  margin-bottom: 2px;
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--text-secondary, #606266);
  transition: background-color 0.2s, color 0.2s;
}

.sidebar-menu :deep(.el-menu-item:hover) {
  background: var(--bg-hover, #f5f7fa);
}

/* 选中态：浅蓝渐变 + 左侧竖条，对齐主侧边栏风格 */
.sidebar-menu :deep(.el-menu-item.is-active) {
  position: relative;
  background: linear-gradient(90deg, rgba(59, 130, 246, 0.12), transparent);
  color: var(--primary-color, #3b82f6);
  font-weight: 600;
}

.sidebar-menu :deep(.el-menu-item.is-active)::before {
  content: '';
  position: absolute;
  left: 0;
  top: 20%;
  height: 60%;
  width: 3px;
  border-radius: 2px;
  background: linear-gradient(180deg, var(--primary-color, #3b82f6), var(--success-color, #10b981));
}

.sidebar-menu :deep(.el-menu-item-group__title) {
  padding: 10px 8px 4px;
  font-size: 12px;
  color: var(--text-secondary, #909399);
}

.cluster-content {
  flex: 1;
  min-width: 0;
}
</style>
