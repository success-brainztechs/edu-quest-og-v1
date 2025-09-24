package resend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/brainztechs/edu-quest/internal/adapter/config"
	"github.com/brainztechs/edu-quest/internal/common/utils"
	"github.com/brainztechs/edu-quest/internal/core/constants"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type EmailSender struct {
	config *config.Resend
}

// New creates a new Resend EmailSender
func NewResend(config *config.Resend) *EmailSender {
	return &EmailSender{
		config: config,
	}
}

// SendNotification sends an email using Resend API
func (s *EmailSender) SendNotification(notification *domain.Notification) error {
	email, ok := notification.Receiver["email"].(string)
	if !ok || email == "" {
		fmt.Println("Errorrr 1")
		return nil
	}
	if s.config.ApiKey == "" {
		fmt.Println("Errorrr 2")
		return nil
	}

	mail := Mail{
		Subject: notification.Title,
		Body:    utils.GenerateHtmlBody(*notification),
		To:      email,
		From:    constants.From,
	}

	return sendEmail(s, mail)
}

type Mail struct {
	Subject string
	Body    string
	To      string
	From    string
}

type resendEmailPayload struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	HTML    string   `json:"html"`
}

func sendEmail(s *EmailSender, m Mail) error {
	payload := resendEmailPayload{
		From:    m.From,
		To:      []string{m.To},
		Subject: m.Subject,
		HTML:    m.Body,
	}

	data, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://api.resend.com/emails", bytes.NewBuffer(data))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+s.config.ApiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("resend API error: %s", resp.Status)
	}

	return nil
}
