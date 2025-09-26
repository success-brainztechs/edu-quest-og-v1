package utils

import (
	"bytes"
	"fmt"
	"html/template"
	"math/rand"
	"strconv"

	"os"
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
	tmplBytes, err := os.ReadFile("templates/email.html")
	if err != nil {
		return notification.Subtitle
	}

	tmpl, err := template.New("email").Parse(string(tmplBytes))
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
