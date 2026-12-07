package handlers

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	"incident-tracker/dto"
)

// Handler містить залежності обробників.
type Handler struct {
	DB        *gorm.DB
	JWTSecret string
	TokenTTL  time.Duration
}

// New створює Handler з терміном дії токена 24 години.
func New(db *gorm.DB, jwtSecret string) *Handler {
	return &Handler{DB: db, JWTSecret: jwtSecret, TokenTTL: 24 * time.Hour}
}

func validationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "поле обов'язкове"
	case "min":
		return fmt.Sprintf("мінімальна довжина/значення: %s", fe.Param())
	case "max":
		return fmt.Sprintf("максимальна довжина/значення: %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("допустимі значення: %s", fe.Param())
	case "email":
		return "некоректний формат email"
	default:
		return "некоректне значення"
	}
}

// respondBindError повертає 400 з переліком некоректних полів.
func respondBindError(c *gin.Context, err error) {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		details := make([]dto.FieldError, 0, len(verrs))
		for _, fe := range verrs {
			details = append(details, dto.FieldError{
				Field:   strings.ToLower(fe.Field()),
				Message: validationMessage(fe),
			})
		}
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Validation failed", Details: details})
		return
	}
	c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid request body"})
}

func respondInternal(c *gin.Context, err error) {
	log.Printf("internal error: %v", err)
	c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Internal server error"})
}

func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid incident id"})
		return 0, false
	}
	return uint(id), true
}
