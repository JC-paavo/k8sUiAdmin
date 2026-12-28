package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	rbacv1 "k8s.io/api/rbac/v1"

	"k8s-ui-admin/internal/k8s"
)

// RBAC 资源 API（Role/ClusterRole/RoleBinding/ClusterRoleBinding）

// ------------------------- Role handlers -------------------------

// ListRoles 列出 Role（?namespace= 可选）
func (api *K8sAPI) ListRoles(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	roles, err := k8s.ListRoles(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, roles)
}

// CreateRole 创建 Role
func (api *K8sAPI) CreateRole(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var role rbacv1.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateRole(cluster, &role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Role创建成功", "role": role})
}

// UpdateRole 更新 Role
func (api *K8sAPI) UpdateRole(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var role rbacv1.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role.Namespace = namespace
	role.Name = name

	err = k8s.UpdateRole(cluster, &role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role更新成功", "role": role})
}

// GetRole 获取 Role 详情
func (api *K8sAPI) GetRole(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	role, err := k8s.GetRole(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, role)
}

// DeleteRole 删除 Role
func (api *K8sAPI) DeleteRole(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteRole(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Role删除成功"})
}

// ------------------------- ClusterRole handlers -------------------------

// ListClusterRoles 列出 ClusterRole（集群级资源）
func (api *K8sAPI) ListClusterRoles(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	roles, err := k8s.ListClusterRoles(cluster)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, roles)
}

// CreateClusterRole 创建 ClusterRole
func (api *K8sAPI) CreateClusterRole(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var role rbacv1.ClusterRole
	if err := c.ShouldBindJSON(&role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateClusterRole(cluster, &role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "ClusterRole创建成功", "clusterRole": role})
}

// UpdateClusterRole 更新 ClusterRole
func (api *K8sAPI) UpdateClusterRole(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	var role rbacv1.ClusterRole
	if err := c.ShouldBindJSON(&role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role.Name = name

	err = k8s.UpdateClusterRole(cluster, &role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ClusterRole更新成功", "clusterRole": role})
}

// GetClusterRole 获取 ClusterRole 详情
func (api *K8sAPI) GetClusterRole(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	role, err := k8s.GetClusterRole(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, role)
}

// DeleteClusterRole 删除 ClusterRole
func (api *K8sAPI) DeleteClusterRole(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	err = k8s.DeleteClusterRole(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ClusterRole删除成功"})
}

// ------------------------- RoleBinding handlers -------------------------

// ListRoleBindings 列出 RoleBinding（?namespace= 可选）
func (api *K8sAPI) ListRoleBindings(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	bindings, err := k8s.ListRoleBindings(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, bindings)
}

// CreateRoleBinding 创建 RoleBinding
func (api *K8sAPI) CreateRoleBinding(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var binding rbacv1.RoleBinding
	if err := c.ShouldBindJSON(&binding); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateRoleBinding(cluster, &binding)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "RoleBinding创建成功", "roleBinding": binding})
}

// UpdateRoleBinding 更新 RoleBinding
func (api *K8sAPI) UpdateRoleBinding(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var binding rbacv1.RoleBinding
	if err := c.ShouldBindJSON(&binding); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	binding.Namespace = namespace
	binding.Name = name

	err = k8s.UpdateRoleBinding(cluster, &binding)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "RoleBinding更新成功", "roleBinding": binding})
}

// GetRoleBinding 获取 RoleBinding 详情
func (api *K8sAPI) GetRoleBinding(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	binding, err := k8s.GetRoleBinding(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, binding)
}

// DeleteRoleBinding 删除 RoleBinding
func (api *K8sAPI) DeleteRoleBinding(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteRoleBinding(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "RoleBinding删除成功"})
}

// ------------------------- ClusterRoleBinding handlers -------------------------

// ListClusterRoleBindings 列出 ClusterRoleBinding（集群级资源）
func (api *K8sAPI) ListClusterRoleBindings(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	bindings, err := k8s.ListClusterRoleBindings(cluster)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, bindings)
}

// CreateClusterRoleBinding 创建 ClusterRoleBinding
func (api *K8sAPI) CreateClusterRoleBinding(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var binding rbacv1.ClusterRoleBinding
	if err := c.ShouldBindJSON(&binding); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateClusterRoleBinding(cluster, &binding)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "ClusterRoleBinding创建成功", "clusterRoleBinding": binding})
}

// UpdateClusterRoleBinding 更新 ClusterRoleBinding
func (api *K8sAPI) UpdateClusterRoleBinding(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	var binding rbacv1.ClusterRoleBinding
	if err := c.ShouldBindJSON(&binding); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	binding.Name = name

	err = k8s.UpdateClusterRoleBinding(cluster, &binding)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ClusterRoleBinding更新成功", "clusterRoleBinding": binding})
}

// GetClusterRoleBinding 获取 ClusterRoleBinding 详情
func (api *K8sAPI) GetClusterRoleBinding(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	binding, err := k8s.GetClusterRoleBinding(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, binding)
}

// DeleteClusterRoleBinding 删除 ClusterRoleBinding
func (api *K8sAPI) DeleteClusterRoleBinding(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	err = k8s.DeleteClusterRoleBinding(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ClusterRoleBinding删除成功"})
}
