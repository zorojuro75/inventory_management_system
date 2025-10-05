package handlers

import (
	"net/http"

	"inventory-management-system/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type AuthHandler struct {
	authService *services.AuthService
	rbacService *services.RBACService
	validator   *validator.Validate
}

func NewAuthHandler(authService *services.AuthService, rbacService *services.RBACService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		rbacService: rbacService,
		validator:   validator.New(),
	}
}

// Login handles user login
func (h *AuthHandler) Login(c echo.Context) error {
	var req services.LoginRequest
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

	// Authenticate user
	response, err := h.authService.Login(req, db)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, response)
}

// Register handles user registration
func (h *AuthHandler) Register(c echo.Context) error {
	var req services.RegisterRequest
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

	// Register user
	response, err := h.authService.Register(req, db)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusCreated, response)
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(c echo.Context) error {
	var req struct {
		RefreshToken string `json:"refresh_token" validate:"required"`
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

	// Refresh token
	response, err := h.authService.RefreshToken(req.RefreshToken, db)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"error": err.Error(),
		})
	}

	return c.JSON(http.StatusOK, response)
}

// Logout handles user logout
func (h *AuthHandler) Logout(c echo.Context) error {
	// In a stateless JWT implementation, logout is typically handled client-side
	// by removing the token from storage. However, you could implement a token
	// blacklist here if needed.

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Logged out successfully",
	})
}

// GetProfile returns the current user's profile
func (h *AuthHandler) GetProfile(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	// Get database from context (this should be injected properly)
	db := c.Get("db").(*gorm.DB)

	// Get user with roles
	var user struct {
		ID        uint    `json:"id"`
		Email     string  `json:"email"`
		Username  string  `json:"username"`
		FirstName string  `json:"first_name"`
		LastName  string  `json:"last_name"`
		IsActive  bool    `json:"is_active"`
		LastLogin *string `json:"last_login,omitempty"`
		Roles     []struct {
			ID          uint   `json:"id"`
			Name        string `json:"name"`
			Description string `json:"description"`
		} `json:"roles"`
	}

	if err := db.Table("users").
		Select("id, email, username, first_name, last_name, is_active, last_login").
		Where("id = ?", userID).
		First(&user).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "User not found",
		})
	}

	// Get user roles
	if err := db.Table("roles").
		Select("roles.id, roles.name, roles.description").
		Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Find(&user.Roles).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to get user roles",
		})
	}

	return c.JSON(http.StatusOK, user)
}

// UpdateProfile updates the current user's profile
func (h *AuthHandler) UpdateProfile(c echo.Context) error {
	userID := c.Get("user_id").(uint)

	var req struct {
		FirstName string `json:"first_name" validate:"omitempty,min=2,max=50"`
		LastName  string `json:"last_name" validate:"omitempty,min=2,max=50"`
		Email     string `json:"email" validate:"omitempty,email"`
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

	// Update user
	updates := make(map[string]interface{})
	if req.FirstName != "" {
		updates["first_name"] = req.FirstName
	}
	if req.LastName != "" {
		updates["last_name"] = req.LastName
	}
	if req.Email != "" {
		// Check if email already exists
		var existingUser struct {
			ID uint
		}
		if err := db.Table("users").Select("id").Where("email = ? AND id != ?", req.Email, userID).First(&existingUser).Error; err == nil {
			return c.JSON(http.StatusBadRequest, map[string]string{
				"error": "Email already exists",
			})
		}
		updates["email"] = req.Email
	}

	if err := db.Table("users").Where("id = ?", userID).Updates(updates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to update profile",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Profile updated successfully",
	})
}
