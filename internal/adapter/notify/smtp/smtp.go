package smtp

import (
	"fmt"
	"net/smtp"
	"os"

	"github.com/brainztechs/edu-quest/internal/adapter/config"
	"github.com/brainztechs/edu-quest/internal/common/utils"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

// SMTPNotifier sends emails using an SMTP server
type EmailSender struct {
	config *config.SMTP
}

// New creates a new SMTPNotifier
func NewSMTP(config *config.SMTP) *EmailSender {
	return &EmailSender{
		config: config,
	}
}

// SendEmail sends an email
func (s *EmailSender) SendNotification(notification *domain.Notification) error {
	email, ok := notification.Receiver["email"].(string)
	if !ok || email == "" {
		return nil
	}
	if !s.config.Enabled {
		return nil
	}
	mail := Mail{
		Subject: notification.Title,
		Body:    utils.GenerateHtmlBody(*notification),
		To:      email,
	}
	return sendEmail(s.config, mail)
}

type Mail struct {
	Subject string
	Body    string
	To      string
}

func sendEmail(s *config.SMTP, m Mail) error {
	if !s.Enabled {
		return nil
	}
	msg := buildMessage(s, m)
	auth := smtp.PlainAuth("", s.User, s.Password, s.Host)
	err := smtp.SendMail(s.Host+":"+s.Port, auth, s.Sender, []string{m.To}, []byte(msg))
	if err != nil {
		return err
	}
	return nil
}

func buildMessage(smtp *config.SMTP, mail Mail) string {
	subjectPrefix := ""
	if os.Getenv("APP_ENV") != "production" {
		subjectPrefix = "(DEV)"
	}
	msg := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\r\n"
	msg += fmt.Sprintf("From: %s\r\n", smtp.Sender)
	msg += fmt.Sprintf("To: %s\r\n", mail.To)
	msg += fmt.Sprintf("Subject: %s %s\r\n", subjectPrefix, mail.Subject)
	msg += fmt.Sprintf("\r\n%s\r\n", mail.Body)
	return msg
}
