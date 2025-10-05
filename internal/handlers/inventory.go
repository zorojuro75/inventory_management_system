package handlers

import (
	"net/http"
	"strconv"

	"inventory-management-system/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type InventoryHandler struct {
	inventoryService *services.InventoryService
	rbacService      *services.RBACService
	validator        *validator.Validate
}

func NewInventoryHandler(inventoryService *services.InventoryService, rbacService *services.RBACService) *InventoryHandler {
	return &InventoryHandler{
		inventoryService: inventoryService,
		rbacService:      rbacService,
		validator:        validator.New(),
	}
}

// GetItems retrieves inventory items with pagination and filtering
func (h *InventoryHandler) GetItems(c echo.Context) error {
	// Get pagination parameters
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Get filter parameters
	search := c.QueryParam("search")
	category := c.QueryParam("category")
	brand := c.QueryParam("brand")
	lowStockOnly := c.QueryParam("low_stock") == "true"

	// Get database from context (this should be injected properly)
	// db := c.Get("db").(*gorm.DB)

	// Get items
	items, total, err := h.inventoryService.GetItems(page, limit, search, category, brand, lowStockOnly)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve items",
		})
	}

	// Calculate pagination info
	totalPages := (total + int64(limit) - 1) / int64(limit)
	hasNext := int64(page) < totalPages
	hasPrev := page > 1

	return c.JSON(http.StatusOK, map[string]interface{}{
		"items": items,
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

// GetItem retrieves a single inventory item
func (h *InventoryHandler) GetItem(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid item ID",
		})
	}

	// Get database from context (this should be injected properly)
	// db := c.Get("db").(*gorm.DB)

	// Get item
	item, err := h.inventoryService.GetItem(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, item)
}

// CreateItem creates a new inventory item
func (h *InventoryHandler) CreateItem(c echo.Context) error {
	var req services.CreateItemRequest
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

	// Get user ID from context
	userID := c.Get("user_id").(uint)

	// Get database from context (this should be injected properly)
	// db := c.Get("db").(*gorm.DB)

	// Create item
	item, err := h.inventoryService.CreateItem(req, userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, item)
}

// UpdateItem updates an existing inventory item
func (h *InventoryHandler) UpdateItem(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid item ID",
		})
	}

	var req services.UpdateItemRequest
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

	// Get user ID from context
	userID := c.Get("user_id").(uint)

	// Get database from context (this should be injected properly)
	// db := c.Get("db").(*gorm.DB)

	// Update item
	item, err := h.inventoryService.UpdateItem(uint(id), req, userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, item)
}

// DeleteItem deletes an inventory item
func (h *InventoryHandler) DeleteItem(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid item ID",
		})
	}

	// Get user ID from context
	userID := c.Get("user_id").(uint)

	// Get database from context (this should be injected properly)
	// db := c.Get("db").(*gorm.DB)

	// Delete item
	if err := h.inventoryService.DeleteItem(uint(id), userID); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Item deleted successfully",
	})
}

// UpdateStock updates stock quantity for an item
func (h *InventoryHandler) UpdateStock(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid item ID",
		})
	}

	var req services.StockMovementRequest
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

	// Get user ID from context
	userID := c.Get("user_id").(uint)

	// Get database from context (this should be injected properly)
	// db := c.Get("db").(*gorm.DB)

	// Update stock
	item, err := h.inventoryService.UpdateStock(uint(id), req, userID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, item)
}

// GetAuditLog retrieves audit logs for an item
func (h *InventoryHandler) GetAuditLog(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid item ID",
		})
	}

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

	// Get audit logs
	logs, total, err := h.inventoryService.GetAuditLog(uint(id), page, limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve audit logs",
		})
	}

	// Calculate pagination info
	totalPages := (total + int64(limit) - 1) / int64(limit)
	hasNext := int64(page) < totalPages
	hasPrev := page > 1

	return c.JSON(http.StatusOK, map[string]interface{}{
		"logs": logs,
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

// GetLowStockItems retrieves items that are below reorder threshold
func (h *InventoryHandler) GetLowStockItems(c echo.Context) error {
	// Get database from context (this should be injected properly)
	// 	db := c.Get("db").(*gorm.DB)

	// Get low stock items
	items, err := h.inventoryService.GetLowStockItems()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to retrieve low stock items",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"items": items,
		"count": len(items),
	})
}
