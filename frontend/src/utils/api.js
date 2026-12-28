import axios from 'axios'
import { useAuthStore } from '@/stores/auth'

const api = axios.create({
  baseURL: '/api',
  timeout: 30000
})

api.interceptors.request.use(
  (config) => {
    const authStore = useAuthStore()
    if (authStore.token.value) {
      config.headers.Authorization = `Bearer ${authStore.token.value}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      const authStore = useAuthStore()
      authStore.logout()
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export const authAPI = {
	login: (username, password) => api.post('/login', { username, password }),
	getUser: () => api.get('/user'),
	changePassword: (oldPassword, newPassword) => 
		api.post('/user/change-password', { old_password: oldPassword, new_password: newPassword }),
	checkClusterPermission: (clusterId) => api.get(`/user/clusters/${clusterId}/permission`)
}

export const userAPI = {
  list: (page, pageSize, keyword) => api.get('/admin/users', { params: { page, pageSize, keyword } }),
  create: (user) => api.post('/admin/users', user),
  get: (id) => api.get(`/admin/users/${id}`),
  update: (id, user) => api.put(`/admin/users/${id}`, user),
  delete: (id) => api.delete(`/admin/users/${id}`)
}

export const clusterAPI = {
  list: () => api.get('/clusters'),
  get: (id) => api.get(`/clusters/${id}`),
  create: (cluster) => api.post('/admin/clusters', cluster),
  update: (id, cluster) => api.put(`/admin/clusters/${id}`, cluster),
  delete: (id) => api.delete(`/admin/clusters/${id}`),
  testConnection: (id) => api.post(`/clusters/test/${id}`),
  refreshStatus: (id) => api.post(`/clusters/refresh/${id}`),
  getCertificates: (id) => api.get(`/clusters/${id}/certificates`),
  getPermissions: (id) => api.get(`/admin/clusters/${id}/permissions`),
  // resourceType 缺省为内置权限（*）；传具体资源类型为自定义资源级权限
  addPermission: (id, userId, permission, resourceType) => 
    api.post(`/admin/clusters/${id}/permissions`, { user_id: userId, permission, resource_type: resourceType }),
  // resourceType 缺省删除内置权限；传具体资源类型删除对应自定义权限
  removePermission: (id, userId, resourceType) => 
    api.delete(`/admin/clusters/${id}/permissions/${userId}`, { params: { resource_type: resourceType } })
}

export const k8sAPI = {
  listNamespaces: (clusterId) => api.get(`/k8s/${clusterId}/namespaces`),
  getClusterResourceUsage: (clusterId) => api.get(`/k8s/${clusterId}/cluster/resource-usage`),
  listNodes: (clusterId, page, pageSize) => 
    api.get(`/k8s/${clusterId}/nodes`, { params: { page, pageSize } }),
  listDeployments: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/deployments`, { params: { namespace } }),
  getDeployment: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/deployments/${namespace}/${name}`),
  createDeployment: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/deployments`, data),
  updateDeployment: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/deployments/${namespace}/${name}`, data),
  deleteDeployment: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/deployments/${namespace}/${name}`),
  scaleDeployment: (clusterId, namespace, name, replicas) => 
    api.post(`/k8s/${clusterId}/deployments/${namespace}/${name}/scale`, {}, { params: { replicas } }),
  getDeploymentHistory: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/deployments/${namespace}/${name}/history`),
  rollbackDeployment: (clusterId, namespace, name, revision) => 
    api.post(`/k8s/${clusterId}/deployments/${namespace}/${name}/rollback`, {}, { params: { revision } }),
  
  listStatefulSets: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/statefulsets`, { params: { namespace } }),
  getStatefulSet: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/statefulsets/${namespace}/${name}`),
  createStatefulSet: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/statefulsets`, data),
  updateStatefulSet: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/statefulsets/${namespace}/${name}`, data),
  deleteStatefulSet: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/statefulsets/${namespace}/${name}`),
  scaleStatefulSet: (clusterId, namespace, name, replicas) => 
    api.post(`/k8s/${clusterId}/statefulsets/${namespace}/${name}/scale`, {}, { params: { replicas } }),
  getStatefulSetEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/statefulsets/${namespace}/${name}/events`),
  
  listServices: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/services`, { params: { namespace } }),
  getService: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/services/${namespace}/${name}`),
  createService: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/services`, data),
  updateService: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/services/${namespace}/${name}`, data),
  deleteService: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/services/${namespace}/${name}`),
  
  listIngresses: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/ingresses`, { params: { namespace } }),
  getIngress: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/ingresses/${namespace}/${name}`),
  createIngress: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/ingresses`, data),
  updateIngress: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/ingresses/${namespace}/${name}`, data),
  deleteIngress: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/ingresses/${namespace}/${name}`),

  // Gateway API 管理（resource ∈ gateways/httproutes/referencegrants）
  getGatewayStatus: (clusterId) => 
    api.get(`/k8s/${clusterId}/gatewayapi/status`),
  listGatewayResources: (clusterId, resource, namespace) => 
    api.get(`/k8s/${clusterId}/gatewayapi/${resource}`, { params: { namespace } }),
  getGatewayResource: (clusterId, resource, namespace, name) => 
    api.get(`/k8s/${clusterId}/gatewayapi/${resource}/${namespace}/${name}`),
  createGatewayResource: (clusterId, resource, data) => 
    api.post(`/k8s/${clusterId}/gatewayapi/${resource}`, data),
  updateGatewayResource: (clusterId, resource, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/gatewayapi/${resource}/${namespace}/${name}`, data),
  deleteGatewayResource: (clusterId, resource, namespace, name) => 
    api.delete(`/k8s/${clusterId}/gatewayapi/${resource}/${namespace}/${name}`),
  getGatewayResourceEvents: (clusterId, resource, namespace, name) => 
    api.get(`/k8s/${clusterId}/gatewayapi/${resource}/${namespace}/${name}/events`),

  // Job 管理
  listJobs: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/jobs`, { params: { namespace } }),
  getJob: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/jobs/${namespace}/${name}`),
  createJob: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/jobs`, data),
  updateJob: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/jobs/${namespace}/${name}`, data),
  deleteJob: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/jobs/${namespace}/${name}`),
  getJobPods: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/jobs/${namespace}/${name}/pods`),
  getJobEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/jobs/${namespace}/${name}/events`),

  // CronJob 管理
  listCronJobs: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/cronjobs`, { params: { namespace } }),
  getCronJob: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/cronjobs/${namespace}/${name}`),
  createCronJob: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/cronjobs`, data),
  updateCronJob: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/cronjobs/${namespace}/${name}`, data),
  deleteCronJob: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/cronjobs/${namespace}/${name}`),
  suspendCronJob: (clusterId, namespace, name, suspend) => 
    api.post(`/k8s/${clusterId}/cronjobs/${namespace}/${name}/suspend`, {}, { params: { suspend } }),
  getCronJobEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/cronjobs/${namespace}/${name}/events`),

  // PVC 管理
  listPVCs: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/persistentvolumeclaims`, { params: { namespace } }),
  getPVC: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/persistentvolumeclaims/${namespace}/${name}`),
  createPVC: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/persistentvolumeclaims`, data),
  updatePVC: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/persistentvolumeclaims/${namespace}/${name}`, data),
  deletePVC: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/persistentvolumeclaims/${namespace}/${name}`),
  getPVCEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/persistentvolumeclaims/${namespace}/${name}/events`),

  // PV 管理（集群级资源）
  listPVs: (clusterId) => 
    api.get(`/k8s/${clusterId}/persistentvolumes`),
  getPV: (clusterId, name) => 
    api.get(`/k8s/${clusterId}/persistentvolumes/${name}`),
  createPV: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/persistentvolumes`, data),
  updatePV: (clusterId, name, data) => 
    api.put(`/k8s/${clusterId}/persistentvolumes/${name}`, data),
  deletePV: (clusterId, name) => 
    api.delete(`/k8s/${clusterId}/persistentvolumes/${name}`),
  getPVEvents: (clusterId, name) => 
    api.get(`/k8s/${clusterId}/persistentvolumes/${name}/events`),

  // StorageClass 管理（集群级资源）
  listStorageClasses: (clusterId) => 
    api.get(`/k8s/${clusterId}/storageclasses`),
  getStorageClass: (clusterId, name) => 
    api.get(`/k8s/${clusterId}/storageclasses/${name}`),
  createStorageClass: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/storageclasses`, data),
  updateStorageClass: (clusterId, name, data) => 
    api.put(`/k8s/${clusterId}/storageclasses/${name}`, data),
  deleteStorageClass: (clusterId, name) => 
    api.delete(`/k8s/${clusterId}/storageclasses/${name}`),
  getStorageClassEvents: (clusterId, name) => 
    api.get(`/k8s/${clusterId}/storageclasses/${name}/events`),

  // ServiceAccount 管理
  listServiceAccounts: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/serviceaccounts`, { params: { namespace } }),
  getServiceAccount: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/serviceaccounts/${namespace}/${name}`),
  createServiceAccount: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/serviceaccounts`, data),
  updateServiceAccount: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/serviceaccounts/${namespace}/${name}`, data),
  deleteServiceAccount: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/serviceaccounts/${namespace}/${name}`),

  // ResourceQuota 管理
  listResourceQuotas: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/resourcequotas`, { params: { namespace } }),
  getResourceQuota: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/resourcequotas/${namespace}/${name}`),
  createResourceQuota: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/resourcequotas`, data),
  updateResourceQuota: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/resourcequotas/${namespace}/${name}`, data),
  deleteResourceQuota: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/resourcequotas/${namespace}/${name}`),
  getResourceQuotaEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/resourcequotas/${namespace}/${name}/events`),

  // LimitRange 管理
  listLimitRanges: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/limitranges`, { params: { namespace } }),
  getLimitRange: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/limitranges/${namespace}/${name}`),
  createLimitRange: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/limitranges`, data),
  updateLimitRange: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/limitranges/${namespace}/${name}`, data),
  deleteLimitRange: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/limitranges/${namespace}/${name}`),
  getLimitRangeEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/limitranges/${namespace}/${name}/events`),
  
  listConfigMaps: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/configmaps`, { params: { namespace } }),
  getConfigMap: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/configmaps/${namespace}/${name}`),
  createConfigMap: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/configmaps`, data),
  updateConfigMap: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/configmaps/${namespace}/${name}`, data),
  deleteConfigMap: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/configmaps/${namespace}/${name}`),
  
  listSecrets: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/secrets`, { params: { namespace } }),
  getSecret: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/secrets/${namespace}/${name}`),
  createSecret: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/secrets`, data),
  updateSecret: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/secrets/${namespace}/${name}`, data),
  deleteSecret: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/secrets/${namespace}/${name}`),
  
  listPods: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/pods`, { params: { namespace } }),
  getPod: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/pods/${namespace}/${name}`),
  deletePod: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/pods/${namespace}/${name}`),
  getPodLogs: (clusterId, namespace, name, container) => 
    api.get(`/k8s/${clusterId}/pods/${namespace}/${name}/logs`, { params: { container } }),
  getPodEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/pods/${namespace}/${name}/events`),
  getPodMetrics: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/pods/${namespace}/${name}/metrics`),
  getDeploymentEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/deployments/${namespace}/${name}/events`),
  getServiceEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/services/${namespace}/${name}/events`),
  getIngressEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/ingresses/${namespace}/${name}/events`),
  getConfigMapEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/configmaps/${namespace}/${name}/events`),
  getSecretEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/secrets/${namespace}/${name}/events`),
  getStatefulSetEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/statefulsets/${namespace}/${name}/events`),
  getDaemonSetEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/daemonsets/${namespace}/${name}/events`),
  
  listDaemonSets: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/daemonsets`, { params: { namespace } }),
  getDaemonSet: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/daemonsets/${namespace}/${name}`),
  createDaemonSet: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/daemonsets`, data),
  updateDaemonSet: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/daemonsets/${namespace}/${name}`, data),
  deleteDaemonSet: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/daemonsets/${namespace}/${name}`),
  getDaemonSetEvents: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/daemonsets/${namespace}/${name}/events`),
  
  listEvents: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/events`, { params: { namespace } }),

  // ---------------- RBAC 管理：Role（命名空间级角色） ----------------
  listRoles: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/roles`, { params: { namespace } }),
  getRole: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/roles/${namespace}/${name}`),
  createRole: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/roles`, data),
  updateRole: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/roles/${namespace}/${name}`, data),
  deleteRole: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/roles/${namespace}/${name}`),

  // ---------------- RBAC 管理：ClusterRole（集群级角色） ----------------
  listClusterRoles: (clusterId) => 
    api.get(`/k8s/${clusterId}/clusterroles`),
  getClusterRole: (clusterId, name) => 
    api.get(`/k8s/${clusterId}/clusterroles/${name}`),
  createClusterRole: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/clusterroles`, data),
  updateClusterRole: (clusterId, name, data) => 
    api.put(`/k8s/${clusterId}/clusterroles/${name}`, data),
  deleteClusterRole: (clusterId, name) => 
    api.delete(`/k8s/${clusterId}/clusterroles/${name}`),

  // ---------------- RBAC 管理：RoleBinding（命名空间级角色绑定） ----------------
  listRoleBindings: (clusterId, namespace) => 
    api.get(`/k8s/${clusterId}/rolebindings`, { params: { namespace } }),
  getRoleBinding: (clusterId, namespace, name) => 
    api.get(`/k8s/${clusterId}/rolebindings/${namespace}/${name}`),
  createRoleBinding: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/rolebindings`, data),
  updateRoleBinding: (clusterId, namespace, name, data) => 
    api.put(`/k8s/${clusterId}/rolebindings/${namespace}/${name}`, data),
  deleteRoleBinding: (clusterId, namespace, name) => 
    api.delete(`/k8s/${clusterId}/rolebindings/${namespace}/${name}`),

  // ---------------- RBAC 管理：ClusterRoleBinding（集群级角色绑定） ----------------
  listClusterRoleBindings: (clusterId) => 
    api.get(`/k8s/${clusterId}/clusterrolebindings`),
  getClusterRoleBinding: (clusterId, name) => 
    api.get(`/k8s/${clusterId}/clusterrolebindings/${name}`),
  createClusterRoleBinding: (clusterId, data) => 
    api.post(`/k8s/${clusterId}/clusterrolebindings`, data),
  updateClusterRoleBinding: (clusterId, name, data) => 
    api.put(`/k8s/${clusterId}/clusterrolebindings/${name}`, data),
  deleteClusterRoleBinding: (clusterId, name) => 
    api.delete(`/k8s/${clusterId}/clusterrolebindings/${name}`)
}

// 审计记录 API（管理员）
export const auditAPI = {
  list: (params) => api.get('/admin/audit-logs', { params }),
  // 导出 CSV（blob 下载）
  export: (params) => api.get('/admin/audit-logs/export', { params, responseType: 'blob' })
}

export default api