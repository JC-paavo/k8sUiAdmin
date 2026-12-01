import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { guest: true }
  },
  {
    path: '/',
    name: 'Layout',
    component: () => import('@/layout/Layout.vue'),
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue')
      },
      {
        path: 'clusters',
        name: 'ClusterList',
        component: () => import('@/views/cluster/ClusterList.vue')
      },
      // 集群详情：外壳布局 + 子路由（概览 / 各资源列表 / 资源详情），URL 路径与原有一致
      {
        path: 'clusters/:id',
        component: () => import('@/views/cluster/ClusterShell.vue'),
        children: [
          {
            path: '',
            name: 'ClusterDetail',
            component: () => import('@/views/cluster/ClusterOverview.vue')
          },
          {
            path: 'deployments',
            name: 'DeploymentList',
            component: () => import('@/views/cluster/DeploymentList.vue')
          },
          {
            path: 'deployments/:namespace/:name',
            name: 'DeploymentDetail',
            component: () => import('@/views/cluster/ResourceDetail.vue')
          },
          {
            path: 'pods',
            name: 'PodList',
            component: () => import('@/views/cluster/PodList.vue')
          },
          {
            path: 'pods/:namespace/:name',
            name: 'PodDetail',
            component: () => import('@/views/cluster/ResourceDetail.vue')
          },
          {
            path: 'services',
            name: 'ServiceList',
            component: () => import('@/views/cluster/ServiceList.vue')
          },
          {
            path: 'services/:namespace/:name',
            name: 'ServiceDetail',
            component: () => import('@/views/cluster/ResourceDetail.vue')
          },
          {
            path: 'ingresses',
            name: 'IngressList',
            component: () => import('@/views/cluster/IngressList.vue')
          },
          {
            path: 'ingresses/:namespace/:name',
            name: 'IngressDetail',
            component: () => import('@/views/cluster/ResourceDetail.vue')
          },
          {
            path: 'gatewayapi',
            name: 'GatewayList',
            component: () => import('@/views/cluster/GatewayList.vue')
          },
          {
            path: 'configmaps',
            name: 'ConfigMapList',
            component: () => import('@/views/cluster/ConfigMapList.vue')
          },
          {
            path: 'configmaps/:namespace/:name',
            name: 'ConfigMapDetail',
            component: () => import('@/views/cluster/ResourceDetail.vue')
          },
          {
            path: 'secrets',
            name: 'SecretList',
            component: () => import('@/views/cluster/SecretList.vue')
          },
          {
            path: 'secrets/:namespace/:name',
            name: 'SecretDetail',
            component: () => import('@/views/cluster/ResourceDetail.vue')
          },
          {
            path: 'statefulsets',
            name: 'StatefulSetList',
            component: () => import('@/views/cluster/StatefulSetList.vue')
          },
          {
            path: 'statefulsets/:namespace/:name',
            name: 'StatefulSetDetail',
            component: () => import('@/views/cluster/ResourceDetail.vue')
          },
          {
            path: 'daemonsets',
            name: 'DaemonSetList',
            component: () => import('@/views/cluster/DaemonSetList.vue')
          },
          {
            path: 'daemonsets/:namespace/:name',
            name: 'DaemonSetDetail',
            component: () => import('@/views/cluster/ResourceDetail.vue')
          },
          {
            path: 'jobs',
            name: 'JobList',
            component: () => import('@/views/cluster/JobList.vue')
          },
          {
            path: 'cronjobs',
            name: 'CronJobList',
            component: () => import('@/views/cluster/CronJobList.vue')
          },
          {
            path: 'persistentvolumeclaims',
            name: 'PvcList',
            component: () => import('@/views/cluster/PvcList.vue')
          },
          {
            path: 'persistentvolumes',
            name: 'PvList',
            component: () => import('@/views/cluster/PvList.vue')
          },
          {
            path: 'storageclasses',
            name: 'StorageClassList',
            component: () => import('@/views/cluster/StorageClassList.vue')
          },
          {
            path: 'serviceaccounts',
            name: 'ServiceAccountList',
            component: () => import('@/views/cluster/ServiceAccountList.vue')
          },
          {
            path: 'roles',
            name: 'RoleList',
            component: () => import('@/views/cluster/RoleList.vue')
          },
          {
            path: 'clusterroles',
            name: 'ClusterRoleList',
            component: () => import('@/views/cluster/ClusterRoleList.vue')
          },
          {
            path: 'rolebindings',
            name: 'RoleBindingList',
            component: () => import('@/views/cluster/RoleBindingList.vue')
          },
          {
            path: 'clusterrolebindings',
            name: 'ClusterRoleBindingList',
            component: () => import('@/views/cluster/ClusterRoleBindingList.vue')
          },
          {
            path: 'resourcequotas',
            name: 'ResourceQuotaList',
            component: () => import('@/views/cluster/ResourceQuotaList.vue')
          },
          {
            path: 'limitranges',
            name: 'LimitRangeList',
            component: () => import('@/views/cluster/LimitRangeList.vue')
          },
          {
            path: 'resources/:type',
            name: 'ResourceList',
            component: () => import('@/views/cluster/ResourceList.vue')
          },
          {
            path: 'resources/:type/:namespace/:name',
            name: 'ResourceDetail',
            component: () => import('@/views/cluster/ResourceDetail.vue')
          }
        ]
      },
      {
        path: 'users',
        name: 'UserList',
        component: () => import('@/views/user/UserList.vue'),
        meta: { requiresAdmin: true }
      },
      {
        path: 'users/create',
        name: 'UserCreate',
        component: () => import('@/views/user/UserCreate.vue'),
        meta: { requiresAdmin: true }
      },
      {
        path: 'users/:id/edit',
        name: 'UserEdit',
        component: () => import('@/views/user/UserEdit.vue'),
        meta: { requiresAdmin: true }
      },
      {
        path: 'audit',
        name: 'AuditLogs',
        component: () => import('@/views/audit/AuditLogs.vue'),
        meta: { requiresAdmin: true }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach(async (to, from, next) => {
  const authStore = useAuthStore()
  
  // 如果用户已登录，尝试获取用户信息
  if (authStore.token.value && !authStore.user.value) {
    try {
      const { authAPI } = await import('@/utils/api')
      const response = await authAPI.getUser()
      authStore.setUser(response.data)
    } catch (error) {
      // Token无效，清除登录状态
      authStore.logout()
      if (!to.meta.guest) {
        next('/login')
        return
      }
    }
  }
  
  // 检查是否需要登录
  if (to.meta.requiresAuth) {
    if (!authStore.token.value) {
      next('/login')
      return
    }
  }
  
  // 检查是否需要管理员权限
  if (to.meta.requiresAdmin) {
    if (!authStore.token.value || authStore.user.value?.role !== 'admin') {
      next('/')
      return
    }
  }
  
  // 如果已登录且访问login页面，重定向到首页
  if (to.meta.guest && authStore.token.value) {
    next('/')
    return
  }
  
  next()
})

export default router
