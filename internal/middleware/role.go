package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRole allows the request only if the logged-in user has the given role.
// It must run after RequireAuth, because that middleware stores the role in the context.
// Otherwise it responds 403 Forbidden and stops the request.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("role") != role {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "you do not have permission for this action"})
			return
		}
		c.Next()
	}
}
