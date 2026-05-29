package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// LocalStorage 将文件存储在本地磁盘。
type LocalStorage struct {
	uploadDir string // 上传目录，如 "./uploads"
	baseURL   string // 文件访问基础 URL，如 "http://localhost:8080/images"
}

// NewLocalStorage 创建本地存储，并确保上传目录存在。
func NewLocalStorage(uploadDir, baseURL string) (*LocalStorage, error) {
	uploadDir = strings.TrimRight(uploadDir, "/\\")
	baseURL = strings.TrimRight(baseURL, "/")

	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return nil, fmt.Errorf("创建上传目录失败: %w", err)
	}

	return &LocalStorage{uploadDir: uploadDir, baseURL: baseURL}, nil
}

// UploadDir 返回上传目录，供静态文件服务使用。
func (s *LocalStorage) UploadDir() string { return s.uploadDir }

func (s *LocalStorage) Upload(filename string, reader io.Reader) (string, error) {
	// 只保留基本名，防止目录穿越。
	filename = filepath.Base(filename)
	if filename == "" || filename == "." {
		filename = "unnamed"
	}

	destPath := filepath.Join(s.uploadDir, filename)

	// 重名则追加随机后缀。
	if _, err := os.Stat(destPath); err == nil {
		ext := filepath.Ext(filename)
		base := strings.TrimSuffix(filename, ext)
		filename = fmt.Sprintf("%s_%s%s", base, randString(8), ext)
		destPath = filepath.Join(s.uploadDir, filename)
	}

	dst, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, reader); err != nil {
		return "", fmt.Errorf("写入文件失败: %w", err)
	}

	return fmt.Sprintf("%s/%s", s.baseURL, filename), nil
}

func (s *LocalStorage) Delete(url string) error {
	filename := filepath.Base(url)
	if filename == "" || filename == "." {
		return fmt.Errorf("无效的文件 URL")
	}

	filePath := filepath.Join(s.uploadDir, filename)
	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			return nil // 文件已不存在，视为删除成功
		}
		return fmt.Errorf("删除文件失败: %w", err)
	}
	return nil
}
