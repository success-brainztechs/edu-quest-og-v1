package http

import (
	"strings"

	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/gin-gonic/gin"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func getAuthPayload(ctx *gin.Context, key string) *domain.TokenPayload {
	return ctx.MustGet(key).(*domain.TokenPayload)
}

var validDays = map[string]struct{}{
	"Monday":    {},
	"Tuesday":   {},
	"Wednesday": {},
	"Thursday":  {},
	"Friday":    {},
	"Saturday":  {},
	"Sunday":    {},
}

// normalizeDay capitalizes the first letter and lowercases the rest
func normalizeDay(day string) string {
	caser := cases.Title(language.English)
	return caser.String(strings.ToLower(day))
}

// validateDay checks if the day string is valid
func validateDay(day string) bool {
	_, ok := validDays[day]
	return ok
}
func extractMeta(c *gin.Context) domain.Meta {
	return domain.Meta{
		UserAgent: c.Request.UserAgent(),
		IPAddress: c.ClientIP(),
	}
}
