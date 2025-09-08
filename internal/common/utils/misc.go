package utils

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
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
