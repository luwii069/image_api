package routers

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"file-service/handlers"
)

func SetupRouter(handler *handlers.FileHandler) *gin.Engine {
	r := gin.Default()

	// 1. Determine Auth Service URL by GIN_MODE
	authServiceURL := os.Getenv("AUTH_SERVICE_URL")
	if authServiceURL == "" {
		if gin.Mode() == gin.ReleaseMode {
			authServiceURL = "https://auth.disqav.com"
		} else {
			authServiceURL = "http://localhost:8080"
		}
	}

	authMiddleware := NewAuthMiddleware(authServiceURL)

	// 2. Unprotected endpoint for health checks / load balancers
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"mode":   gin.Mode(),
		})
	})

	// 3. Protected API routes
	api := r.Group("/api/v1")
	api.Use(authMiddleware.RequireAuth())
	{
		api.POST("/files/upload", handler.Upload)
		api.DELETE("/files/:id", handler.Delete)
		api.GET("/shops/:shop_id/usage", handler.GetUsage)
	}

	return r
}