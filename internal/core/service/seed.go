package service

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
)

type SeedService struct {
	repo port.SeedRepository
}

func NewSeedService(repo port.SeedRepository) *SeedService {
	return &SeedService{
		repo,
	}
}

// func (s *SeedService) CreateSuperuser(ctx context.Context) error {
// 	superuserUsername := s.config.Admin.Username
// 	superuserPassword := s.config.Admin.Password

// 	if superuserUsername == "" || superuserPassword == "" {
// 		slog.Error("Superuser credentials are not set in environment variables")
// 		return nil
// 	}

// 	// check if users count is greater than 0
// 	count, _ := s.authSvc.GetUserCount(ctx)

// 	// if count is greater than 0, then superuser already exists
// 	if count > 0 {
// 		return nil
// 	}

// 	// create superuser
// 	superuser := &domain.User{
// 		Email:              valueobjects.Name{Value: superuserUsername},
// 		Password:           superuserPassword,
// 		Role:               "SUPER_ADMIN",
// 		IsProfileCompleted: true,
// 	}

// 	err := s.authSvc.RegisterAdmin(ctx, superuser)
// 	if err != nil {
// 		log.Printf("Error creating superuser: %v\n", err)
// 		return err
// 	}

// 	log.Println("Superuser created successfully")
// 	return nil
// }

func (s SeedService) SeedRoleTableFromCSV(ctx context.Context, filePath string) error {

	isEmpty, err := s.repo.IsRoleTableEmpty(ctx)

	if err != nil {
		return err
	}

	if isEmpty {
		err = s.repo.SeedRoleTableFromCSV(ctx, filePath)
		if err != nil {
			return err
		}
	}

	return nil
}
func (s SeedService) SeedCountriesFromCSV(ctx context.Context, filePath string) error {
	isEmpty, err := s.repo.IsCountriesTableEmpty(ctx)

	if err != nil {
		return err
	}

	if isEmpty {
		err = s.repo.SeedCountriesFromCSV(ctx, filePath)
		if err != nil {
			return err
		}
	}

	return nil

}
func (s SeedService) SeedCategoryFromCSV(ctx context.Context, filePath string) error {

	isEmpty, err := s.repo.IsCourseCategoryTableEmpty(ctx)

	if err != nil || !isEmpty {
		return err
	}

	err = s.repo.SeedCategoryFromCSV(ctx, filePath)
	if err != nil {
		return err
	}
	return nil
}

func (s SeedService) SeedLanguageFromCSV(ctx context.Context, filePath string) error {

	isEmpty, err := s.repo.IsLanguageTableEmpty(ctx)

	if err != nil || !isEmpty {
		return err
	}

	err = s.repo.SeedLanguageFromCSV(ctx, filePath)
	if err != nil {
		return err
	}
	return nil
}
func (s SeedService) GetCountries(ctx context.Context) ([]*domain.Country, error) {
	return s.repo.GetCountries(ctx)
}
