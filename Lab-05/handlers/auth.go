package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"incident-tracker/auth"
	"incident-tracker/dto"
	"incident-tracker/models"
)

// RegisterHandler godoc
// @Summary      Реєстрація інженера
// @Description  Створює користувача; пароль зберігається у вигляді bcrypt-гешу
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input  body      dto.RegisterDTO  true  "Облікові дані"
// @Success      201    {object}  models.User
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      409    {object}  dto.ErrorResponse
// @Router       /auth/register [post]
func (h *Handler) RegisterHandler(c *gin.Context) {
	var in dto.RegisterDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		respondBindError(c, err)
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))

	var count int64
	if err := h.DB.Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		respondInternal(c, err)
		return
	}
	if count > 0 {
		c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "User with this email already exists"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		respondInternal(c, err)
		return
	}

	user := models.User{Email: email, PasswordHash: string(hash)}
	if err := h.DB.Create(&user).Error; err != nil {
		respondInternal(c, err)
		return
	}
	c.JSON(http.StatusCreated, user)
}

// LoginHandler godoc
// @Summary      Вхід і отримання JWT
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input  body      dto.LoginDTO  true  "Облікові дані"
// @Success      200    {object}  dto.TokenResponse
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      401    {object}  dto.ErrorResponse
// @Router       /auth/login [post]
func (h *Handler) LoginHandler(c *gin.Context) {
	var in dto.LoginDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		respondBindError(c, err)
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))

	var user models.User
	err := h.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid email or password"})
			return
		}
		respondInternal(c, err)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid email or password"})
		return
	}

	token, err := auth.GenerateToken(user.ID, h.JWTSecret, h.TokenTTL)
	if err != nil {
		respondInternal(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.TokenResponse{Token: token})
}
