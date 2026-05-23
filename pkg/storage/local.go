package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// LocalStorage 将文件存储在本地磁盘
type LocalStorage struct {
	UploadDir string // 上传目录的绝对或相对路径，如 "./uploads"
	BaseURL   string // 文件访问的基础 URL，如 "http://localhost:8080/images"
}

func NewLocalStorage(uploadDir, baseURL string) *LocalStorage {
	// 确保上传目录末尾没有斜杠
	uploadDir = strings.TrimRight(uploadDir, "/\\")
	baseURL = strings.TrimRight(baseURL, "/")

	// 确保上传目录存在
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		panic(fmt.Sprintf("创建上传目录失败: %v", err))
	}

	return &LocalStorage{
		UploadDir: uploadDir,
		BaseURL:   baseURL,
	}
}

func (s *LocalStorage) Upload(filename string, reader io.Reader) (string, error) {
	// 确保文件名安全（只保留基本名，防止目录穿越）
	filename = filepath.Base(filename)
	if filename == "" || filename == "." {
		filename = "unnamed"
	}

	destPath := filepath.Join(s.UploadDir, filename)

	// 检查文件是否已存在，如果存在则追加随机后缀
	if _, err := os.Stat(destPath); err == nil {
		ext := filepath.Ext(filename)
		base := strings.TrimSuffix(filename, ext)
		filename = fmt.Sprintf("%s_%s%s", base, randString(8), ext)
		destPath = filepath.Join(s.UploadDir, filename)
	}

	dst, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, reader); err != nil {
		return "", fmt.Errorf("写入文件失败: %w", err)
	}

	return fmt.Sprintf("%s/%s", s.BaseURL, filename), nil
}

func (s *LocalStorage) Delete(url string) error {
	// 从 URL 中提取文件名：http://host/images/abc.jpg → abc.jpg
	filename := filepath.Base(url)
	if filename == "" || filename == "." {
		return fmt.Errorf("无效的文件 URL")
	}

	filePath := filepath.Join(s.UploadDir, filename)
	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			return nil // 文件已不存在视为删除成功
		}
		return fmt.Errorf("删除文件失败: %w", err)
	}

	return nil
}
