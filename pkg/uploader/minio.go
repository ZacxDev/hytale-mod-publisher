// Package uploader handles asset uploads to MinIO S3.
package uploader

import (
	"context"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinIOUploader uploads assets to MinIO S3.
type MinIOUploader struct {
	client     *minio.Client
	bucket     string
	publicURL  string
	pathPrefix string
}

// MinIOConfig holds MinIO connection configuration.
type MinIOConfig struct {
	Endpoint   string // MinIO endpoint (e.g., "minio.cluster.local:9000")
	AccessKey  string
	SecretKey  string
	Bucket     string // Bucket name
	PublicURL  string // Public URL base (e.g., "https://s3.homelab.lan")
	UseSSL     bool   // Use HTTPS for MinIO connection
	PathPrefix string // Prefix for uploaded objects (e.g., "mods/custom-arrows")
}

// NewMinIOUploader creates a new MinIO uploader.
func NewMinIOUploader(cfg MinIOConfig) (*MinIOUploader, error) {
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("creating MinIO client: %w", err)
	}

	return &MinIOUploader{
		client:     client,
		bucket:     cfg.Bucket,
		publicURL:  cfg.PublicURL,
		pathPrefix: cfg.PathPrefix,
	}, nil
}

// EnsureBucket creates the bucket if it doesn't exist.
func (u *MinIOUploader) EnsureBucket(ctx context.Context) error {
	exists, err := u.client.BucketExists(ctx, u.bucket)
	if err != nil {
		return fmt.Errorf("checking bucket: %w", err)
	}
	if !exists {
		if err := u.client.MakeBucket(ctx, u.bucket, minio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("creating bucket: %w", err)
		}
	}
	return nil
}

// UploadFile uploads a single file and returns its public URL.
func (u *MinIOUploader) UploadFile(ctx context.Context, localPath string) (string, error) {
	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("opening file: %w", err)
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("getting file info: %w", err)
	}

	// Determine content type
	contentType := detectContentType(localPath)

	// Build object name
	objectName := u.objectName(localPath)

	_, err = u.client.PutObject(ctx, u.bucket, objectName, file, stat.Size(), minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("uploading: %w", err)
	}

	return u.publicURL + "/" + u.bucket + "/" + objectName, nil
}

// UploadReader uploads from a reader.
func (u *MinIOUploader) UploadReader(ctx context.Context, reader io.Reader, size int64, objectName string, contentType string) (string, error) {
	fullName := filepath.Join(u.pathPrefix, objectName)

	_, err := u.client.PutObject(ctx, u.bucket, fullName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("uploading: %w", err)
	}

	return u.publicURL + "/" + u.bucket + "/" + fullName, nil
}

// UploadAll uploads multiple files and returns a map of local path -> public URL.
func (u *MinIOUploader) UploadAll(ctx context.Context, paths []string) (map[string]string, error) {
	result := make(map[string]string)

	for _, path := range paths {
		url, err := u.UploadFile(ctx, path)
		if err != nil {
			return nil, fmt.Errorf("uploading %s: %w", path, err)
		}
		result[path] = url
	}

	return result, nil
}

// objectName generates the S3 object name for a local file.
func (u *MinIOUploader) objectName(localPath string) string {
	// Extract filename
	filename := filepath.Base(localPath)

	// Categorize by file type
	ext := strings.ToLower(filepath.Ext(filename))
	var category string
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp":
		// Check if it's an icon
		if strings.Contains(localPath, "Icons") {
			category = "icons"
		} else {
			category = "textures"
		}
	case ".blockymodel":
		category = "models"
	case ".blockyanim":
		category = "animations"
	default:
		category = "assets"
	}

	return filepath.Join(u.pathPrefix, category, filename)
}

// detectContentType determines the MIME type for a file.
func detectContentType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))

	// Common types
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".json", ".blockymodel", ".blockyanim":
		return "application/json"
	case ".svg":
		return "image/svg+xml"
	}

	// Fallback to mime package
	if mimeType := mime.TypeByExtension(ext); mimeType != "" {
		return mimeType
	}

	return "application/octet-stream"
}

// DryRunUploader simulates uploads without actually uploading.
type DryRunUploader struct {
	publicURL  string
	pathPrefix string
}

// NewDryRunUploader creates a dry-run uploader for testing.
func NewDryRunUploader(publicURL, pathPrefix string) *DryRunUploader {
	return &DryRunUploader{
		publicURL:  publicURL,
		pathPrefix: pathPrefix,
	}
}

// UploadAll simulates uploading files and returns mock URLs.
func (u *DryRunUploader) UploadAll(paths []string) map[string]string {
	result := make(map[string]string)

	for _, path := range paths {
		filename := filepath.Base(path)
		ext := strings.ToLower(filepath.Ext(filename))

		var category string
		switch ext {
		case ".png", ".jpg", ".jpeg":
			if strings.Contains(path, "Icons") {
				category = "icons"
			} else {
				category = "textures"
			}
		case ".blockymodel":
			category = "models"
		default:
			category = "assets"
		}

		result[path] = u.publicURL + "/" + u.pathPrefix + "/" + category + "/" + filename
	}

	return result
}
