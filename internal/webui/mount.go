package webui

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// Mount 挂载内嵌管理端 SPA（与 API 同端口，完全独立，不依赖 kernel-ui）。
func Mount(r *gin.Engine) {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return
	}
	static := http.FS(sub)
	r.NoRoute(func(c *gin.Context) {
		if isAPIPath(c.Request.URL.Path) {
			c.JSON(http.StatusNotFound, gin.H{"r_status": false, "r_code": 404, "r_data": "not found"})
			return
		}
		path := strings.TrimPrefix(c.Request.URL.Path, "/")
		if path == "" {
			serveFile(c, static, "index.html")
			return
		}
		if f, err := sub.Open(path); err == nil {
			_ = f.Close()
			c.FileFromFS(path, static)
			return
		}
		serveFile(c, static, "index.html")
	})
	r.GET("/", func(c *gin.Context) { serveFile(c, static, "index.html") })
}

func isAPIPath(p string) bool {
	return strings.HasPrefix(p, "/tool/") ||
		strings.HasPrefix(p, "/generator/") ||
		p == "/health"
}

func serveFile(c *gin.Context, static http.FileSystem, name string) {
	c.FileFromFS(name, static)
}
