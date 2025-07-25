package port

import (
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type AwsService interface {
	GetPreSignedURLSave(file *domain.UploadFile) (*domain.UploadFileResponse, error)
	GetPreSignedURLRead(filename string) (string, error)
}

type AwsRepository interface {
	GetPreSignedURLSave(file *domain.UploadFile) (*domain.UploadFileResponse, error)
	GetPreSignedURLRead(filename string) (string, error)
}
