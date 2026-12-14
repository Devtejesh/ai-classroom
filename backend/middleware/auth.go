package middleware

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"ai-classroom/backend/services"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware(
	jwtService *services.JWTService, db *sql.DB,
) gin.HandlerFunc {

	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header is required",
			})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header",
			})
			c.Abort()
			return
		}

		claims, err := jwtService.ValidateToken(c.Request.Context(), parts[1])

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token",
			})
			c.Abort()
			return
		}

		var currentVersion int64

		err = db.QueryRowContext(
			c.Request.Context(),
			`SELECT session_version
     FROM users
     WHERE id = $1 AND is_verified = TRUE`,
			claims.UserID,
		).Scan(&currentVersion)

		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid user session",
			})
			c.Abort()
			return
		}

		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "session validation unavailable",
			})
			c.Abort()
			return
		}

		if currentVersion != claims.SessionVersion {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "session expired. Please log in again.",
			})
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)

		c.Next()
	}
}
