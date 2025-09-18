package repository

import (
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/brainztechs/edu-quest/internal/adapter/config"
	"github.com/brainztechs/edu-quest/internal/common/utils"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type AwsRepository struct {
	aws *config.Aws
}

func NewAwsRepository(config *config.Aws) *AwsRepository {
	return &AwsRepository{
		aws: config,
	}
}

func (r *AwsRepository) getAwsSession() *session.Session {
	return session.Must(session.NewSession(
		&aws.Config{
			Region: aws.String(r.aws.Region),
		},
	))
}

func (r *AwsRepository) getAwsS3Client() *s3.S3 {
	awsSessions := r.getAwsSession()
	s3Client := s3.New(awsSessions)
	return s3Client
}
func (r *AwsRepository) GetPreSignedURLSave(file *domain.UploadFile) (*domain.UploadFileResponse, error) {
	s3Client := r.getAwsS3Client()

	key := utils.GenerateFilename(file.Prefix, file.FileName)

	if r.aws.Bucket == "" {
		return nil, fmt.Errorf("S3 bucket name is missing in the configuration")
	}

	req, _ := s3Client.PutObjectRequest(&s3.PutObjectInput{
		Bucket:      aws.String(r.aws.Bucket),
		Key:         aws.String(key),
		ContentType: aws.String(file.MimeType),
	})

	url, err := req.Presign(15 * time.Minute)
	if err != nil {
		return nil, fmt.Errorf("error generating presigned URL for %s: %w", file.FileName, err)
	}

	return &domain.UploadFileResponse{
		URL: url,
		Key: key,
	}, nil
}

func (r *AwsRepository) GetPreSignedURLRead(filename string) (string, error) {
	s3Client := r.getAwsS3Client()

	req, _ := s3Client.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(r.aws.Bucket),
		Key:    aws.String(filename),
	})

	url, err := req.Presign(15 * 60 * time.Second)
	if err != nil {
		return "", err
	}

	return url, nil
}
