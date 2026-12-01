package k8s

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"k8s-ui-admin/internal/model"
)

// legacyCronJobAPIVersion 老版本 CronJob API，K8s < 1.21（batch/v1 于 1.21 才引入）
const legacyCronJobAPIVersion = "batch/v1beta1"

// ParseCronJobAPIVersion 根据集群版本判断 CronJob API 版本
// 简单二分：< 1.21 使用 batch/v1beta1，否则（含版本解析失败）使用 batch/v1
func ParseCronJobAPIVersion(version string) string {
	if m := clusterVersionRE.FindStringSubmatch(version); m != nil {
		if minor, err := strconv.Atoi(m[2]); err == nil && minor < 21 {
			return legacyCronJobAPIVersion
		}
	}
	return "batch/v1"
}

// legacyCronJobGVR 老版本 CronJob 的 GroupVersionResource
var legacyCronJobGVR = schema.GroupVersionResource{
	Group:    "batch",
	Version:  "v1beta1",
	Resource: "cronjobs",
}

// ------------------------- typed 与 unstructured 互转 -------------------------

// cronJobsToTyped 将 unstructured 列表转为 typed batchv1.CronJob
// v1beta1 与 v1 CronJob 结构同构（JobTemplateSpec 内部均为 batchv1 类型），JSON 转换无损
func cronJobsToTyped(items []unstructured.Unstructured) ([]batchv1.CronJob, error) {
	data, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	var result []batchv1.CronJob
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// cronJobToTyped 将单个 unstructured 转为 typed batchv1.CronJob
func cronJobToTyped(u *unstructured.Unstructured) (*batchv1.CronJob, error) {
	data, err := json.Marshal(u.Object)
	if err != nil {
		return nil, err
	}
	var result batchv1.CronJob
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// typedCronJobToUnstructured 将 typed CronJob 转为 unstructured，并覆写为老版本 apiVersion
func typedCronJobToUnstructured(cronJob *batchv1.CronJob) (*unstructured.Unstructured, error) {
	data, err := json.Marshal(cronJob)
	if err != nil {
		return nil, err
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}
	// 老集群只认 batch/v1beta1，apiVersion 必须覆写
	obj["apiVersion"] = legacyCronJobAPIVersion
	obj["kind"] = "CronJob"
	return &unstructured.Unstructured{Object: obj}, nil
}

// ------------------------- 老版本 CRUD（dynamic client）-------------------------

func listCronJobsLegacy(cluster *model.Cluster, namespace string) ([]batchv1.CronJob, error) {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return nil, err
	}

	var list *unstructured.UnstructuredList
	if namespace == "" {
		list, err = client.Resource(legacyCronJobGVR).List(context.TODO(), metav1.ListOptions{})
	} else {
		list, err = client.Resource(legacyCronJobGVR).Namespace(namespace).List(context.TODO(), metav1.ListOptions{})
	}
	if err != nil {
		return nil, err
	}

	return cronJobsToTyped(list.Items)
}

func getCronJobLegacy(cluster *model.Cluster, namespace, name string) (*batchv1.CronJob, error) {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return nil, err
	}

	u, err := client.Resource(legacyCronJobGVR).Namespace(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return cronJobToTyped(u)
}

func createCronJobLegacy(cluster *model.Cluster, cronJob *batchv1.CronJob) error {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return err
	}

	u, err := typedCronJobToUnstructured(cronJob)
	if err != nil {
		return err
	}

	ns := u.GetNamespace()
	if ns == "" {
		ns = "default"
		u.SetNamespace(ns)
	}

	_, err = client.Resource(legacyCronJobGVR).Namespace(ns).Create(context.TODO(), u, metav1.CreateOptions{})
	return err
}

func updateCronJobLegacy(cluster *model.Cluster, cronJob *batchv1.CronJob) error {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return err
	}

	u, err := typedCronJobToUnstructured(cronJob)
	if err != nil {
		return err
	}

	if u.GetNamespace() == "" {
		return fmt.Errorf("CronJob 缺少 namespace")
	}

	_, err = client.Resource(legacyCronJobGVR).Namespace(u.GetNamespace()).Update(context.TODO(), u, metav1.UpdateOptions{})
	return err
}

func deleteCronJobLegacy(cluster *model.Cluster, namespace, name string) error {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return err
	}

	return client.Resource(legacyCronJobGVR).Namespace(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

// suspendCronJobLegacy 挂起/恢复老版本 CronJob（unstructured get → 改 spec.suspend → update）
func suspendCronJobLegacy(cluster *model.Cluster, namespace, name string, suspend bool) error {
	client, err := GetDynamicClient(cluster)
	if err != nil {
		return err
	}

	u, err := client.Resource(legacyCronJobGVR).Namespace(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return err
	}

	spec, ok := u.Object["spec"].(map[string]interface{})
	if !ok {
		spec = map[string]interface{}{}
		u.Object["spec"] = spec
	}
	spec["suspend"] = suspend

	_, err = client.Resource(legacyCronJobGVR).Namespace(namespace).Update(context.TODO(), u, metav1.UpdateOptions{})
	return err
}
