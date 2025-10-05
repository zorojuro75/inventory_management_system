package handlers

import (
	"net/http"
	"strconv"

	"inventory-management-system/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type NotificationHandler struct {
	notificationService *services.NotificationService
	validator           *validator.Validate
}

func NewNotificationHandler(notificationService *services.NotificationService) *NotificationHandler {
	return &NotificationHandler{
		notificationService: notificationService,
		validator:           validator.New(),
	}
}

// GetNotifications retrieves notifications for the current user
func (h *NotificationHandler) GetNotifications(c echo.Context) error {
	// Get user ID from context
	userID := c.Get("user_id").(uint)

	// Get pagination parameters
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Get database from context (this should be injected properly)
	// db := c.Get("db").(*gorm.DB)

	// Get notifications
	notifications, total, err := h.notificationService.GetNotifications(userID, page, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve notifications",
		})
	}

	// Calculate pagination info
	totalPages := (total + int64(limit) - 1) / int64(limit)
	hasNext := int64(page) < totalPages
	hasPrev := page > 1

	return c.JSON(http.StatusOK, map[string]interface{}{
		"notifications": notifications,
		"pagination": map[string]interface{}{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
			"has_next":    hasNext,
			"has_prev":    hasPrev,
		},
	})
}

// MarkAsRead marks a notification as read
func (h *NotificationHandler) MarkAsRead(c echo.Context) error {
	// Get user ID from context
	userID := c.Get("user_id").(uint)

	// Get notification ID from URL parameter
	notificationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid notification ID",
		})
	}

	// Get database from context (this should be injected properly)
	// db := c.Get("db").(*gorm.DB)

	// Mark notification as read
	if err := h.notificationService.MarkAsRead(uint(notificationID), userID); err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Notification not found",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Notification marked as read",
	})
}

// SendNotification sends a custom notification
func (h *NotificationHandler) SendNotification(c echo.Context) error {
	var req struct {
		UserIDs []uint `json:"user_ids" validate:"required,min=1"`
		Title   string `json:"title" validate:"required,min=1,max=255"`
		Message string `json:"message" validate:"required,min=1,max=1000"`
		Type    string `json:"type" validate:"required,oneof=info warning error success"`
	}

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	// Validate request
	if err := h.validator.Struct(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Validation failed",
			"details": err.Error(),
		})
	}

	// Get database from context (this should be injected properly)
	db := c.Get("db").(*gorm.DB)

	// Send notification to each user
	for _, userID := range req.UserIDs {
		// Create notification record
		notification := struct {
			UserID  uint   `json:"user_id"`
			Title   string `json:"title"`
			Message string `json:"message"`
			Type    string `json:"type"`
		}{
			UserID:  userID,
			Title:   req.Title,
			Message: req.Message,
			Type:    req.Type,
		}

		if err := db.Table("notifications").Create(&notification).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Failed to create notification",
			})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Notifications sent successfully",
	})
}

// GetUnreadCount returns the count of unread notifications
func (h *NotificationHandler) GetUnreadCount(c echo.Context) error {
	// Get user ID from context
	userID := c.Get("user_id").(uint)

	// Get database from context (this should be injected properly)
	db := c.Get("db").(*gorm.DB)

	// Count unread notifications
	var count int64
	if err := db.Table("notifications").
		Where("user_id = ? AND is_read = ?", userID, false).
		Count(&count).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to count unread notifications",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"unread_count": count,
	})
}

// MarkAllAsRead marks all notifications as read for the current user
func (h *NotificationHandler) MarkAllAsRead(c echo.Context) error {
	// Get user ID from context
	userID := c.Get("user_id").(uint)

	// Get database from context (this should be injected properly)
	db := c.Get("db").(*gorm.DB)

	// Mark all notifications as read
	if err := db.Table("notifications").
		Where("user_id = ? AND is_read = ?", userID, false).
		Update("is_read", true).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to mark notifications as read",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "All notifications marked as read",
	})
}
