package http

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// 	"main.go/internal/core/service"
// )

// type LoginHandler struct {
// 	Service *service.LoginService
// }

// func NewLoginHandler(ser *service.LoginService) *LoginHandler {
// 	return &LoginHandler{Service: ser}
// }

// func (h *LoginHandler) LoginUser(ctx *gin.Context) {
// 	var req service.LoginRequest

// 	if err := ctx.ShouldBindJSON(&req); err != nil {
// 		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	result, err := h.Service.LoginUser(ctx.Request.Context(), req)
// 	if err != nil {
// 		ctx.JSON(http.StatusInternalServerError, gin.H{
// 			"error": err.Error(),
// 		})
// 		return
// 	}

// 	ctx.JSON(http.StatusOK, result)
// }
