// Directs the HTTP method and route path to the appropriate handler.
package routers

import (
	"github.com/gin-gonic/gin"

	"file-service/handlers"
)

func SetupRouter(handler *handlers.FileHandler) *gin.Engine {
	r := gin.Default()

	// Protected routes behind dual cookie validation
	api := r.Group("/api/v1")
	api.Use(DualCookieAuthMiddleware())
	{
		api.POST("/files/upload", handler.Upload)
		api.DELETE("/files/:id", handler.Delete)
		api.GET("/shops/:shop_id/usage", handler.GetUsage)
	}

	return r
}