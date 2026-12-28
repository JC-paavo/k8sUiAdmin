package service

import (
	"errors"
	"log"

	"k8s-ui-admin/internal/k8s"
	"k8s-ui-admin/internal/model"
	"k8s-ui-admin/internal/repository"
)

type ClusterService struct{}

func NewClusterService() *ClusterService {
	return &ClusterService{}
}

func (s *ClusterService) CreateCluster(cluster *model.Cluster) error {
	var existing model.Cluster
	err := repository.DB.Where("name = ?", cluster.Name).First(&existing).Error
	if err == nil {
		return errors.New("集群名称已存在")
	}

	cluster.Status = "pending"
	err = repository.DB.Create(cluster).Error
	if err != nil {
		return err
	}

	version, err := k8s.GetVersion(cluster)
	if err != nil {
		cluster.Status = "error"
		cluster.Version = ""
	} else {
		cluster.Status = "connected"
		cluster.Version = version
	}

	return repository.DB.Save(cluster).Error
}

func (s *ClusterService) GetClusterByID(id uint) (*model.Cluster, error) {
	var cluster model.Cluster
	err := repository.DB.First(&cluster, id).Error
	if err != nil {
		return nil, err
	}
	return &cluster, nil
}

func (s *ClusterService) UpdateCluster(cluster *model.Cluster) error {
	oldCluster, err := s.GetClusterByID(cluster.ID)
	if err != nil {
		return err
	}

	if oldCluster.Name != cluster.Name {
		var existing model.Cluster
		err := repository.DB.Where("name = ? AND id != ?", cluster.Name, cluster.ID).First(&existing).Error
		if err == nil {
			return errors.New("集群名称已存在")
		}
	}

	k8s.RemoveClient(cluster.ID)
	k8s.RemoveDynamicClient(cluster.ID)
	k8s.RemoveDiscoveryClient(cluster.ID)

	err = repository.DB.Save(cluster).Error
	if err != nil {
		return err
	}

	err = k8s.TestConnection(cluster)
	if err != nil {
		cluster.Status = "error"
	} else {
		cluster.Status = "connected"
		version, _ := k8s.GetVersion(cluster)
		cluster.Version = version
	}

	return repository.DB.Save(cluster).Error
}

func (s *ClusterService) DeleteCluster(id uint) error {
	k8s.RemoveClient(id)
	k8s.RemoveDynamicClient(id)
	k8s.RemoveDiscoveryClient(id)
	return repository.DB.Delete(&model.Cluster{}, id).Error
}

func (s *ClusterService) ListClusters() ([]model.Cluster, error) {
	var clusters []model.Cluster
	err := repository.DB.Find(&clusters).Error
	return clusters, err
}

func (s *ClusterService) ListClustersByUser(userID uint) ([]model.Cluster, error) {
	var clusters []model.Cluster
	// 一个用户在同一集群可能有多条权限记录（内置权限 + 自定义资源级权限），JOIN 后需去重，避免集群列表重复展示
	err := repository.DB.Model(&model.Cluster{}).
		Distinct("clusters.*").
		Joins("JOIN cluster_permissions ON clusters.id = cluster_permissions.cluster_id").
		Where("cluster_permissions.user_id = ?", userID).
		Find(&clusters).Error
	return clusters, err
}

func (s *ClusterService) TestClusterConnection(id uint) error {
	cluster, err := s.GetClusterByID(id)
	if err != nil {
		return err
	}

	return k8s.TestConnection(cluster)
}

func (s *ClusterService) RefreshClusterStatus(id uint) error {
	cluster, err := s.GetClusterByID(id)
	if err != nil {
		return err
	}

	k8s.RemoveClient(id)
	k8s.RemoveDynamicClient(id)
	k8s.RemoveDiscoveryClient(id)

	err = k8s.TestConnection(cluster)
	if err != nil {
		cluster.Status = "error"
	} else {
		cluster.Status = "connected"
		version, _ := k8s.GetVersion(cluster)
		cluster.Version = version
	}

	return repository.DB.Save(cluster).Error
}

func (s *ClusterService) RefreshAllClustersStatus() {
	var clusters []model.Cluster
	err := repository.DB.Find(&clusters).Error
	if err != nil {
		log.Printf("刷新集群状态: 获取集群列表失败: %v", err)
		return
	}

	log.Printf("刷新集群状态: 开始刷新 %d 个集群", len(clusters))

	for _, cluster := range clusters {
		err := s.RefreshClusterStatus(cluster.ID)
		if err != nil {
			log.Printf("刷新集群状态: 集群 %s 刷新失败: %v", cluster.Name, err)
		} else {
			var updated model.Cluster
			repository.DB.First(&updated, cluster.ID)
			log.Printf("刷新集群状态: 集群 %s 状态=%s 版本=%s", cluster.Name, updated.Status, updated.Version)
		}
	}

	log.Printf("刷新集群状态: 完成")
}

// AddUserPermission 为用户添加/更新集群权限（内置权限 resourceType 传 "*"，自定义权限传具体资源类型）
// 同一 user+cluster+resource_type 已存在则更新权限级别（幂等）
func (s *ClusterService) AddUserPermission(userID, clusterID uint, permission, resourceType string) error {
	if resourceType == "" {
		resourceType = "*" // 缺省为内置全资源权限，向后兼容老调用
	}
	var existing model.ClusterPermission
	err := repository.DB.Unscoped().Where("user_id = ? AND cluster_id = ? AND resource_type = ?", userID, clusterID, resourceType).First(&existing).Error
	if err == nil {
		// 恢复软删除残留行（deleted_at 置空）并更新权限，避免唯一索引冲突
		return repository.DB.Unscoped().Model(&existing).Updates(map[string]interface{}{
			"permission": permission,
			"deleted_at": nil,
		}).Error
	}

	perm := &model.ClusterPermission{
		UserID:       userID,
		ClusterID:    clusterID,
		Permission:   permission,
		ResourceType: resourceType,
	}

	return repository.DB.Create(perm).Error
}

// RemoveUserPermission 移除用户在集群上的权限（resourceType 为空时删除内置权限，向后兼容老调用）
// 硬删除：避免软删除残留行占用 (user_id, cluster_id, resource_type) 唯一索引
func (s *ClusterService) RemoveUserPermission(userID, clusterID uint, resourceType string) error {
	if resourceType == "" {
		resourceType = "*"
	}
	return repository.DB.Unscoped().Where("user_id = ? AND cluster_id = ? AND resource_type = ?", userID, clusterID, resourceType).Delete(&model.ClusterPermission{}).Error
}

func (s *ClusterService) GetClusterPermissions(clusterID uint) ([]model.ClusterPermission, error) {
	var permissions []model.ClusterPermission
	err := repository.DB.Preload("User").Where("cluster_id = ?", clusterID).Find(&permissions).Error
	return permissions, err
}