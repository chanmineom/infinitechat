// storage 包封装了 MinIO 预签名 URL。
package storage

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Storage 为单个存储桶生成上传和下载 URL。
type Storage struct {
	client  *minio.Client
	baseURL string
	bucket  string
}

// New 根据服务配置创建一个 Storage。
func New(rawURL, accessKey, secretKey, bucket string) (*Storage, error) {
	if rawURL == "" {
		return nil, fmt.Errorf("storage: url is empty")
	}
	if bucket == "" {
		bucket = "infinitechat"
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("storage: parse url: %w", err)
	}
	client, err := minio.New(u.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: u.Scheme == "https",
	})
	if err != nil {
		return nil, fmt.Errorf("storage: new client: %w", err)
	}
	return &Storage{
		client:  client,
		baseURL: strings.TrimRight(rawURL, "/"),
		bucket:  bucket,
	}, nil
}

// UploadURL 返回一个预签名的 PUT URL。
func (s *Storage) UploadURL(object string, ttl time.Duration) (string, error) {
	u, err := s.client.PresignedPutObject(context.Background(), s.bucket, object, ttl)
	if err != nil {
		return "", fmt.Errorf("storage: presign put: %w", err)
	}
	return u.String(), nil
}

// DownloadURL 返回公开的下载 URL。
func (s *Storage) DownloadURL(object string) string {
	return s.baseURL + "/" + s.bucket + "/" + object
}

// Bucket 返回已配置的存储桶名称。
func (s *Storage) Bucket() string {
	return s.bucket
}
