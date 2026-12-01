package k8s

import (
	"context"
	"encoding/json"
	"log"
	"strconv"
	"sync"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"

	"k8s-ui-admin/internal/model"
)

func ListDeployments(cluster *model.Cluster, namespace string) ([]appsv1.Deployment, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.AppsV1().Deployments(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetDeployment(cluster *model.Cluster, namespace, name string) (*appsv1.Deployment, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	deployment, err := client.AppsV1().Deployments(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	deployment.TypeMeta = metav1.TypeMeta{APIVersion: "apps/v1", Kind: "Deployment"}
	return deployment, nil
}

func CreateDeployment(cluster *model.Cluster, deployment *appsv1.Deployment) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.AppsV1().Deployments(deployment.Namespace).Create(context.TODO(), deployment, metav1.CreateOptions{})
	return err
}

func UpdateDeployment(cluster *model.Cluster, deployment *appsv1.Deployment) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.AppsV1().Deployments(deployment.Namespace).Update(context.TODO(), deployment, metav1.UpdateOptions{})
	return err
}

func DeleteDeployment(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.AppsV1().Deployments(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func ScaleDeployment(cluster *model.Cluster, namespace, name string, replicas int32) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	deployment, err := client.AppsV1().Deployments(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return err
	}

	deployment.Spec.Replicas = &replicas
	_, err = client.AppsV1().Deployments(namespace).Update(context.TODO(), deployment, metav1.UpdateOptions{})
	return err
}

func ListStatefulSets(cluster *model.Cluster, namespace string) ([]appsv1.StatefulSet, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.AppsV1().StatefulSets(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetStatefulSet(cluster *model.Cluster, namespace, name string) (*appsv1.StatefulSet, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	statefulSet, err := client.AppsV1().StatefulSets(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	statefulSet.TypeMeta = metav1.TypeMeta{APIVersion: "apps/v1", Kind: "StatefulSet"}
	return statefulSet, nil
}

func ListDaemonSets(cluster *model.Cluster, namespace string) ([]appsv1.DaemonSet, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.AppsV1().DaemonSets(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetDaemonSet(cluster *model.Cluster, namespace, name string) (*appsv1.DaemonSet, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	daemonSet, err := client.AppsV1().DaemonSets(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	daemonSet.TypeMeta = metav1.TypeMeta{APIVersion: "apps/v1", Kind: "DaemonSet"}
	return daemonSet, nil
}

func CreateDaemonSet(cluster *model.Cluster, daemonSet *appsv1.DaemonSet) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.AppsV1().DaemonSets(daemonSet.Namespace).Create(context.TODO(), daemonSet, metav1.CreateOptions{})
	return err
}

func UpdateDaemonSet(cluster *model.Cluster, daemonSet *appsv1.DaemonSet) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.AppsV1().DaemonSets(daemonSet.Namespace).Update(context.TODO(), daemonSet, metav1.UpdateOptions{})
	return err
}

func DeleteDaemonSet(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.AppsV1().DaemonSets(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func ListServices(cluster *model.Cluster, namespace string) ([]corev1.Service, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Services(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetService(cluster *model.Cluster, namespace, name string) (*corev1.Service, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	service, err := client.CoreV1().Services(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	service.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "Service"}
	return service, nil
}

func CreateService(cluster *model.Cluster, service *corev1.Service) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().Services(service.Namespace).Create(context.TODO(), service, metav1.CreateOptions{})
	return err
}

func UpdateService(cluster *model.Cluster, service *corev1.Service) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().Services(service.Namespace).Update(context.TODO(), service, metav1.UpdateOptions{})
	return err
}

func DeleteService(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.CoreV1().Services(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func ListIngresses(cluster *model.Cluster, namespace string) ([]map[string]interface{}, error) {
	if ParseIngressAPIVersion(cluster.Version) == legacyIngressAPIVersion {
		return listIngressesLegacy(cluster, namespace)
	}

	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.NetworkingV1().Ingresses(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return v1IngressListToMaps(list.Items)
}

func GetIngress(cluster *model.Cluster, namespace, name string) (map[string]interface{}, error) {
	if ParseIngressAPIVersion(cluster.Version) == legacyIngressAPIVersion {
		return getIngressLegacy(cluster, namespace, name)
	}

	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	ingress, err := client.NetworkingV1().Ingresses(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	ingress.TypeMeta = metav1.TypeMeta{APIVersion: "networking.k8s.io/v1", Kind: "Ingress"}

	return v1IngressToMap(ingress)
}

func CreateIngress(cluster *model.Cluster, obj map[string]interface{}) error {
	if ParseIngressAPIVersion(cluster.Version) == legacyIngressAPIVersion {
		return createIngressLegacy(cluster, normalizeLegacyIngress(obj))
	}

	ingress, err := mapToV1Ingress(obj)
	if err != nil {
		return err
	}

	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.NetworkingV1().Ingresses(ingress.Namespace).Create(context.TODO(), ingress, metav1.CreateOptions{})
	return err
}

func UpdateIngress(cluster *model.Cluster, namespace, name string, obj map[string]interface{}) error {
	// 路径参数优先，覆盖 metadata
	setUnstructuredMetadata(obj, namespace, name)

	if ParseIngressAPIVersion(cluster.Version) == legacyIngressAPIVersion {
		return updateIngressLegacy(cluster, normalizeLegacyIngress(obj))
	}

	ingress, err := mapToV1Ingress(obj)
	if err != nil {
		return err
	}

	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.NetworkingV1().Ingresses(namespace).Update(context.TODO(), ingress, metav1.UpdateOptions{})
	return err
}

func DeleteIngress(cluster *model.Cluster, namespace, name string) error {
	if ParseIngressAPIVersion(cluster.Version) == legacyIngressAPIVersion {
		return deleteIngressLegacy(cluster, namespace, name)
	}

	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.NetworkingV1().Ingresses(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func ListConfigMaps(cluster *model.Cluster, namespace string) ([]corev1.ConfigMap, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().ConfigMaps(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetConfigMap(cluster *model.Cluster, namespace, name string) (*corev1.ConfigMap, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	configMap, err := client.CoreV1().ConfigMaps(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	configMap.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "ConfigMap"}
	return configMap, nil
}

func CreateConfigMap(cluster *model.Cluster, configMap *corev1.ConfigMap) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().ConfigMaps(configMap.Namespace).Create(context.TODO(), configMap, metav1.CreateOptions{})
	return err
}

func UpdateConfigMap(cluster *model.Cluster, configMap *corev1.ConfigMap) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().ConfigMaps(configMap.Namespace).Update(context.TODO(), configMap, metav1.UpdateOptions{})
	return err
}

func DeleteConfigMap(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.CoreV1().ConfigMaps(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func ListSecrets(cluster *model.Cluster, namespace string) ([]corev1.Secret, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Secrets(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetSecret(cluster *model.Cluster, namespace, name string) (*corev1.Secret, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	secret, err := client.CoreV1().Secrets(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	secret.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "Secret"}
	return secret, nil
}

func CreateSecret(cluster *model.Cluster, secret *corev1.Secret) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().Secrets(secret.Namespace).Create(context.TODO(), secret, metav1.CreateOptions{})
	return err
}

func UpdateSecret(cluster *model.Cluster, secret *corev1.Secret) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().Secrets(secret.Namespace).Update(context.TODO(), secret, metav1.UpdateOptions{})
	return err
}

func DeleteSecret(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.CoreV1().Secrets(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func ListPods(cluster *model.Cluster, namespace string) ([]corev1.Pod, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetPod(cluster *model.Cluster, namespace, name string) (*corev1.Pod, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	pod, err := client.CoreV1().Pods(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	pod.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "Pod"}
	return pod, nil
}

func DeletePod(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.CoreV1().Pods(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func GetPodLogs(cluster *model.Cluster, namespace, podName, containerName string) (string, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return "", err
	}

	req := client.CoreV1().Pods(namespace).GetLogs(podName, &corev1.PodLogOptions{
		Container: containerName,
	})

	logs, err := req.Do(context.TODO()).Raw()
	if err != nil {
		return "", err
	}

	return string(logs), nil
}

func ListNamespaces(cluster *model.Cluster) ([]corev1.Namespace, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Namespaces().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

type NodeResourceUsage struct {
	Name                string  `json:"name"`
	IP                  string  `json:"ip"`
	CPUCores            float64 `json:"cpu_cores"`
	CPUCapacity         float64 `json:"cpu_capacity"`
	CPUPercent          float64 `json:"cpu_percent"`
	MemoryMi            float64 `json:"memory_mi"`
	MemoryCapacityMi    float64 `json:"memory_capacity_mi"`
	MemoryPercent       float64 `json:"memory_percent"`
	Status              string  `json:"status"`
	ActualCPUCores      float64 `json:"actual_cpu_cores"`
	ActualMemoryMi      float64 `json:"actual_memory_mi"`
	ActualCPUPercent    float64 `json:"actual_cpu_percent"`
	ActualMemoryPercent float64 `json:"actual_memory_percent"`
	KubeletCertNotAfter string  `json:"kubelet_cert_not_after"` // RFC3339，空表示未知（探测失败/不可达）
}

type ClusterResourceUsage struct {
	Nodes              int                 `json:"nodes"`
	TotalCPUCores      float64             `json:"total_cpu_cores"`
	TotalMemoryMi      float64             `json:"total_memory_mi"`
	AllocatedCPUCores  float64             `json:"allocated_cpu_cores"`
	AllocatedMemoryMi  float64             `json:"allocated_memory_mi"`
	CPUPercent         float64             `json:"cpu_percent"`
	MemoryPercent      float64             `json:"memory_percent"`
	ActualCPUCores     float64             `json:"actual_cpu_cores"`
	ActualMemoryMi     float64             `json:"actual_memory_mi"`
	ActualCPUPercent   float64             `json:"actual_cpu_percent"`
	ActualMemoryPercent float64            `json:"actual_memory_percent"`
	NodeDetails        []NodeResourceUsage `json:"node_details"`
}

func ListNodes(cluster *model.Cluster) ([]corev1.Node, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetClusterResourceUsage(cluster *model.Cluster) (*ClusterResourceUsage, error) {
	nodes, err := ListNodes(cluster)
	if err != nil {
		return nil, err
	}

	usage := &ClusterResourceUsage{
		Nodes: len(nodes),
		NodeDetails: make([]NodeResourceUsage, 0, len(nodes)),
	}

	metricsClient, metricsErr := GetMetricsClient(cluster)
	var nodeMetricsList *metricsv1beta1.NodeMetricsList
	if metricsErr == nil {
		nodeMetricsList, metricsErr = metricsClient.MetricsV1beta1().NodeMetricses().List(context.TODO(), metav1.ListOptions{})
	}
	if metricsErr != nil {
		log.Printf("警告: metrics-server API 不可用，回退到 allocatable 计算: %v", metricsErr)
	}
	useMetrics := metricsErr == nil && nodeMetricsList != nil

	for _, node := range nodes {
		capacityCPU := node.Status.Capacity.Cpu().MilliValue()
		capacityMem := node.Status.Capacity.Memory().Value()

		allocatableCPU := node.Status.Allocatable.Cpu().MilliValue()
		allocatableMem := node.Status.Allocatable.Memory().Value()

		totalCPU := float64(capacityCPU) / 1000
		totalMem := float64(capacityMem) / (1024 * 1024)

		allocCPU := float64(allocatableCPU) / 1000
		allocMem := float64(allocatableMem) / (1024 * 1024)

		var status string
		nodeIP := ""
		for _, condition := range node.Status.Conditions {
			if condition.Type == corev1.NodeReady && condition.Status == corev1.ConditionTrue {
				status = "Ready"
				break
			}
		}
		if status == "" {
			status = "NotReady"
		}
		for _, addr := range node.Status.Addresses {
			if addr.Type == corev1.NodeInternalIP {
				nodeIP = addr.Address
				break
			}
		}
		if nodeIP == "" {
			for _, addr := range node.Status.Addresses {
				if addr.Type == corev1.NodeExternalIP {
					nodeIP = addr.Address
					break
				}
			}
		}

		nodeUsage := NodeResourceUsage{
			Name:             node.Name,
			IP:               nodeIP,
			CPUCores:         allocCPU,
			CPUCapacity:      totalCPU,
			MemoryMi:         allocMem,
			MemoryCapacityMi: totalMem,
			Status:           status,
		}

		if useMetrics {
			for _, nm := range nodeMetricsList.Items {
				if nm.Name == node.Name {
					actualCPU := float64(nm.Usage.Cpu().MilliValue()) / 1000
					actualMem := float64(nm.Usage.Memory().Value()) / (1024 * 1024)
					nodeUsage.ActualCPUCores = actualCPU
					nodeUsage.ActualMemoryMi = actualMem
					nodeUsage.ActualCPUPercent = safePercent(actualCPU, totalCPU)
					nodeUsage.ActualMemoryPercent = safePercent(actualMem, totalMem)
					nodeUsage.CPUPercent = nodeUsage.ActualCPUPercent
					nodeUsage.MemoryPercent = nodeUsage.ActualMemoryPercent
					break
				}
			}
		}

		if !useMetrics || (nodeUsage.ActualCPUCores == 0 && nodeUsage.ActualMemoryMi == 0) {
			nodeUsage.ActualCPUCores = allocCPU
			nodeUsage.ActualMemoryMi = allocMem
			nodeUsage.ActualCPUPercent = safePercent(allocCPU, totalCPU)
			nodeUsage.ActualMemoryPercent = safePercent(allocMem, totalMem)
			nodeUsage.CPUPercent = nodeUsage.ActualCPUPercent
			nodeUsage.MemoryPercent = nodeUsage.ActualMemoryPercent
		}

		usage.TotalCPUCores += totalCPU
		usage.TotalMemoryMi += totalMem
		usage.AllocatedCPUCores += allocCPU
		usage.AllocatedMemoryMi += allocMem
		usage.ActualCPUCores += nodeUsage.ActualCPUCores
		usage.ActualMemoryMi += nodeUsage.ActualMemoryMi
		usage.NodeDetails = append(usage.NodeDetails, nodeUsage)
	}

	usage.CPUPercent = safePercent(usage.ActualCPUCores, usage.TotalCPUCores)
	usage.MemoryPercent = safePercent(usage.ActualMemoryMi, usage.TotalMemoryMi)
	usage.ActualCPUPercent = usage.CPUPercent
	usage.ActualMemoryPercent = usage.MemoryPercent

	// 并发探测各节点 kubelet 服务证书过期时间（直连 nodeIP:10250，不可达时留空）
	var wg sync.WaitGroup
	for i := range usage.NodeDetails {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			node := &usage.NodeDetails[idx]
			if node.IP == "" {
				return
			}
			if notAfter, err := GetKubeletCertExpiry(node.IP); err == nil {
				node.KubeletCertNotAfter = notAfter.UTC().Format(time.RFC3339)
			} else {
				log.Printf("节点 %s kubelet 证书探测失败: %v", node.Name, err)
			}
		}(i)
	}
	wg.Wait()

	return usage, nil
}

func safePercent(used, total float64) float64 {
	if total == 0 {
		return 0
	}
	return used / total * 100
}

func ListEvents(cluster *model.Cluster, namespace string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetPodEvents(cluster *model.Cluster, namespace, podName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + podName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetDeploymentEvents(cluster *model.Cluster, namespace, deploymentName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + deploymentName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetServiceEvents(cluster *model.Cluster, namespace, serviceName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + serviceName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetIngressEvents(cluster *model.Cluster, namespace, ingressName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + ingressName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetConfigMapEvents(cluster *model.Cluster, namespace, configMapName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + configMapName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetSecretEvents(cluster *model.Cluster, namespace, secretName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + secretName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetStatefulSetEvents(cluster *model.Cluster, namespace, statefulSetName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + statefulSetName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetDaemonSetEvents(cluster *model.Cluster, namespace, daemonSetName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + daemonSetName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetResourceAsJSON(resource interface{}) ([]byte, error) {
	return json.MarshalIndent(resource, "", "  ")
}

type NodeListResult struct {
	Total int               `json:"total"`
	Items []NodeResourceUsage `json:"items"`
}

func ListNodesWithUsage(cluster *model.Cluster, page, pageSize int) (*NodeListResult, error) {
	usage, err := GetClusterResourceUsage(cluster)
	if err != nil {
		return nil, err
	}

	total := len(usage.NodeDetails)

	start := (page - 1) * pageSize
	end := start + pageSize
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	items := usage.NodeDetails[start:end]

	return &NodeListResult{
		Total: total,
		Items: items,
	}, nil
}

type DeploymentHistoryItem struct {
	Revision         int64  `json:"revision"`
	CreationTimestamp string `json:"creationTimestamp"`
	Replicas         int32  `json:"replicas"`
	Image            string `json:"image"`
}

func GetDeploymentHistory(cluster *model.Cluster, namespace, name string) ([]DeploymentHistoryItem, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	// 获取Deployment
	deployment, err := client.AppsV1().Deployments(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	// 获取该命名空间下的所有ReplicaSets
	rsList, err := client.AppsV1().ReplicaSets(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	history := make([]DeploymentHistoryItem, 0)
	for _, rs := range rsList.Items {
		// 检查ReplicaSet是否属于该Deployment
		isOwned := false
		for _, ownerRef := range rs.OwnerReferences {
			if ownerRef.UID == deployment.UID {
				isOwned = true
				break
			}
		}

		if !isOwned {
			continue
		}

		// 从annotation中获取revision
		revision := int64(0)
		if rs.Annotations != nil {
			if revStr, exists := rs.Annotations["deployment.kubernetes.io/revision"]; exists {
				if r, err := strconv.ParseInt(revStr, 10, 64); err == nil {
					revision = r
				}
			}
		}

		image := ""
		if len(rs.Spec.Template.Spec.Containers) > 0 {
			image = rs.Spec.Template.Spec.Containers[0].Image
		}

		history = append(history, DeploymentHistoryItem{
			Revision:          revision,
			CreationTimestamp: rs.CreationTimestamp.UTC().Format(time.RFC3339),
			Replicas:          rs.Status.Replicas,
			Image:             image,
		})
	}

	return history, nil
}

// ------------------------- Job（工作负载） -------------------------

func ListJobs(cluster *model.Cluster, namespace string) ([]batchv1.Job, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.BatchV1().Jobs(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetJob(cluster *model.Cluster, namespace, name string) (*batchv1.Job, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	job, err := client.BatchV1().Jobs(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	job.TypeMeta = metav1.TypeMeta{APIVersion: "batch/v1", Kind: "Job"}
	return job, nil
}

func CreateJob(cluster *model.Cluster, job *batchv1.Job) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.BatchV1().Jobs(job.Namespace).Create(context.TODO(), job, metav1.CreateOptions{})
	return err
}

func UpdateJob(cluster *model.Cluster, job *batchv1.Job) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.BatchV1().Jobs(job.Namespace).Update(context.TODO(), job, metav1.UpdateOptions{})
	return err
}

func DeleteJob(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.BatchV1().Jobs(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

// ListJobPods 通过 job-name 标签查询 Job 关联的 Pod 列表
func ListJobPods(cluster *model.Cluster, namespace, jobName string) ([]corev1.Pod, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{
		LabelSelector: "job-name=" + jobName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetJobEvents(cluster *model.Cluster, namespace, jobName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + jobName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

// ------------------------- CronJob（定时任务） -------------------------

func ListCronJobs(cluster *model.Cluster, namespace string) ([]batchv1.CronJob, error) {
	// 老版本集群（< 1.21）自动回退 batch/v1beta1
	if ParseCronJobAPIVersion(cluster.Version) == legacyCronJobAPIVersion {
		return listCronJobsLegacy(cluster, namespace)
	}

	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.BatchV1().CronJobs(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetCronJob(cluster *model.Cluster, namespace, name string) (*batchv1.CronJob, error) {
	// 老版本集群（< 1.21）自动回退 batch/v1beta1
	if ParseCronJobAPIVersion(cluster.Version) == legacyCronJobAPIVersion {
		return getCronJobLegacy(cluster, namespace, name)
	}

	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	cronJob, err := client.BatchV1().CronJobs(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	cronJob.TypeMeta = metav1.TypeMeta{APIVersion: "batch/v1", Kind: "CronJob"}
	return cronJob, nil
}

func CreateCronJob(cluster *model.Cluster, cronJob *batchv1.CronJob) error {
	// 老版本集群（< 1.21）自动回退 batch/v1beta1
	if ParseCronJobAPIVersion(cluster.Version) == legacyCronJobAPIVersion {
		return createCronJobLegacy(cluster, cronJob)
	}

	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.BatchV1().CronJobs(cronJob.Namespace).Create(context.TODO(), cronJob, metav1.CreateOptions{})
	return err
}

func UpdateCronJob(cluster *model.Cluster, cronJob *batchv1.CronJob) error {
	// 老版本集群（< 1.21）自动回退 batch/v1beta1
	if ParseCronJobAPIVersion(cluster.Version) == legacyCronJobAPIVersion {
		return updateCronJobLegacy(cluster, cronJob)
	}

	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.BatchV1().CronJobs(cronJob.Namespace).Update(context.TODO(), cronJob, metav1.UpdateOptions{})
	return err
}

func DeleteCronJob(cluster *model.Cluster, namespace, name string) error {
	// 老版本集群（< 1.21）自动回退 batch/v1beta1
	if ParseCronJobAPIVersion(cluster.Version) == legacyCronJobAPIVersion {
		return deleteCronJobLegacy(cluster, namespace, name)
	}

	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.BatchV1().CronJobs(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

// SuspendCronJob 挂起/恢复 CronJob（get → 修改 spec.suspend → update）
func SuspendCronJob(cluster *model.Cluster, namespace, name string, suspend bool) error {
	// 老版本集群（< 1.21）自动回退 batch/v1beta1
	if ParseCronJobAPIVersion(cluster.Version) == legacyCronJobAPIVersion {
		return suspendCronJobLegacy(cluster, namespace, name, suspend)
	}

	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	cronJob, err := client.BatchV1().CronJobs(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return err
	}

	cronJob.Spec.Suspend = &suspend
	_, err = client.BatchV1().CronJobs(namespace).Update(context.TODO(), cronJob, metav1.UpdateOptions{})
	return err
}

func GetCronJobEvents(cluster *model.Cluster, namespace, cronJobName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + cronJobName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

// ------------------------- PersistentVolumeClaim（存储声明） -------------------------

func ListPVCs(cluster *model.Cluster, namespace string) ([]corev1.PersistentVolumeClaim, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().PersistentVolumeClaims(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetPVC(cluster *model.Cluster, namespace, name string) (*corev1.PersistentVolumeClaim, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	pvc, err := client.CoreV1().PersistentVolumeClaims(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	pvc.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "PersistentVolumeClaim"}
	return pvc, nil
}

func CreatePVC(cluster *model.Cluster, pvc *corev1.PersistentVolumeClaim) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().PersistentVolumeClaims(pvc.Namespace).Create(context.TODO(), pvc, metav1.CreateOptions{})
	return err
}

func UpdatePVC(cluster *model.Cluster, pvc *corev1.PersistentVolumeClaim) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().PersistentVolumeClaims(pvc.Namespace).Update(context.TODO(), pvc, metav1.UpdateOptions{})
	return err
}

func DeletePVC(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.CoreV1().PersistentVolumeClaims(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func GetPVCEvents(cluster *model.Cluster, namespace, pvcName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + pvcName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

// ------------------------- PersistentVolume（持久卷，集群级） -------------------------

func ListPVs(cluster *model.Cluster) ([]corev1.PersistentVolume, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().PersistentVolumes().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetPV(cluster *model.Cluster, name string) (*corev1.PersistentVolume, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	pv, err := client.CoreV1().PersistentVolumes().Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	pv.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "PersistentVolume"}
	return pv, nil
}

func CreatePV(cluster *model.Cluster, pv *corev1.PersistentVolume) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().PersistentVolumes().Create(context.TODO(), pv, metav1.CreateOptions{})
	return err
}

func UpdatePV(cluster *model.Cluster, pv *corev1.PersistentVolume) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().PersistentVolumes().Update(context.TODO(), pv, metav1.UpdateOptions{})
	return err
}

func DeletePV(cluster *model.Cluster, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.CoreV1().PersistentVolumes().Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func GetPVEvents(cluster *model.Cluster, pvName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	// PV 为集群级资源，事件统一从 default 命名空间及全量事件中过滤获取
	list, err := client.CoreV1().Events("").List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + pvName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

// ------------------------- StorageClass（存储类，集群级） -------------------------

func ListStorageClasses(cluster *model.Cluster) ([]storagev1.StorageClass, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.StorageV1().StorageClasses().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetStorageClass(cluster *model.Cluster, name string) (*storagev1.StorageClass, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	sc, err := client.StorageV1().StorageClasses().Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	sc.TypeMeta = metav1.TypeMeta{APIVersion: "storage.k8s.io/v1", Kind: "StorageClass"}
	return sc, nil
}

func CreateStorageClass(cluster *model.Cluster, sc *storagev1.StorageClass) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.StorageV1().StorageClasses().Create(context.TODO(), sc, metav1.CreateOptions{})
	return err
}

func UpdateStorageClass(cluster *model.Cluster, sc *storagev1.StorageClass) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.StorageV1().StorageClasses().Update(context.TODO(), sc, metav1.UpdateOptions{})
	return err
}

func DeleteStorageClass(cluster *model.Cluster, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.StorageV1().StorageClasses().Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func GetStorageClassEvents(cluster *model.Cluster, scName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events("").List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + scName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

// ------------------------- ServiceAccount（服务账号） -------------------------

func ListServiceAccounts(cluster *model.Cluster, namespace string) ([]corev1.ServiceAccount, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().ServiceAccounts(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetServiceAccount(cluster *model.Cluster, namespace, name string) (*corev1.ServiceAccount, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	sa, err := client.CoreV1().ServiceAccounts(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	sa.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "ServiceAccount"}
	return sa, nil
}

func CreateServiceAccount(cluster *model.Cluster, sa *corev1.ServiceAccount) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().ServiceAccounts(sa.Namespace).Create(context.TODO(), sa, metav1.CreateOptions{})
	return err
}

func UpdateServiceAccount(cluster *model.Cluster, sa *corev1.ServiceAccount) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().ServiceAccounts(sa.Namespace).Update(context.TODO(), sa, metav1.UpdateOptions{})
	return err
}

func DeleteServiceAccount(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.CoreV1().ServiceAccounts(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

// ------------------------- ResourceQuota（资源配额） -------------------------

func ListResourceQuotas(cluster *model.Cluster, namespace string) ([]corev1.ResourceQuota, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().ResourceQuotas(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetResourceQuota(cluster *model.Cluster, namespace, name string) (*corev1.ResourceQuota, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	rq, err := client.CoreV1().ResourceQuotas(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	rq.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "ResourceQuota"}
	return rq, nil
}

func CreateResourceQuota(cluster *model.Cluster, rq *corev1.ResourceQuota) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().ResourceQuotas(rq.Namespace).Create(context.TODO(), rq, metav1.CreateOptions{})
	return err
}

func UpdateResourceQuota(cluster *model.Cluster, rq *corev1.ResourceQuota) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().ResourceQuotas(rq.Namespace).Update(context.TODO(), rq, metav1.UpdateOptions{})
	return err
}

func DeleteResourceQuota(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.CoreV1().ResourceQuotas(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func GetResourceQuotaEvents(cluster *model.Cluster, namespace, rqName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + rqName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

// ------------------------- LimitRange（限制范围） -------------------------

func ListLimitRanges(cluster *model.Cluster, namespace string) ([]corev1.LimitRange, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().LimitRanges(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetLimitRange(cluster *model.Cluster, namespace, name string) (*corev1.LimitRange, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	lr, err := client.CoreV1().LimitRanges(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	lr.TypeMeta = metav1.TypeMeta{APIVersion: "v1", Kind: "LimitRange"}
	return lr, nil
}

func CreateLimitRange(cluster *model.Cluster, lr *corev1.LimitRange) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().LimitRanges(lr.Namespace).Create(context.TODO(), lr, metav1.CreateOptions{})
	return err
}

func UpdateLimitRange(cluster *model.Cluster, lr *corev1.LimitRange) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.CoreV1().LimitRanges(lr.Namespace).Update(context.TODO(), lr, metav1.UpdateOptions{})
	return err
}

func DeleteLimitRange(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.CoreV1().LimitRanges(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

func GetLimitRangeEvents(cluster *model.Cluster, namespace, lrName string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + lrName,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}