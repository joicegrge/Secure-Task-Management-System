// Package middleware holds functions that run before protected handlers.
package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"secure-task-management-system/internal/auth"
)

// RequireAuth stops requests that do not carry a valid token.
// It expects the header "Authorization: Bearer <token>".
// On success it stores the user's ID and role in the request context for later handlers.
// On failure it responds 401 and stops the request.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read the Authorization header and check that it uses the Bearer scheme.
		header := c.GetHeader("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(header, prefix) {
			abortUnauthorized(c, "missing or invalid authorization header")
			return
		}
		tokenString := strings.TrimSpace(strings.TrimPrefix(header, prefix))

		// Check the signature, algorithm and expiry. Expired or altered tokens fail here.
		claims, err := auth.ParseToken(tokenString)
		if err != nil {
			abortUnauthorized(c, "invalid or expired token")
			return
		}

		// The subject holds the user ID as text; convert it back to a number.
		userID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil {
			abortUnauthorized(c, "invalid or expired token")
			return
		}

		// Save the trusted identity so handlers can use it without reading the token again.
		c.Set("userID", userID)
		c.Set("role", claims.Role)

		// Continue to the next handler.
		c.Next()
	}
}

// abortUnauthorized sends a 401 response with a message and stops the request chain.
func abortUnauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": message})
}
