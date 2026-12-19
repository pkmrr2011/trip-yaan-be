package storage

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"

	"github.com/pkmrr2011/tripyaan-backend/internal/config"
)

const MaxUploadBytes = 10 * 1024 * 1024 // 10 MB

var allowedMIMEs = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/avif": ".avif",
}

type S3Service struct {
	bucket     string
	cdnBaseURL string
	client     *s3.Client
	presigner  *s3.PresignClient
}

type PresignResult struct {
	UploadURL  string `json:"uploadUrl"`
	StorageKey string `json:"storageKey"`
	PublicURL  string `json:"publicUrl"`
	ExpiresIn  int    `json:"expiresIn"`
}

func NewS3(ctx context.Context, cfg *config.Config) (*S3Service, error) {
	if cfg.S3Bucket == "" {
		return nil, nil
	}

	opts := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.S3Region),
	}
	if cfg.S3AccessKeyID != "" && cfg.S3SecretAccessKey != "" {
		opts = append(opts, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.S3AccessKeyID, cfg.S3SecretAccessKey, ""),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if cfg.S3Endpoint != "" {
			o.BaseEndpoint = aws.String(cfg.S3Endpoint)
		}
		o.UsePathStyle = cfg.S3UsePathStyle
	})

	cdnBase := cfg.CDNBaseURL
	if cdnBase == "" {
		if cfg.S3Endpoint != "" {
			cdnBase = strings.TrimRight(cfg.S3Endpoint, "/") + "/" + cfg.S3Bucket
		} else {
			cdnBase = fmt.Sprintf("https://%s.s3.%s.amazonaws.com", cfg.S3Bucket, cfg.S3Region)
		}
	}

	return &S3Service{
		bucket:     cfg.S3Bucket,
		cdnBaseURL: cdnBase,
		client:     client,
		presigner:  s3.NewPresignClient(client),
	}, nil
}

func (s *S3Service) PresignPut(ctx context.Context, folder, filename, mimeType string, fileSize int64) (*PresignResult, error) {
	if s == nil {
		return nil, fmt.Errorf("S3 storage is not configured")
	}
	ext, ok := allowedMIMEs[strings.ToLower(strings.TrimSpace(mimeType))]
	if !ok {
		return nil, fmt.Errorf("unsupported image mime type: %s", mimeType)
	}
	if fileSize <= 0 || fileSize > MaxUploadBytes {
		return nil, fmt.Errorf("file size must be between 1 byte and 10 MB")
	}

	safeFolder := strings.Trim(strings.ReplaceAll(folder, "..", ""), "/")
	if safeFolder == "" {
		safeFolder = "uploads"
	}
	base := strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename))
	base = sanitizeSlug(base)
	if base == "" {
		base = "asset"
	}
	key := fmt.Sprintf("%s/%s-%s%s", safeFolder, time.Now().UTC().Format("2006/01"), uuid.NewString()[:8]+"-"+base, ext)

	req, err := s.presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		ContentType:   aws.String(mimeType),
		ContentLength: aws.Int64(fileSize),
	}, s3.WithPresignExpires(5*time.Minute))
	if err != nil {
		return nil, fmt.Errorf("presign put object: %w", err)
	}

	return &PresignResult{
		UploadURL:  req.URL,
		StorageKey: key,
		PublicURL:  s.cdnBaseURL + "/" + key,
		ExpiresIn:  300,
	}, nil
}

func (s *S3Service) DeleteObject(ctx context.Context, key string) error {
	if s == nil || strings.TrimSpace(key) == "" {
		return nil
	}
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	return err
}

func sanitizeSlug(in string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(in) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_' || r == ' ':
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
