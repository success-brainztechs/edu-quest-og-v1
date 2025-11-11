package service

import (
	"context"
	"errors"

	"time"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type ChapterService struct {
	repo         port.ChaptersRepository
	courserepo   port.CourseRepository
	AduitService port.AuditService
}

func NewChapterService(repo port.ChaptersRepository, crepo port.CourseRepository, aduit port.AuditService) *ChapterService {
	return &ChapterService{repo: repo,
		courserepo:   crepo,
		AduitService: aduit,
	}
}

func (cs *ChapterService) CreateChapter(ctx context.Context, ch *domain.Chapters, meta *domain.Meta) (*domain.Chapters, error) {

	c, err := cs.courserepo.GetCourseIDAndCreatedBy(ctx, ch.CourseID)
	if err != nil {
		return nil, errors.New("courseId error ")
	}
	if c.CreatedBy != ch.CreatedBy {
		return nil, domain.ErrCreatingChapter
	}
	exists, err := cs.repo.IsChapterTitleExist(ctx, ch.Title, ch.CourseID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrChapterExists
	}

	ch.ID = uuid.New()

	now := time.Now()
	ch.CreatedAt = now
	ch.UpdatedAt = now

	chapter, err := cs.repo.NewChapter(ctx, ch)
	if err != nil {
		return nil, err
	}
	afterMap, err := StructToMap(chapter)
	if err != nil {
		return nil, err
	}

	audit := &domain.AuditLog{
		ActorId:    meta.UserID,
		ActorRole:  "Instructor",
		EntityType: "chapters",
		EntityId:   chapter.ID,
		Action:     "chapter.create",
		OccurredAt: time.Now(),
		IpAddress:  meta.IPAddress,
		UserAgent:  meta.UserAgent,
		DiffJson: map[string]any{
			"before": nil,
			"after":  afterMap,
		},
	}

	err = cs.AduitService.CreateAudit(ctx, audit)
	if err != nil {
		return nil, err
	}
	err = cs.courserepo.UpdateCourseUpdatedAt(ctx, ch.CourseID)
	if err != nil {
		return nil, err
	}

	return chapter, err

}
func (cs *ChapterService) UpdateChapters(ctx context.Context, chapter *domain.Chapters, meta *domain.Meta) (*domain.Chapters, error) {

	creatorID, err := cs.repo.GetChapterOwnerbyID(ctx, chapter.ID)
	if err != nil {
		return nil, err
	}

	// Check if the authenticated user is authorized
	if creatorID != meta.UserID {
		return nil, errors.New("unauthorized: you are not the owner of this chapter's course")
	}

	exisitingChapter, err := cs.repo.GetChapterByID(ctx, chapter.ID)
	if err != nil {
		return nil, err
	}

	chapter.ID = exisitingChapter.ID

	updatedChapter, err := cs.repo.UpdateChapter(ctx, chapter)
	if err != nil {
		return nil, err
	}
	err = cs.courserepo.UpdateCourseUpdatedAt(ctx, chapter.CourseID)
	if err != nil {
		return nil, err
	}
	beforeMap, err := StructToMap(exisitingChapter)
	if err != nil {
		return nil, err
	}
	afterMap, err := StructToMap(updatedChapter)
	if err != nil {
		return nil, err
	}

	diff := ComputeDiff(beforeMap, afterMap)
	if diff != nil {
		audit := &domain.AuditLog{
			ActorId:    meta.UserID,
			ActorRole:  "Instructor",
			EntityType: "chapters",
			EntityId:   updatedChapter.ID,
			Action:     "chapter.update",
			OccurredAt: time.Now(),
			IpAddress:  meta.IPAddress,
			UserAgent:  meta.UserAgent,
			DiffJson:   diff,
		}
		err = cs.AduitService.CreateAudit(ctx, audit)
		if err != nil {
			return nil, err
		}
	}
	return updatedChapter, nil
}

func (s *ChapterService) DeleteChapter(ctx context.Context, chapter *domain.Chapters, meta *domain.Meta) error {

	chap, err := s.repo.GetChapterByID(ctx, chapter.ID)
	if err != nil {

		return err
	}

	err = s.repo.DeleteChapterByID(ctx, chap.ID)
	if err != nil {
		return err
	}
	beforeMap, err := StructToMap(chap)
	if err != nil {
		return err
	}
	audit := &domain.AuditLog{
		ActorId:    meta.UserID,
		ActorRole:  "Instructor",
		EntityType: "chapters",
		EntityId:   chap.ID,
		Action:     "chapter.delete",
		OccurredAt: time.Now(),
		IpAddress:  meta.IPAddress,
		UserAgent:  meta.UserAgent,
		DiffJson: map[string]any{
			"before": beforeMap,
			"after":  nil,
		},
	}
	err = s.AduitService.CreateAudit(ctx, audit)
	if err != nil {
		return err
	}
	return nil
}

func (s ChapterService) UpdateChapterOrder(ctx context.Context, chapterIDs []uuid.UUID) error {
	return s.repo.UpdateChapterOrder(ctx, chapterIDs)
}
