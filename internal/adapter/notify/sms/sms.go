package sms

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"strings"

	"github.com/brainztechs/edu-quest/internal/adapter/config"
	"github.com/brainztechs/edu-quest/internal/core/domain"
)

// SMSNotifier sends SMS messages using an external gateway
type SMSSender struct {
	config *config.SMS
	Client *http.Client
}

// New creates a new SMSNotifier
func NewSMSSender(config *config.SMS) *SMSSender {
	return &SMSSender{
		config: config,
		Client: &http.Client{},
	}
}

func (s *SMSSender) SendNotification(notification *domain.Notification) error {
	phone, ok := notification.Receiver["phone"].(string)
	if !ok || phone == "" {
		return nil
	}
	if os.Getenv("SMS_ENABLED") != "true" {
		return nil
	}

	res := sendSMS(strings.ReplaceAll(phone, "+977", ""), notification.Subtitle)
	fmt.Println("SMS Response:", res)
	return nil
}

func sendSMS(to string, text string) error {
	url := os.Getenv("SMS_URL")
	if url == "" {
		url = "https://sms.aakashsms.com/sms/v3/send"
	}
	token := os.Getenv("SMS_TOKEN")
	if token == "" {
		token = "a387d7df2d2b611e77f49216b62baf0d80d02c44f169b2c797010db70324ecf7"
	}
	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)
	_ = writer.WriteField("auth_token", token)
	_ = writer.WriteField("to", to)
	_ = writer.WriteField("text", text)
	err := writer.Close()
	if err != nil {
		return err
	}
	client := &http.Client{}
	req, err := http.NewRequest("POST", url, payload)

	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	// body, err := io.ReadAll(res.Body)
	// if err != nil {
	// 	return err
	// }
	// fmt.Println("SMS Response Body:", string(body))
	return nil
}
