// Package common 实现通用文件上传与下载接口。
package common

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"sky-takeout-go/internal/platform/storage"
	"sky-takeout-go/internal/platform/web"

	"github.com/gin-gonic/gin"
)

// Handler 处理文件上传/下载请求。
type Handler struct {
	storage     storage.Storage
	uploadDir   string
	maxFileSize int64
	allowedExts []string
}

// NewHandler 创建通用文件 Handler。
func NewHandler(s storage.Storage, uploadDir string, maxFileSize int64, allowedExts []string) *Handler {
	return &Handler{storage: s, uploadDir: uploadDir, maxFileSize: maxFileSize, allowedExts: allowedExts}
}

// Upload 处理 multipart/form-data 文件上传（字段名 file）。
func (h *Handler) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		web.FailMsg(c, "请选择要上传的文件")
		return
	}
	defer file.Close()

	if header.Size > h.maxFileSize {
		web.FailMsg(c, fmt.Sprintf("文件大小不能超过 %d MB", h.maxFileSize/1024/1024))
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !h.extAllowed(ext) {
		web.FailMsg(c, fmt.Sprintf("不支持的文件格式: %s，允许: %s", ext, strings.Join(h.allowedExts, ", ")))
		return
	}

	url, err := h.storage.Upload(header.Filename, file)
	if err != nil {
		web.FailMsg(c, "文件上传失败: "+err.Error())
		return
	}
	web.Success(c, url)
}

// UploadBase64 处理 base64 图片上传，JSON body: {"file": "data:image/png;base64,..."}。
func (h *Handler) UploadBase64(c *gin.Context) {
	var req struct {
		File string `json:"file" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		web.FailMsg(c, "请提供 base64 图片数据")
		return
	}

	url, err := storage.SaveBase64Data(h.storage, req.File)
	if err != nil {
		web.FailMsg(c, "图片上传失败: "+err.Error())
		return
	}
	web.Success(c, url)
}

// Download 兼容原版前端 /common/download?name=xxx 图片预览接口。
func (h *Handler) Download(c *gin.Context) {
	name := c.Query("name")
	if name == "" {
		web.FailMsg(c, "文件名不能为空")
		return
	}

	if strings.HasPrefix(name, "http://") || strings.HasPrefix(name, "https://") {
		c.Redirect(http.StatusFound, name)
		return
	}

	name = strings.TrimPrefix(name, "/images/")
	name = filepath.Base(name)
	filePath := filepath.Join(h.uploadDir, name)
	if _, err := os.Stat(filePath); err != nil {
		web.FailMsg(c, "文件不存在")
		return
	}
	c.File(filePath)
}

func (h *Handler) extAllowed(ext string) bool {
	for _, e := range h.allowedExts {
		if ext == e {
			return true
		}
	}
	return false
}

// RegisterAdmin 注册管理端通用文件路由到 /admin/common。
func (h *Handler) RegisterAdmin(authed *gin.RouterGroup) {
	g := authed.Group("/common")
	g.POST("/upload", h.Upload)
	g.POST("/upload/base64", h.UploadBase64)
	g.GET("/download", h.Download)
}

// RegisterUser 注册用户端通用文件路由到 /user/common。
func (h *Handler) RegisterUser(authed *gin.RouterGroup) {
	g := authed.Group("/common")
	g.GET("/download", h.Download)
}
