package handler

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"forum/internal/service"
)

// BackupHandler exposes admin-only database backup endpoints.
type BackupHandler struct {
	svc *service.BackupService
}

func NewBackupHandler(svc *service.BackupService) *BackupHandler {
	return &BackupHandler{svc: svc}
}

func (h *BackupHandler) List(c *gin.Context) {
	if h.svc == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "msg": "备份服务未启用（检查 MySQL DSN 与备份目录）"})
		return
	}
	files, err := h.svc.List()
	if err != nil {
		slog.Default().Error("list backups failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "读取备份列表失败，请查看服务端日志"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{"list": files}})
}

func (h *BackupHandler) Create(c *gin.Context) {
	if h.svc == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "msg": "备份服务未启用（检查 MySQL DSN 与备份目录）"})
		return
	}
	file, err := h.svc.RunBackup(c.Request.Context())
	if err != nil {
		// 错误详情（可能含 mysqldump stderr / 主机信息）只写日志，不回传客户端
		slog.Default().Error("create backup failed", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "备份失败，请查看服务端日志"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": file})
}

func (h *BackupHandler) Download(c *gin.Context) {
	if h.svc == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": 503, "msg": "备份服务未启用（检查 MySQL DSN 与备份目录）"})
		return
	}
	name := c.Param("name")
	path, err := h.svc.Path(name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "备份文件不存在"})
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	c.File(path)
}
