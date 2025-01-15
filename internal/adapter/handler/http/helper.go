package http

import (
	"github.com/gin-gonic/gin"
	"main.go/internal/core/domain"
)

func getAuthPayload(ctx *gin.Context, key string) *domain.TokenPayload {
	return ctx.MustGet(key).(*domain.TokenPayload)
}
