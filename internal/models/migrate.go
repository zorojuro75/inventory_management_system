package models

import (
	"gorm.io/gorm"
)

// AutoMigrate runs database migrations for all models
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		// User related models
		&User{},
		&Role{},
		&Permission{},
		&UserRole{},
		&RolePermission{},

		// Inventory related models
		&Supplier{},
		&Warehouse{},
		&InventoryItem{},
		&StockMovement{},
		&Order{},
		&OrderItem{},
		&AuditLog{},
		&Notification{},
	)
}

// SeedData seeds the database with initial data
func SeedData(db *gorm.DB) error {
	// Create default roles
	roles := []Role{
		{
			Name:        "admin",
			Description: "Full system access",
			IsActive:    true,
		},
		{
			Name:        "warehouse_staff",
			Description: "Manage stock quantities and physical audits",
			IsActive:    true,
		},
		{
			Name:        "sales",
			Description: "View inventory and create orders",
			IsActive:    true,
		},
	}

	for _, role := range roles {
		if err := db.FirstOrCreate(&role, Role{Name: role.Name}).Error; err != nil {
			return err
		}
	}

	// Create default permissions
	permissions := []Permission{
		// Inventory permissions
		{Name: "inventory:read", Resource: "inventory", Action: "read", Description: "Read inventory items"},
		{Name: "inventory:write", Resource: "inventory", Action: "write", Description: "Create/update inventory items"},
		{Name: "inventory:delete", Resource: "inventory", Action: "delete", Description: "Delete inventory items"},
		{Name: "inventory:stock", Resource: "inventory", Action: "stock", Description: "Manage stock quantities"},

		// User permissions
		{Name: "users:read", Resource: "users", Action: "read", Description: "Read users"},
		{Name: "users:write", Resource: "users", Action: "write", Description: "Create/update users"},
		{Name: "users:delete", Resource: "users", Action: "delete", Description: "Delete users"},

		// Order permissions
		{Name: "orders:read", Resource: "orders", Action: "read", Description: "Read orders"},
		{Name: "orders:write", Resource: "orders", Action: "write", Description: "Create/update orders"},
		{Name: "orders:delete", Resource: "orders", Action: "delete", Description: "Delete orders"},

		// Report permissions
		{Name: "reports:read", Resource: "reports", Action: "read", Description: "Read reports"},
		{Name: "reports:write", Resource: "reports", Action: "write", Description: "Create reports"},

		// Notification permissions
		{Name: "notifications:read", Resource: "notifications", Action: "read", Description: "Read notifications"},
		{Name: "notifications:write", Resource: "notifications", Action: "write", Description: "Send notifications"},
	}

	for _, permission := range permissions {
		if err := db.FirstOrCreate(&permission, Permission{Name: permission.Name}).Error; err != nil {
			return err
		}
	}

	// Assign permissions to roles
	var adminRole, warehouseRole, salesRole Role
	db.Where("name = ?", "admin").First(&adminRole)
	db.Where("name = ?", "warehouse_staff").First(&warehouseRole)
	db.Where("name = ?", "sales").First(&salesRole)

	// Admin gets all permissions
	var allPermissions []Permission
	db.Find(&allPermissions)
	for _, permission := range allPermissions {
		db.Model(&adminRole).Association("Permissions").Append(&permission)
	}

	// Warehouse staff permissions
	warehousePermissions := []string{
		"inventory:read", "inventory:write", "inventory:stock",
		"orders:read", "notifications:read",
	}
	for _, permName := range warehousePermissions {
		var permission Permission
		db.Where("name = ?", permName).First(&permission)
		db.Model(&warehouseRole).Association("Permissions").Append(&permission)
	}

	// Sales permissions
	salesPermissions := []string{
		"inventory:read", "orders:read", "orders:write",
		"notifications:read",
	}
	for _, permName := range salesPermissions {
		var permission Permission
		db.Where("name = ?", permName).First(&permission)
		db.Model(&salesRole).Association("Permissions").Append(&permission)
	}

	// Create default warehouse
	warehouse := Warehouse{
		Name:     "Main Warehouse",
		Code:     "MAIN",
		Address:  "123 Main Street",
		City:     "New York",
		State:    "NY",
		Country:  "USA",
		IsActive: true,
	}
	if err := db.FirstOrCreate(&warehouse, Warehouse{Code: warehouse.Code}).Error; err != nil {
		return err
	}

	// Create default supplier
	supplier := Supplier{
		Name:        "Default Supplier",
		ContactName: "John Doe",
		Email:       "contact@supplier.com",
		Phone:       "+1-555-0123",
		Address:     "456 Supplier Ave",
		City:        "Chicago",
		State:       "IL",
		Country:     "USA",
		IsActive:    true,
	}
	if err := db.FirstOrCreate(&supplier, Supplier{Name: supplier.Name}).Error; err != nil {
		return err
	}

	return nil
}
