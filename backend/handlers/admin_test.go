package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-workshop-backend/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockAdminService is a mock for AdminService
type MockAdminService struct {
	validatePasswordResult bool
	generateTokenResult    string
	generateTokenErr       error
	validateTokenResult    bool
}

func (m *MockAdminService) ValidatePassword(password string) bool {
	return m.validatePasswordResult
}

func (m *MockAdminService) GenerateToken() (string, error) {
	if m.generateTokenErr != nil {
		return "", m.generateTokenErr
	}
	return m.generateTokenResult, nil
}

func (m *MockAdminService) ValidateToken(tokenString string) bool {
	return m.validateTokenResult
}

func TestAdminHandler_Login(t *testing.T) {
	tests := []struct {
		name           string
		password       string
		validateResult bool
		token          string
		tokenErr       error
		expectedStatus int
	}{
		{
			name:           "successful login",
			password:       "correct-password",
			validateResult: true,
			token:          "test-token",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid password",
			password:       "wrong-password",
			validateResult: false,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "token generation error",
			password:       "correct-password",
			validateResult: true,
			tokenErr:       assert.AnError,
			expectedStatus: http.StatusInternalServerError,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockAdminService := &MockAdminService{
				validatePasswordResult: tt.validateResult,
				generateTokenResult:    tt.token,
				generateTokenErr:       tt.tokenErr,
			}
			
			mockAttendeeService := &MockAttendeeService{}
			mockSpeakerService := &MockSpeakerService{}
			mockSessionService := &MockSessionService{}
			
			handler := &AdminHandler{
				adminService:    mockAdminService,
				attendeeService: mockAttendeeService,
				speakerService:  mockSpeakerService,
				sessionService:  mockSessionService,
			}
			
			router := setupRouter()
			router.POST("/login", handler.Login)
			
			body := map[string]interface{}{
				"password": tt.password,
			}
			
			bodyBytes, _ := json.Marshal(body)
			req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			
			router.ServeHTTP(w, req)
			
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				require.NoError(t, err)
				assert.NotEmpty(t, response["token"])
			}
		})
	}
}

func TestAdminHandler_Verify(t *testing.T) {
	mockAdminService := &MockAdminService{}
	mockAttendeeService := &MockAttendeeService{}
	mockSpeakerService := &MockSpeakerService{}
	mockSessionService := &MockSessionService{}
	
	handler := &AdminHandler{
		adminService:    mockAdminService,
		attendeeService: mockAttendeeService,
		speakerService:  mockSpeakerService,
		sessionService:  mockSessionService,
	}
	
	router := setupRouter()
	router.GET("/verify", handler.Verify)
	
	req := httptest.NewRequest("GET", "/verify", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.True(t, response["verified"].(bool))
}

func TestAdminHandler_GetStats(t *testing.T) {
	mockAdminService := &MockAdminService{}
	mockAttendeeService := &MockAttendeeService{
		attendees: []*services.Attendee{
			{ID: "1", Designation: "Developer"},
			{ID: "2", Designation: "Designer"},
			{ID: "3", Designation: "Developer"},
		},
		count: 3,
	}
	mockSpeakerService := &MockSpeakerService{
		speakers: []*services.Speaker{
			{ID: "1"},
			{ID: "2"},
		},
	}
	mockSessionService := &MockSessionService{
		sessions: []*services.Session{
			{ID: "1"},
		},
	}
	
	handler := &AdminHandler{
		adminService:    mockAdminService,
		attendeeService: mockAttendeeService,
		speakerService:  mockSpeakerService,
		sessionService:  mockSessionService,
	}
	
	router := setupRouter()
	router.GET("/stats", handler.GetStats)
	
	req := httptest.NewRequest("GET", "/stats", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
	
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, float64(3), response["totalAttendees"])
	assert.Equal(t, float64(2), response["totalSpeakers"])
	assert.Equal(t, float64(1), response["totalSessions"])
}

