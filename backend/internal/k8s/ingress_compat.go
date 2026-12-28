package k8s

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"k8s-ui-admin/internal/model"
)

// legacyIngressAPIVersion 老版本 Ingress API，K8s < 1.19
const legacyIngressAPIVersion = "extensions/v1beta1"

// clusterVersionRE 解析 GitVersion（如 v1.19.3）中的主/次版本号
var clusterVersionRE = regexp.MustCompile(`^v?(\d+)\.(\d+)`)

// ParseIngressAPIVersion 根据集群版本判断 Ingress API 版本
// 简单二分：< 1.19 使用 extensions/v1beta1，否则（含版本解析失败）使用 networking.k8s.io/v1
func ParseIngressAPIVersion(version string) string {
	if m := clusterVersionRE.FindStringSubmatch(version); m != nil {
		if minor, err := strconv.Atoi(m[2]); err == nil && minor < 19 {
			return legacyIngressAPIVersion
		}
	}
	return "networking.k8s.io/v1"
}

// legacyIngressGVR 老版本 Ingress 的 GroupVersionResource
var legacyIngressGVR = schema.GroupVersionResource{
	Group:    "extensions",
	Version:  "v1beta1",
	Resource: "ingresses",
}

// ------------------------- v1 map 与 typed 互转 -------------------------

// v1IngressListToMaps 将 typed Ingress 列表转为通用 JSON 形状，保持新老版本 API 返回结构统一
func v1IngressListToMaps(items []networkingv1.Ingress) ([]map[string]interface{}, error) {
	data, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	var result []map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// v1IngressToMap 将 typed Ingress 转为通用 JSON 形状
func v1IngressToMap(ingress *networkingv1.Ingress) (map[string]interface{}, error) {
	data, err := json.Marshal(ingress)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// mapToV1Ingress 将通用 JSON 形状转为 typed Ingress（等价于 typed 绑定，多余字段被忽略）
func mapToV1Ingress(obj map[string]interface{}) (*networkingv1.Ingress, error) {
	data, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	var ingress networkingv1.Ingress
	if err := json.Unmarshal(data, &ingress); err != nil {
		return nil, err
	}
	return &ingress, nil
}

// setUnstructuredMetadata 用路径参数覆盖 metadata 中的 namespace/name（Gateway API 等通用场景复用）
func setUnstructuredMetadata(obj map[string]interface{}, namespace, name string) {
	meta, ok := obj["metadata"].(map[string]interface{})
	if !ok {
		meta = map[string]interface{}{}
		obj["metadata"] = meta
	}
	meta["namespace"] = namespace
	meta["name"] = name
}

// ------------------------- 老版本结构转换 -------------------------

// normalizeLegacyIngress 将 v1 风格的 Ingress JSON 降级为老版本结构；
// 若输入已是老结构（backend.serviceName/servicePort）则原样返回。
// 转换规则：
//   spec.defaultBackend {service:{name,port:{number}}} -> spec.backend {serviceName, servicePort}
//   path 级 backend 同上，并删除 pathType
func normalizeLegacyIngress(obj map[string]interface{}) map[string]interface{} {
	spec, ok := obj["spec"].(map[string]interface{})
	if !ok {
		spec = map[string]interface{}{}
		obj["spec"] = spec
	}

	if backend, ok := spec["defaultBackend"].(map[string]interface{}); ok {
		spec["backend"] = v1BackendToLegacy(backend)
		delete(spec, "defaultBackend")
	}

	if rules, ok := spec["rules"].([]interface{}); ok {
		for _, r := range rules {
			rule, ok := r.(map[string]interface{})
			if !ok {
				continue
			}
			http, ok := rule["http"].(map[string]interface{})
			if !ok {
				continue
			}
			paths, ok := http["paths"].([]interface{})
			if !ok {
				continue
			}
			for _, p := range paths {
				path, ok := p.(map[string]interface{})
				if !ok {
					continue
				}
				delete(path, "pathType")
				if backend, ok := path["backend"].(map[string]interface{}); ok {
					path["backend"] = v1BackendToLegacy(backend)
				}
			}
		}
	}

	obj["apiVersion"] = legacyIngressAPIVersion
	obj["kind"] = "Ingress"
	return obj
}

// v1BackendToLegacy 将 v1 风格 backend 转为老版本 backend
// v1:   {"service": {"name": "x", "port": {"number": 80}}}
// 老版: {"serviceName": "x", "servicePort": 80}
func v1BackendToLegacy(backend map[string]interface{}) map[string]interface{} {
	// 已是老结构则原样返回
	if _, ok := backend["serviceName"]; ok {
		return backend
	}
	svc, ok := backend["service"].(map[string]interface{})
	if !ok {
		return backend
	}
	legacy := map[string]interface{}{}
	if name, ok := svc["name"].(string); ok {
		legacy["serviceName"] = name
	}
	if port, ok := svc["port"].(map[string]interface{}); ok {
		if num, ok := port["number"]; ok {
			legacy["servicePort"] = num
		}
	}
	return legacy
}

// ------------------------- 老版本 CRUD（dynamic client）-------------------------

func listIngressesLegacy(cluster *model.Cluster, namespace string) ([]map[string]interface{}, error) {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return nil, err
	}

	var list *unstructured.UnstructuredList
	if namespace == "" {
		list, err = client.Resource(legacyIngressGVR).List(context.TODO(), metav1.ListOptions{})
	} else {
		list, err = client.Resource(legacyIngressGVR).Namespace(namespace).List(context.TODO(), metav1.ListOptions{})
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

func getIngressLegacy(cluster *model.Cluster, namespace, name string) (map[string]interface{}, error) {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return nil, err
	}

	u, err := client.Resource(legacyIngressGVR).Namespace(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return u.Object, nil
}

func createIngressLegacy(cluster *model.Cluster, obj map[string]interface{}) error {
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

	_, err = client.Resource(legacyIngressGVR).Namespace(ns).Create(context.TODO(), u, metav1.CreateOptions{})
	return err
}

func updateIngressLegacy(cluster *model.Cluster, obj map[string]interface{}) error {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return err
	}

	u := &unstructured.Unstructured{Object: obj}
	if u.GetNamespace() == "" {
		return fmt.Errorf("Ingress 缺少 namespace")
	}

	_, err = client.Resource(legacyIngressGVR).Namespace(u.GetNamespace()).Update(context.TODO(), u, metav1.UpdateOptions{})
	return err
}

func deleteIngressLegacy(cluster *model.Cluster, namespace, name string) error {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return err
	}

	return client.Resource(legacyIngressGVR).Namespace(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}
