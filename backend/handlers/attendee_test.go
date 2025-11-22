package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-workshop-backend/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockAttendeeService is a mock for AttendeeService
type MockAttendeeService struct {
	attendees  []*services.Attendee
	count      int
	deleteErr  error
	createErr  error
	getAllErr  error
	getCountErr error
}

func (m *MockAttendeeService) Create(attendee *services.Attendee) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.attendees = append(m.attendees, attendee)
	m.count++
	return nil
}

func (m *MockAttendeeService) GetAll() ([]*services.Attendee, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	return m.attendees, nil
}

func (m *MockAttendeeService) GetCount() (int, error) {
	if m.getCountErr != nil {
		return 0, m.getCountErr
	}
	return m.count, nil
}

func (m *MockAttendeeService) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	for i, a := range m.attendees {
		if a.ID == id {
			m.attendees = append(m.attendees[:i], m.attendees[i+1:]...)
			m.count--
			return nil
		}
	}
	return nil
}

func (m *MockAttendeeService) GetByDesignation() (map[string]int, error) {
	breakdown := make(map[string]int)
	for _, a := range m.attendees {
		breakdown[a.Designation]++
	}
	return breakdown, nil
}

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestAttendeeHandler_CreateAttendee(t *testing.T) {
	mockService := &MockAttendeeService{}
	handler := &AttendeeHandler{service: mockService}
	
	router := setupRouter()
	router.POST("/attendees", handler.CreateAttendee)
	
	tests := []struct {
		name           string
		body           interface{}
		expectedStatus int
		setupMock      func(*MockAttendeeService)
	}{
		{
			name: "successful creation",
			body: map[string]interface{}{
				"name":        "Test User",
				"email":       "test@example.com",
				"designation": "Developer",
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "invalid JSON",
			body:           "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service error",
			body: map[string]interface{}{
				"name":        "Test User",
				"email":       "test@example.com",
				"designation": "Developer",
			},
			expectedStatus: http.StatusInternalServerError,
			setupMock: func(m *MockAttendeeService) {
				m.createErr = assert.AnError
			},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService.createErr = nil
			if tt.setupMock != nil {
				tt.setupMock(mockService)
			}
			
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest("POST", "/attendees", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			
			router.ServeHTTP(w, req)
			
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestAttendeeHandler_GetAll(t *testing.T) {
	mockService := &MockAttendeeService{
		attendees: []*services.Attendee{
			{ID: "1", Name: "User 1", Email: "user1@example.com", Designation: "Dev"},
			{ID: "2", Name: "User 2", Email: "user2@example.com", Designation: "Designer"},
		},
		count: 2,
	}
	handler := &AttendeeHandler{service: mockService}
	
	router := setupRouter()
	router.GET("/attendees", handler.GetAll)
	
	req := httptest.NewRequest("GET", "/attendees", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response []*services.Attendee
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Len(t, response, 2)
}

func TestAttendeeHandler_GetCount(t *testing.T) {
	mockService := &MockAttendeeService{count: 5}
	handler := &AttendeeHandler{service: mockService}
	
	router := setupRouter()
	router.GET("/count", handler.GetCount)
	
	req := httptest.NewRequest("GET", "/count", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, float64(5), response["count"])
}

func TestAttendeeHandler_Delete(t *testing.T) {
	mockService := &MockAttendeeService{
		attendees: []*services.Attendee{
			{ID: "1", Name: "User 1"},
		},
		count: 1,
	}
	handler := &AttendeeHandler{service: mockService}
	
	router := setupRouter()
	router.DELETE("/attendees/:id", handler.Delete)
	
	req := httptest.NewRequest("DELETE", "/attendees/1", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

