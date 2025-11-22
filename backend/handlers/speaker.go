package handlers

import (
	"net/http"

	"ai-workshop-backend/services"

	"github.com/gin-gonic/gin"
)

type SpeakerHandler struct {
	service services.SpeakerServiceInterface
}

func NewSpeakerHandler(service services.SpeakerServiceInterface) *SpeakerHandler {
	return &SpeakerHandler{service: service}
}

func (h *SpeakerHandler) Create(c *gin.Context) {
	var speaker services.Speaker
	if err := c.ShouldBindJSON(&speaker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Create(&speaker); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create speaker"})
		return
	}

	c.JSON(http.StatusCreated, speaker)
}

func (h *SpeakerHandler) GetAll(c *gin.Context) {
	speakers, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch speakers"})
		return
	}

	c.JSON(http.StatusOK, speakers)
}

func (h *SpeakerHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var speaker services.Speaker
	if err := c.ShouldBindJSON(&speaker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Update(id, &speaker); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update speaker"})
		return
	}

	speaker.ID = id
	c.JSON(http.StatusOK, speaker)
}

func (h *SpeakerHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete speaker"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Speaker deleted successfully"})
}

