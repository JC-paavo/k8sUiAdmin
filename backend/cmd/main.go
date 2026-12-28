package main

import (
	"log"
	"os"
	// "path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"k8s-ui-admin/internal/api"
	"k8s-ui-admin/internal/middleware"
	"k8s-ui-admin/internal/repository"
	"k8s-ui-admin/internal/service"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}
}

func main() {
	// 优先使用当前目录下的数据库文件，避免环境变量干扰
	dbPath := "k8s_ui_admin.db"
	if os.Getenv("DB_PATH") == "" {
		log.Printf("DB_PATH not set, using default path: %s", dbPath)
	} else {
		dbPath = os.Getenv("DB_PATH")
		log.Printf("Using database file: %s", dbPath)
	}
	// wd, err := os.Getwd()
	// if err != nil {
	// 	log.Printf("Warning: Failed to get working directory: %v", err)
	// 	wd = "."
	// }

	// fullPath := filepath.Join(wd, dbPath)
	// log.Printf("Using database file: %s", fullPath)

	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		adminPassword = "admin"
		log.Printf("Warning: ADMIN_PASSWORD not set, using default password 'admin'")
	}

	err := repository.InitDB(dbPath, adminPassword)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}
		c.Next()
	})

	userAPI := api.NewUserAPI()
	clusterAPI := api.NewClusterAPI()
	k8sAPI := api.NewK8sAPI()
	auditAPI := api.NewAuditAPI()
	clusterService := service.NewClusterService()

	r.POST("/api/login", userAPI.Login)

	auth := r.Group("/api")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/user", userAPI.GetUser)
		auth.POST("/user/change-password", userAPI.ChangePassword)
		auth.GET("/user/permissions", userAPI.GetUserClusterPermissions)
		auth.GET("/user/clusters/:cluster_id/permission", userAPI.CheckClusterPermission)

		auth.GET("/clusters", clusterAPI.ListClusters)
		auth.GET("/clusters/:id", clusterAPI.GetCluster)
		auth.GET("/clusters/:id/certificates", clusterAPI.GetClusterCertificates)
		auth.POST("/clusters/test/:id", clusterAPI.TestConnection)
		auth.POST("/clusters/refresh/:id", clusterAPI.RefreshStatus)

		admin := auth.Group("/admin")
		admin.Use(middleware.AdminMiddleware())
		admin.Use(middleware.AuditMiddleware()) // 记录管理员写操作（用户/集群/权限管理）
		{
			admin.POST("/users", userAPI.CreateUser)
			admin.GET("/users", userAPI.ListUsers)
			admin.GET("/users/:id", userAPI.GetUserByAdmin)
			admin.PUT("/users/:id", userAPI.UpdateUser)
			admin.DELETE("/users/:id", userAPI.DeleteUser)

			admin.POST("/clusters", clusterAPI.CreateCluster)
			admin.PUT("/clusters/:id", clusterAPI.UpdateCluster)
			admin.DELETE("/clusters/:id", clusterAPI.DeleteCluster)
			admin.GET("/clusters/:id/permissions", clusterAPI.GetClusterPermissions)
			admin.POST("/clusters/:id/permissions", clusterAPI.AddUserPermission)
			admin.DELETE("/clusters/:id/permissions/:user_id", clusterAPI.RemoveUserPermission)

			// 审计记录查询与导出
			admin.GET("/audit-logs", auditAPI.ListAuditLogs)
			admin.GET("/audit-logs/export", auditAPI.ExportAuditLogs)
		}

		read := auth.Group("/k8s/:cluster_id")
		read.Use(middleware.ClusterPermissionMiddleware("read"))
		{
			read.GET("/namespaces", k8sAPI.ListNamespaces)
			read.GET("/cluster/resource-usage", k8sAPI.GetClusterResourceUsage)
			read.GET("/nodes", k8sAPI.ListNodes)
			read.GET("/deployments", k8sAPI.ListDeployments)
			read.GET("/deployments/:namespace/:name", k8sAPI.GetDeployment)
			read.GET("/deployments/:namespace/:name/events", k8sAPI.GetDeploymentEvents)
			read.GET("/deployments/:namespace/:name/history", k8sAPI.GetDeploymentHistory)
			read.GET("/statefulsets", k8sAPI.ListStatefulSets)
			read.GET("/statefulsets/:namespace/:name", k8sAPI.GetStatefulSet)
			read.GET("/statefulsets/:namespace/:name/events", k8sAPI.GetStatefulSetEvents)
			read.GET("/daemonsets", k8sAPI.ListDaemonSets)
			read.GET("/daemonsets/:namespace/:name", k8sAPI.GetDaemonSet)
			read.GET("/daemonsets/:namespace/:name/events", k8sAPI.GetDaemonSetEvents)
			read.GET("/services", k8sAPI.ListServices)
			read.GET("/services/:namespace/:name", k8sAPI.GetService)
			read.GET("/services/:namespace/:name/events", k8sAPI.GetServiceEvents)
			read.GET("/ingresses", k8sAPI.ListIngresses)
			read.GET("/ingresses/:namespace/:name", k8sAPI.GetIngress)
			read.GET("/ingresses/:namespace/:name/events", k8sAPI.GetIngressEvents)
			read.GET("/configmaps", k8sAPI.ListConfigMaps)
			read.GET("/configmaps/:namespace/:name", k8sAPI.GetConfigMap)
			read.GET("/configmaps/:namespace/:name/events", k8sAPI.GetConfigMapEvents)
			read.GET("/secrets", k8sAPI.ListSecrets)
			read.GET("/secrets/:namespace/:name", k8sAPI.GetSecret)
			read.GET("/secrets/:namespace/:name/events", k8sAPI.GetSecretEvents)
			read.GET("/pods", k8sAPI.ListPods)
			read.GET("/pods/:namespace/:name", k8sAPI.GetPod)
			read.GET("/pods/:namespace/:name/logs", k8sAPI.GetPodLogs)
			read.GET("/pods/:namespace/:name/metrics", k8sAPI.GetPodMetrics)
			read.GET("/pods/:namespace/:name/events", k8sAPI.GetPodEvents)
			read.GET("/pods/:namespace/:name/exec", k8sAPI.ExecPod)
			read.GET("/events", k8sAPI.ListEvents)
			// Job / CronJob（工作负载）
			read.GET("/jobs", k8sAPI.ListJobs)
			read.GET("/jobs/:namespace/:name", k8sAPI.GetJob)
			read.GET("/jobs/:namespace/:name/events", k8sAPI.GetJobEvents)
			read.GET("/jobs/:namespace/:name/pods", k8sAPI.ListJobPods)
			read.GET("/cronjobs", k8sAPI.ListCronJobs)
			read.GET("/cronjobs/:namespace/:name", k8sAPI.GetCronJob)
			read.GET("/cronjobs/:namespace/:name/events", k8sAPI.GetCronJobEvents)
			// PVC / PV / StorageClass（存储）
			read.GET("/persistentvolumeclaims", k8sAPI.ListPVCs)
			read.GET("/persistentvolumeclaims/:namespace/:name", k8sAPI.GetPVC)
			read.GET("/persistentvolumeclaims/:namespace/:name/events", k8sAPI.GetPVCEvents)
			read.GET("/persistentvolumes", k8sAPI.ListPVs)
			read.GET("/persistentvolumes/:name", k8sAPI.GetPV)
			read.GET("/persistentvolumes/:name/events", k8sAPI.GetPVEvents)
			read.GET("/storageclasses", k8sAPI.ListStorageClasses)
			read.GET("/storageclasses/:name", k8sAPI.GetStorageClass)
			read.GET("/storageclasses/:name/events", k8sAPI.GetStorageClassEvents)
			// ServiceAccount / ResourceQuota / LimitRange（配额与账号）
			read.GET("/serviceaccounts", k8sAPI.ListServiceAccounts)
			read.GET("/serviceaccounts/:namespace/:name", k8sAPI.GetServiceAccount)
			read.GET("/resourcequotas", k8sAPI.ListResourceQuotas)
			read.GET("/resourcequotas/:namespace/:name", k8sAPI.GetResourceQuota)
			read.GET("/resourcequotas/:namespace/:name/events", k8sAPI.GetResourceQuotaEvents)
			read.GET("/limitranges", k8sAPI.ListLimitRanges)
			read.GET("/limitranges/:namespace/:name", k8sAPI.GetLimitRange)
			read.GET("/limitranges/:namespace/:name/events", k8sAPI.GetLimitRangeEvents)
			// Gateway API（CRD，discovery 检测可用性，status 为静态路径与 :resource 参数路由共存）
			read.GET("/gatewayapi/status", k8sAPI.GatewayAPIStatus)
			read.GET("/gatewayapi/:resource", k8sAPI.ListGatewayResources)
			read.GET("/gatewayapi/:resource/:namespace/:name", k8sAPI.GetGatewayResource)
			read.GET("/gatewayapi/:resource/:namespace/:name/events", k8sAPI.GetGatewayResourceEvents)
			// RBAC（权限与访问：Role/ClusterRole/RoleBinding/ClusterRoleBinding）
			read.GET("/roles", k8sAPI.ListRoles)
			read.GET("/roles/:namespace/:name", k8sAPI.GetRole)
			read.GET("/clusterroles", k8sAPI.ListClusterRoles)
			read.GET("/clusterroles/:name", k8sAPI.GetClusterRole)
			read.GET("/rolebindings", k8sAPI.ListRoleBindings)
			read.GET("/rolebindings/:namespace/:name", k8sAPI.GetRoleBinding)
			read.GET("/clusterrolebindings", k8sAPI.ListClusterRoleBindings)
			read.GET("/clusterrolebindings/:name", k8sAPI.GetClusterRoleBinding)
		}

		write := auth.Group("/k8s/:cluster_id")
		write.Use(middleware.ClusterPermissionMiddleware("write"))
		write.Use(middleware.AuditMiddleware()) // 记录集群资源写操作（创建/更新/删除）
		{
			write.POST("/deployments", k8sAPI.CreateDeployment)
			write.PUT("/deployments/:namespace/:name", k8sAPI.UpdateDeployment)
			write.DELETE("/deployments/:namespace/:name", k8sAPI.DeleteDeployment)
			write.POST("/deployments/:namespace/:name/scale", k8sAPI.ScaleDeployment)

			write.POST("/daemonsets", k8sAPI.CreateDaemonSet)
			write.PUT("/daemonsets/:namespace/:name", k8sAPI.UpdateDaemonSet)
			write.DELETE("/daemonsets/:namespace/:name", k8sAPI.DeleteDaemonSet)

			write.POST("/services", k8sAPI.CreateService)
			write.PUT("/services/:namespace/:name", k8sAPI.UpdateService)
			write.DELETE("/services/:namespace/:name", k8sAPI.DeleteService)

			write.POST("/ingresses", k8sAPI.CreateIngress)
			write.PUT("/ingresses/:namespace/:name", k8sAPI.UpdateIngress)
			write.DELETE("/ingresses/:namespace/:name", k8sAPI.DeleteIngress)

			write.POST("/configmaps", k8sAPI.CreateConfigMap)
			write.PUT("/configmaps/:namespace/:name", k8sAPI.UpdateConfigMap)
			write.DELETE("/configmaps/:namespace/:name", k8sAPI.DeleteConfigMap)

			write.POST("/secrets", k8sAPI.CreateSecret)
			write.PUT("/secrets/:namespace/:name", k8sAPI.UpdateSecret)
			write.DELETE("/secrets/:namespace/:name", k8sAPI.DeleteSecret)

			write.DELETE("/pods/:namespace/:name", k8sAPI.DeletePod)
			// Job / CronJob 写操作
			write.POST("/jobs", k8sAPI.CreateJob)
			write.PUT("/jobs/:namespace/:name", k8sAPI.UpdateJob)
			write.DELETE("/jobs/:namespace/:name", k8sAPI.DeleteJob)
			write.POST("/cronjobs", k8sAPI.CreateCronJob)
			write.PUT("/cronjobs/:namespace/:name", k8sAPI.UpdateCronJob)
			write.DELETE("/cronjobs/:namespace/:name", k8sAPI.DeleteCronJob)
			write.POST("/cronjobs/:namespace/:name/suspend", k8sAPI.SuspendCronJob)
			// PVC / PV / StorageClass 写操作
			write.POST("/persistentvolumeclaims", k8sAPI.CreatePVC)
			write.PUT("/persistentvolumeclaims/:namespace/:name", k8sAPI.UpdatePVC)
			write.DELETE("/persistentvolumeclaims/:namespace/:name", k8sAPI.DeletePVC)
			write.POST("/persistentvolumes", k8sAPI.CreatePV)
			write.PUT("/persistentvolumes/:name", k8sAPI.UpdatePV)
			write.DELETE("/persistentvolumes/:name", k8sAPI.DeletePV)
			write.POST("/storageclasses", k8sAPI.CreateStorageClass)
			write.PUT("/storageclasses/:name", k8sAPI.UpdateStorageClass)
			write.DELETE("/storageclasses/:name", k8sAPI.DeleteStorageClass)
			// ServiceAccount / ResourceQuota / LimitRange 写操作
			write.POST("/serviceaccounts", k8sAPI.CreateServiceAccount)
			write.PUT("/serviceaccounts/:namespace/:name", k8sAPI.UpdateServiceAccount)
			write.DELETE("/serviceaccounts/:namespace/:name", k8sAPI.DeleteServiceAccount)
			write.POST("/resourcequotas", k8sAPI.CreateResourceQuota)
			write.PUT("/resourcequotas/:namespace/:name", k8sAPI.UpdateResourceQuota)
			write.DELETE("/resourcequotas/:namespace/:name", k8sAPI.DeleteResourceQuota)
			write.POST("/limitranges", k8sAPI.CreateLimitRange)
			write.PUT("/limitranges/:namespace/:name", k8sAPI.UpdateLimitRange)
			write.DELETE("/limitranges/:namespace/:name", k8sAPI.DeleteLimitRange)
			// Gateway API 写操作
			write.POST("/gatewayapi/:resource", k8sAPI.CreateGatewayResource)
			write.PUT("/gatewayapi/:resource/:namespace/:name", k8sAPI.UpdateGatewayResource)
			write.DELETE("/gatewayapi/:resource/:namespace/:name", k8sAPI.DeleteGatewayResource)
			// RBAC 写操作
			write.POST("/roles", k8sAPI.CreateRole)
			write.PUT("/roles/:namespace/:name", k8sAPI.UpdateRole)
			write.DELETE("/roles/:namespace/:name", k8sAPI.DeleteRole)
			write.POST("/clusterroles", k8sAPI.CreateClusterRole)
			write.PUT("/clusterroles/:name", k8sAPI.UpdateClusterRole)
			write.DELETE("/clusterroles/:name", k8sAPI.DeleteClusterRole)
			write.POST("/rolebindings", k8sAPI.CreateRoleBinding)
			write.PUT("/rolebindings/:namespace/:name", k8sAPI.UpdateRoleBinding)
			write.DELETE("/rolebindings/:namespace/:name", k8sAPI.DeleteRoleBinding)
			write.POST("/clusterrolebindings", k8sAPI.CreateClusterRoleBinding)
			write.PUT("/clusterrolebindings/:name", k8sAPI.UpdateClusterRoleBinding)
			write.DELETE("/clusterrolebindings/:name", k8sAPI.DeleteClusterRoleBinding)
		}
	}

	serveFrontend(r)

	// 启动时刷新所有集群状态，确保采集器能采集到 connected 状态的集群
	clusterService.RefreshAllClustersStatus()

	service.StartMetricsCollector()
	service.StartAuditRetentionCleanup() // 审计日志按保留天数自动清理

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	err = r.Run(":" + port)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
