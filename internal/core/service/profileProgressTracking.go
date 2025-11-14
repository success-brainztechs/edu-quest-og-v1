package service

import (
	"context"
	"errors"
	"log"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type ProfileProgressTrackingService struct {
	repo                port.ProfileProgressTrackingRepository
	userRepo            port.UserRepository
	notificationService port.NotificationService
}

func NewProfileProgressTrackingService(repo port.ProfileProgressTrackingRepository, userRepo port.UserRepository, notif port.NotificationService) *ProfileProgressTrackingService {
	return &ProfileProgressTrackingService{
		repo:                repo,
		userRepo:            userRepo,
		notificationService: notif,
	}
}

func (p *ProfileProgressTrackingService) GetInstructorProfileProgress(ctx context.Context, profileId uuid.UUID) (*domain.InstructorProfileProgress, error) {
	return p.repo.GetInstructorProfileProgress(ctx, profileId)
}

func (p *ProfileProgressTrackingService) InsertInstructorProfileProgress(ctx context.Context, profileProgress *domain.InstructorProfileProgress) (*domain.InstructorProfileProgress, error) {
	return p.repo.InsertInstructorProfileProgress(ctx, profileProgress)
}

func (p *ProfileProgressTrackingService) TrackInstructorProfileProgress(ctx context.Context, profileProgress *domain.InstructorProfileProgress, user_id uuid.UUID) (*domain.InstructorProfileProgress, error) {
	// Get the profile_id
	profile_id, err := p.userRepo.GetProfileIdByUserId(ctx, user_id)
	if err != nil {
		return nil, errors.New("could not get profile id from user id")
	}

	profileProgress.ProfileId = *profile_id

	profileProgress, err = p.InsertInstructorProfileProgress(ctx, profileProgress)
	if err != nil {
		return nil, err

	}

	if profileProgress.Feature == "review" && profileProgress.Step == 7 {
		go func() {

			ctx := context.Background()
			notifAdmin := &domain.Notification{
				Title:     "New Instructor Registration",
				Subtitle:  "A new instructor has registered. Please review and verify their profile.",
				Channel:   "in-app",
				EventType: "user_created",
				Category:  "message",
				Status:    "unread",
				Receiver: domain.MapType{
					"role": "ROLE_ADMIN",
				},
			}

			if _, err := p.notificationService.CreateNotification(ctx, notifAdmin); err != nil {
				log.Println("notification error:", err)
			}
		}()

	}

	return profileProgress, nil
}
