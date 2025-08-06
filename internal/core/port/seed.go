package port

import (
	"context"
)

type SeedRepository interface {
	IsLanguageTableEmpty(ctx context.Context) (bool, error)
	IsCourseCategoryTableEmpty(ctx context.Context) (bool, error)
	IsRoleTableEmpty(ctx context.Context) (bool, error)
	SeedRoleTableFromCSV(ctx context.Context, filePath string) error
	SeedCategoryFromCSV(ctx context.Context, filePath string) error
	SeedLanguageFromCSV(ctx context.Context, filePath string) error
}

type SeedService interface {
	SeedRoleTableFromCSV(ctx context.Context, filePath string) error
	SeedCategoryFromCSV(ctx context.Context, filePath string) error
	SeedLanguageFromCSV(ctx context.Context, filePath string) error
}
