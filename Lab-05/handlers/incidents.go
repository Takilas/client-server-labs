package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"incident-tracker/dto"
	"incident-tracker/models"
)

// ListIncidentsHandler godoc
// @Summary      Список інцидентів
// @Tags         incidents
// @Produce      json
// @Success      200  {array}   models.Incident
// @Router       /incidents [get]
func (h *Handler) ListIncidentsHandler(c *gin.Context) {
	incidents := []models.Incident{}
	if err := h.DB.Order("id").Find(&incidents).Error; err != nil {
		respondInternal(c, err)
		return
	}
	c.JSON(http.StatusOK, incidents)
}

// GetIncidentHandler godoc
// @Summary      Отримати інцидент за ID
// @Tags         incidents
// @Produce      json
// @Param        id   path      int  true  "ID інциденту"
// @Success      200  {object}  models.Incident
// @Failure      404  {object}  dto.ErrorResponse
// @Router       /incidents/{id} [get]
func (h *Handler) GetIncidentHandler(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var incident models.Incident
	if err := h.DB.First(&incident, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Incident not found"})
			return
		}
		respondInternal(c, err)
		return
	}
	c.JSON(http.StatusOK, incident)
}

// CreateIncidentHandler godoc
// @Summary      Створити інцидент (від імені авторизованого інженера)
// @Tags         incidents
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        input  body      dto.CreateIncidentDTO  true  "Дані інциденту"
// @Success      201    {object}  models.Incident
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      401    {object}  dto.ErrorResponse
// @Router       /incidents [post]
func (h *Handler) CreateIncidentHandler(c *gin.Context) {
	var in dto.CreateIncidentDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		respondBindError(c, err)
		return
	}

	raw, exists := c.Get("userID")
	userID, ok := raw.(uint)
	if !exists || !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Unauthorized access"})
		return
	}

	incident := models.Incident{
		Title:       in.Title,
		Description: in.Description,
		Priority:    in.Priority,
		Status:      "open",
		UserID:      &userID,
	}
	if err := h.DB.Create(&incident).Error; err != nil {
		respondInternal(c, err)
		return
	}
	c.JSON(http.StatusCreated, incident)
}

// UpdateStatusHandler godoc
// @Summary      Змінити статус інциденту
// @Tags         incidents
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id     path      int                 true  "ID інциденту"
// @Param        input  body      dto.UpdateStatusDTO true  "Новий статус"
// @Success      200    {object}  models.Incident
// @Failure      400    {object}  dto.ErrorResponse
// @Failure      401    {object}  dto.ErrorResponse
// @Failure      404    {object}  dto.ErrorResponse
// @Router       /incidents/{id}/status [patch]
func (h *Handler) UpdateStatusHandler(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in dto.UpdateStatusDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		respondBindError(c, err)
		return
	}

	var incident models.Incident
	if err := h.DB.First(&incident, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Incident not found"})
			return
		}
		respondInternal(c, err)
		return
	}

	if err := h.DB.Model(&incident).Update("status", in.Status).Error; err != nil {
		respondInternal(c, err)
		return
	}
	incident.Status = in.Status
	c.JSON(http.StatusOK, incident)
}

// DeleteIncidentHandler godoc
// @Summary      Видалити інцидент
// @Tags         incidents
// @Security     BearerAuth
// @Param        id   path  int  true  "ID інциденту"
// @Success      204  "No Content"
// @Failure      401  {object}  dto.ErrorResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Router       /incidents/{id} [delete]
func (h *Handler) DeleteIncidentHandler(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	result := h.DB.Delete(&models.Incident{}, id)
	if result.Error != nil {
		respondInternal(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Incident not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
