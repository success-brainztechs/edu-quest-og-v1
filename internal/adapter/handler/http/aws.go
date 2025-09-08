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
}

func (h *AwsHandler) CreatePresignedUrl(ctx *gin.Context) {
	var req PresignUrlRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}
	// payload, exists := ctx.Get(authorizationPayloadKey)
	// if !exists {
	// 	validationError(ctx, domain.ErrEmptyAuthorizationHeader)
	// 	return
	// }
	// userPayload, ok := payload.(*domain.TokenPayload)
	// if !ok {
	// 	validationError(ctx, domain.ErrInvalidAuthorizationHeader)
	// 	return
	// }

	file := &domain.UploadFile{
		FileName: req.FileName,
		Prefix:   req.Prefix,
	}

	upload, err := h.awsService.GetPreSignedURLSave(file)
	if err != nil {
		validationError(ctx, err)
		return
	}
	handleSuccess(ctx, upload)
}
