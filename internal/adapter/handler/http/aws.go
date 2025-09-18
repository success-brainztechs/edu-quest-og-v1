package http

import (
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
)

type AwsHandler struct {
	awsService port.AwsService
}

func NewAwsHandler(a port.AwsService) *AwsHandler {
	return &AwsHandler{awsService: a}
}

type PresignUrlRequest struct {
	FileName string `json:"file_name"`
	Prefix   string `json:"prefix" binding:"required"`
	MimeType string `json:"mime_type"`
}

func (h *AwsHandler) CreatePresignedUrl(ctx *gin.Context) {
	var req PresignUrlRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	file := &domain.UploadFile{
		FileName: req.FileName,
		Prefix:   req.Prefix,
		MimeType: req.MimeType,
	}

	upload, err := h.awsService.GetPreSignedURLSave(file)
	if err != nil {
		validationError(ctx, err)
		return
	}
	handleSuccess(ctx, upload)
}
