package services

import (
	"fmt"
	"log"

	"inventory-management-system/internal/models"

	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

type RBACService struct {
	enforcer *casbin.Enforcer
	db       *gorm.DB
}

func NewRBACService(db *gorm.DB) *RBACService {
	// Initialize Casbin adapter
	adapter, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		log.Fatal("Failed to initialize Casbin adapter:", err)
	}

	// Create enforcer with model file
	enforcer, err := casbin.NewEnforcer("rbac_model.conf", adapter)
	if err != nil {
		log.Fatal("Failed to create Casbin enforcer:", err)
	}

	// Load policies from database
	if err := enforcer.LoadPolicy(); err != nil {
		log.Fatal("Failed to load policies:", err)
	}

	// Initialize policies if empty
	if len(enforcer.GetPolicy()) == 0 {
		if err := initializePolicies(enforcer, db); err != nil {
			log.Fatal("Failed to initialize policies:", err)
		}
	}

	return &RBACService{
		enforcer: enforcer,
		db:       db,
	}
}

// CheckPermission checks if a user has permission to perform an action on a resource
func (r *RBACService) CheckPermission(userID uint, resource, action string) (bool, error) {
	// Get user roles
	user, err := r.getUserWithRoles(userID)
	if err != nil {
		return false, err
	}

	// Check permission for each role
	for _, role := range user.Roles {
		allowed, err := r.enforcer.Enforce(role.Name, resource, action)
		if err != nil {
			return false, err
		}
		if allowed {
			return true, nil
		}
	}

	return false, nil
}

// AddRole adds a role to a user
func (r *RBACService) AddRole(userID uint, roleName string) error {
	// Get user
	var user models.User
	if err := r.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return err
	}

	// Get role
	var role models.Role
	if err := r.db.Where("name = ?", roleName).First(&role).Error; err != nil {
		return err
	}

	// Add role to user
	if err := r.db.Model(&user).Association("Roles").Append(&role); err != nil {
		return err
	}

	// Add policy to Casbin
	_, err := r.enforcer.AddPolicy(roleName, "*", "*")
	return err
}

// RemoveRole removes a role from a user
func (r *RBACService) RemoveRole(userID uint, roleName string) error {
	// Get user
	var user models.User
	if err := r.db.Where("id = ?", userID).First(&user).Error; err != nil {
		return err
	}

	// Get role
	var role models.Role
	if err := r.db.Where("name = ?", roleName).First(&role).Error; err != nil {
		return err
	}

	// Remove role from user
	if err := r.db.Model(&user).Association("Roles").Delete(&role); err != nil {
		return err
	}

	// Remove policy from Casbin
	_, err := r.enforcer.RemovePolicy(roleName, "*", "*")
	return err
}

// GetUserPermissions returns all permissions for a user
func (r *RBACService) GetUserPermissions(userID uint) ([]string, error) {
	user, err := r.getUserWithRoles(userID)
	if err != nil {
		return nil, err
	}

	var permissions []string
	for _, role := range user.Roles {
		// Get role permissions from database
		var rolePermissions []models.Permission
		if err := r.db.Model(&role).Association("Permissions").Find(&rolePermissions); err != nil {
			return nil, err
		}

		for _, perm := range rolePermissions {
			permissions = append(permissions, fmt.Sprintf("%s:%s", perm.Resource, perm.Action))
		}
	}

	return permissions, nil
}

// getUserWithRoles gets a user with their roles loaded
func (r *RBACService) getUserWithRoles(userID uint) (*models.User, error) {
	var user models.User
	if err := r.db.Preload("Roles").Where("id = ?", userID).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// initializePolicies initializes default policies
func initializePolicies(enforcer *casbin.Enforcer, db *gorm.DB) error {
	// Get all roles and their permissions
	var roles []models.Role
	if err := db.Preload("Permissions").Find(&roles).Error; err != nil {
		return err
	}

	// Add policies for each role
	for _, role := range roles {
		for _, permission := range role.Permissions {
			_, err := enforcer.AddPolicy(role.Name, permission.Resource, permission.Action)
			if err != nil {
				return err
			}
		}
	}

	// Save policies
	return enforcer.SavePolicy()
}

// GetEnforcer returns the Casbin enforcer (for testing purposes)
func (r *RBACService) GetEnforcer() *casbin.Enforcer {
	return r.enforcer
}
