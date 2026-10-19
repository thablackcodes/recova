package responses

import (
	"log"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"recova/internal/config"
)

type AppError struct {
	StatusCode int         `json:"-"`
	Message    interface{} `json:"message"`
}

func (e *AppError) ToJSON() map[string]interface{} {
	return map[string]interface{}{"message": e.Message}
}

func (e *AppError) Write(ctx *gin.Context) {
	ctx.JSON(e.StatusCode, e.ToJSON())
}

var pgErrors = map[string]string{
	"22p02": "Invalid data format provided",
	"23505": "Resource already exists",
	"23503": "Invalid reference provided",
	"23514": "The provided data did not pass validation.",
	"23502": "A required field is missing.",
	"42p01": "Something went wrong. Please try again later.",
	"42703": "Something went wrong. Please try again later.",
}

var internalPatterns = []string{
	"failed to", "could not", "unable to", "connection refused", "no rows",
	"sql:", "pgx:", "context deadline", "context canceled", "EOF",
	"broken pipe", "dial tcp", "i/o timeout", "begin transaction",
	"commit transaction", "rollback", "load history", "update history",
	"payout", "queue",
}

func Error(ctx *gin.Context, statusCode int, message interface{}) {
	log.Printf("[Error %d]: %v", statusCode, message)
	if statusCode >= 500 || config.AppConfig.Env == "production" {
		message = sanitize(message, statusCode)
	}
	(&AppError{StatusCode: statusCode, Message: message}).Write(ctx)
}

func sanitize(message interface{}, statusCode int) interface{} {
	switch v := message.(type) {
	case string:
		return sanitizeString(v, statusCode)
	case error:
		return sanitizeString(v.Error(), statusCode)
	case map[string]string:
		result := make(map[string]string)
		for k, value := range v {
			result[k] = sanitizeString(value, statusCode)
		}
		return result
	default:
		return fallbackMessage(statusCode)
	}
}

func sanitizeString(input string, statusCode int) string {
	if input == "" {
		return fallbackMessage(statusCode)
	}
	lower := strings.ToLower(input)
	for code, message := range pgErrors {
		if strings.Contains(lower, code) {
			return message
		}
	}
	if strings.Contains(lower, "sqlstate") {
		if matches := regexp.MustCompile(`sqlstate\s+(\w+)`).FindStringSubmatch(lower); len(matches) > 1 {
			if message, exists := pgErrors[matches[1]]; exists {
				return message
			}
		}
		return fallbackMessage(statusCode)
	}
	for _, pattern := range internalPatterns {
		if strings.Contains(lower, pattern) {
			return fallbackMessage(statusCode)
		}
	}
	return input
}

func fallbackMessage(statusCode int) string {
	switch statusCode {
	case 400:
		return "The request was invalid. Please check your input and try again."
	case 401:
		return "Authentication is required. Please log in and try again."
	case 403:
		return "You do not have permission to perform this action."
	case 404:
		return "The requested resource could not be found."
	case 409:
		return "This action conflicts with the current state. Please refresh and try again."
	case 422:
		return "The provided data could not be processed. Please verify and try again."
	case 429:
		return "Too many requests. Please wait a moment and try again."
	default:
		return "Something went wrong on our end. Please try again later."
	}
}

func ValidationErrorToJSON(err error) map[string]string {
	result := make(map[string]string)
	if errs, ok := err.(validator.ValidationErrors); ok {
		for _, fieldErr := range errs {
			field := strings.ToLower(fieldErr.Field())
			var message string
			switch fieldErr.Tag() {
			case "required":
				message = field + " is required"
			case "min":
				message = field + " must be at least " + fieldErr.Param() + " characters"
			case "max":
				message = field + " must be at most " + fieldErr.Param() + " characters"
			case "eqfield":
				message = field + " must match " + strings.ToLower(fieldErr.Param())
			case "email":
				message = "Please provide a valid email address."
			case "oneof":
				message = field + " must be one of: " + fieldErr.Param()
			default:
				message = "Invalid value for " + field
			}
			result[field] = message
		}
		return result
	}

	message := err.Error()
	if config.AppConfig.Env == "production" {
		message = sanitizeString(message, 400)
	}
	result["error"] = message
	return result
}
