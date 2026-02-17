package storage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"time"

	"design-service/internal/config"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// S3Storage handles S3/MinIO operations
type S3Storage struct {
	client     *minio.Client
	bucketName string
}

// NewS3Storage creates a new S3 storage instance
func NewS3Storage(cfg *config.S3Config) (*S3Storage, error) {
	// Initialize MinIO client
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	storage := &S3Storage{
		client:     client,
		bucketName: cfg.BucketName,
	}

	// Ensure bucket exists
	if err := storage.ensureBucketExists(context.Background()); err != nil {
		return nil, err
	}

	return storage, nil
}

// ensureBucketExists creates the bucket if it doesn't exist
func (s *S3Storage) ensureBucketExists(ctx context.Context) error {
	exists, err := s.client.BucketExists(ctx, s.bucketName)
	if err != nil {
		return fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = s.client.MakeBucket(ctx, s.bucketName, minio.MakeBucketOptions{})
		if err != nil {
			return fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	return nil
}

// UploadFile uploads a file to S3 and returns the file URL
func (s *S3Storage) UploadFile(ctx context.Context, file multipart.File, fileHeader *multipart.FileHeader, assetType string) (string, error) {
	// Generate unique file name
	ext := filepath.Ext(fileHeader.Filename)
	fileName := fmt.Sprintf("%s/%s%s", assetType, uuid.New().String(), ext)

	// Get file size
	fileSize := fileHeader.Size

	// Upload to MinIO
	_, err := s.client.PutObject(
		ctx,
		s.bucketName,
		fileName,
		file,
		fileSize,
		minio.PutObjectOptions{
			ContentType: fileHeader.Header.Get("Content-Type"),
		},
	)
	if err != nil {
		return "", fmt.Errorf("failed to upload file to S3: %w", err)
	}

	// Return the file URL
	fileURL := fmt.Sprintf("%s/%s/%s", s.client.EndpointURL().String(), s.bucketName, fileName)
	return fileURL, nil
}

// GetPresignedURL generates a presigned URL for secure file access
func (s *S3Storage) GetPresignedURL(ctx context.Context, objectKey string, expiry time.Duration) (string, error) {
	url, err := s.client.PresignedGetObject(ctx, s.bucketName, objectKey, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	return url.String(), nil
}

// DeleteFile deletes a file from S3
func (s *S3Storage) DeleteFile(ctx context.Context, objectKey string) error {
	err := s.client.RemoveObject(ctx, s.bucketName, objectKey, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file from S3: %w", err)
	}

	return nil
}

// GetFileInfo retrieves file metadata
func (s *S3Storage) GetFileInfo(ctx context.Context, objectKey string) (*minio.ObjectInfo, error) {
	info, err := s.client.StatObject(ctx, s.bucketName, objectKey, minio.StatObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return &info, nil
}

// DownloadFile downloads a file from S3
func (s *S3Storage) DownloadFile(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	object, err := s.client.GetObject(ctx, s.bucketName, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to download file: %w", err)
	}

	return object, nil
}
