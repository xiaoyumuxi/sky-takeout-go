// Package storage 提供文件存储抽象，便于后续接入 S3/OSS。
package storage

import (
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

// Storage 文件存储抽象接口。
type Storage interface {
	// Upload 保存文件并返回可访问的 URL。
	Upload(filename string, reader io.Reader) (url string, err error)
	// Delete 根据 URL 删除已上传的文件。
	Delete(url string) error
}

// SaveBase64Data 将 base64 data URL 保存到存储后端，返回图片 URL。
// dataURL 格式: "data:image/png;base64,xxxx..."；若已是普通 URL 则原样返回。
func SaveBase64Data(s Storage, dataURL string) (string, error) {
	if !strings.HasPrefix(dataURL, "data:") {
		return dataURL, nil
	}

	comma := strings.Index(dataURL, ",")
	if comma < 0 {
		return "", fmt.Errorf("invalid data URL")
	}

	mimePart := dataURL[5:comma] // "image/png;base64"
	b64Data := dataURL[comma+1:]

	ext := extFromMime(mimePart)

	decoded, err := base64.StdEncoding.DecodeString(b64Data)
	if err != nil {
		return "", fmt.Errorf("decode base64: %w", err)
	}

	filename := fmt.Sprintf("img_%s%s", randString(16), ext)
	return s.Upload(filename, strings.NewReader(string(decoded)))
}

func extFromMime(mimePart string) string {
	switch {
	case strings.Contains(mimePart, "image/png"):
		return ".png"
	case strings.Contains(mimePart, "image/jpeg"), strings.Contains(mimePart, "image/jpg"):
		return ".jpg"
	case strings.Contains(mimePart, "image/gif"):
		return ".gif"
	case strings.Contains(mimePart, "image/webp"):
		return ".webp"
	}

	slash := strings.Index(mimePart, "/")
	if slash < 0 {
		return ".bin"
	}
	semi := strings.Index(mimePart, ";")
	if semi < 0 {
		semi = len(mimePart)
	}
	return "." + mimePart[slash+1:semi]
}
