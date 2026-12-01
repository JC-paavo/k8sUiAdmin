import { authAPI } from './api'

/**
 * 检查当前用户在指定集群对指定资源的访问权限
 * 返回 { hasRead, hasWrite }：
 * - has_read/has_write 为内置权限（只读/完全权限，全资源生效）
 * - custom_permissions 为自定义资源级权限，当前页面资源被授权时合并进对应权限位（write 包含 read）
 * - resourceType 传空时仅返回内置权限判定结果
 */
export async function checkResourcePermission(clusterId, resourceType = '') {
  try {
    const response = await authAPI.checkClusterPermission(clusterId)
    const data = response.data || {}
    let hasRead = !!data.has_read
    let hasWrite = !!data.has_write
    if (resourceType) {
      const mine = (data.custom_permissions || []).filter(p => p.resource_type === resourceType)
      if (mine.length > 0) {
        hasRead = true
        if (mine.some(p => p.permission === 'write')) hasWrite = true
      }
    }
    return { hasRead, hasWrite }
  } catch (error) {
    console.error('检查权限失败:', error)
    return { hasRead: false, hasWrite: false }
  }
}

/**
 * 从集群详情页路由路径提取资源类型
 * 适配命名路由 /clusters/:id/<type>/... 与通用路由 /clusters/:id/resources/<type>/...
 */
export function resourceTypeFromRoute(routePath = '') {
  const m = routePath.match(/^\/clusters\/[^/]+\/(?:resources\/)?([^/]+)/)
  return m ? m[1] : ''
}
