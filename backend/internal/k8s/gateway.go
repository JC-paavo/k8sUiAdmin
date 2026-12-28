package k8s

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"k8s-ui-admin/internal/model"
)

// gatewayAPIGroup Gateway API 的 CRD 组名
const gatewayAPIGroup = "gateway.networking.k8s.io"

// gatewayResourceCandidates 各 Gateway API 资源按 gateway-api 版本演进的候选 API 版本（从新到旧尝试）
// gateway-api >= 1.0: Gateways/HTTPRoutes 为 v1；0.5 - 0.8: v1beta1；ReferenceGrant 始终为 v1beta1
var gatewayResourceCandidates = map[string][]string{
	"gateways":        {"v1", "v1beta1"},
	"httproutes":      {"v1", "v1beta1"},
	"referencegrants": {"v1beta1"},
}

// validGatewayResources :resource 路径参数白名单，防止透传访问任意 CRD
var validGatewayResources = map[string]bool{
	"gateways":        true,
	"httproutes":      true,
	"referencegrants": true,
}

// ValidGatewayResource 校验资源类型是否在白名单内
func ValidGatewayResource(resource string) bool {
	return validGatewayResources[resource]
}

// GatewayAPIStatus Gateway API CRD 检测结果
type GatewayAPIStatus struct {
	Available bool              `json:"available"`
	Versions  map[string]string `json:"versions"`          // 资源复数名 -> 实际可用的 apiVersion
	Message   string            `json:"message,omitempty"` // 不可用时的提示信息
}

// resolveGatewayVersion 通过 discovery 探测单个资源实际可用的 apiVersion（"" 表示不存在）
func resolveGatewayVersion(cluster *model.Cluster, resource string) (string, error) {
	dclient, err := GetDiscoveryClient(cluster)
	if err != nil {
		return "", err
	}

	for _, v := range gatewayResourceCandidates[resource] {
		// 该 group-version 不存在时返回错误，继续尝试更旧的候选版本
		list, err := dclient.ServerResourcesForGroupVersion(gatewayAPIGroup + "/" + v)
		if err != nil {
			continue
		}
		for i := range list.APIResources {
			if list.APIResources[i].Name == resource {
				return v, nil
			}
		}
	}
	return "", nil
}

// GetGatewayAPIStatus 检测集群是否安装 Gateway API CRD，并返回各资源的可用版本
func GetGatewayAPIStatus(cluster *model.Cluster) (*GatewayAPIStatus, error) {
	status := &GatewayAPIStatus{
		Versions: map[string]string{},
	}

	// gateways 是 Gateway API 的核心资源，以它判断整体可用性
	gwVersion, err := resolveGatewayVersion(cluster, "gateways")
	if err != nil {
		return nil, fmt.Errorf("探测 Gateway API 失败: %v", err)
	}

	if gwVersion == "" {
		status.Message = "集群未安装 Gateway API CRD，可执行: " +
			"kubectl apply -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.1.0/standard-install.yaml " +
			"安装后重新检测（详见 https://gateway-api.sigs.k8s.io/）"
		return status, nil
	}

	status.Available = true
	status.Versions["gateways"] = gwVersion

	// HTTPRoute 与 Gateway 通常同版本，独立探测以兼容部分渠道只装了部分 CRD 的情况
	hrVersion, err := resolveGatewayVersion(cluster, "httproutes")
	if err != nil {
		return nil, fmt.Errorf("探测 HTTPRoute 失败: %v", err)
	}
	status.Versions["httproutes"] = hrVersion

	rgVersion, err := resolveGatewayVersion(cluster, "referencegrants")
	if err != nil {
		return nil, fmt.Errorf("探测 ReferenceGrant 失败: %v", err)
	}
	status.Versions["referencegrants"] = rgVersion

	return status, nil
}

// resolveGatewayGVR 组装资源的 GroupVersionResource（每次现查 discovery，避免缓存失效问题）
func resolveGatewayGVR(cluster *model.Cluster, resource string) (schema.GroupVersionResource, error) {
	version, err := resolveGatewayVersion(cluster, resource)
	if err != nil {
		return schema.GroupVersionResource{}, err
	}
	if version == "" {
		return schema.GroupVersionResource{}, fmt.Errorf("集群未安装 %s 的 Gateway API CRD", resource)
	}
	return schema.GroupVersionResource{
		Group:    gatewayAPIGroup,
		Version:  version,
		Resource: resource,
	}, nil
}

// ------------------------- 通用 CRUD（dynamic client，unstructured 透传）-------------------------

// ListGatewayResources 列出 Gateway API 资源，namespace 为空时列出全部命名空间
func ListGatewayResources(cluster *model.Cluster, resource, namespace string) ([]map[string]interface{}, error) {
	gvr, err := resolveGatewayGVR(cluster, resource)
	if err != nil {
		return nil, err
	}

	client, err := GetDynamicClient(cluster)
	if err != nil {
		return nil, err
	}

	var list *unstructured.UnstructuredList
	if namespace == "" {
		list, err = client.Resource(gvr).List(context.TODO(), metav1.ListOptions{})
	} else {
		list, err = client.Resource(gvr).Namespace(namespace).List(context.TODO(), metav1.ListOptions{})
	}
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, 0, len(list.Items))
	for i := range list.Items {
		result = append(result, list.Items[i].Object)
	}
	return result, nil
}

// GetGatewayResource 获取单个 Gateway API 资源
func GetGatewayResource(cluster *model.Cluster, resource, namespace, name string) (map[string]interface{}, error) {
	gvr, err := resolveGatewayGVR(cluster, resource)
	if err != nil {
		return nil, err
	}

	client, err := GetDynamicClient(cluster)
	if err != nil {
		return nil, err
	}

	u, err := client.Resource(gvr).Namespace(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return u.Object, nil
}

// CreateGatewayResource 创建 Gateway API 资源，namespace 为空时默认 default
func CreateGatewayResource(cluster *model.Cluster, resource string, obj map[string]interface{}) error {
	gvr, err := resolveGatewayGVR(cluster, resource)
	if err != nil {
		return err
	}

	client, err := GetDynamicClient(cluster)
	if err != nil {
		return err
	}

	u := &unstructured.Unstructured{Object: obj}
	ns := u.GetNamespace()
	if ns == "" {
		ns = "default"
		u.SetNamespace(ns)
	}

	_, err = client.Resource(gvr).Namespace(ns).Create(context.TODO(), u, metav1.CreateOptions{})
	return err
}

// UpdateGatewayResource 更新 Gateway API 资源，路径参数覆盖 metadata
func UpdateGatewayResource(cluster *model.Cluster, resource, namespace, name string, obj map[string]interface{}) error {
	gvr, err := resolveGatewayGVR(cluster, resource)
	if err != nil {
		return err
	}

	client, err := GetDynamicClient(cluster)
	if err != nil {
		return err
	}

	setUnstructuredMetadata(obj, namespace, name)

	u := &unstructured.Unstructured{Object: obj}
	_, err = client.Resource(gvr).Namespace(namespace).Update(context.TODO(), u, metav1.UpdateOptions{})
	return err
}

// DeleteGatewayResource 删除 Gateway API 资源
func DeleteGatewayResource(cluster *model.Cluster, resource, namespace, name string) error {
	gvr, err := resolveGatewayGVR(cluster, resource)
	if err != nil {
		return err
	}

	client, err := GetDynamicClient(cluster)
	if err != nil {
		return err
	}

	return client.Resource(gvr).Namespace(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

// GetGatewayResourceEvents 查询 Gateway API 资源相关事件（按 involvedObject.name 过滤，与资源类型无关）
func GetGatewayResourceEvents(cluster *model.Cluster, namespace, name string) ([]corev1.Event, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.CoreV1().Events(namespace).List(context.TODO(), metav1.ListOptions{
		FieldSelector: "involvedObject.name=" + name,
	})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}
