package main

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed dist/*
var distFS embed.FS

func serveFrontend(r *gin.Engine) {
	staticFiles, err := fs.Sub(distFS, "dist")
	if err != nil {
		return
	}

	fileServer := http.FileServer(http.FS(staticFiles))

	r.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.Next()
			return
		}

		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/assets/") {
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		}

		// 先检查文件是否存在
		requestPath := strings.TrimPrefix(path, "/")
		if requestPath == "" {
			requestPath = "."
		}

		file, err := staticFiles.Open(requestPath)
		if err == nil {
			stat, statErr := file.Stat()
			file.Close()
			// 是文件才提供静态文件服务，是目录则 fallback 到 index.html
			if statErr == nil && !stat.IsDir() {
				fileServer.ServeHTTP(c.Writer, c.Request)
				c.Abort()
				return
			}
		}

		// 文件不存在，返回 index.html 支持 SPA 路由
		indexBytes, err := distFS.ReadFile("dist/index.html")
		if err != nil {
			c.String(http.StatusNotFound, "Not Found")
			c.Abort()
			return
		}
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexBytes)
		c.Abort()
	})
}
