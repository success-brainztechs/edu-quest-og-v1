package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type SeedRepository interface {
	IsLanguageTableEmpty(ctx context.Context) (bool, error)
	IsCourseCategoryTableEmpty(ctx context.Context) (bool, error)
	IsRoleTableEmpty(ctx context.Context) (bool, error)
	IsCountriesTableEmpty(ctx context.Context) (bool, error)
	SeedRoleTableFromCSV(ctx context.Context, filePath string) error
	SeedCategoryFromCSV(ctx context.Context, filePath string) error
	SeedLanguageFromCSV(ctx context.Context, filePath string) error
	SeedCountriesFromCSV(ctx context.Context, filePath string) error
	GetCountries(ctx context.Context) ([]*domain.Country, error)
}

type SeedService interface {
	SeedRoleTableFromCSV(ctx context.Context, filePath string) error
	SeedCategoryFromCSV(ctx context.Context, filePath string) error
	SeedLanguageFromCSV(ctx context.Context, filePath string) error
	SeedCountriesFromCSV(ctx context.Context, filePath string) error
	GetCountries(ctx context.Context) ([]*domain.Country, error)
}
