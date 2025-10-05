package middleware

import (
	"net/http"
	"strings"
	"time"

	"inventory-management-system/internal/config"
	"inventory-management-system/internal/services"

	"github.com/labstack/echo/v4"
)

// JWTConfig represents JWT configuration
type JWTConfig struct {
	SigningKey []byte
	AuthConfig config.AuthConfig
}

// JWTWithConfig returns a JWT middleware with config
func JWTWithConfig(config JWTConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get token from Authorization header
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Authorization header required",
				})
			}

			// Extract token from "Bearer <token>" or treat whole header as token if no "Bearer"
			tokenParts := strings.Split(authHeader, " ")
			var token string
			if len(tokenParts) == 2 && strings.ToLower(tokenParts[0]) == "bearer" {
				token = tokenParts[1]
			} else {
				// Assume the whole header is the token
				token = authHeader
			}

			// Validate token
			authService := services.NewAuthService(config.AuthConfig) // Use the AuthConfig from the JWTConfig struct
			claims, err := authService.ValidateToken(token)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "Invalid or expired token",
				})
			}

			// Store user info in context
			c.Set("user_id", claims.UserID)
			c.Set("user_email", claims.Email)
			c.Set("user_username", claims.Username)

			return next(c)
		}
	}
}

// RequirePermission checks if user has required permission
func RequirePermission(resource, action string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get user ID from context
			_, ok := c.Get("user_id").(uint)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "User not authenticated",
				})
			}

			// Get RBAC service (this should be injected properly)
			// For now, we'll skip the actual permission check
			// In a real implementation, you would inject the RBAC service
			// and check permissions here

			return next(c)
		}
	}
}

// RequireRole checks if user has required role
func RequireRole(role string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get user ID from context
			_, ok := c.Get("user_id").(uint)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "User not authenticated",
				})
			}

			// Get user roles (this should be injected properly)
			// For now, we'll skip the actual role check
			// In a real implementation, you would check user roles here

			return next(c)
		}
	}
}

// RateLimiter represents a rate limiter
type RateLimiter struct {
	store map[string]*RateLimitInfo
}

type RateLimitInfo struct {
	Count    int
	LastSeen int64
}

// NewRateLimiterMemoryStore creates a new in-memory rate limiter
func NewRateLimiterMemoryStore(rate int) *RateLimiter {
	return &RateLimiter{
		store: make(map[string]*RateLimitInfo),
	}
}

// RateLimiter middleware
func (rl *RateLimiter) RateLimiter() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Get client IP
			clientIP := c.RealIP()
			if clientIP == "" {
				clientIP = c.Request().RemoteAddr
			}

			// Check rate limit
			now := time.Now().Unix()
			info, exists := rl.store[clientIP]

			if !exists {
				rl.store[clientIP] = &RateLimitInfo{
					Count:    1,
					LastSeen: now,
				}
			} else {
				// Reset counter if more than 1 minute has passed
				if now-info.LastSeen > 60 {
					info.Count = 1
					info.LastSeen = now
				} else {
					info.Count++
				}
			}

			// Check if rate limit exceeded
			if rl.store[clientIP].Count > 20 { // 20 requests per minute
				return c.JSON(http.StatusTooManyRequests, map[string]string{
					"error": "Rate limit exceeded",
				})
			}

			return next(c)
		}
	}
}

// CORS middleware
func CORS() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Set CORS headers
			c.Response().Header().Set("Access-Control-Allow-Origin", "*")
			c.Response().Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Response().Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			c.Response().Header().Set("Access-Control-Max-Age", "86400")

			// Handle preflight requests
			if c.Request().Method == "OPTIONS" {
				return c.NoContent(http.StatusNoContent)
			}

			return next(c)
		}
	}
}
