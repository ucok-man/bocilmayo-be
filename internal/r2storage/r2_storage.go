package r2storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/ucok-man/bocilmayo-backend/internal/utility"
)

type Config struct {
	AccountID       string
	AccessKeyID     string
	SecretAccessKey string
	BucketName      string
	PublicURL       string
}

type Storage struct {
	client     *s3.Client
	bucketName string
	publicURL  string
}

func New(cfg Config) *Storage {
	endpoint := fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.AccountID)

	client := s3.New(s3.Options{
		Region:       "auto",
		BaseEndpoint: aws.String(endpoint),
		Credentials: aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(
			cfg.AccessKeyID,
			cfg.SecretAccessKey,
			"",
		)),
	})

	return &Storage{
		client:     client,
		bucketName: cfg.BucketName,
		publicURL:  cfg.PublicURL,
	}
}

// Upload uploads an object and returns its public URL.
// Retries up to 3 times with exponential backoff on transient errors.
func (s *Storage) Upload(ctx context.Context, key, contentType string, body io.Reader) (string, error) {
	var publicURL string

	err := utility.Retry(ctx, 3, 500*time.Millisecond, func() error {
		_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(s.bucketName),
			Key:         aws.String(key),
			Body:        body,
			ContentType: aws.String(contentType),
		})
		return err
	}, utility.WithMaxDelay(5*time.Second))
	if err != nil {
		return "", fmt.Errorf("r2storage: upload %q: %w", key, err)
	}

	publicURL = fmt.Sprintf("%s/%s", s.publicURL, key)
	return publicURL, nil
}

// UploadImage uploads an image under the images/ prefix and returns its public URL.
func (s *Storage) UploadImage(ctx context.Context, filename, contentType string, body io.Reader) (string, error) {
	prefix := time.Now().Format("20060102-150405")
	key := fmt.Sprintf("images/%s-%s", prefix, filename)
	return s.Upload(ctx, key, contentType, body)
}

// Delete removes an object from the bucket.
// Retries up to 3 times with exponential backoff on transient errors.
func (s *Storage) Delete(ctx context.Context, key string) error {
	err := utility.Retry(ctx, 3, 500*time.Millisecond, func() error {
		_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(s.bucketName),
			Key:    aws.String(key),
		})
		return err
	}, utility.WithMaxDelay(5*time.Second))
	if err != nil {
		return fmt.Errorf("r2storage: delete %q: %w", key, err)
	}
	return nil
}

// PresignURL generates a pre-signed GET URL valid for the given duration.
func (s *Storage) PresignURL(ctx context.Context, key string, ttl time.Duration) (string, error) {
	presigner := s3.NewPresignClient(s.client)

	result, err := presigner.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucketName),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(ttl))
	if err != nil {
		return "", fmt.Errorf("r2storage: presign %q: %w", key, err)
	}

	return result.URL, nil
}
