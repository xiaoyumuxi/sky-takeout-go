package storage

import (
	"fmt"
	"io"
)

// S3Storage S3/OSS 存储占位实现
// TODO: 接入 AWS S3 / 阿里云 OSS / 腾讯云 COS 等对象存储
type S3Storage struct {
	Bucket   string
	Endpoint string
	BaseURL  string
}

func NewS3Storage(endpoint, bucket, baseURL string) *S3Storage {
	return &S3Storage{
		Bucket:   bucket,
		Endpoint: endpoint,
		BaseURL:  baseURL,
	}
}

func (s *S3Storage) Upload(filename string, reader io.Reader) (string, error) {
	// TODO: 调用 S3 SDK 上传文件
	return "", fmt.Errorf("S3Storage 尚未实现，请配置 LocalStorage 或实现 S3Storage")
}

func (s *S3Storage) Delete(url string) error {
	// TODO: 调用 S3 SDK 删除文件
	return fmt.Errorf("S3Storage 尚未实现，请配置 LocalStorage 或实现 S3Storage")
}
