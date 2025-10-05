package handlers

import (
	"net/http"
	"strconv"
	"time"

	"inventory-management-system/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type FileHandler struct {
	fileService *services.FileService
	validator   *validator.Validate
}

func NewFileHandler(fileService *services.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
		validator:   validator.New(),
	}
}

// UploadFile handles file upload
func (h *FileHandler) UploadFile(c echo.Context) error {
	// Get the uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "No file uploaded",
		})
	}

	// Get folder from form data (default to "uploads")
	folder := c.FormValue("folder")
	if folder == "" {
		folder = "uploads"
	}

	// Validate file size (max 10MB)
	maxSize := int64(10 * 1024 * 1024) // 10MB
	if file.Size > maxSize {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "File size exceeds maximum allowed size (10MB)",
		})
	}

	// Validate file type
	allowedTypes := []string{
		"image/jpeg",
		"image/png",
		"image/gif",
		"image/webp",
		"application/pdf",
		"text/csv",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	}

	contentType := file.Header.Get("Content-Type")
	if !isAllowedFileType(contentType, allowedTypes) {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "File type not allowed. Allowed types: " + joinStrings(allowedTypes, ", "),
		})
	}

	// Upload file
	result, err := h.fileService.UploadFile(file, folder)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to upload file",
		})
	}

	return c.JSON(http.StatusOK, result)
}

// DeleteFile handles file deletion
func (h *FileHandler) DeleteFile(c echo.Context) error {
	// Get file ID from URL parameter
	fileID := c.Param("id")
	if fileID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "File ID is required",
		})
	}

	// Delete file
	if err := h.fileService.DeleteFile(fileID); err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "File not found",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "File deleted successfully",
	})
}

// GetFileURL generates a presigned URL for file access
func (h *FileHandler) GetFileURL(c echo.Context) error {
	// Get file key from URL parameter
	fileKey := c.Param("key")
	if fileKey == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "File key is required",
		})
	}

	// Get expiry from query parameter (default to 1 hour)
	expiryStr := c.QueryParam("expiry")
	expiry := int64(3600) // 1 hour in seconds
	if expiryStr != "" {
		if exp, err := strconv.ParseInt(expiryStr, 10, 64); err == nil {
			expiry = exp
		}
	}

	// Generate presigned URL
	url, err := h.fileService.GetFileURL(fileKey, time.Duration(expiry)*time.Second)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "File not found",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"url": url,
	})
}

// ListFiles lists files in a folder
func (h *FileHandler) ListFiles(c echo.Context) error {
	// Get folder from query parameter
	folder := c.QueryParam("folder")
	if folder == "" {
		folder = "uploads"
	}

	// Get recursive flag from query parameter
	recursive := c.QueryParam("recursive") == "true"

	// List files
	files, err := h.fileService.ListFiles(folder, recursive)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to list files",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"files": files,
		"count": len(files),
	})
}

// GetFileInfo retrieves information about a file
func (h *FileHandler) GetFileInfo(c echo.Context) error {
	// Get file key from URL parameter
	fileKey := c.Param("key")
	if fileKey == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "File key is required",
		})
	}

	// Get file info
	info, err := h.fileService.GetFileInfo(fileKey)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "File not found",
		})
	}

	return c.JSON(http.StatusOK, info)
}

// isAllowedFileType checks if the file type is allowed
func isAllowedFileType(contentType string, allowedTypes []string) bool {
	for _, allowedType := range allowedTypes {
		if contentType == allowedType {
			return true
		}
	}
	return false
}

// joinStrings joins a slice of strings with a separator
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}

	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}

	return result
}
