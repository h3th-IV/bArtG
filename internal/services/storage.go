package services

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// StorageService handles secure file uploads to S3 (or compatible object storage).
type StorageService struct {
	client *s3.Client
	bucket string
}

func NewStorageService(region, bucket, accessKey, secretKey string) (*StorageService, error) {
	if bucket == "" {
		log.Warn().Msg("S3 bucket not configured; file uploads will be skipped")
		return &StorageService{}, nil
	}

	var cfg aws.Config
	var err error

	if accessKey != "" && secretKey != "" {
		cfg, err = awsconfig.LoadDefaultConfig(context.Background(),
			awsconfig.WithRegion(region),
			awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
		)
	} else {
		cfg, err = awsconfig.LoadDefaultConfig(context.Background(), awsconfig.WithRegion(region))
	}
	if err != nil {
		return nil, err
	}

	return &StorageService{
		client: s3.NewFromConfig(cfg),
		bucket: bucket,
	}, nil
}

// Upload stores a file and returns its public URL.
func (s *StorageService) Upload(ctx context.Context, folder, fileName string, body io.Reader, contentType string) (string, error) {
	if s.client == nil {
		return fmt.Sprintf("https://placeholder.local/%s/%s", folder, fileName), nil
	}

	key := fmt.Sprintf("%s/%s-%s", folder, uuid.New().String(), filepath.Base(fileName))
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(key),
		Body:        body,
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("https://%s.s3.amazonaws.com/%s", s.bucket, key), nil
}

// PresignedURL generates a time-limited download URL for private files.
func (s *StorageService) PresignedURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	if s.client == nil {
		return "", fmt.Errorf("storage not configured")
	}
	presigner := s3.NewPresignClient(s.client)
	result, err := presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expiry))
	if err != nil {
		return "", err
	}
	return result.URL, nil
}
