package http

import (
	"net/http"
	"strings"

	"github.com/brainztechs/edu-quest/internal/core/port"
	"github.com/gin-gonic/gin"
)

const (
	authorizationHeaderKey  = "Authorization"
	authorizationType       = "Bearer"
	authorizationPayloadKey = "authorization_payload"
)

// func CORSMiddleware(allowedOrigins string) gin.HandlerFunc {
// 	originMap := map[string]bool{}
// 	for _, o := range strings.Split(allowedOrigins, ",") {
// 		originMap[strings.TrimSpace(o)] = true
// 	}

// 	return func(c *gin.Context) {
// 		origin := c.Request.Header.Get("Origin")

// 		if originMap[origin] {
// 			c.Header("Access-Control-Allow-Origin", origin)
// 			c.Header("Access-Control-Allow-Credentials", "true")
// 			c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, x-agent-code")
// 			c.Header("Access-Control-Allow-Methods", "POST, HEAD, PATCH, OPTIONS, GET, PUT, DELETE")
// 		}

// 		if c.Request.Method == http.MethodOptions {
// 			c.AbortWithStatus(http.StatusNoContent)
// 			return
// 		}

// 		c.Next()
// 	}
// }

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, x-agent-code")
		c.Header("Access-Control-Allow-Methods", "POST, HEAD, PATCH, OPTIONS, GET, PUT, DELETE")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func authMiddleware(token port.TokenService) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		authorizationHeader := ctx.GetHeader(authorizationHeaderKey)
		isEmpty := len(authorizationHeader) == 0

		if isEmpty {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Token is empty",
			})
			return

		}

		fields := strings.Fields(authorizationHeader)

		isValid := len(fields) == 2

		if !isValid {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Authorization Error format is invalid",
			})
			return
		}
		currentAuthorizationtype := fields[0]

		if currentAuthorizationtype != authorizationType {

			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Token should be Bearer Token",
			})
			return

		}
		accessToken := fields[1]

		payload, err := token.VerifyToken(accessToken)

		if err != nil {

			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Authorization Error -> format is invalid",
			})
			return

		}
		ctx.Set(authorizationPayloadKey, payload)
		ctx.Next()

	}
}

func instructorMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		payload := getAuthPayload(ctx, authorizationPayloadKey)

		isInstructor := payload.RoleName == "ROLE_INSTRUCTOR"

		if !isInstructor {

			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "Authorization Error -> You must be a an instructor to create a course",
			})
			return
		}

		ctx.Next()
	}
}
