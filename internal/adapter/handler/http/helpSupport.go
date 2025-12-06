package http

import (
	"github.com/brainztechs/edu-quest/internal/core/domain"
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type HelpSupportHandler struct {
	svc port.HelpSupportService
}

func NewHelpSupprtHandler(service port.HelpSupportService) *HelpSupportHandler {
	return &HelpSupportHandler{svc: service}
}

type CreateSupportRequestInput struct {
	FullName    string `json:"full_name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	PhoneNumber string `json:"phone_number"`
	Department  string `json:"department" binding:"required"`
	Subject     string `json:"subject" binding:"required"`
	Message     string `json:"message" binding:"required"`
}

func (h *HelpSupportHandler) CreateSupportRequest(ctx *gin.Context) {

	var input CreateSupportRequestInput
	if err := ctx.ShouldBindJSON(&input); err != nil {
		validationError(ctx, err)
		return
	}

	req := &domain.HelpSupportRequest{
		FullName:    input.FullName,
		Email:       input.Email,
		PhoneNumber: input.PhoneNumber,
		Department:  input.Department,
		Subject:     input.Subject,
		Message:     input.Message,
	}

	_, err := h.svc.CreateHelpTicket(ctx, req)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}

func (h *HelpSupportHandler) ListHelpRequests(ctx *gin.Context) {
	reqs, err := h.svc.ListSupportRequest(ctx)
	if err != nil {
		handleError(ctx, err)
		return
	}

	var resp []HelpRequestList
	for _, r := range reqs {
		resp = append(resp, NewHelpRequestList(r))
	}

	handleSuccess(ctx, resp)
}
func (h *HelpSupportHandler) GetHelpRequestByID(ctx *gin.Context) {
	idParam := ctx.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		validationError(ctx, err)
		return
	}

	req, err := h.svc.SupportRequestByID(ctx, id)
	if err != nil {
		handleError(ctx, err)
		return
	}

	resp := NewHelpRequestDetails(req)
	handleSuccess(ctx, resp)
}

type updateRequestBody struct {
	Status string  `json:"status" binding:"required"`
	Reply  string  `json:"reply"`
	Note   *string `json:"note"`
}

func (h *HelpSupportHandler) UpdateHelpRequest(ctx *gin.Context) {

	payload, exists := ctx.Get(authorizationPayloadKey)
	if !exists {
		validationError(ctx, domain.ErrEmptyAuthorizationHeader)
		return
	}

	userPayload, ok := payload.(*domain.TokenPayload)
	if !ok {
		validationError(ctx, domain.ErrInvalidAuthorizationHeader)
		return
	}
	idParam := ctx.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		validationError(ctx, err)
		return
	}

	var body updateRequestBody
	if err := ctx.ShouldBindJSON(&body); err != nil {
		handleError(ctx, err)
		return
	}

	up := domain.UpdateHelpAndSupport{
		ID:        id,
		Status:    body.Status,
		Reply:     body.Reply,
		Note:      body.Note,
		UpdatedBy: userPayload.UserId,
	}

	if err := h.svc.UpdateRequest(ctx, up); err != nil {
		handleError(ctx, err)
		return
	}

	resp := NewUpdatedHelpResponse(up)
	handleSuccess(ctx, resp)
}
