package controller

import (
	"fmt"
	"path/filepath"
	"strings"

	"sky-takeout-go/internal/config"
	"sky-takeout-go/internal/utils/response"
	"sky-takeout-go/internal/utils/storage"

	"github.com/gin-gonic/gin"
)

type CommonController struct {
	storage storage.Storage
}

func NewCommonController(storage storage.Storage) *CommonController {
	return &CommonController{
		storage: storage,
	}
}

// Upload 处理 multipart/form-data 文件上传 (field name: "file")
func (cc *CommonController) Upload(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, "请选择要上传的文件")
		return
	}
	defer file.Close()

	// 文件大小校验
	if header.Size > config.Cfg.MaxFileSize {
		response.Error(c, fmt.Sprintf("文件大小不能超过 %d MB", config.Cfg.MaxFileSize/1024/1024))
		return
	}

	// 文件类型校验
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := false
	for _, e := range config.Cfg.AllowedExts {
		if ext == e {
			allowed = true
			break
		}
	}
	if !allowed {
		response.Error(c, fmt.Sprintf("不支持的文件格式: %s，允许: %s", ext, strings.Join(config.Cfg.AllowedExts, ", ")))
		return
	}

	url, err := cc.storage.Upload(header.Filename, file)
	if err != nil {
		response.Error(c, "文件上传失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"url": url,
	})
}

// UploadBase64 处理 base64 图片上传
// JSON body: {"file": "data:image/png;base64,..."}
// 兼容前端直接发送 base64 图片的场景
func (cc *CommonController) UploadBase64(c *gin.Context) {
	var req struct {
		File string `json:"file" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, "请提供 base64 图片数据")
		return
	}

	url, err := storage.SaveBase64Data(cc.storage, req.File)
	if err != nil {
		response.Error(c, "图片上传失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"url": url,
	})
}
