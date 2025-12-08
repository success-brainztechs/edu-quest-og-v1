package utils

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html/template"
	"math/rand"
	"strconv"
	"time"

	"path/filepath"
	"strings"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

func GenerateFilename(prefix, originalFilename string) string {
	// Get extension
	ext := filepath.Ext(originalFilename)

	// Generate a random 5-digit number
	randomNumber := rand.Intn(90000) + 10000 // ensures number is always 5 digits
	// Clean base name
	baseName := strings.TrimSuffix(originalFilename, ext)
	safeBase := strings.ReplaceAll(baseName, " ", "_")

	// Build structured S3 key
	return fmt.Sprintf("%s/%d_%s%s", prefix, randomNumber, safeBase, ext)
}
func GenerateHtmlBody(notification domain.Notification) string {
	tmpl, err := template.ParseFiles("templates/email.html")
	if err != nil {
		return notification.Subtitle
	}

	// Expect Metadata["body"] map or fall back to defaults
	bodyData, ok := notification.Metadata["body"].(map[string]any)
	if !ok {
		bodyData = map[string]any{
			"Header":     notification.Title,
			"Message":    notification.Subtitle,
			"Highlight":  "",
			"ButtonURL":  "",
			"ButtonText": "",
		}
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, bodyData); err != nil {
		return notification.Subtitle
	}

	return buf.String()
}

func GenerateRandomNumber() string {
	min := 100000
	max := 999999
	// The range for IntN is max - min + 1
	randomNumber := min + rand.Intn(max-min+1)

	return strconv.Itoa(randomNumber)

}
func GenerateNumericReference() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Take last 2 digits of Unix timestamp
	timestampPart := time.Now().Unix() % 100

	// Take 4 random digits
	randomPart := r.Intn(10000)

	return fmt.Sprintf("%02d%04d", timestampPart, randomPart)
}

const SignedFieldNames = "total_amount,transaction_uuid,product_code"

func GenerateSignature(totalAmount, txUUID, productCode, secretKey string) (string, string) {
	message := fmt.Sprintf(
		"total_amount=%s,transaction_uuid=%s,product_code=%s",
		totalAmount, txUUID, productCode,
	)
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(message))
	raw := mac.Sum(nil)
	return base64.StdEncoding.EncodeToString(raw), SignedFieldNames
}

func GenerateSignatureV2(secretKey string, message string) string {
	// 1. Initialize HMAC with SHA256 and the secret key
	h := hmac.New(sha256.New, []byte(secretKey))

	// 2. Write the message bytes to the hash
	h.Write([]byte(message))

	// 3. Get the digest (h.Sum(nil)) and Base64-encode it (like base64.b64encode(digest).decode('utf-8'))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))

	return signature
}
