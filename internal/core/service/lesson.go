package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"main.go/internal/core/domain"
	"main.go/internal/core/port"
)

type LessonService struct {
	Repo port.LessonRepository
}

func NewLessonService(repo port.LessonRepository) *LessonService {
	return &LessonService{
		Repo: repo,
	}
}

func (ls *LessonService) Newlesson(ctx context.Context, lss *domain.LessonAggregate) (*domain.LessonAggregate, error) {
	lss.ID = uuid.New()
	lss.CreatedAt = time.Now()
	lss.UpdatedAt = time.Now()

	_, err := ls.Repo.GetChapterIDByURI(ctx, lss.ChapterID)

	if err != nil {
		return nil, errors.New("chapterID error")
	}

	var title string
	switch lss.LessonType {
	case "video":
		title = lss.Video.Title
	case "pdf":
		title = lss.Pdf.Title
	case "quiz":
		title = lss.Quiz.Title
	default:
		return nil, errors.New("invalid lesson type")
	}
	exists, err := ls.Repo.IsLessonTitleExist(ctx, title, lss.ChapterID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrConflictingData
	}
	lesson, err := ls.Repo.CreateLesson(ctx, lss)
	if err != nil {
		return nil, err
	}

	count, err := ls.Repo.GetLessonCountByChapterId(ctx, lss.ChapterID)

	if err != nil {
		return nil, err

	}

	if count > 0 {
		err := ls.Repo.UpdateChapterStatusToPublish(ctx, lss.ChapterID)

		if err != nil {
			return nil, err
		}

	}

	return lesson, nil

}

func (ls *LessonService) UpdateLesson(ctx context.Context, lss *domain.LessonAggregate) (*domain.LessonAggregate, error) {

	lesson, err := ls.Repo.GetLessonsByID(ctx, lss.ID) // just return domain.Lesson
	if err != nil {
		if errors.Is(err, domain.ErrDataNotFound) {
			return nil, err
		}
		return nil, err
	}

	switch lesson.LessonType {

	case "pdf":
		lesson_pdf, err := ls.Repo.GetPdfByLessonId(ctx, lesson.ID)
		if err != nil {
			if errors.Is(err, domain.ErrDataNotFound) {
				return nil, err
			}
			return nil, err
		}
		emptyData := lesson_pdf.PdfUrl == "" &&
			lesson_pdf.Title == ""

		if emptyData {
			return nil, err
		}
		sameData := lesson_pdf.PdfUrl == lss.Pdf.PdfUrl &&
			lesson_pdf.Title == lss.Pdf.Title

		if sameData {
			return nil, nil
		}

		lss.Pdf.Id = lesson_pdf.Id
		updatedLessonPdf, err := ls.Repo.UpdatePdf(ctx, lss.Pdf)
		if err != nil {
			return nil, err
		}

		lss.Pdf = updatedLessonPdf

	case "video":
		lesson_video, err := ls.Repo.GetVideoByLessonId(ctx, lesson.ID)
		if err != nil {
			if errors.Is(err, domain.ErrDataNotFound) {
				return nil, err
			}
			return nil, err
		}
		emptyData := lesson_video.VideoUrl == "" &&
			lesson_video.Title == ""

		if emptyData {
			return nil, err
		}
		sameData := lesson_video.VideoUrl == lss.Video.VideoUrl &&
			lesson_video.Title == lss.Video.Title

		if sameData {
			return nil, nil
		}

		lss.Video.Id = lesson_video.Id
		updatedLessonVideo, err := ls.Repo.UpdateVideo(ctx, lss.Video)
		if err != nil {
			return nil, errors.New("updateee errorrrr")
		}

		lss.Video = updatedLessonVideo

	default:
		return nil, errors.New("unsupported lesson type")
	}

	return lss, nil
}

func (s *LessonService) DeleteLesson(ctx context.Context, lss *domain.Lessons) error {

	less, err := s.Repo.GetLessonsByID(ctx, lss.ID)

	if err != nil {
		if errors.Is(err, domain.ErrDataNotFound) {
			return err
		}
		return err
	}

	switch less.LessonType {
	case "pdf":

		lesson_pdf, err := s.Repo.GetPdfByLessonId(ctx, less.ID)
		if err != nil {
			return err
		}

		err = s.Repo.DeletePdfByID(ctx, lesson_pdf.Id)
		if err != nil {
			return err
		}

		err = s.Repo.DeleteLessonByID(ctx, less.ID)
		if err != nil {
			return err
		}
		count, err := s.Repo.GetLessonCountByChapterId(ctx, lss.ChapterID)

		if err != nil {
			return err

		}

		if count > 0 {
			err := s.Repo.UpdateChapterStatusToPublish(ctx, lss.ChapterID)

			if err != nil {
				return err
			}

		}
		if count == 0 {
			err := s.Repo.UpdateChapterStatusToDraft(ctx, lss.ChapterID)
			if err != nil {
				return err
			}
		}

	case "video":

		lesson_video, err := s.Repo.GetVideoByLessonId(ctx, less.ID)
		if err != nil {
			return err
		}

		err = s.Repo.DeleteVideoByID(ctx, lesson_video.Id)
		if err != nil {
			return err
		}

		err = s.Repo.DeleteLessonByID(ctx, less.ID)
		if err != nil {
			return err
		}
		count, err := s.Repo.GetLessonCountByChapterId(ctx, lss.ChapterID)

		if err != nil {
			return err

		}

		if count > 0 {
			err := s.Repo.UpdateChapterStatusToPublish(ctx, lss.ChapterID)

			if err != nil {
				return err
			}

		}
		if count == 0 {
			err := s.Repo.UpdateChapterStatusToDraft(ctx, lss.ChapterID)
			if err != nil {
				return err
			}
		}

	}
	return nil

}

func (s *LessonService) GetLessonCountByCourseID(ctx context.Context, courseID uuid.UUID) (int, error) {

	count, err := s.Repo.GetLessonCountByCourseID(ctx, courseID)
	if err != nil {
		return 0, err
	}
	return count, nil

}

func (s *LessonService) GetChapterIDFromLessonID(ctx context.Context, lessonId uuid.UUID) (uuid.UUID, error) {
	return s.Repo.GetChapterIDFromLessonID(ctx, lessonId)
}

func (s *LessonService) GetLessonCountByChapterId(ctx context.Context, chapterID uuid.UUID) (int, error) {
	return s.Repo.LessonCountByChapterID(ctx, chapterID)

}
