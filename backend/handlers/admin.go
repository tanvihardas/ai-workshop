package handlers

import (
	"log"
	"net/http"

	"ai-workshop-backend/services"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminService    services.AdminServiceInterface
	attendeeService services.AttendeeServiceInterface
	speakerService  services.SpeakerServiceInterface
	sessionService  services.SessionServiceInterface
}

func NewAdminHandler(
	adminService services.AdminServiceInterface,
	attendeeService services.AttendeeServiceInterface,
	speakerService services.SpeakerServiceInterface,
	sessionService services.SessionServiceInterface,
) *AdminHandler {
	return &AdminHandler{
		adminService:    adminService,
		attendeeService: attendeeService,
		speakerService:  speakerService,
		sessionService:  sessionService,
	}
}

func (h *AdminHandler) Login(c *gin.Context) {
	var req struct {
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password is required"})
		return
	}

	if !h.adminService.ValidatePassword(req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password. Please check your password and try again."})
		return
	}

	token, err := h.adminService.GenerateToken()
	if err != nil {
		log.Printf("Error generating token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

func (h *AdminHandler) Verify(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"verified": true})
}

func (h *AdminHandler) GetStats(c *gin.Context) {
	attendeeCount, _ := h.attendeeService.GetCount()
	speakers, _ := h.speakerService.GetAll()
	sessions, _ := h.sessionService.GetAll()
	breakdown, _ := h.attendeeService.GetByDesignation()

	designationBreakdown := make([]map[string]interface{}, 0)
	for designation, count := range breakdown {
		designationBreakdown = append(designationBreakdown, map[string]interface{}{
			"designation": designation,
			"count":       count,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"totalAttendees":       attendeeCount,
		"totalSpeakers":        len(speakers),
		"totalSessions":        len(sessions),
		"designationBreakdown": designationBreakdown,
	})
}
