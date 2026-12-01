package service

import (
	"log"
	"os"
	"strconv"
	"time"

	"k8s-ui-admin/internal/model"
	"k8s-ui-admin/internal/repository"
)

// AuditRetentionDays 读取审计日志保留天数（AUDIT_RETENTION_DAYS，默认 10 天，最小 1 天）
func AuditRetentionDays() int {
	v := os.Getenv("AUDIT_RETENTION_DAYS")
	if v == "" {
		return 10
	}
	d, err := strconv.Atoi(v)
	if err != nil || d < 1 {
		return 10
	}
	return d
}

// StartAuditRetentionCleanup 启动审计日志定期清理：
// 启动时立即清理一次，此后每小时执行（清理间隔固定，不作为配置项）
func StartAuditRetentionCleanup() {
	days := AuditRetentionDays()
	log.Printf("审计日志清理：启动，保留=%d天", days)

	go func() {
		cleanupAuditLogs(days)

		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			cleanupAuditLogs(days)
		}
	}()
}

// cleanupAuditLogs 硬删除超过保留期的审计日志（Unscoped 绕过软删除，真正释放磁盘空间）
func cleanupAuditLogs(days int) {
	// CreatedAt 为 "2006-01-02 15:04:05" 格式字符串，字典序比较即时间比较
	cutoff := time.Now().AddDate(0, 0, -days).Format("2006-01-02 15:04:05")
	result := repository.DB.Unscoped().Where("created_at < ?", cutoff).Delete(&model.AuditLog{})
	if result.Error != nil {
		log.Printf("审计日志清理失败: %v", result.Error)
		return
	}
	if result.RowsAffected > 0 {
		log.Printf("审计日志清理: 删除 %d 条过期记录（保留 %d 天）", result.RowsAffected, days)
	}
}
