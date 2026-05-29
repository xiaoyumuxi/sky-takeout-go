package storage

import (
	"fmt"
	"io"
)

// S3Storage S3/OSS 存储占位实现。
// TODO: 接入 AWS S3 / 阿里云 OSS / 腾讯云 COS 等对象存储。
type S3Storage struct {
	Bucket   string
	Endpoint string
	BaseURL  string
}

// NewS3Storage 创建 S3 存储占位实现。
func NewS3Storage(endpoint, bucket, baseURL string) *S3Storage {
	return &S3Storage{Bucket: bucket, Endpoint: endpoint, BaseURL: baseURL}
}

func (s *S3Storage) Upload(filename string, reader io.Reader) (string, error) {
	return "", fmt.Errorf("S3Storage 尚未实现，请配置 LocalStorage 或实现 S3Storage")
}

func (s *S3Storage) Delete(url string) error {
	return fmt.Errorf("S3Storage 尚未实现，请配置 LocalStorage 或实现 S3Storage")
}
