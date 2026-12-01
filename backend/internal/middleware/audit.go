package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"k8s-ui-admin/internal/model"
	"k8s-ui-admin/internal/repository"
)

// AuditMiddleware 审计中间件：对写操作（POST/PUT/DELETE）成功后自动记录审计日志
// 适用路由组：/api/k8s/:cluster_id 写路由组、/api/admin 管理路由组
// 记录字段：用户、集群、资源类型、动作（创建/更新/删除）、资源名称、命名空间、时间、详情
func AuditMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 只记录写操作
		if c.Request.Method != http.MethodPost && c.Request.Method != http.MethodPut && c.Request.Method != http.MethodDelete {
			c.Next()
			return
		}

		// 在进入 handler 前提取用户上下文（避免 handler 内部修改）
		var userID uint
		if v, ok := c.Get("user_id"); ok {
			if id, ok := v.(uint); ok {
				userID = id
			}
		}
		username := c.GetString("username")

		// 集群 ID：k8s 路由组为 cluster_id，admin 路由组为 id（如 /clusters/:id）
		clusterID := parseUintParam(c.Param("cluster_id"))
		if clusterID == 0 {
			clusterID = parseUintParam(c.Param("id"))
		}

		// 捕获请求体快照（用于提取资源名称/命名空间），并恢复 Body 供后续 handler 读取
		var bodySnapshot []byte
		if c.Request.Body != nil && strings.Contains(c.Request.Header.Get("Content-Type"), "application/json") {
			bodySnapshot, _ = io.ReadAll(io.LimitReader(c.Request.Body, 16*1024))
			c.Request.Body = io.NopCloser(bytes.NewReader(bodySnapshot))
		}

		c.Next()

		// 仅记录成功（状态码 < 400）的写操作
		if c.Writer.Status() >= http.StatusBadRequest {
			return
		}

		action, details := classifyAuditAction(c.Request.Method, c.FullPath(), c.Request.URL.RawQuery)

		entry := model.AuditLog{
			// 时间格式与 PodMetrics.CollectedAt 保持一致，便于前端展示与按字符串排序
			CreatedAt:    time.Now().Format("2006-01-02 15:04:05"),
			UserID:       userID,
			Username:     username,
			ClusterID:    clusterID,
			Action:       action,
			Resource:     extractAuditResource(c),
			ResourceName: extractAuditResourceName(c, bodySnapshot),
			Namespace:    extractAuditNamespace(c, bodySnapshot),
			Details:      details,
		}

		// 异步写入，避免阻塞响应
		go func(entry model.AuditLog) {
			if err := repository.DB.Create(&entry).Error; err != nil {
				log.Printf("写入审计日志失败: %v", err)
			}
		}(entry)
	}
}

// classifyAuditAction 根据 HTTP 方法与路径归类动作；特殊操作（扩缩容/挂起恢复）补充详情
func classifyAuditAction(method, fullPath, rawQuery string) (action, details string) {
	switch method {
	case http.MethodPost:
		action = "create"
	case http.MethodPut:
		action = "update"
	case http.MethodDelete:
		action = "delete"
	default:
		action = strings.ToLower(method)
	}

	if strings.Contains(fullPath, "/scale") {
		action = "update"
		details = "扩缩容副本数"
	} else if strings.Contains(fullPath, "/suspend") {
		action = "update"
		details = "挂起/恢复: " + rawQuery
	}

	return action, details
}

// extractAuditResource 从请求路径提取资源类型（/api/k8s/<cluster_id>/<resource> 或 /api/admin/<resource>）
func extractAuditResource(c *gin.Context) string {
	path := c.Request.URL.Path

	// Gateway API 使用动态资源参数（gateways/httproutes 等）
	if r := c.Param("resource"); r != "" && strings.HasPrefix(path, "/api/k8s/") {
		return r
	}

	segments := strings.Split(strings.Trim(path, "/"), "/")
	// /api/k8s/<cluster_id>/<resource>/... → 第 4 段；/api/admin/<resource>/... → 第 3 段
	if len(segments) >= 4 && segments[1] == "k8s" {
		return segments[3]
	}
	if len(segments) >= 3 && segments[2] == "admin" {
		return segments[3]
	}
	return ""
}

// extractAuditResourceName 优先取路径参数，POST 类创建操作回退到请求体 metadata.name / name / username
func extractAuditResourceName(c *gin.Context, body []byte) string {
	if name := c.Param("name"); name != "" {
		return name
	}
	if id := c.Param("user_id"); id != "" {
		return id
	}
	if id := c.Param("id"); id != "" {
		return id
	}

	// 从请求体提取（创建集群/用户/权限等场景）
	var bodyMap map[string]interface{}
	if err := json.Unmarshal(body, &bodyMap); err == nil {
		if metadata, ok := bodyMap["metadata"].(map[string]interface{}); ok {
			if name, ok := metadata["name"].(string); ok && name != "" {
				return name
			}
		}
		for _, key := range []string{"name", "username"} {
			if v, ok := bodyMap[key].(string); ok && v != "" {
				return v
			}
		}
	}

	return ""
}

// extractAuditNamespace 优先取路径参数，回退到请求体 metadata.namespace
func extractAuditNamespace(c *gin.Context, body []byte) string {
	if ns := c.Param("namespace"); ns != "" {
		return ns
	}

	var bodyMap map[string]interface{}
	if err := json.Unmarshal(body, &bodyMap); err == nil {
		if metadata, ok := bodyMap["metadata"].(map[string]interface{}); ok {
			if ns, ok := metadata["namespace"].(string); ok && ns != "" {
				return ns
			}
		}
	}

	return ""
}

// parseUintParam 解析无符号整数路径参数，非法值返回 0
func parseUintParam(s string) uint {
	if s == "" {
		return 0
	}
	var v uint64
	if _, err := fmt.Sscanf(s, "%d", &v); err != nil {
		return 0
	}
	return uint(v)
}
