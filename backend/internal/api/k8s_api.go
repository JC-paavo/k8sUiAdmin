package api

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"k8s-ui-admin/internal/k8s"
	"k8s-ui-admin/internal/model"
	"k8s-ui-admin/internal/repository"
	"k8s-ui-admin/internal/service"
)

type K8sAPI struct {
	clusterService *service.ClusterService
}

func NewK8sAPI() *K8sAPI {
	return &K8sAPI{
		clusterService: service.NewClusterService(),
	}
}

func (api *K8sAPI) getCluster(c *gin.Context) (*model.Cluster, error) {
	clusterIDStr := c.Param("cluster_id")
	clusterID, err := strconv.ParseUint(clusterIDStr, 10, 32)
	if err != nil {
		return nil, err
	}
	return api.clusterService.GetClusterByID(uint(clusterID))
}

func (api *K8sAPI) ListNamespaces(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespaces, err := k8s.ListNamespaces(cluster)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, namespaces)
}

func (api *K8sAPI) ListDeployments(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	deployments, err := k8s.ListDeployments(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, deployments)
}

func (api *K8sAPI) GetDeployment(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	deployment, err := k8s.GetDeployment(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, deployment)
}

func (api *K8sAPI) CreateDeployment(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var deployment appsv1.Deployment
	if err := c.ShouldBindJSON(&deployment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateDeployment(cluster, &deployment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Deployment创建成功", "deployment": deployment})
}

func (api *K8sAPI) UpdateDeployment(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var deployment appsv1.Deployment
	if err := c.ShouldBindJSON(&deployment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deployment.Namespace = namespace
	deployment.Name = name

	err = k8s.UpdateDeployment(cluster, &deployment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Deployment更新成功", "deployment": deployment})
}

func (api *K8sAPI) DeleteDeployment(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteDeployment(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Deployment删除成功"})
}

func (api *K8sAPI) ScaleDeployment(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")
	replicasStr := c.Query("replicas")
	replicas, err := strconv.ParseInt(replicasStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "副本数格式错误"})
		return
	}

	err = k8s.ScaleDeployment(cluster, namespace, name, int32(replicas))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Deployment缩放成功"})
}

func (api *K8sAPI) ListStatefulSets(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	sts, err := k8s.ListStatefulSets(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, sts)
}

func (api *K8sAPI) GetStatefulSet(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	statefulSet, err := k8s.GetStatefulSet(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, statefulSet)
}

func (api *K8sAPI) ListDaemonSets(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	daemonSets, err := k8s.ListDaemonSets(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, daemonSets)
}

func (api *K8sAPI) GetClusterResourceUsage(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	usage, err := k8s.GetClusterResourceUsage(cluster)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usage)
}

func (api *K8sAPI) ListNodes(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	page := 1
	pageSize := 10
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if pageSizeStr := c.Query("pageSize"); pageSizeStr != "" {
		if ps, err := strconv.Atoi(pageSizeStr); err == nil && ps > 0 {
			pageSize = ps
		}
	}

	result, err := k8s.ListNodesWithUsage(cluster, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (api *K8sAPI) CreateDaemonSet(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var daemonSet appsv1.DaemonSet
	if err := c.ShouldBindJSON(&daemonSet); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateDaemonSet(cluster, &daemonSet)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "DaemonSet创建成功", "daemonSet": daemonSet})
}

func (api *K8sAPI) UpdateDaemonSet(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var daemonSet appsv1.DaemonSet
	if err := c.ShouldBindJSON(&daemonSet); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	daemonSet.Namespace = namespace
	daemonSet.Name = name

	err = k8s.UpdateDaemonSet(cluster, &daemonSet)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "DaemonSet更新成功", "daemonSet": daemonSet})
}

func (api *K8sAPI) GetDaemonSet(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	daemonSet, err := k8s.GetDaemonSet(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, daemonSet)
}

func (api *K8sAPI) DeleteDaemonSet(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteDaemonSet(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "DaemonSet删除成功"})
}

func (api *K8sAPI) ListServices(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	services, err := k8s.ListServices(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, services)
}

func (api *K8sAPI) GetService(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	service, err := k8s.GetService(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, service)
}

func (api *K8sAPI) CreateService(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var service corev1.Service
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateService(cluster, &service)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Service创建成功", "service": service})
}

func (api *K8sAPI) UpdateService(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var service corev1.Service
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	service.Namespace = namespace
	service.Name = name

	err = k8s.UpdateService(cluster, &service)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Service更新成功", "service": service})
}

func (api *K8sAPI) DeleteService(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteService(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Service删除成功"})
}

func (api *K8sAPI) ListIngresses(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	ingresses, err := k8s.ListIngresses(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ingresses)
}

func (api *K8sAPI) GetIngress(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	ingress, err := k8s.GetIngress(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ingress)
}

func (api *K8sAPI) CreateIngress(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	// 用 map 绑定避免老版本字段（backend.serviceName 等）被 typed 结构体丢弃
	var obj map[string]interface{}
	if err := c.ShouldBindJSON(&obj); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateIngress(cluster, obj)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Ingress创建成功", "ingress": obj})
}

func (api *K8sAPI) UpdateIngress(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	// 用 map 绑定避免老版本字段（backend.serviceName 等）被 typed 结构体丢弃
	var obj map[string]interface{}
	if err := c.ShouldBindJSON(&obj); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.UpdateIngress(cluster, namespace, name, obj)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ingress更新成功", "ingress": obj})
}

func (api *K8sAPI) DeleteIngress(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteIngress(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Ingress删除成功"})
}

func (api *K8sAPI) ListConfigMaps(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	configMaps, err := k8s.ListConfigMaps(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, configMaps)
}

func (api *K8sAPI) GetConfigMap(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	configMap, err := k8s.GetConfigMap(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, configMap)
}

func (api *K8sAPI) CreateConfigMap(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var configMap corev1.ConfigMap
	if err := c.ShouldBindJSON(&configMap); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateConfigMap(cluster, &configMap)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "ConfigMap创建成功", "configMap": configMap})
}

func (api *K8sAPI) UpdateConfigMap(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var configMap corev1.ConfigMap
	if err := c.ShouldBindJSON(&configMap); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	configMap.Namespace = namespace
	configMap.Name = name

	err = k8s.UpdateConfigMap(cluster, &configMap)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ConfigMap更新成功", "configMap": configMap})
}

func (api *K8sAPI) DeleteConfigMap(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteConfigMap(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ConfigMap删除成功"})
}

func (api *K8sAPI) ListSecrets(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	secrets, err := k8s.ListSecrets(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, secrets)
}

func (api *K8sAPI) GetSecret(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	secret, err := k8s.GetSecret(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, secret)
}

func (api *K8sAPI) CreateSecret(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var secret corev1.Secret
	if err := c.ShouldBindJSON(&secret); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateSecret(cluster, &secret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Secret创建成功", "secret": secret})
}

func (api *K8sAPI) UpdateSecret(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var secret corev1.Secret
	if err := c.ShouldBindJSON(&secret); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	secret.Namespace = namespace
	secret.Name = name

	err = k8s.UpdateSecret(cluster, &secret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Secret更新成功", "secret": secret})
}

func (api *K8sAPI) DeleteSecret(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteSecret(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Secret删除成功"})
}

func (api *K8sAPI) ListPods(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	pods, err := k8s.ListPods(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pods)
}

func (api *K8sAPI) GetPod(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	pod, err := k8s.GetPod(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pod)
}

func (api *K8sAPI) DeletePod(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeletePod(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pod删除成功"})
}

func (api *K8sAPI) GetPodEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetPodEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (api *K8sAPI) GetDeploymentEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetDeploymentEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (api *K8sAPI) ListEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	events, err := k8s.ListEvents(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (api *K8sAPI) GetPodLogs(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	podName := c.Param("name")
	containerName := c.DefaultQuery("container", "")

	logs, err := k8s.GetPodLogs(cluster, namespace, podName, containerName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

func (api *K8sAPI) GetServiceEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetServiceEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (api *K8sAPI) GetIngressEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetIngressEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (api *K8sAPI) GetConfigMapEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetConfigMapEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (api *K8sAPI) GetSecretEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetSecretEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (api *K8sAPI) GetStatefulSetEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetStatefulSetEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (api *K8sAPI) GetDaemonSetEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetDaemonSetEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

func (api *K8sAPI) GetDeploymentHistory(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	history, err := k8s.GetDeploymentHistory(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, history)
}

func (api *K8sAPI) GetPodMetrics(c *gin.Context) {
	clusterIDStr := c.Param("cluster_id")
	clusterID, err := strconv.ParseUint(clusterIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	podName := c.Param("name")

	retention := service.MetricsRetentionMinutes()
	cutoff := time.Now().Add(-time.Duration(retention) * time.Minute).Format("2006-01-02 15:04:05")

	var metrics []model.PodMetrics
	err = repository.DB.Where(
		"cluster_id = ? AND namespace = ? AND pod_name = ? AND collected_at >= ?",
		uint(clusterID), namespace, podName, cutoff,
	).Order("collected_at asc").Find(&metrics).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(metrics) == 0 {
		var cluster model.Cluster
		if err := repository.DB.First(&cluster, clusterID).Error; err != nil {
			c.JSON(http.StatusOK, gin.H{"data": []interface{}{}})
			return
		}
		livePoint := fetchLiveMetrics(&cluster, namespace, podName)
		if livePoint == nil {
			c.JSON(http.StatusOK, gin.H{"data": []interface{}{}})
			return
		}
		c.JSON(http.StatusOK, gin.H{"data": []TimelinePoint{*livePoint}})
		return
	}

	type TimelinePoint struct {
		Time   string  `json:"time"`
		CPU    float64 `json:"cpu"`
		Memory float64 `json:"memory"`
	}

	grouped := make(map[string][]model.PodMetrics)
	for _, m := range metrics {
		grouped[m.CollectedAt] = append(grouped[m.CollectedAt], m)
	}

	timeline := make([]TimelinePoint, 0, len(grouped))
	for ts, items := range grouped {
		var totalCPU, totalMem int64
		for _, item := range items {
			totalCPU += item.CPUMillicores
			totalMem += item.MemoryBytes
		}
		timeline = append(timeline, TimelinePoint{
			Time:   ts,
			CPU:    float64(totalCPU) / 1000.0,
			Memory: float64(totalMem) / (1024 * 1024),
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": timeline})
}

type TimelinePoint struct {
	Time   string  `json:"time"`
	CPU    float64 `json:"cpu"`
	Memory float64 `json:"memory"`
}

func fetchLiveMetrics(cluster *model.Cluster, namespace, podName string) *TimelinePoint {
	metricsClient, err := k8s.GetMetricsClient(cluster)
	if err != nil {
		return nil
	}

	podMetricsList, err := metricsClient.MetricsV1beta1().PodMetricses(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "metadata.name=" + podName,
	})
	if err != nil {
		return nil
	}

	for _, pm := range podMetricsList.Items {
		if pm.Name == podName {
			var totalCPU, totalMem int64
			for _, container := range pm.Containers {
				totalCPU += container.Usage.Cpu().MilliValue()
				totalMem += container.Usage.Memory().Value()
			}
			now := time.Now().Format("2006-01-02 15:04:05")
			return &TimelinePoint{
				Time:   now,
				CPU:    float64(totalCPU) / 1000.0,
				Memory: float64(totalMem) / (1024 * 1024),
			}
		}
	}
	return nil
}

func (api *K8sAPI) ExecPod(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	podName := c.Param("name")
	container := c.DefaultQuery("container", "")
	if container == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定容器名称"})
		return
	}

	conn, err := k8s.Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	err = k8s.ExecPod(c.Request.Context(), cluster, namespace, podName, container, []string{"/bin/sh", "-c", "TERM=xterm-256color; export TERM; [ -x /bin/bash ] && exec /bin/bash || exec /bin/sh"}, conn)
	if err != nil {
		log.Printf("Pod exec failed: %v", err)
	}
}

// ------------------------- Gateway API 管理 -------------------------

// gatewayResourceParam 校验并返回 :resource 路径参数，非法时直接写响应
func gatewayResourceParam(c *gin.Context) (string, bool) {
	resource := c.Param("resource")
	if !k8s.ValidGatewayResource(resource) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的 Gateway API 资源类型: " + resource})
		return "", false
	}
	return resource, true
}

// GatewayAPIStatus 检测集群是否安装 Gateway API CRD 及各资源的可用 API 版本
func (api *K8sAPI) GatewayAPIStatus(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	status, err := k8s.GetGatewayAPIStatus(cluster)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, status)
}

// ListGatewayResources 通用列表，:resource ∈ {gateways, httproutes, referencegrants}
func (api *K8sAPI) ListGatewayResources(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}
	resource, ok := gatewayResourceParam(c)
	if !ok {
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	resources, err := k8s.ListGatewayResources(cluster, resource, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resources)
}

// GetGatewayResource 获取单个 Gateway API 资源
func (api *K8sAPI) GetGatewayResource(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}
	resource, ok := gatewayResourceParam(c)
	if !ok {
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	obj, err := k8s.GetGatewayResource(cluster, resource, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, obj)
}

// CreateGatewayResource 创建 Gateway API 资源（map 绑定，unstructured 透传 CRD 字段）
func (api *K8sAPI) CreateGatewayResource(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}
	resource, ok := gatewayResourceParam(c)
	if !ok {
		return
	}

	var obj map[string]interface{}
	if err := c.ShouldBindJSON(&obj); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := k8s.CreateGatewayResource(cluster, resource, obj); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "创建成功", "resource": obj})
}

// UpdateGatewayResource 更新 Gateway API 资源（map 绑定，unstructured 透传 CRD 字段）
func (api *K8sAPI) UpdateGatewayResource(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}
	resource, ok := gatewayResourceParam(c)
	if !ok {
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var obj map[string]interface{}
	if err := c.ShouldBindJSON(&obj); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := k8s.UpdateGatewayResource(cluster, resource, namespace, name, obj); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功", "resource": obj})
}

// DeleteGatewayResource 删除 Gateway API 资源
func (api *K8sAPI) DeleteGatewayResource(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}
	resource, ok := gatewayResourceParam(c)
	if !ok {
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	if err := k8s.DeleteGatewayResource(cluster, resource, namespace, name); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// GetGatewayResourceEvents 查询 Gateway API 资源相关事件
func (api *K8sAPI) GetGatewayResourceEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}
	if _, ok := gatewayResourceParam(c); !ok {
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetGatewayResourceEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// ------------------------- Job handlers -------------------------

// ListJobs 列出 Job（?namespace= 可选）
func (api *K8sAPI) ListJobs(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	jobs, err := k8s.ListJobs(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, jobs)
}

// CreateJob 创建 Job
func (api *K8sAPI) CreateJob(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var job batchv1.Job
	if err := c.ShouldBindJSON(&job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateJob(cluster, &job)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Job创建成功", "job": job})
}

// UpdateJob 更新 Job
func (api *K8sAPI) UpdateJob(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var job batchv1.Job
	if err := c.ShouldBindJSON(&job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	job.Namespace = namespace
	job.Name = name

	err = k8s.UpdateJob(cluster, &job)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Job更新成功", "job": job})
}

// GetJob 获取 Job 详情
func (api *K8sAPI) GetJob(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	job, err := k8s.GetJob(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, job)
}

// DeleteJob 删除 Job
func (api *K8sAPI) DeleteJob(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteJob(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Job删除成功"})
}

// ListJobPods 列出 Job 关联的 Pod（按 job-name 标签过滤）
func (api *K8sAPI) ListJobPods(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	pods, err := k8s.ListJobPods(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pods)
}

// GetJobEvents 获取 Job 事件
func (api *K8sAPI) GetJobEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetJobEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// ------------------------- CronJob handlers -------------------------

// ListCronJobs 列出 CronJob（?namespace= 可选）
func (api *K8sAPI) ListCronJobs(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	cronJobs, err := k8s.ListCronJobs(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cronJobs)
}

// CreateCronJob 创建 CronJob
func (api *K8sAPI) CreateCronJob(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var cronJob batchv1.CronJob
	if err := c.ShouldBindJSON(&cronJob); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateCronJob(cluster, &cronJob)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "CronJob创建成功", "cronJob": cronJob})
}

// UpdateCronJob 更新 CronJob
func (api *K8sAPI) UpdateCronJob(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var cronJob batchv1.CronJob
	if err := c.ShouldBindJSON(&cronJob); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cronJob.Namespace = namespace
	cronJob.Name = name

	err = k8s.UpdateCronJob(cluster, &cronJob)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "CronJob更新成功", "cronJob": cronJob})
}

// GetCronJob 获取 CronJob 详情
func (api *K8sAPI) GetCronJob(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	cronJob, err := k8s.GetCronJob(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cronJob)
}

// DeleteCronJob 删除 CronJob
func (api *K8sAPI) DeleteCronJob(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteCronJob(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "CronJob删除成功"})
}

// SuspendCronJob 挂起/恢复 CronJob（?suspend=true|false）
func (api *K8sAPI) SuspendCronJob(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")
	suspendStr := c.Query("suspend")
	suspend, err := strconv.ParseBool(suspendStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "suspend参数格式错误"})
		return
	}

	err = k8s.SuspendCronJob(cluster, namespace, name, suspend)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if suspend {
		c.JSON(http.StatusOK, gin.H{"message": "CronJob已挂起"})
	} else {
		c.JSON(http.StatusOK, gin.H{"message": "CronJob已恢复调度"})
	}
}

// GetCronJobEvents 获取 CronJob 事件
func (api *K8sAPI) GetCronJobEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetCronJobEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// ------------------------- PVC handlers -------------------------

// ListPVCs 列出 PersistentVolumeClaim（?namespace= 可选）
func (api *K8sAPI) ListPVCs(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	pvcs, err := k8s.ListPVCs(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pvcs)
}

// CreatePVC 创建 PersistentVolumeClaim
func (api *K8sAPI) CreatePVC(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var pvc corev1.PersistentVolumeClaim
	if err := c.ShouldBindJSON(&pvc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreatePVC(cluster, &pvc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "PVC创建成功", "pvc": pvc})
}

// UpdatePVC 更新 PersistentVolumeClaim
func (api *K8sAPI) UpdatePVC(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var pvc corev1.PersistentVolumeClaim
	if err := c.ShouldBindJSON(&pvc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pvc.Namespace = namespace
	pvc.Name = name

	err = k8s.UpdatePVC(cluster, &pvc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "PVC更新成功", "pvc": pvc})
}

// GetPVC 获取 PersistentVolumeClaim 详情
func (api *K8sAPI) GetPVC(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	pvc, err := k8s.GetPVC(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pvc)
}

// DeletePVC 删除 PersistentVolumeClaim
func (api *K8sAPI) DeletePVC(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeletePVC(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "PVC删除成功"})
}

// GetPVCEvents 获取 PVC 事件
func (api *K8sAPI) GetPVCEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetPVCEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// ------------------------- PV handlers（集群级） -------------------------

// ListPVs 列出 PersistentVolume
func (api *K8sAPI) ListPVs(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	pvs, err := k8s.ListPVs(cluster)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pvs)
}

// CreatePV 创建 PersistentVolume
func (api *K8sAPI) CreatePV(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var pv corev1.PersistentVolume
	if err := c.ShouldBindJSON(&pv); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreatePV(cluster, &pv)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "PV创建成功", "pv": pv})
}

// UpdatePV 更新 PersistentVolume
func (api *K8sAPI) UpdatePV(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	var pv corev1.PersistentVolume
	if err := c.ShouldBindJSON(&pv); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	pv.Name = name

	err = k8s.UpdatePV(cluster, &pv)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "PV更新成功", "pv": pv})
}

// GetPV 获取 PersistentVolume 详情
func (api *K8sAPI) GetPV(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	pv, err := k8s.GetPV(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pv)
}

// DeletePV 删除 PersistentVolume
func (api *K8sAPI) DeletePV(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	err = k8s.DeletePV(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "PV删除成功"})
}

// GetPVEvents 获取 PV 事件
func (api *K8sAPI) GetPVEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	events, err := k8s.GetPVEvents(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// ------------------------- StorageClass handlers（集群级） -------------------------

// ListStorageClasses 列出 StorageClass
func (api *K8sAPI) ListStorageClasses(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	storageClasses, err := k8s.ListStorageClasses(cluster)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, storageClasses)
}

// CreateStorageClass 创建 StorageClass
func (api *K8sAPI) CreateStorageClass(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var storageClass storagev1.StorageClass
	if err := c.ShouldBindJSON(&storageClass); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateStorageClass(cluster, &storageClass)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "StorageClass创建成功", "storageClass": storageClass})
}

// UpdateStorageClass 更新 StorageClass
func (api *K8sAPI) UpdateStorageClass(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	var storageClass storagev1.StorageClass
	if err := c.ShouldBindJSON(&storageClass); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	storageClass.Name = name

	err = k8s.UpdateStorageClass(cluster, &storageClass)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "StorageClass更新成功", "storageClass": storageClass})
}

// GetStorageClass 获取 StorageClass 详情
func (api *K8sAPI) GetStorageClass(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	storageClass, err := k8s.GetStorageClass(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, storageClass)
}

// DeleteStorageClass 删除 StorageClass
func (api *K8sAPI) DeleteStorageClass(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	err = k8s.DeleteStorageClass(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "StorageClass删除成功"})
}

// GetStorageClassEvents 获取 StorageClass 事件
func (api *K8sAPI) GetStorageClassEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	name := c.Param("name")

	events, err := k8s.GetStorageClassEvents(cluster, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// ------------------------- ServiceAccount handlers -------------------------

// ListServiceAccounts 列出 ServiceAccount（?namespace= 可选）
func (api *K8sAPI) ListServiceAccounts(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	serviceAccounts, err := k8s.ListServiceAccounts(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, serviceAccounts)
}

// CreateServiceAccount 创建 ServiceAccount
func (api *K8sAPI) CreateServiceAccount(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var sa corev1.ServiceAccount
	if err := c.ShouldBindJSON(&sa); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateServiceAccount(cluster, &sa)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "ServiceAccount创建成功", "serviceAccount": sa})
}

// UpdateServiceAccount 更新 ServiceAccount
func (api *K8sAPI) UpdateServiceAccount(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var sa corev1.ServiceAccount
	if err := c.ShouldBindJSON(&sa); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sa.Namespace = namespace
	sa.Name = name

	err = k8s.UpdateServiceAccount(cluster, &sa)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ServiceAccount更新成功", "serviceAccount": sa})
}

// GetServiceAccount 获取 ServiceAccount 详情
func (api *K8sAPI) GetServiceAccount(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	sa, err := k8s.GetServiceAccount(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, sa)
}

// DeleteServiceAccount 删除 ServiceAccount
func (api *K8sAPI) DeleteServiceAccount(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteServiceAccount(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ServiceAccount删除成功"})
}

// ------------------------- ResourceQuota handlers -------------------------

// ListResourceQuotas 列出 ResourceQuota（?namespace= 可选）
func (api *K8sAPI) ListResourceQuotas(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	quotas, err := k8s.ListResourceQuotas(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, quotas)
}

// CreateResourceQuota 创建 ResourceQuota
func (api *K8sAPI) CreateResourceQuota(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var quota corev1.ResourceQuota
	if err := c.ShouldBindJSON(&quota); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateResourceQuota(cluster, &quota)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "ResourceQuota创建成功", "resourceQuota": quota})
}

// UpdateResourceQuota 更新 ResourceQuota
func (api *K8sAPI) UpdateResourceQuota(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var quota corev1.ResourceQuota
	if err := c.ShouldBindJSON(&quota); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	quota.Namespace = namespace
	quota.Name = name

	err = k8s.UpdateResourceQuota(cluster, &quota)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ResourceQuota更新成功", "resourceQuota": quota})
}

// GetResourceQuota 获取 ResourceQuota 详情
func (api *K8sAPI) GetResourceQuota(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	quota, err := k8s.GetResourceQuota(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, quota)
}

// DeleteResourceQuota 删除 ResourceQuota
func (api *K8sAPI) DeleteResourceQuota(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteResourceQuota(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ResourceQuota删除成功"})
}

// GetResourceQuotaEvents 获取 ResourceQuota 事件
func (api *K8sAPI) GetResourceQuotaEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetResourceQuotaEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

// ------------------------- LimitRange handlers -------------------------

// ListLimitRanges 列出 LimitRange（?namespace= 可选）
func (api *K8sAPI) ListLimitRanges(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.DefaultQuery("namespace", "")

	limitRanges, err := k8s.ListLimitRanges(cluster, namespace)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, limitRanges)
}

// CreateLimitRange 创建 LimitRange
func (api *K8sAPI) CreateLimitRange(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	var limitRange corev1.LimitRange
	if err := c.ShouldBindJSON(&limitRange); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = k8s.CreateLimitRange(cluster, &limitRange)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "LimitRange创建成功", "limitRange": limitRange})
}

// UpdateLimitRange 更新 LimitRange
func (api *K8sAPI) UpdateLimitRange(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	var limitRange corev1.LimitRange
	if err := c.ShouldBindJSON(&limitRange); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	limitRange.Namespace = namespace
	limitRange.Name = name

	err = k8s.UpdateLimitRange(cluster, &limitRange)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "LimitRange更新成功", "limitRange": limitRange})
}

// GetLimitRange 获取 LimitRange 详情
func (api *K8sAPI) GetLimitRange(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	limitRange, err := k8s.GetLimitRange(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, limitRange)
}

// DeleteLimitRange 删除 LimitRange
func (api *K8sAPI) DeleteLimitRange(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	err = k8s.DeleteLimitRange(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "LimitRange删除成功"})
}

// GetLimitRangeEvents 获取 LimitRange 事件
func (api *K8sAPI) GetLimitRangeEvents(c *gin.Context) {
	cluster, err := api.getCluster(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "集群ID格式错误"})
		return
	}

	namespace := c.Param("namespace")
	name := c.Param("name")

	events, err := k8s.GetLimitRangeEvents(cluster, namespace, name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, events)
}

