package handlers

import (
	"log"
	"net/http"

	"ai-workshop-backend/services"

	"github.com/gin-gonic/gin"
)

type AttendeeHandler struct {
	service services.AttendeeServiceInterface
}

func NewAttendeeHandler(service services.AttendeeServiceInterface) *AttendeeHandler {
	return &AttendeeHandler{service: service}
}

func (h *AttendeeHandler) CreateAttendee(c *gin.Context) {
	var attendee services.Attendee
	if err := c.ShouldBindJSON(&attendee); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Create(&attendee); err != nil {
		log.Printf("Error creating attendee: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create attendee: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, attendee)
}

func (h *AttendeeHandler) GetAll(c *gin.Context) {
	attendees, err := h.service.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attendees"})
		return
	}

	c.JSON(http.StatusOK, attendees)
}

func (h *AttendeeHandler) GetCount(c *gin.Context) {
	count, err := h.service.GetCount()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch count"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *AttendeeHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete attendee"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Attendee deleted successfully"})
}

