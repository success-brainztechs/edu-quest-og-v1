package repository

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"os"

	"github.com/brainztechs/edu-quest/internal/adapter/storage/postgres"
	"github.com/google/uuid"
)

type SeedRepository struct {
	db *postgres.DB
}

func NewSeedRepository(db *postgres.DB) *SeedRepository {
	return &SeedRepository{
		db,
	}
}
func (sr *SeedRepository) IsCourseCategoryTableEmpty(ctx context.Context) (bool, error) {
	query := sr.db.QueryBuilder.
		Select("COUNT(*)").
		From("course_category")

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return false, err
	}

	var count int
	err = sr.db.QueryRow(ctx, sqlStr, args...).Scan(&count)
	return count == 0, err
}
func (sr *SeedRepository) IsLanguageTableEmpty(ctx context.Context) (bool, error) {
	query := sr.db.QueryBuilder.
		Select("COUNT(*)").
		From("language")

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return false, err
	}

	var count int
	err = sr.db.QueryRow(ctx, sqlStr, args...).Scan(&count)
	return count == 0, err
}
func (sr *SeedRepository) IsRoleTableEmpty(ctx context.Context) (bool, error) {
	query := sr.db.QueryBuilder.
		Select("COUNT(*)").
		From("role")

	sqlStr, args, err := query.ToSql()
	if err != nil {
		return false, err
	}

	var count int
	err = sr.db.QueryRow(ctx, sqlStr, args...).Scan(&count)
	if err != nil {
		return false, nil
	}

	return count == 0, err
}
func (sr *SeedRepository) SeedRoleTableFromCSV(ctx context.Context, filePath string) error {

	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, err = reader.Read()
	if err != nil {
		return err
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		insertQuery := sr.db.QueryBuilder.
			Insert("role").
			Columns("id", "role_type").
			Values(
				uuid.New(), //id of type uuid
				record[0],  //role_name....
			)
		sqlStr, args, err := insertQuery.ToSql()
		if err != nil {
			return err
		}
		fmt.Println("sql", sqlStr)

		_, err = sr.db.Exec(ctx, sqlStr, args...)
		if err != nil {
			return err
		}
	}

	return nil
}
func (sr *SeedRepository) SeedCategoryFromCSV(ctx context.Context, filePath string) error {

	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, err = reader.Read()
	if err != nil {
		return err
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		insertQuery := sr.db.QueryBuilder.
			Insert("course_category").
			Columns("id", "name").
			Values(
				record[0], //id of type uuid
				record[1], //category....
			)
		sqlStr, args, err := insertQuery.ToSql()
		if err != nil {
			return err
		}

		_, err = sr.db.Exec(ctx, sqlStr, args...)
		if err != nil {
			return err
		}
	}

	return nil
}
func (sr *SeedRepository) SeedLanguageFromCSV(ctx context.Context, filePath string) error {

	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, err = reader.Read()
	if err != nil {
		return err
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		insertQuery := sr.db.QueryBuilder.
			Insert("language").
			Columns("id", "name").
			Values(
				record[0], //id of type uuid
				record[1], //language....
			)
		sqlStr, args, err := insertQuery.ToSql()
		if err != nil {
			return err
		}

		_, err = sr.db.Exec(ctx, sqlStr, args...)
		if err != nil {
			return err
		}
	}

	return nil
}
