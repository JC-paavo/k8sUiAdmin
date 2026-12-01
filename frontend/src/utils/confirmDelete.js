import { ElMessageBox } from 'element-plus'

/**
 * 危险删除操作确认：必须输入与资源名称完全一致的内容才允许删除
 * @param {string} resourceName 资源名称（用户需要输入的内容）
 * @param {string} resourceLabel 资源类型显示名（如 Deployment）
 * @returns {Promise<boolean>} 是否通过确认
 */
export async function confirmDeleteByName(resourceName, resourceLabel = '资源') {
  try {
    await ElMessageBox.prompt(
      `即将删除 ${resourceLabel}「${resourceName}」，该操作不可撤销。请输入资源名称以确认：`,
      '删除确认',
      {
        confirmButtonText: '删除',
        cancelButtonText: '取消',
        type: 'warning',
        inputPlaceholder: resourceName,
        inputValidator: (value) => (value === resourceName ? true : '输入的名称与资源名称不一致，请重新输入')
      }
    )
    return true
  } catch {
    return false
  }
}
