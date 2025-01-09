package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"main.go/internal/core/service"
)

/*pattern for  handler function is create a struct of the handler inside which you take the reference of the service

as you can see type RoleHandler struct {

Service *service.RoleService => all the services that are required by the handler is defined in the service.
}

*/

type RoleHandler struct {
	Service *service.RoleService
}

/*  now you need to create a constructor. where a suction newRole handler of type role service returns a reference of role handler
return &role handler {service:sercive}

*/

func NewRoleHandler(service *service.RoleService) *RoleHandler {
	return &RoleHandler{Service: service}
}

/* In handler we define how we get in the send the request body*/

type GetRoleRequest struct {
	Name string `json:"name" binding:"required"`
}

/* we define what we do from the incoming request. we use gin context to define a function.*/

func (h *RoleHandler) Role(ctx *gin.Context) { //function or method Role can only we used by struct role handler
	var req GetRoleRequest

	if err := ctx.ShouldBindJSON(&req); err != nil { //if error comes while we bind json a error is thrown as a bad request
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// we have called a service function create tole which returns a uuid.Uuid or a erroe and it is handled in a certain way
	roleID, err := h.Service.CreateRole(ctx.Request.Context(), req.Name)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Respond to the client
	ctx.JSON(http.StatusOK, gin.H{ //if everything is ok we respond this for the request
		"role_id":   roleID,
		"role_name": req.Name,
	})
}
