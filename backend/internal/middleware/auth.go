package middleware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"k8s-ui-admin/internal/pkg"
	"k8s-ui-admin/internal/service"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			token = c.Query("token")
		}
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			c.Abort()
			return
		}

		token = strings.TrimPrefix(token, "Bearer ")

		claims, err := pkg.ParseToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "token无效"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"error": "无权限"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// extractResourceType 从路由 FullPath 模板提取资源类型（第 5 段，如 /api/k8s/:cluster_id/<resource>/...）
func extractResourceType(fullPath string) string {
	segs := strings.Split(fullPath, "/")
	if len(segs) >= 5 {
		return segs[4]
	}
	return ""
}

// isClusterLevelReadEndpoint 判断是否为集群级只读端点（不属于任何可授权资源类型）
func isClusterLevelReadEndpoint(fullPath string) bool {
	switch fullPath {
	case "/api/k8s/:cluster_id/namespaces",
		"/api/k8s/:cluster_id/nodes",
		"/api/k8s/:cluster_id/events",
		"/api/k8s/:cluster_id/cluster/resource-usage",
		"/api/k8s/:cluster_id/gatewayapi/status":
		return true
	}
	return false
}

// ClusterPermissionMiddleware 集群资源权限中间件
// permission 为请求级别（read/write）。判定顺序：
// ① 管理员直通；② 内置权限（resource_type='*'，只读/完全权限）全资源放行；
// ③ read 组集群级端点（命名空间/节点/全局事件等）：持有任意权限（内置或自定义）即可；
// ④ 资源级端点：检查该资源类型的自定义权限（自定义读写包含只读）
func ClusterPermissionMiddleware(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			c.Abort()
			return
		}

		role, _ := c.Get("role")
		if role == "admin" {
			c.Next()
			return
		}

		clusterID := c.Param("cluster_id")
		if clusterID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "缺少集群ID"})
			c.Abort()
			return
		}

		var clusterIDUint uint
		_, err := fmt.Sscanf(clusterID, "%d", &clusterIDUint)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
			c.Abort()
			return
		}

		userService := service.NewUserService()

		// ① 内置权限检查（只读/完全权限，全资源生效）
		hasBuiltin, err := userService.CheckClusterPermission(userID.(uint), clusterIDUint, permission)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "权限检查失败"})
			c.Abort()
			return
		}
		if hasBuiltin {
			c.Next()
			return
		}

		// ② 集群级只读端点：持有任意权限（内置或任一自定义）即可访问（集群概览/命名空间/节点等）
		if permission == "read" && isClusterLevelReadEndpoint(c.FullPath()) {
			hasAny, err := userService.HasAnyClusterPermission(userID.(uint), clusterIDUint)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "权限检查失败"})
				c.Abort()
				return
			}
			if hasAny {
				c.Next()
				return
			}
			c.JSON(http.StatusForbidden, gin.H{"error": "无权限访问该集群"})
			c.Abort()
			return
		}

		// ③ 资源级端点：检查该资源类型的自定义权限
		hasCustom, err := userService.CheckCustomPermission(userID.(uint), clusterIDUint, extractResourceType(c.FullPath()), permission)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "权限检查失败"})
			c.Abort()
			return
		}
		if hasCustom {
			c.Next()
			return
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "无权限访问该资源"})
		c.Abort()
	}
}