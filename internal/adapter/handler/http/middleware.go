package http

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func requiredAuth(ctx *gin.Context) {
	fmt.Println("I am inside the middleware ")
	ctx.Next()

}
