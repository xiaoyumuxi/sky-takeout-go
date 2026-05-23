package storage

import (
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

// Storage 文件存储抽象接口，方便后续接入 S3/OSS
type Storage interface {
	// Upload 保存文件并返回可访问的 URL
	// filename 建议使用原始文件名（实现方可根据需要重命名）
	// reader  文件内容读取器
	Upload(filename string, reader io.Reader) (url string, err error)

	// Delete 根据 URL 删除已上传的文件
	Delete(url string) error
}

// SaveBase64Data 将 base64 data URL 保存到存储后端，返回图片 URL
// dataURL 格式: "data:image/png;base64,xxxx..."
// 如果 dataURL 已经是普通 URL（不以 data: 开头），则直接返回
func SaveBase64Data(s Storage, dataURL string) (string, error) {
	if !strings.HasPrefix(dataURL, "data:") {
		return dataURL, nil
	}

	// 提取 MIME 类型和 base64 数据
	// data:image/png;base64,iVBOR...
	comma := strings.Index(dataURL, ",")
	if comma < 0 {
		return "", fmt.Errorf("invalid data URL")
	}

	mimePart := dataURL[5:comma] // "image/png;base64"
	b64Data := dataURL[comma+1:]

	// 确定扩展名
	var ext string
	switch {
	case strings.Contains(mimePart, "image/png"):
		ext = ".png"
	case strings.Contains(mimePart, "image/jpeg"), strings.Contains(mimePart, "image/jpg"):
		ext = ".jpg"
	case strings.Contains(mimePart, "image/gif"):
		ext = ".gif"
	case strings.Contains(mimePart, "image/webp"):
		ext = ".webp"
	default:
		// 从 mime 中提取子类型作为扩展名
		slash := strings.Index(mimePart, "/")
		if slash >= 0 {
			semi := strings.Index(mimePart, ";")
			if semi < 0 {
				semi = len(mimePart)
			}
			ext = "." + mimePart[slash+1:semi]
		} else {
			ext = ".bin"
		}
	}

	decoded, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return "", fmt.Errorf("decode base64: %w", err)
	}

	filename := fmt.Sprintf("img_%s%s", randString(16), ext)
	url, err := s.Upload(filename, strings.NewReader(string(decoded)))
	if err != nil {
		return "", err
	}

	return url, nil
}
