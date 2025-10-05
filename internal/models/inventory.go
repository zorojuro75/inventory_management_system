package models

import (
	"time"

	"gorm.io/gorm"
)

// InventoryItem represents an item in the inventory
type InventoryItem struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	SKU              string         `json:"sku" gorm:"uniqueIndex;not null" validate:"required,min=3,max=50"`
	Name             string         `json:"name" gorm:"not null" validate:"required,min=2,max=255"`
	Description      string         `json:"description" validate:"max=1000"`
	Quantity         int            `json:"quantity" gorm:"default:0" validate:"min=0"`
	ReorderThreshold int            `json:"reorder_threshold" gorm:"default:10" validate:"min=0"`
	UnitPrice        float64        `json:"unit_price" gorm:"type:decimal(10,2)" validate:"min=0"`
	CostPrice        float64        `json:"cost_price" gorm:"type:decimal(10,2)" validate:"min=0"`
	Category         string         `json:"category" validate:"max=100"`
	Brand            string         `json:"brand" validate:"max=100"`
	Barcode          string         `json:"barcode" gorm:"uniqueIndex"`
	ImageURL         string         `json:"image_url"`
	IsActive         bool           `json:"is_active" gorm:"default:true"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Foreign Keys
	SupplierID  uint `json:"supplier_id" gorm:"not null"`
	WarehouseID uint `json:"warehouse_id" gorm:"not null"`

	// Relationships
	Supplier       Supplier        `json:"supplier,omitempty" gorm:"foreignKey:SupplierID"`
	Warehouse      Warehouse       `json:"warehouse,omitempty" gorm:"foreignKey:WarehouseID"`
	StockMovements []StockMovement `json:"stock_movements,omitempty" gorm:"foreignKey:ItemID"`
	OrderItems     []OrderItem     `json:"order_items,omitempty" gorm:"foreignKey:ItemID"`
	AuditLogs      []AuditLog      `json:"audit_logs,omitempty" gorm:"foreignKey:ItemID"`
}

// Supplier represents a supplier
type Supplier struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null" validate:"required,min=2,max=255"`
	ContactName string         `json:"contact_name" validate:"max=255"`
	Email       string         `json:"email" validate:"email"`
	Phone       string         `json:"phone" validate:"max=20"`
	Address     string         `json:"address" validate:"max=500"`
	City        string         `json:"city" validate:"max=100"`
	State       string         `json:"state" validate:"max=100"`
	Country     string         `json:"country" validate:"max=100"`
	PostalCode  string         `json:"postal_code" validate:"max=20"`
	IsActive    bool           `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relationships
	Items []InventoryItem `json:"items,omitempty" gorm:"foreignKey:SupplierID"`
}

// Warehouse represents a warehouse or location
type Warehouse struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	Name       string         `json:"name" gorm:"not null" validate:"required,min=2,max=255"`
	Code       string         `json:"code" gorm:"uniqueIndex;not null" validate:"required,min=2,max=20"`
	Address    string         `json:"address" validate:"max=500"`
	City       string         `json:"city" validate:"max=100"`
	State      string         `json:"state" validate:"max=100"`
	Country    string         `json:"country" validate:"max=100"`
	PostalCode string         `json:"postal_code" validate:"max=20"`
	IsActive   bool           `json:"is_active" gorm:"default:true"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relationships
	Items []InventoryItem `json:"items,omitempty" gorm:"foreignKey:WarehouseID"`
}

// StockMovement represents a stock movement (in/out/adjustment)
type StockMovement struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	ItemID    uint           `json:"item_id" gorm:"not null"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	Type      string         `json:"type" gorm:"not null" validate:"required,oneof=in out adjustment transfer"`
	Quantity  int            `json:"quantity" gorm:"not null" validate:"required"`
	Reason    string         `json:"reason" validate:"max=500"`
	Reference string         `json:"reference" validate:"max=100"`
	Notes     string         `json:"notes" validate:"max=1000"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relationships
	Item InventoryItem `json:"item,omitempty" gorm:"foreignKey:ItemID"`
	User User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// Order represents an order
type Order struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	OrderNumber string         `json:"order_number" gorm:"uniqueIndex;not null" validate:"required"`
	Status      string         `json:"status" gorm:"not null;default:'pending'" validate:"required,oneof=pending processing shipped delivered cancelled"`
	TotalAmount float64        `json:"total_amount" gorm:"type:decimal(10,2)" validate:"min=0"`
	Notes       string         `json:"notes" validate:"max=1000"`
	CreatedBy   uint           `json:"created_by" gorm:"not null"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relationships
	Creator    User        `json:"creator,omitempty" gorm:"foreignKey:CreatedBy"`
	OrderItems []OrderItem `json:"order_items,omitempty" gorm:"foreignKey:OrderID"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	OrderID    uint           `json:"order_id" gorm:"not null"`
	ItemID     uint           `json:"item_id" gorm:"not null"`
	Quantity   int            `json:"quantity" gorm:"not null" validate:"required,min=1"`
	UnitPrice  float64        `json:"unit_price" gorm:"type:decimal(10,2)" validate:"min=0"`
	TotalPrice float64        `json:"total_price" gorm:"type:decimal(10,2)" validate:"min=0"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relationships
	Order Order         `json:"order,omitempty" gorm:"foreignKey:OrderID"`
	Item  InventoryItem `json:"item,omitempty" gorm:"foreignKey:ItemID"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	ItemID    *uint          `json:"item_id,omitempty"`
	Action    string         `json:"action" gorm:"not null" validate:"required"`
	Details   string         `json:"details" validate:"max=1000"`
	IPAddress string         `json:"ip_address" validate:"max=45"`
	UserAgent string         `json:"user_agent" validate:"max=500"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relationships
	User User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Item *InventoryItem `json:"item,omitempty" gorm:"foreignKey:ItemID"`
}

// Notification represents a notification
type Notification struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	Title     string         `json:"title" gorm:"not null" validate:"required,max=255"`
	Message   string         `json:"message" gorm:"not null" validate:"required,max=1000"`
	Type      string         `json:"type" gorm:"not null" validate:"required,oneof=info warning error success"`
	IsRead    bool           `json:"is_read" gorm:"default:false"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`

	// Relationships
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}
