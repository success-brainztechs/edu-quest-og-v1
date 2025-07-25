package service

import (
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
)

type AwsService struct {
	awsRepository port.AwsRepository
}

func NewAwsService(awsRepository port.AwsRepository) *AwsService {
	return &AwsService{
		awsRepository: awsRepository,
	}
}
func (s *AwsService) GetPreSignedURLSave(file *domain.UploadFile) (*domain.UploadFileResponse, error) {
	return s.awsRepository.GetPreSignedURLSave(file)
}

func (s *AwsService) GetPreSignedURLRead(filename string) (string, error) {
	return s.awsRepository.GetPreSignedURLRead(filename)
}
