package middleware

import (
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type ValidationError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Value   string `json:"value"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error   string            `json:"error"`
	Details []ValidationError `json:"details,omitempty"`
}

// Validator is a custom validator instance
var Validator = validator.New()

// ValidateStruct validates a struct and returns validation errors
func ValidateStruct(s interface{}) []ValidationError {
	var errors []ValidationError

	err := Validator.Struct(s)
	if err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			errors = append(errors, ValidationError{
				Field:   err.Field(),
				Tag:     err.Tag(),
				Value:   err.Param(),
				Message: getValidationMessage(err),
			})
		}
	}

	return errors
}

// getValidationMessage returns a human-readable validation message
func getValidationMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return err.Field() + " is required"
	case "email":
		return err.Field() + " must be a valid email address"
	case "min":
		return err.Field() + " must be at least " + err.Param() + " characters"
	case "max":
		return err.Field() + " must be at most " + err.Param() + " characters"
	case "oneof":
		return err.Field() + " must be one of: " + err.Param()
	case "numeric":
		return err.Field() + " must be numeric"
	case "alpha":
		return err.Field() + " must contain only letters"
	case "alphanum":
		return err.Field() + " must contain only letters and numbers"
	default:
		return err.Field() + " is invalid"
	}
}

// ValidateRequest validates the request body against a struct
func ValidateRequest(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Get the request body
		var req interface{}
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "Invalid request body",
			})
		}

		// Validate the request
		errors := ValidateStruct(req)
		if len(errors) > 0 {
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "Validation failed",
				Details: errors,
			})
		}

		// Store validated request in context
		c.Set("validated_request", req)

		return next(c)
	}
}

// ValidateQuery validates query parameters
func ValidateQuery(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Get query parameters
		query := c.QueryParams()

		// Validate required query parameters
		requiredParams := []string{"page", "limit"}
		for _, param := range requiredParams {
			if !query.Has(param) {
				return c.JSON(http.StatusBadRequest, ErrorResponse{
					Error: "Missing required query parameter: " + param,
				})
			}
		}

		// Validate page and limit are numeric
		page := c.QueryParam("page")
		limit := c.QueryParam("limit")

		if !isNumeric(page) || !isNumeric(limit) {
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "Page and limit must be numeric",
			})
		}

		return next(c)
	}
}

// isNumeric checks if a string is numeric
func isNumeric(s string) bool {
	if s == "" {
		return false
	}

	for _, char := range s {
		if char < '0' || char > '9' {
			return false
		}
	}

	return true
}

// ValidateFileUpload validates file uploads
func ValidateFileUpload(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Get the uploaded file
		file, err := c.FormFile("file")
		if err != nil {
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "No file uploaded",
			})
		}

		// Validate file size (max 10MB)
		maxSize := int64(10 * 1024 * 1024) // 10MB
		if file.Size > maxSize {
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "File size exceeds maximum allowed size (10MB)",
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
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "File type not allowed. Allowed types: " + strings.Join(allowedTypes, ", "),
			})
		}

		// Store file in context
		c.Set("uploaded_file", file)

		return next(c)
	}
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

// ValidatePagination validates pagination parameters
func ValidatePagination(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Get pagination parameters
		page := c.QueryParam("page")
		limit := c.QueryParam("limit")

		// Set defaults if not provided
		if page == "" {
			page = "1"
		}
		if limit == "" {
			limit = "10"
		}

		// Validate page and limit
		if !isNumeric(page) || !isNumeric(limit) {
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "Page and limit must be numeric",
			})
		}

		// Convert to int and validate ranges
		pageInt := parseInt(page)
		limitInt := parseInt(limit)

		if pageInt < 1 {
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "Page must be greater than 0",
			})
		}

		if limitInt < 1 || limitInt > 100 {
			return c.JSON(http.StatusBadRequest, ErrorResponse{
				Error: "Limit must be between 1 and 100",
			})
		}

		// Store validated pagination in context
		c.Set("page", pageInt)
		c.Set("limit", limitInt)

		return next(c)
	}
}

// parseInt converts a string to int
func parseInt(s string) int {
	result := 0
	for _, char := range s {
		result = result*10 + int(char-'0')
	}
	return result
}
