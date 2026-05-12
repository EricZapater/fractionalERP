package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	// ContextKeyUserID is the key used to store the authenticated user ID in gin.Context.
	ContextKeyUserID = "userID"
)

// Middleware returns a Gin middleware that validates JWT tokens from the
// Authorization header (Bearer scheme). On success it stores the user ID
// in the context so downstream handlers can access it via
// c.GetString(auth.ContextKeyUserID).
func Middleware(jwtManager Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token d'autenticació requerit"})
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "format de token invàlid, utilitza Bearer <token>"})
			return
		}

		claims, err := jwtManager.Parse(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token invàlid o expirat"})
			return
		}

		c.Set(ContextKeyUserID, claims.UserID.String())
		c.Next()
	}
}
