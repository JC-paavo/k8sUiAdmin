package k8s

import (
	"context"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"k8s-ui-admin/internal/model"
)

// RBAC 资源操作（Role/ClusterRole/RoleBinding/ClusterRoleBinding）
// RBAC API 自 v1.8 起稳定为 rbac/v1，无需老版本回退

// ------------------------- Role（命名空间级角色） -------------------------

func ListRoles(cluster *model.Cluster, namespace string) ([]rbacv1.Role, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.RbacV1().Roles(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetRole(cluster *model.Cluster, namespace, name string) (*rbacv1.Role, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	role, err := client.RbacV1().Roles(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	role.TypeMeta = metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "Role"}
	return role, nil
}

func CreateRole(cluster *model.Cluster, role *rbacv1.Role) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.RbacV1().Roles(role.Namespace).Create(context.TODO(), role, metav1.CreateOptions{})
	return err
}

func UpdateRole(cluster *model.Cluster, role *rbacv1.Role) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.RbacV1().Roles(role.Namespace).Update(context.TODO(), role, metav1.UpdateOptions{})
	return err
}

func DeleteRole(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.RbacV1().Roles(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

// ------------------------- ClusterRole（集群级角色） -------------------------

func ListClusterRoles(cluster *model.Cluster) ([]rbacv1.ClusterRole, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.RbacV1().ClusterRoles().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetClusterRole(cluster *model.Cluster, name string) (*rbacv1.ClusterRole, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	clusterRole, err := client.RbacV1().ClusterRoles().Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	clusterRole.TypeMeta = metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "ClusterRole"}
	return clusterRole, nil
}

func CreateClusterRole(cluster *model.Cluster, role *rbacv1.ClusterRole) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.RbacV1().ClusterRoles().Create(context.TODO(), role, metav1.CreateOptions{})
	return err
}

func UpdateClusterRole(cluster *model.Cluster, role *rbacv1.ClusterRole) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.RbacV1().ClusterRoles().Update(context.TODO(), role, metav1.UpdateOptions{})
	return err
}

func DeleteClusterRole(cluster *model.Cluster, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.RbacV1().ClusterRoles().Delete(context.TODO(), name, metav1.DeleteOptions{})
}

// ------------------------- RoleBinding（命名空间级角色绑定） -------------------------

func ListRoleBindings(cluster *model.Cluster, namespace string) ([]rbacv1.RoleBinding, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.RbacV1().RoleBindings(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetRoleBinding(cluster *model.Cluster, namespace, name string) (*rbacv1.RoleBinding, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	roleBinding, err := client.RbacV1().RoleBindings(namespace).Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	roleBinding.TypeMeta = metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "RoleBinding"}
	return roleBinding, nil
}

func CreateRoleBinding(cluster *model.Cluster, binding *rbacv1.RoleBinding) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.RbacV1().RoleBindings(binding.Namespace).Create(context.TODO(), binding, metav1.CreateOptions{})
	return err
}

func UpdateRoleBinding(cluster *model.Cluster, binding *rbacv1.RoleBinding) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.RbacV1().RoleBindings(binding.Namespace).Update(context.TODO(), binding, metav1.UpdateOptions{})
	return err
}

func DeleteRoleBinding(cluster *model.Cluster, namespace, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.RbacV1().RoleBindings(namespace).Delete(context.TODO(), name, metav1.DeleteOptions{})
}

// ------------------------- ClusterRoleBinding（集群级角色绑定） -------------------------

func ListClusterRoleBindings(cluster *model.Cluster) ([]rbacv1.ClusterRoleBinding, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	list, err := client.RbacV1().ClusterRoleBindings().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	return list.Items, nil
}

func GetClusterRoleBinding(cluster *model.Cluster, name string) (*rbacv1.ClusterRoleBinding, error) {
	client, err := GetClient(cluster)
	if err != nil {
		return nil, err
	}

	clusterRoleBinding, err := client.RbacV1().ClusterRoleBindings().Get(context.TODO(), name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	// client-go typed 客户端返回的对象通常不含 TypeMeta，补齐 apiVersion/kind 供前端 YAML 编辑展示
	clusterRoleBinding.TypeMeta = metav1.TypeMeta{APIVersion: "rbac.authorization.k8s.io/v1", Kind: "ClusterRoleBinding"}
	return clusterRoleBinding, nil
}

func CreateClusterRoleBinding(cluster *model.Cluster, binding *rbacv1.ClusterRoleBinding) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.RbacV1().ClusterRoleBindings().Create(context.TODO(), binding, metav1.CreateOptions{})
	return err
}

func UpdateClusterRoleBinding(cluster *model.Cluster, binding *rbacv1.ClusterRoleBinding) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	_, err = client.RbacV1().ClusterRoleBindings().Update(context.TODO(), binding, metav1.UpdateOptions{})
	return err
}

func DeleteClusterRoleBinding(cluster *model.Cluster, name string) error {
	client, err := GetClient(cluster)
	if err != nil {
		return err
	}

	return client.RbacV1().ClusterRoleBindings().Delete(context.TODO(), name, metav1.DeleteOptions{})
}
