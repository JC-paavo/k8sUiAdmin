// 可授权资源类型清单（与 ClusterShell 侧边栏菜单 path / 后端 write 路由一一对应）
// 供 ClusterOverview 权限分配下拉 与 ClusterShell 菜单权限过滤 共用
export const RESOURCE_TYPES = [
  { value: 'pods', label: 'Pods' },
  { value: 'deployments', label: 'Deployments' },
  { value: 'statefulsets', label: 'StatefulSets' },
  { value: 'daemonsets', label: 'DaemonSets' },
  { value: 'jobs', label: 'Jobs' },
  { value: 'cronjobs', label: 'CronJobs' },
  { value: 'services', label: 'Services' },
  { value: 'ingresses', label: 'Ingresses' },
  { value: 'gatewayapi', label: 'Gateway API' },
  { value: 'configmaps', label: 'ConfigMaps' },
  { value: 'secrets', label: 'Secrets' },
  { value: 'persistentvolumeclaims', label: 'PVC' },
  { value: 'persistentvolumes', label: 'PV' },
  { value: 'storageclasses', label: 'StorageClass' },
  { value: 'resourcequotas', label: 'ResourceQuota' },
  { value: 'limitranges', label: 'LimitRange' },
  { value: 'serviceaccounts', label: 'ServiceAccount' },
  { value: 'roles', label: 'Roles' },
  { value: 'clusterroles', label: 'ClusterRoles' },
  { value: 'rolebindings', label: 'RoleBindings' },
  { value: 'clusterrolebindings', label: 'ClusterRoleBindings' }
]

// 资源类型 value → 中文/英文名映射（权限 chips 展示用）
export const RESOURCE_TYPE_MAP = RESOURCE_TYPES.reduce((map, item) => {
  map[item.value] = item.label
  return map
}, {})

// 自定义权限级别映射（只读/读写）
export const PERMISSION_LEVEL_LABELS = { read: '只读', write: '读写' }
