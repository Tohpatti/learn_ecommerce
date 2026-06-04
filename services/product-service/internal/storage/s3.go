package storage

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Uploader struct {
	client *s3.Client
	bucket string
	region string
}

func NewS3Uploader(client *s3.Client, bucket string, region string) *S3Uploader {
	return &S3Uploader{client: client, bucket: bucket, region: region}
}

func (u *S3Uploader) Upload(
	ctx context.Context,
	productID string,
	file multipart.File,
	header *multipart.FileHeader,
) (string, error) {
	// Validasi tipe file
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]string{
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".png":  "image/png",
		".webp": "image/webp",
	}

	contentType, ok := allowed[ext]
	if !ok {
		return "", fmt.Errorf("file type not allowed: %s", ext)
	}

	// Validasi ukuran file — max 5MB
	if header.Size > 5*1024*1024 {
		return "", fmt.Errorf("file size exceeds 5MB limit")
	}

	// Generate S3 key yang unik
	// Format: products/<productID>/<timestamp><ext>
	key := fmt.Sprintf("products/%s/%d%s", productID, time.Now().UnixNano(), ext)

	_, err := u.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(u.bucket),
		Key:         aws.String(key),
		Body:        file,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload to S3: %w", err)
	}

	// Return URL publik S3
	url := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s",
		u.bucket, u.region, key)

	return url, nil
}

func (u *S3Uploader) Delete(ctx context.Context, imageURL string) error {
	// Extract S3 key dari URL
	// URL format: https://<bucket>.s3.<region>.amazonaws.com/<key>
	parts := strings.SplitN(imageURL, ".amazonaws.com/", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid S3 URL format")
	}

	key := parts[1]

	_, err := u.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete from S3: %w", err)
	}

	return nil
}
