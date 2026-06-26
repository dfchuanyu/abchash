package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"cloud-platform/backend/internal/shared/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var client *s3.Client
var bucket string
var cdnDomain string
var localBaseURL string

func Init(cfg config.S3Config) error {
	bucket = cfg.Bucket
	cdnDomain = strings.TrimRight(cfg.CDNDomain, "/")
	localBaseURL = strings.TrimRight(os.Getenv("APP_SERVER_PUBLIC_URL"), "/")

	opts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.Region),
	}

	if cfg.AccessKey != "" && cfg.SecretKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return fmt.Errorf("load aws config: %w", err)
	}

	var s3Opts []func(*s3.Options)
	if cfg.Endpoint != "" {
		s3Opts = append(s3Opts, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(cfg.Endpoint)
			o.UsePathStyle = true
		})
	}

	client = s3.NewFromConfig(awsCfg, s3Opts...)
	return nil
}

// Upload uploads a file to S3 and returns the public URL.
// key is the object key (e.g. "avatars/123_1700000000.jpg").
func Upload(ctx context.Context, key string, body io.Reader, contentType string) (string, error) {
	if client == nil || bucket == "" {
		return uploadLocal(key, body)
	}

	data, err := io.ReadAll(body)
	if err != nil {
		return "", fmt.Errorf("read upload body: %w", err)
	}

	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		if isCredentialError(err) {
			return uploadLocalBytes(key, data)
		}
		return "", fmt.Errorf("s3 upload: %w", err)
	}

	if cdnDomain != "" {
		return fmt.Sprintf("%s/%s", cdnDomain, key), nil
	}

	return fmt.Sprintf("https://%s.s3.amazonaws.com/%s", bucket, key), nil
}

func uploadLocal(key string, body io.Reader) (string, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		return "", fmt.Errorf("read upload body: %w", err)
	}
	return uploadLocalBytes(key, data)
}

func uploadLocalBytes(key string, data []byte) (string, error) {
	cleanKey := path.Clean(strings.TrimPrefix(key, "/"))
	fullPath := filepath.Join("uploads", filepath.FromSlash(cleanKey))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return "", fmt.Errorf("create upload dir: %w", err)
	}
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return "", fmt.Errorf("write upload file: %w", err)
	}
	if localBaseURL != "" {
		return fmt.Sprintf("%s/uploads/%s", localBaseURL, cleanKey), nil
	}
	return fmt.Sprintf("/uploads/%s", cleanKey), nil
}

func isCredentialError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "credentials") ||
		strings.Contains(msg, "no ec2 imds") ||
		strings.Contains(msg, "ec2imds") ||
		strings.Contains(msg, "no credential providers")
}

// GenerateAvatarKey creates a unique S3 key for an avatar file.
func GenerateAvatarKey(userID int64, ext string) string {
	ts := time.Now().UnixMilli()
	return path.Join("avatars", fmt.Sprintf("%d_%d%s", userID, ts, ext))
}

// GenerateKey creates a unique S3 key under the given directory prefix.
// e.g. GenerateKey("miners", ".jpg") => "miners/1700000000_abc123.jpg"
func GenerateKey(dir string, ext string) string {
	ts := time.Now().UnixMilli()
	return path.Join(dir, fmt.Sprintf("%d%s", ts, ext))
}
