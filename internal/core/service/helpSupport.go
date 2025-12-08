package service

import (
	"context"
	"fmt"
	"log"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/google/uuid"
)

type HelpSupportService struct {
	repo         port.HelpSupportRepository
	notifService port.NotificationService
}

func NewHelpSupportService(repo port.HelpSupportRepository, notifService port.NotificationService) *HelpSupportService {
	return &HelpSupportService{repo: repo, notifService: notifService}
}
func (s *HelpSupportService) CreateHelpTicket(ctx context.Context, req *domain.HelpSupportRequest) (*domain.HelpSupportRequest, error) {

	created, err := s.repo.CreateHelpTicket(ctx, req)
	if err != nil {
		return nil, err
	}
	go func(details *domain.HelpSupportRequest) {

		ctx := context.Background()

		notifStudent := &domain.Notification{
			Title:     "Help & Support Ticket Created",
			Channel:   "email",
			EventType: "support_ticket_created",
			Category:  "system",
			Status:    "unread",
			//ReceiverID: studentProfile.UserID,
			Receiver: domain.MapType{
				"email": details.Email,
			},
			Metadata: domain.MapType{
				"body": map[string]any{
					"Header": "Your Help And Support Ticket Has Been Created",
					"Message": fmt.Sprintf(
						"Hi %s,\n\nYour help & support ticket **%s** has been successfully received.\nOur support team will review your request and get back to you shortly.\n\nThank you,\nSupport Team",
						details.FullName,
						details.Subject),
				},
			},
		}
		notifTeam := &domain.Notification{
			Title:     "New Help & Support Request",
			Channel:   "email",
			EventType: "support_ticket_new",
			Category:  "system",
			Status:    "unread",
			Receiver: domain.MapType{
				"email": "brainztechsnepal@gmail.com",
			},
			Metadata: domain.MapType{
				"body": map[string]any{
					"Header": "New Help And Support Ticket",
					"Message": fmt.Sprintf(
						"A new help & support ticket has been submitted.<br><br>"+
							"Ticket ID: %s<br>"+
							"Customer: %s<br>"+
							"Email: %s<br>"+
							"Subject: %s<br>"+
							"Details: %s",
						details.ID,
						details.FullName,
						details.Email,
						details.Subject,
						details.Message,
					),
				},
			},
		}

		if _, err := s.notifService.CreateNotification(ctx, notifStudent); err != nil {
			log.Println("notification error:", err)
		}
		if _, err := s.notifService.CreateNotification(ctx, notifTeam); err != nil {
			log.Println("notification error:", err)
		}

	}(req)

	return created, nil
}
func (s *HelpSupportService) ListSupportRequest(ctx context.Context) ([]*domain.HelpSupportRequest, error) {
	return s.repo.ListSupportRequest(ctx)
}
func (s *HelpSupportService) SupportRequestByID(ctx context.Context, id uuid.UUID) (*domain.HelpSupportRequest, error) {
	return s.repo.SupportRequestByID(ctx, id)
}
func (s *HelpSupportService) UpdateRequest(ctx context.Context, up domain.UpdateHelpAndSupport) error {
	return s.repo.UpdateRequest(ctx, up)
}
