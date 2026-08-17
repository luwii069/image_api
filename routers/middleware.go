// Validates the two required authentication cookies before allowing downstream access.
// if coookie is missing it aborts
// essentially  maps routes to handler functions
package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func DualCookieAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenCookie, err1 := c.Cookie("session_token")
		userCookie, err2 := c.Cookie("user_session")

		if err1 != nil || err2 != nil || tokenCookie == "" || userCookie == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication failed: Missing or invalid authentication cookies",
			})
			c.Abort()
			return
		}

		// Inject verified metadata into Gin context
		c.Set("user_id", userCookie)
		c.Next()
	}
}