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

	lesson, err := ls.Repo.CreateLesson(ctx, lss)
	if err != nil {
		return nil, err
	}

	count, err := ls.Repo.GetLessonCount(ctx, lss.ChapterID)

	if err != nil {
		return nil, err

	}

	if count > 0 {
		err := ls.Repo.UpdateLessonStatusToPublish(ctx, count)

		if err != nil {
			return nil, err
		}

	}

	return lesson, err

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
		// sameData := lesson_pdf.PdfUrl == lss.Pdf.PdfUrl &&
		// 	lesson_pdf.Title == lss.Pdf.Title

		// if sameData {
		// 	return nil, err
		// }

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
		// sameData := lesson_video.VideoUrl == lss.Video.VideoUrl &&
		// 	lesson_video.Title == lss.Video.Title

		// if sameData {
		// 	return nil, err
		// }

		lss.Video.Id = lesson_video.Id
		updatedLessonVideo, err := ls.Repo.UpdateVideo(ctx, lss.Video)
		if err != nil {
			return nil, errors.New("updateee errorrrr")
		}

		lss.Video = updatedLessonVideo

	default:
		return nil, errors.New("unsupported lesson type")
	}

	return lss, err
}
