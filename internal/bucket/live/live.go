package live

import (
	"consumer-service/internal/domain"
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/rs/zerolog"
)

type S3Bucket struct {
	client *s3.Client
	bucket string
	logger zerolog.Logger
}

func New(bucket string, logger zerolog.Logger) (*S3Bucket, error) {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	return &S3Bucket{
		client: s3.NewFromConfig(cfg),
		bucket: bucket,
		logger: logger,
	}, nil
}

func (r *S3Bucket) Save(ctx context.Context, data *domain.Data) (string, error) {
	return "", fmt.Errorf("TODO: Implement")
}

func (r *S3Bucket) GetLatest(ctx context.Context, endpoint string) (*domain.Data, error) {
	return nil, fmt.Errorf("TODO: Implement")
}
