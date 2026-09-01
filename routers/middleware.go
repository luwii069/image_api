package routers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	authServiceURL string
	httpClient     *http.Client
}

func NewAuthMiddleware(authServiceURL string) *AuthMiddleware {
	return &AuthMiddleware{
		authServiceURL: authServiceURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Extract auth_session cookie
		cookie, err := c.Cookie("auth_session")
		if err != nil || cookie == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Missing authentication session cookie",
			})
			return
		}

		// 2. Build verification request to /api/auth/verify
		verifyURL := fmt.Sprintf("%s/api/auth/verify", m.authServiceURL)
		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, verifyURL, nil)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to construct verification request",
			})
			return
		}

		req.AddCookie(&http.Cookie{
			Name:  "auth_session",
			Value: cookie,
		})

		// 3. Forward cookie to external Auth Service
		resp, err := m.httpClient.Do(req)
		if err != nil || resp.StatusCode != http.StatusOK {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Unauthorized session context",
			})
			return
		}
		defer resp.Body.Close()

		// 4. Extract user ID from auth response headers
		userID := resp.Header.Get("X-User-ID")
		if userID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid session verification context",
			})
			return
		}

		// 5. Inject user context and proceed
		c.Set("user_id", userID)
		c.Next()
	}
}