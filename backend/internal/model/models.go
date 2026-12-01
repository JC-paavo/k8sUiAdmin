package model

import "gorm.io/gorm"

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Username          string               `gorm:"unique;not null" json:"username"`
	Password          string               `gorm:"not null" json:"-"`
	Email             string               `json:"email"`
	Role              string               `gorm:"not null;default:'user'" json:"role"`
	Status            bool                 `gorm:"default:true" json:"status"`
	ClusterPermissions []ClusterPermission `gorm:"foreignKey:UserID"`
}

type Cluster struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Name        string               `gorm:"unique;not null" json:"name"`
	Alias       string               `json:"alias"`
	Server      string               `gorm:"not null" json:"server"`
	Kubeconfig  string               `json:"kubeconfig"`
	CACert      string               `json:"caCert"`
	Token       string               `json:"-"`
	Version     string               `json:"version"`
	Status      string               `gorm:"default:'pending'" json:"status"`
	Description string               `json:"description"`
	Permissions []ClusterPermission  `gorm:"foreignKey:ClusterID"`
}

type ClusterPermission struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	UserID     uint   `gorm:"not null" json:"user_id"`
	ClusterID  uint   `gorm:"not null" json:"cluster_id"`
	Permission string `gorm:"not null" json:"permission"`
	// ResourceType: "*" 表示内置权限（全资源生效），具体资源类型（如 deployments）表示自定义资源级权限
	ResourceType string `gorm:"not null;default:'*'" json:"resource_type"`
	User       User    `gorm:"foreignKey:UserID" json:"user"`
	Cluster    Cluster `gorm:"foreignKey:ClusterID" json:"cluster"`
}

type AuditLog struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	Username    string    `json:"username"` // 冗余存储用户名，用户被删除后审计记录仍可追溯
	ClusterID   uint      `json:"cluster_id"`
	Action      string    `gorm:"not null" json:"action"`
	Resource    string    `json:"resource"`
	ResourceName string   `json:"resource_name"`
	Namespace   string    `json:"namespace"`
	Details     string    `json:"details"`
	User        User      `gorm:"foreignKey:UserID"`
	Cluster     Cluster   `gorm:"foreignKey:ClusterID" json:"cluster,omitempty"`
}

type PodMetrics struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	CollectedAt string  `gorm:"not null;index" json:"collected_at"`
	ClusterID   uint    `gorm:"not null;index" json:"cluster_id"`
	PodName     string  `gorm:"not null;index" json:"pod_name"`
	Namespace   string  `gorm:"not null;index" json:"namespace"`
	CPUMillicores int64 `json:"cpu_millicores"`
	MemoryBytes   int64 `json:"memory_bytes"`
}