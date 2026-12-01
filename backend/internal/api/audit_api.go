package api

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"k8s-ui-admin/internal/model"
	"k8s-ui-admin/internal/repository"
)

// AuditAPI 审计记录 API（管理员）
type AuditAPI struct {
}

func NewAuditAPI() *AuditAPI {
	return &AuditAPI{}
}

// buildAuditQuery 构建审计日志过滤查询（列表与导出共用）
func (api *AuditAPI) buildAuditQuery(c *gin.Context) *gorm.DB {
	query := repository.DB.Model(&model.AuditLog{})

	// 按集群过滤
	if v := c.Query("cluster_id"); v != "" {
		if id, err := strconv.Atoi(v); err == nil {
			query = query.Where("cluster_id = ?", id)
		}
	}

	// 按动作过滤（create/update/delete）
	if v := c.Query("action"); v != "" {
		query = query.Where("action = ?", v)
	}

	// 按资源类型过滤
	if v := c.Query("resource"); v != "" {
		query = query.Where("resource = ?", v)
	}

	// 关键字：用户名 / 资源名称模糊匹配
	if v := c.Query("keyword"); v != "" {
		kw := "%" + v + "%"
		query = query.Where("username LIKE ? OR resource_name LIKE ?", kw, kw)
	}

	// 按时间范围过滤（CreatedAt 为 "2006-01-02 15:04:05" 格式字符串，字典序即时间序）
	if v := c.Query("start_time"); v != "" {
		query = query.Where("created_at >= ?", v)
	}
	if v := c.Query("end_time"); v != "" {
		query = query.Where("created_at <= ?", v)
	}

	return query
}

// ListAuditLogs 分页查询审计日志（含用户与集群信息）
func (api *AuditAPI) ListAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	query := api.buildAuditQuery(c)

	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var logs []model.AuditLog
	if err := query.Preload("User").Preload("Cluster").
		Order("created_at DESC, id DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).
		Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 脱敏：审计列表仅展示集群名称，不返回 kubeconfig 等敏感凭证
	for i := range logs {
		logs[i].Cluster.Kubeconfig = ""
		logs[i].Cluster.CACert = ""
	}

	c.JSON(http.StatusOK, gin.H{
		"items":    logs,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// ExportAuditLogs 导出审计日志 CSV（不分页）
// 导出范围：ids 参数（勾选记录导出，忽略其他筛选）优先，否则应用与列表相同的过滤条件
func (api *AuditAPI) ExportAuditLogs(c *gin.Context) {
	query := repository.DB.Model(&model.AuditLog{})

	// 勾选记录导出：仅导出指定 ID 的记录
	if idsParam := c.Query("ids"); idsParam != "" {
		var ids []uint
		for _, s := range strings.Split(idsParam, ",") {
			if id, err := strconv.ParseUint(strings.TrimSpace(s), 10, 32); err == nil {
				ids = append(ids, uint(id))
			}
		}
		if len(ids) > 0 {
			query = query.Where("id IN ?", ids)
		}
	} else {
		query = api.buildAuditQuery(c)
	}

	var logs []model.AuditLog
	if err := query.Preload("User").Preload("Cluster").
		Order("created_at DESC, id DESC").
		Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	filename := fmt.Sprintf("audit_logs_%s.csv", time.Now().Format("20060102_150405"))
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Header("Content-Type", "text/csv; charset=utf-8")

	// 写入 UTF-8 BOM，便于 Excel 正确识别中文
	if _, err := c.Writer.WriteString("\xEF\xBB\xBF"); err != nil {
		return
	}

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	// 表头
	if err := writer.Write([]string{"时间", "用户", "集群", "资源类型", "动作", "资源名称", "命名空间", "详情"}); err != nil {
		return
	}

	// 数据行
	for _, log := range logs {
		clusterName := "-"
		if log.Cluster.Name != "" {
			clusterName = log.Cluster.Name
		}
		username := log.Username
		if username == "" && log.User.Username != "" {
			username = log.User.Username
		}
		row := []string{
			log.CreatedAt,
			username,
			clusterName,
			log.Resource,
			log.Action,
			log.ResourceName,
			log.Namespace,
			log.Details,
		}
		if err := writer.Write(row); err != nil {
			return
		}
	}
}
