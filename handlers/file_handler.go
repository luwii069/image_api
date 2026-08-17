// functions
// Receives the validated request, parses form-data/query params/route params,
// validates input presence, and delegates work to the service layer.
package handlers

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"

	"file-service/services"
)

type FileHandler struct {
	service *services.FileService
}

func NewFileHandler(service *services.FileService) *FileHandler {
	return &FileHandler{service: service}
}

func (h *FileHandler) Upload(c *gin.Context) {
	shopID := c.PostForm("shop_id")
	if shopID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "shop_id is required"})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file payload is required"})
		return
	}

	fileRecord, err := h.service.ProcessAndUpload(c.Request.Context(), shopID, fileHeader)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "File uploaded successfully",
		"data":    fileRecord,
	})
}

func (h *FileHandler) Delete(c *gin.Context) {
	fileID := c.Param("id")
	shopID := c.Query("shop_id")

	if fileID == "" || shopID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file id and shop_id query parameter are required"})
		return
	}

	err := h.service.Delete(c.Request.Context(), fileID, shopID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File deleted successfully"})
}

func (h *FileHandler) GetUsage(c *gin.Context) {
	shopID := c.Param("shop_id")
	if shopID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "shop_id parameter is required"})
		return
	}

	usage, err := h.service.GetUsage(c.Request.Context(), shopID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": usage})
}