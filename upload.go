package truss

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// defaultS3Region is the region where Baseten's S3 buckets are located
const defaultS3Region = "us-west-2"

func uploadToS3(ctx context.Context, filePath string, creds *S3Credentials) error {
	file, err := os.Open(filePath)
	if err != nil {
		return &UploadError{Cause: err}
	}
	defer file.Close()

	cfg := aws.Config{
		Region: defaultS3Region,
		Credentials: credentials.NewStaticCredentialsProvider(
			creds.AccessKeyID,
			creds.SecretAccessKey,
			creds.SessionToken,
		),
	}

	client := s3.NewFromConfig(cfg)
	uploader := manager.NewUploader(client, func(u *manager.Uploader) {
		u.PartSize = 10 * 1024 * 1024 // 10 MB parts
		u.Concurrency = 10
	})

	_, err = uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(creds.Bucket),
		Key:    aws.String(creds.Key),
		Body:   file,
	})

	if err != nil {
		return &UploadError{Cause: err}
	}

	return nil
}
