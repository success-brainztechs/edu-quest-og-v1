package http

import (
	"io"

	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
)

type MuxHandler struct {
	muxService port.MuxService
}

func NewmuxHandler(s port.MuxService) *MuxHandler {
	return &MuxHandler{muxService: s}
}

func (h *MuxHandler) CreateUPloadUrl(ctx *gin.Context) {
	upload, err := h.muxService.CreateUploadURL(ctx)
	if err != nil {
		validationError(ctx, err)
		return
	}
	handleSuccess(ctx, upload)
}

func (h *MuxHandler) Webhook(ctx *gin.Context) {
	body, _ := io.ReadAll(ctx.Request.Body)
	err := h.muxService.HandleWebhook(ctx, body)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}
