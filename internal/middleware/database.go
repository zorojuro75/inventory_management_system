package middleware

import (
	"gorm.io/gorm"
	"github.com/labstack/echo/v4"
)

// DatabaseMiddleware sets the database in the context
func DatabaseMiddleware(db *gorm.DB) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("db", db)
			return next(c)
		}
	}
}

