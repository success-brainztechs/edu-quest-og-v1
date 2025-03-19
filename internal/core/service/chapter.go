package service

import (
	"context"
	"errors"
	"fmt"

	"time"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type ChapterService struct {
	repo       port.ChaptersRepository
	courserepo port.CourseRepository
}

func NewChapterService(repo port.ChaptersRepository, crepo port.CourseRepository) *ChapterService {
	return &ChapterService{repo: repo,
		courserepo: crepo,
	}
}

func (cs *ChapterService) CreateChapter(ctx context.Context, ch *domain.Chapters) (*domain.Chapters, error) {

	_, err := cs.courserepo.GetCourseIDByURI(ctx, ch.CourseID)
	if err != nil {
		return nil, errors.New("courseId error ")
	}
	exists, err := cs.repo.IsChapterTitleExist(ctx, ch.Title, ch.CourseID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrConflictingData
	}

	ch.ID = uuid.New()

	now := time.Now()
	ch.CreatedAt = now
	ch.UpdatedAt = now

	chapter, err := cs.repo.NewChapter(ctx, ch)
	if err != nil {
		return nil, err
	}

	return chapter, err

}
func (cs *ChapterService) UpdateChapters(ctx context.Context, chapter *domain.Chapters, userID uuid.UUID) (*domain.Chapters, error) {

	creatorID, err := cs.repo.GetChapterOwnerbyID(ctx, chapter.ID)
	if err != nil {
		return nil, err
	}

	fmt.Println("thissssssssss issss creatorrrr id ", creatorID)
	fmt.Println(" thisssssssssssss issssssss useridddd", userID)
	// Check if the authenticated user is authorized
	if creatorID != userID {
		return nil, errors.New("unauthorized: you are not the owner of this chapter's course")
	}

	exisitingChapter, err := cs.repo.GetChapterByID(ctx, chapter.ID)
	if err != nil {
		return nil, err
	}

	// Check if there's any actual data to update
	// emptyData := chapter.Description == "" &&
	// 	chapter.Title == ""

	// if emptyData {
	// 	return nil, err
	// }
	// sameData := exisitingChapter.Title == chapter.Title &&
	// 	exisitingChapter.Description == chapter.Description

	// if sameData {
	// 	return nil, nil
	// }

	chapter.ID = exisitingChapter.ID

	updatedChapter, err := cs.repo.UpdateChapter(ctx, chapter)
	if err != nil {
		return nil, err
	}
	return updatedChapter, nil

}

func (s *ChapterService) DeleteChapter(ctx context.Context, chapter *domain.Chapters) error {

	chap, err := s.repo.GetChapterByID(ctx, chapter.ID)
	if err != nil {

		return err
	}

	err = s.repo.DeleteChapterByID(ctx, chap.ID)

	if err != nil {
		return err
	}

	return nil

}
