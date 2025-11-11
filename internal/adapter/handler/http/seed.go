package http

import (
	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
)

type SeedHandler struct {
	seedService port.SeedService
}

func NewSeedHandler(seedService port.SeedService) *SeedHandler {
	return &SeedHandler{
		seedService: seedService,
	}
}

func (h *SeedHandler) SeedRole(ctx *gin.Context) {
	err := h.seedService.SeedRoleTableFromCSV(ctx, "roles.csv")

	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}
func (h *SeedHandler) SeedLanguage(ctx *gin.Context) {
	err := h.seedService.SeedLanguageFromCSV(ctx, "languages.csv")

	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}
func (h *SeedHandler) GetCountries(ctx *gin.Context) {
	c, err := h.seedService.GetCountries(ctx)

	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, c)
}
func (h *SeedHandler) SeedCategory(ctx *gin.Context) {
	err := h.seedService.SeedCategoryFromCSV(ctx, "categories.csv")

	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}
