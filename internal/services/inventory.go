package services

import (
	"errors"
	"fmt"

	"inventory-management-system/internal/models"

	"gorm.io/gorm"
)

type InventoryService struct {
	db *gorm.DB
}

type CreateItemRequest struct {
	SKU              string  `json:"sku" validate:"required,min=3,max=50"`
	Name             string  `json:"name" validate:"required,min=2,max=255"`
	Description      string  `json:"description" validate:"max=1000"`
	Quantity         int     `json:"quantity" validate:"min=0"`
	ReorderThreshold int     `json:"reorder_threshold" validate:"min=0"`
	UnitPrice        float64 `json:"unit_price" validate:"min=0"`
	CostPrice        float64 `json:"cost_price" validate:"min=0"`
	Category         string  `json:"category" validate:"max=100"`
	Brand            string  `json:"brand" validate:"max=100"`
	Barcode          string  `json:"barcode"`
	ImageURL         string  `json:"image_url"`
	SupplierID       uint    `json:"supplier_id" validate:"required"`
	WarehouseID      uint    `json:"warehouse_id" validate:"required"`
}

type UpdateItemRequest struct {
	Name             *string  `json:"name" validate:"omitempty,min=2,max=255"`
	Description      *string  `json:"description" validate:"omitempty,max=1000"`
	ReorderThreshold *int     `json:"reorder_threshold" validate:"omitempty,min=0"`
	UnitPrice        *float64 `json:"unit_price" validate:"omitempty,min=0"`
	CostPrice        *float64 `json:"cost_price" validate:"omitempty,min=0"`
	Category         *string  `json:"category" validate:"omitempty,max=100"`
	Brand            *string  `json:"brand" validate:"omitempty,max=100"`
	Barcode          *string  `json:"barcode"`
	ImageURL         *string  `json:"image_url"`
	IsActive         *bool    `json:"is_active"`
}

type StockMovementRequest struct {
	Type      string `json:"type" validate:"required,oneof=in out adjustment transfer"`
	Quantity  int    `json:"quantity" validate:"required"`
	Reason    string `json:"reason" validate:"max=500"`
	Reference string `json:"reference" validate:"max=100"`
	Notes     string `json:"notes" validate:"max=1000"`
}

type InventoryResponse struct {
	*models.InventoryItem
	LowStock bool `json:"low_stock"`
}

func NewInventoryService(db *gorm.DB) *InventoryService {
	return &InventoryService{db: db}
}

// GetItems retrieves inventory items with pagination and filtering
func (s *InventoryService) GetItems(page, limit int, search, category, brand string, lowStockOnly bool) ([]InventoryResponse, int64, error) {
	var items []models.InventoryItem
	var total int64

	query := s.db.Model(&models.InventoryItem{}).Preload("Supplier").Preload("Warehouse")

	// Apply filters
	if search != "" {
		query = query.Where("name LIKE ? OR sku LIKE ? OR description LIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}
	if brand != "" {
		query = query.Where("brand = ?", brand)
	}
	if lowStockOnly {
		query = query.Where("quantity <= reorder_threshold")
	}

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Find(&items).Error; err != nil {
		return nil, 0, err
	}

	// Convert to response format
	var responses []InventoryResponse
	for _, item := range items {
		responses = append(responses, InventoryResponse{
			InventoryItem: &item,
			LowStock:      item.Quantity <= item.ReorderThreshold,
		})
	}

	return responses, total, nil
}

// GetItem retrieves a single inventory item
func (s *InventoryService) GetItem(id uint) (*InventoryResponse, error) {
	var item models.InventoryItem
	if err := s.db.Preload("Supplier").Preload("Warehouse").First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("item not found")
		}
		return nil, err
	}

	return &InventoryResponse{
		InventoryItem: &item,
		LowStock:      item.Quantity <= item.ReorderThreshold,
	}, nil
}

// CreateItem creates a new inventory item
func (s *InventoryService) CreateItem(req CreateItemRequest, userID uint) (*InventoryResponse, error) {
	// Check if SKU already exists
	var existingItem models.InventoryItem
	if err := s.db.Where("sku = ?", req.SKU).First(&existingItem).Error; err == nil {
		return nil, errors.New("item with this SKU already exists")
	}

	// Check if barcode already exists (if provided)
	if req.Barcode != "" {
		if err := s.db.Where("barcode = ?", req.Barcode).First(&existingItem).Error; err == nil {
			return nil, errors.New("item with this barcode already exists")
		}
	}

	// Verify supplier and warehouse exist
	var supplier models.Supplier
	if err := s.db.First(&supplier, req.SupplierID).Error; err != nil {
		return nil, errors.New("supplier not found")
	}

	var warehouse models.Warehouse
	if err := s.db.First(&warehouse, req.WarehouseID).Error; err != nil {
		return nil, errors.New("warehouse not found")
	}

	// Create item
	item := models.InventoryItem{
		SKU:              req.SKU,
		Name:             req.Name,
		Description:      req.Description,
		Quantity:         req.Quantity,
		ReorderThreshold: req.ReorderThreshold,
		UnitPrice:        req.UnitPrice,
		CostPrice:        req.CostPrice,
		Category:         req.Category,
		Brand:            req.Brand,
		Barcode:          req.Barcode,
		ImageURL:         req.ImageURL,
		SupplierID:       req.SupplierID,
		WarehouseID:      req.WarehouseID,
		IsActive:         true,
	}

	if err := s.db.Create(&item).Error; err != nil {
		return nil, err
	}

	// Create initial stock movement if quantity > 0
	if req.Quantity > 0 {
		movement := models.StockMovement{
			ItemID:    item.ID,
			UserID:    userID,
			Type:      "in",
			Quantity:  req.Quantity,
			Reason:    "Initial stock",
			Reference: "INITIAL",
		}
		s.db.Create(&movement)
	}

	// Create audit log
	auditLog := models.AuditLog{
		UserID:  userID,
		ItemID:  &item.ID,
		Action:  "CREATE_ITEM",
		Details: fmt.Sprintf("Created item: %s (%s)", item.Name, item.SKU),
	}
	s.db.Create(&auditLog)

	// Load relationships
	s.db.Preload("Supplier").Preload("Warehouse").First(&item, item.ID)

	return &InventoryResponse{
		InventoryItem: &item,
		LowStock:      item.Quantity <= item.ReorderThreshold,
	}, nil
}

// UpdateItem updates an existing inventory item
func (s *InventoryService) UpdateItem(id uint, req UpdateItemRequest, userID uint) (*InventoryResponse, error) {
	var item models.InventoryItem
	if err := s.db.First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("item not found")
		}
		return nil, err
	}

	// Update fields
	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.ReorderThreshold != nil {
		updates["reorder_threshold"] = *req.ReorderThreshold
	}
	if req.UnitPrice != nil {
		updates["unit_price"] = *req.UnitPrice
	}
	if req.CostPrice != nil {
		updates["cost_price"] = *req.CostPrice
	}
	if req.Category != nil {
		updates["category"] = *req.Category
	}
	if req.Brand != nil {
		updates["brand"] = *req.Brand
	}
	if req.Barcode != nil {
		// Check if barcode already exists (if provided)
		if *req.Barcode != "" {
			var existingItem models.InventoryItem
			if err := s.db.Where("barcode = ? AND id != ?", *req.Barcode, id).First(&existingItem).Error; err == nil {
				return nil, errors.New("item with this barcode already exists")
			}
		}
		updates["barcode"] = *req.Barcode
	}
	if req.ImageURL != nil {
		updates["image_url"] = *req.ImageURL
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	if err := s.db.Model(&item).Updates(updates).Error; err != nil {
		return nil, err
	}

	// Create audit log
	auditLog := models.AuditLog{
		UserID:  userID,
		ItemID:  &item.ID,
		Action:  "UPDATE_ITEM",
		Details: fmt.Sprintf("Updated item: %s (%s)", item.Name, item.SKU),
	}
	s.db.Create(&auditLog)

	// Load relationships
	s.db.Preload("Supplier").Preload("Warehouse").First(&item, id)

	return &InventoryResponse{
		InventoryItem: &item,
		LowStock:      item.Quantity <= item.ReorderThreshold,
	}, nil
}

// DeleteItem soft deletes an inventory item
func (s *InventoryService) DeleteItem(id uint, userID uint) error {
	var item models.InventoryItem
	if err := s.db.First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("item not found")
		}
		return err
	}

	// Check if item has stock
	if item.Quantity > 0 {
		return errors.New("cannot delete item with remaining stock")
	}

	if err := s.db.Delete(&item).Error; err != nil {
		return err
	}

	// Create audit log
	auditLog := models.AuditLog{
		UserID:  userID,
		ItemID:  &item.ID,
		Action:  "DELETE_ITEM",
		Details: fmt.Sprintf("Deleted item: %s (%s)", item.Name, item.SKU),
	}
	s.db.Create(&auditLog)

	return nil
}

// UpdateStock updates stock quantity for an item
func (s *InventoryService) UpdateStock(id uint, req StockMovementRequest, userID uint) (*InventoryResponse, error) {
	var item models.InventoryItem
	if err := s.db.First(&item, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("item not found")
		}
		return nil, err
	}

	// Calculate new quantity
	var newQuantity int
	switch req.Type {
	case "in", "adjustment":
		newQuantity = item.Quantity + req.Quantity
	case "out", "transfer":
		newQuantity = item.Quantity - req.Quantity
		if newQuantity < 0 {
			return nil, errors.New("insufficient stock")
		}
	default:
		return nil, errors.New("invalid movement type")
	}

	// Update quantity
	if err := s.db.Model(&item).Update("quantity", newQuantity).Error; err != nil {
		return nil, err
	}

	// Create stock movement record
	movement := models.StockMovement{
		ItemID:    item.ID,
		UserID:    userID,
		Type:      req.Type,
		Quantity:  req.Quantity,
		Reason:    req.Reason,
		Reference: req.Reference,
		Notes:     req.Notes,
	}
	if err := s.db.Create(&movement).Error; err != nil {
		return nil, err
	}

	// Create audit log
	auditLog := models.AuditLog{
		UserID:  userID,
		ItemID:  &item.ID,
		Action:  "UPDATE_STOCK",
		Details: fmt.Sprintf("Stock %s: %d units. New quantity: %d", req.Type, req.Quantity, newQuantity),
	}
	s.db.Create(&auditLog)

	// Check for low stock notification
	if newQuantity <= item.ReorderThreshold {
		// Create notification
		notification := models.Notification{
			UserID: userID,
			Title:  "Low Stock Alert",
			Message: fmt.Sprintf("Item %s (%s) is running low. Current quantity: %d, Reorder threshold: %d",
				item.Name, item.SKU, newQuantity, item.ReorderThreshold),
			Type: "warning",
		}
		s.db.Create(&notification)
	}

	// Load relationships
	s.db.Preload("Supplier").Preload("Warehouse").First(&item, id)

	return &InventoryResponse{
		InventoryItem: &item,
		LowStock:      item.Quantity <= item.ReorderThreshold,
	}, nil
}

// GetAuditLog retrieves audit logs for an item
func (s *InventoryService) GetAuditLog(itemID uint, page, limit int) ([]models.AuditLog, int64, error) {
	var logs []models.AuditLog
	var total int64

	query := s.db.Model(&models.AuditLog{}).Where("item_id = ?", itemID).Preload("User")

	// Get total count
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * limit
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// GetLowStockItems retrieves items that are below reorder threshold
func (s *InventoryService) GetLowStockItems() ([]InventoryResponse, error) {
	var items []models.InventoryItem
	if err := s.db.Preload("Supplier").Preload("Warehouse").
		Where("quantity <= reorder_threshold AND is_active = ?", true).
		Find(&items).Error; err != nil {
		return nil, err
	}

	var responses []InventoryResponse
	for _, item := range items {
		responses = append(responses, InventoryResponse{
			InventoryItem: &item,
			LowStock:      true,
		})
	}

	return responses, nil
}
