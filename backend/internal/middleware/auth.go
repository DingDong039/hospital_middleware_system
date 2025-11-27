package middleware

import (
	"net/http"
	"strings"

	"github.com/agnos-hospital/backend/internal/service"
	"github.com/gin-gonic/gin"
)

// JWTAuth returns a middleware that validates JWT tokens
func JWTAuth(secret string) gin.HandlerFunc {
	authService := service.NewAuthService(secret, 0)

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "UNAUTHORIZED",
					"message": "Authorization header required",
				},
			})
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    "UNAUTHORIZED",
					"message": "Invalid authorization header format",
				},
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validate token
		claims, err := authService.ValidateToken(tokenString)
		if err != nil {
			code := "UNAUTHORIZED"
			message := "Invalid token"

			if err == service.ErrTokenExpired {
				code = "TOKEN_EXPIRED"
				message = "Token has expired"
			}

			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": gin.H{
					"code":    code,
					"message": message,
				},
			})
			c.Abort()
			return
		}

		// Set claims in context for handlers to use
		c.Set("staff_id", claims.StaffID)
		c.Set("hospital_id", claims.HospitalID)
		c.Set("username", claims.Username)

		c.Next()
	}
}
