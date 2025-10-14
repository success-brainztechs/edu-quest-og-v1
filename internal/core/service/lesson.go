package service

import (
	"context"
	"errors"
	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type LessonService struct {
	CourseRepo   port.CourseRepository
	Repo         port.LessonRepository
	AwsService   port.AwsService
	AuditService port.AuditService
}

func NewLessonService(repo port.LessonRepository, courseRepo port.CourseRepository, awsSvc port.AwsService, auditService port.AuditService) *LessonService {
	return &LessonService{
		Repo:         repo,
		CourseRepo:   courseRepo,
		AwsService:   awsSvc,
		AuditService: auditService,
	}
}

func (ls *LessonService) Newlesson(ctx context.Context, lss *domain.LessonAggregate, meta *domain.Meta) (*domain.LessonAggregate, error) {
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
		return nil, domain.ErrSameLesson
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
	switch lss.LessonType {
	case "video":
		lss.Video.LessonID = lss.ID
		afterMap, err := StructToMap(lss.Video)
		if err != nil {
			return nil, err
		}

		audit := &domain.AuditLog{
			ActorId:    meta.UserID,
			ActorRole:  "Instructor",
			EntityType: "videos",
			EntityId:   lesson.ID,
			Action:     "lesson.create.video",
			OccurredAt: time.Now(),
			IpAddress:  meta.IPAddress,
			UserAgent:  meta.UserAgent,
			DiffJson: map[string]any{
				"before": nil,
				"after":  afterMap,
			},
		}
		err = ls.AuditService.CreateAudit(ctx, audit)
		if err != nil {
			return nil, err
		}
	case "pdf":
		lss.Pdf.LessonID = lss.ID
		afterMap, err := StructToMap(lss)
		if err != nil {
			return nil, err
		}

		audit := &domain.AuditLog{
			ActorId:    meta.UserID,
			ActorRole:  "Instructor",
			EntityType: "pdf",
			EntityId:   lesson.ID,
			Action:     "lesson.create.pdf",
			OccurredAt: time.Now(),
			IpAddress:  meta.IPAddress,
			UserAgent:  meta.UserAgent,
			DiffJson: map[string]any{
				"before": nil,
				"after":  afterMap,
			},
		}
		err = ls.AuditService.CreateAudit(ctx, audit)
		if err != nil {
			return nil, err
		}

	}

	return lesson, nil

}

func (ls *LessonService) UpdateLesson(ctx context.Context, lss *domain.UpdateLessonAggregate, meta *domain.Meta) (*domain.UpdateLessonAggregate, error) {

	lesson, err := ls.Repo.GetLessonsByID(ctx, lss.Id)
	if err != nil {
		if errors.Is(err, domain.ErrDataNotFound) {
			return nil, err
		}
		return nil, err
	}
	err = ls.Repo.UpdateLessonUpdatedAt(ctx, lss.Id)
	if err != nil {
		return nil, err
	}
	err = ls.CourseRepo.UpdateCourseUpdatedAt(ctx, lss.CourseID)
	if err != nil {
		return nil, err
	}
	switch lesson.LessonType {

	case "pdf":
		lesson_pdf, err := ls.Repo.GetPdfByLessonId(ctx, lesson.ID)
		if err != nil {
			return nil, err
		}

		lss.Pdf.Id = lesson_pdf.Id

		updatedLessonPdf, err := ls.Repo.UpdatePdf(ctx, lss.Pdf)
		if err != nil {
			return nil, err
		}

		err = ls.Repo.UpdateLessonDuration(ctx, lss.Duration, lesson.ID)
		if err != nil {
			return nil, err
		}

		lss.Pdf = updatedLessonPdf

		beforeMap, err := StructToMap(lesson_pdf)
		if err != nil {
			return nil, err
		}
		afterMap, err := StructToMap(updatedLessonPdf)
		if err != nil {
			return nil, err
		}

		diff := ComputeDiff(beforeMap, afterMap)
		if diff != nil {
			audit := &domain.AuditLog{
				ActorId:    meta.UserID,
				ActorRole:  "Instructor",
				EntityType: "pdf",
				EntityId:   lesson.ID,
				Action:     "course.update.pdf",
				OccurredAt: time.Now(),
				IpAddress:  meta.IPAddress,
				UserAgent:  meta.UserAgent,
				DiffJson:   diff,
			}
			err = ls.AuditService.CreateAudit(ctx, audit)
			if err != nil {
				return nil, err
			}
		}

	case "video":
		lesson_video, err := ls.Repo.GetVideoByLessonId(ctx, lesson.ID)
		if err != nil {
			return nil, err
		}

		lss.Video.Id = lesson_video.Id
		updatedLessonVideo, err := ls.Repo.UpdateVideo(ctx, lss.Video)
		if err != nil {
			return nil, err
		}

		err = ls.Repo.UpdateLessonDuration(ctx, lss.Duration, lesson.ID)
		if err != nil {
			return nil, err
		}

		lss.Video = updatedLessonVideo
		beforeMap, err := StructToMap(lesson_video)
		if err != nil {
			return nil, err
		}
		afterMap, err := StructToMap(updatedLessonVideo)
		if err != nil {
			return nil, err
		}

		diff := ComputeDiff(beforeMap, afterMap)
		if diff != nil {
			audit := &domain.AuditLog{
				ActorId:    meta.UserID,
				ActorRole:  "Instructor",
				EntityType: "videos",
				EntityId:   lesson.ID,
				Action:     "lesson.update.video",
				OccurredAt: time.Now(),
				IpAddress:  meta.IPAddress,
				UserAgent:  meta.UserAgent,
				DiffJson:   diff,
			}
			err = ls.AuditService.CreateAudit(ctx, audit)
			if err != nil {
				return nil, err
			}
		}

	case "quiz":
		lesson_quiz, err := ls.Repo.GetQuizByLessonId(ctx, lesson.ID)
		if err != nil {
			if errors.Is(err, domain.ErrDataNotFound) {
				return nil, err
			}
			return nil, err
		}
		emptyData := lesson_quiz.Description == "" &&
			lesson_quiz.Title == ""

		if emptyData {
			return nil, err
		}

		lss.Quiz.Id = lesson_quiz.Id
		updatedLessonQuiz, err := ls.Repo.UpdateQuiz(ctx, lss.Quiz)
		if err != nil {
			return nil, err
		}

		lss.Quiz.Id = updatedLessonQuiz.Id
		for i := range lss.Quiz.Questions {
			if lss.Quiz.Questions[i].Id == uuid.Nil {
				_, err := ls.Repo.CreateQuestion(ctx, &lss.Quiz.Questions[i], lss.Quiz.Id)
				if err != nil {
					return nil, err
				}

			} else {
				_, err := ls.Repo.UpdateQuestion(ctx, &lss.Quiz.Questions[i], lss.Quiz.Id)
				if err != nil {
					return nil, err
				}

				if len(lss.Quiz.Questions[i].DeletedAnswersId) > 0 {
					err = ls.Repo.DeleteAnswerByIds(ctx, lss.Quiz.Questions[i].DeletedAnswersId)
					if err != nil {
						return nil, err
					}
				}
			}
		}

		//Now delete questions left.
		err = ls.Repo.DeleteQuestionByIds(ctx, lss.Quiz.DeletedQuestions)
		if err != nil {
			return nil, err
		}

	default:
		return nil, err
	}

	return lss, nil
}

func (s *LessonService) DeleteLesson(ctx context.Context, lss *domain.Lessons, meta *domain.Meta) error {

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
		beforeMap, err := StructToMap(lesson_pdf)
		if err != nil {
			return err
		}

		err = s.Repo.DeleteLessonByID(ctx, less.ID)
		if err != nil {
			return err
		}
		audit := &domain.AuditLog{
			ActorId:    meta.UserID,
			ActorRole:  "Instructor",
			EntityType: "pdf",
			EntityId:   less.ID,
			Action:     "lesson.delete.pdf",
			OccurredAt: time.Now(),
			IpAddress:  meta.IPAddress,
			UserAgent:  meta.UserAgent,
			DiffJson: map[string]any{
				"before": beforeMap,
				"after":  nil,
			},
		}
		err = s.AuditService.CreateAudit(ctx, audit)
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
		beforeMap, err := StructToMap(lesson_video)
		if err != nil {
			return err
		}

		err = s.Repo.DeleteLessonByID(ctx, less.ID)
		if err != nil {
			return err
		}
		audit := &domain.AuditLog{
			ActorId:    meta.UserID,
			ActorRole:  "Instructor",
			EntityType: "videos",
			EntityId:   less.ID,
			Action:     "lesson.delete.video",
			OccurredAt: time.Now(),
			IpAddress:  meta.IPAddress,
			UserAgent:  meta.UserAgent,
			DiffJson: map[string]any{
				"before": beforeMap,
				"after":  nil,
			},
		}
		err = s.AuditService.CreateAudit(ctx, audit)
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

	case "quiz":
		lesson_quiz, err := s.Repo.GetQuizByLessonId(ctx, less.ID)
		if err != nil {
			return err
		}

		err = s.Repo.DeleteQuizById(ctx, lesson_quiz.Id)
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

func (s *LessonService) UpdateLessonPreview(ctx context.Context, status bool, lessonID uuid.UUID) error {
	return s.Repo.UpdateLessonPreview(ctx, status, lessonID)

}

func (s *LessonService) UpdateLessonOrder(ctx context.Context, lessonIDs []uuid.UUID) error {
	return s.Repo.UpdateLessonOrder(ctx, lessonIDs)
}
func (s *LessonService) UpdateMuxData(ctx context.Context, video *domain.Video) (*domain.Video, error) {
	return s.Repo.UpdateMuxData(ctx, video)
}
func (s *LessonService) GetCourseIDFromLessonID(ctx context.Context, LessonId uuid.UUID) (uuid.UUID, error) {
	return s.Repo.GetCourseIDFromLessonID(ctx, LessonId)
}
func (s *LessonService) UpdateLessonDuration(ctx context.Context, duration string, lessonID uuid.UUID) error {
	return s.Repo.UpdateLessonDuration(ctx, duration, lessonID)
}
