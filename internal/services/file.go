package services

import (
	"context"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"strings"
	"time"

	"inventory-management-system/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type FileService struct {
	client     *minio.Client
	config     config.S3Config
	bucketName string
}

type UploadResult struct {
	URL      string `json:"url"`
	Key      string `json:"key"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
}

func NewFileService(cfg config.S3Config) *FileService {
	// Initialize MinIO client
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		log.Printf("Warning: Failed to initialize MinIO client: %v", err)
		log.Println("File service will run in mock mode")
		return &FileService{
			client:     nil,
			bucketName: cfg.BucketName,
		}
	}

	// Ensure bucket exists
	ctx := context.Background()
	exists, err := client.BucketExists(ctx, cfg.BucketName)
	if err != nil {
		log.Printf("Warning: Failed to check bucket existence: %v", err)
		log.Println("File service will run in mock mode")
		return &FileService{
			client:     nil,
			bucketName: cfg.BucketName,
		}
	}

	if !exists {
		err = client.MakeBucket(ctx, cfg.BucketName, minio.MakeBucketOptions{
			Region: cfg.Region,
		})
		if err != nil {
			log.Printf("Warning: Failed to create bucket: %v", err)
			log.Println("File service will run in mock mode")
			return &FileService{
				client:     nil,
				bucketName: cfg.BucketName,
			}
		}
	}

	return &FileService{
		client:     client,
		config:     cfg,
		bucketName: cfg.BucketName,
	}
}

// UploadFile uploads a file to S3-compatible storage
func (s *FileService) UploadFile(file *multipart.FileHeader, folder string) (*UploadResult, error) {
	// Check if in mock mode
	if s.client == nil {
		fileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), sanitizeFileName(file.Filename))
		objectName := fmt.Sprintf("%s/%s", folder, fileName)
		return &UploadResult{
			URL:      fmt.Sprintf("mock://%s/%s", s.bucketName, objectName),
			Key:      objectName,
			Size:     file.Size,
			MimeType: file.Header.Get("Content-Type"),
		}, nil
	}

	// Open file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Generate unique filename
	fileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), sanitizeFileName(file.Filename))
	objectName := fmt.Sprintf("%s/%s", folder, fileName)

	// Get content type
	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Upload file
	ctx := context.Background()
	_, err = s.client.PutObject(ctx, s.config.BucketName, objectName, src, file.Size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Generate URL
	url := s.generateURL(objectName)

	return &UploadResult{
		URL:      url,
		Key:      objectName,
		Size:     file.Size,
		MimeType: contentType,
	}, nil
}

// UploadFromReader uploads a file from an io.Reader
func (s *FileService) UploadFromReader(reader io.Reader, fileName, folder, contentType string, size int64) (*UploadResult, error) {
	// Check if in mock mode
	if s.client == nil {
		uniqueFileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), sanitizeFileName(fileName))
		objectName := fmt.Sprintf("%s/%s", folder, uniqueFileName)
		return &UploadResult{
			URL:      fmt.Sprintf("mock://%s/%s", s.bucketName, objectName),
			Key:      objectName,
			Size:     size,
			MimeType: contentType,
		}, nil
	}

	// Generate unique filename
	uniqueFileName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), sanitizeFileName(fileName))
	objectName := fmt.Sprintf("%s/%s", folder, uniqueFileName)

	// Set default content type
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Upload file
	ctx := context.Background()
	_, err := s.client.PutObject(ctx, s.config.BucketName, objectName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Generate URL
	url := s.generateURL(objectName)

	return &UploadResult{
		URL:      url,
		Key:      objectName,
		Size:     size,
		MimeType: contentType,
	}, nil
}

// DeleteFile deletes a file from S3-compatible storage
func (s *FileService) DeleteFile(key string) error {
	// Check if in mock mode
	if s.client == nil {
		log.Printf("Mock mode: File deletion simulated for key: %s", key)
		return nil
	}

	ctx := context.Background()
	err := s.client.RemoveObject(ctx, s.bucketName, key, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// GetFileURL generates a presigned URL for file access
func (s *FileService) GetFileURL(key string, expiry time.Duration) (string, error) {
	// Check if in mock mode
	if s.client == nil {
		return fmt.Sprintf("mock://%s/%s", s.bucketName, key), nil
	}

	ctx := context.Background()
	url, err := s.client.PresignedGetObject(ctx, s.bucketName, key, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}
	return url.String(), nil
}

// ListFiles lists files in a folder
func (s *FileService) ListFiles(folder string, recursive bool) ([]string, error) {
	// Check if in mock mode
	if s.client == nil {
		log.Printf("Mock mode: File listing simulated for folder: %s", folder)
		return []string{}, nil
	}

	ctx := context.Background()
	var files []string

	objectCh := s.client.ListObjects(ctx, s.bucketName, minio.ListObjectsOptions{
		Prefix:    folder,
		Recursive: recursive,
	})

	for object := range objectCh {
		if object.Err != nil {
			return nil, fmt.Errorf("failed to list objects: %w", object.Err)
		}
		files = append(files, object.Key)
	}

	return files, nil
}

// generateURL generates a public URL for the object
func (s *FileService) generateURL(objectName string) string {
	protocol := "http"
	if s.config.UseSSL {
		protocol = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", protocol, s.config.Endpoint, s.config.BucketName, objectName)
}

// sanitizeFileName sanitizes a filename for safe storage
func sanitizeFileName(fileName string) string {
	// Remove path separators and other dangerous characters
	fileName = strings.ReplaceAll(fileName, "/", "_")
	fileName = strings.ReplaceAll(fileName, "\\", "_")
	fileName = strings.ReplaceAll(fileName, "..", "_")
	fileName = strings.ReplaceAll(fileName, " ", "_")

	// Remove any remaining dangerous characters
	fileName = strings.Trim(fileName, ".")

	// Ensure filename is not empty
	if fileName == "" {
		fileName = "file"
	}

	return fileName
}

// GetFileInfo retrieves information about a file
func (s *FileService) GetFileInfo(key string) (*FileInfo, error) {
	// Check if in mock mode
	if s.client == nil {
		log.Printf("Mock mode: File info simulated for key: %s", key)
		return &FileInfo{
			Key:          key,
			Size:         0,
			LastModified: time.Now(),
			ContentType:  "application/octet-stream",
			ETag:         "mock-etag",
		}, nil
	}

	ctx := context.Background()
	object, err := s.client.StatObject(ctx, s.bucketName, key, minio.StatObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return &FileInfo{
		Key:          object.Key,
		Size:         object.Size,
		LastModified: object.LastModified,
		ContentType:  object.ContentType,
		ETag:         object.ETag,
	}, nil
}

type FileInfo struct {
	Key          string    `json:"key"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"last_modified"`
	ContentType  string    `json:"content_type"`
	ETag         string    `json:"etag"`
}
