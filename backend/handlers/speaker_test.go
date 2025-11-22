package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-workshop-backend/services"

	"github.com/stretchr/testify/assert"
)

// MockSpeakerService is a mock for SpeakerService
type MockSpeakerService struct {
	speakers  []*services.Speaker
	createErr error
	getAllErr error
	updateErr error
	deleteErr error
	getByIDErr error
}

func (m *MockSpeakerService) Create(speaker *services.Speaker) error {
	if m.createErr != nil {
		return m.createErr
	}
	speaker.ID = "test-id"
	m.speakers = append(m.speakers, speaker)
	return nil
}

func (m *MockSpeakerService) GetAll() ([]*services.Speaker, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	return m.speakers, nil
}

func (m *MockSpeakerService) GetByID(id string) (*services.Speaker, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	for _, s := range m.speakers {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, nil
}

func (m *MockSpeakerService) Update(id string, speaker *services.Speaker) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	for i, s := range m.speakers {
		if s.ID == id {
			speaker.ID = id
			m.speakers[i] = speaker
			return nil
		}
	}
	return nil
}

func (m *MockSpeakerService) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	for i, s := range m.speakers {
		if s.ID == id {
			m.speakers = append(m.speakers[:i], m.speakers[i+1:]...)
			return nil
		}
	}
	return nil
}

func TestSpeakerHandler_Create(t *testing.T) {
	mockService := &MockSpeakerService{}
	handler := &SpeakerHandler{service: mockService}
	
	router := setupRouter()
	router.POST("/speakers", handler.Create)
	
	body := map[string]interface{}{
		"name":        "Test Speaker",
		"designation": "Engineer",
		"bio":         "Test Bio",
		"photo":       "photo.jpg",
	}
	
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/speakers", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestSpeakerHandler_GetAll(t *testing.T) {
	mockService := &MockSpeakerService{
		speakers: []*services.Speaker{
			{ID: "1", Name: "Speaker 1"},
			{ID: "2", Name: "Speaker 2"},
		},
	}
	handler := &SpeakerHandler{service: mockService}
	
	router := setupRouter()
	router.GET("/speakers", handler.GetAll)
	
	req := httptest.NewRequest("GET", "/speakers", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSpeakerHandler_Update(t *testing.T) {
	mockService := &MockSpeakerService{
		speakers: []*services.Speaker{
			{ID: "1", Name: "Original"},
		},
	}
	handler := &SpeakerHandler{service: mockService}
	
	router := setupRouter()
	router.PUT("/speakers/:id", handler.Update)
	
	body := map[string]interface{}{
		"name":        "Updated",
		"designation": "Updated",
		"bio":         "Updated",
		"photo":       "updated.jpg",
	}
	
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("PUT", "/speakers/1", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSpeakerHandler_Delete(t *testing.T) {
	mockService := &MockSpeakerService{
		speakers: []*services.Speaker{
			{ID: "1", Name: "To Delete"},
		},
	}
	handler := &SpeakerHandler{service: mockService}
	
	router := setupRouter()
	router.DELETE("/speakers/:id", handler.Delete)
	
	req := httptest.NewRequest("DELETE", "/speakers/1", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}


package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ai-workshop-backend/services"

	"github.com/stretchr/testify/assert"
)

// MockSpeakerService is a mock for SpeakerService
type MockSpeakerService struct {
	speakers  []*services.Speaker
	createErr error
	getAllErr error
	updateErr error
	deleteErr error
	getByIDErr error
}

func (m *MockSpeakerService) Create(speaker *services.Speaker) error {
	if m.createErr != nil {
		return m.createErr
	}
	speaker.ID = "test-id"
	m.speakers = append(m.speakers, speaker)
	return nil
}

func (m *MockSpeakerService) GetAll() ([]*services.Speaker, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	return m.speakers, nil
}

func (m *MockSpeakerService) GetByID(id string) (*services.Speaker, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	for _, s := range m.speakers {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, nil
}

func (m *MockSpeakerService) Update(id string, speaker *services.Speaker) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	for i, s := range m.speakers {
		if s.ID == id {
			speaker.ID = id
			m.speakers[i] = speaker
			return nil
		}
	}
	return nil
}

func (m *MockSpeakerService) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	for i, s := range m.speakers {
		if s.ID == id {
			m.speakers = append(m.speakers[:i], m.speakers[i+1:]...)
			return nil
		}
	}
	return nil
}

func TestSpeakerHandler_Create(t *testing.T) {
	mockService := &MockSpeakerService{}
	handler := &SpeakerHandler{service: mockService}
	
	router := setupRouter()
	router.POST("/speakers", handler.Create)
	
	body := map[string]interface{}{
		"name":        "Test Speaker",
		"designation": "Engineer",
		"bio":         "Test Bio",
		"photo":       "photo.jpg",
	}
	
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/speakers", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestSpeakerHandler_GetAll(t *testing.T) {
	mockService := &MockSpeakerService{
		speakers: []*services.Speaker{
			{ID: "1", Name: "Speaker 1"},
			{ID: "2", Name: "Speaker 2"},
		},
	}
	handler := &SpeakerHandler{service: mockService}
	
	router := setupRouter()
	router.GET("/speakers", handler.GetAll)
	
	req := httptest.NewRequest("GET", "/speakers", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSpeakerHandler_Update(t *testing.T) {
	mockService := &MockSpeakerService{
		speakers: []*services.Speaker{
			{ID: "1", Name: "Original"},
		},
	}
	handler := &SpeakerHandler{service: mockService}
	
	router := setupRouter()
	router.PUT("/speakers/:id", handler.Update)
	
	body := map[string]interface{}{
		"name":        "Updated",
		"designation": "Updated",
		"bio":         "Updated",
		"photo":       "updated.jpg",
	}
	
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("PUT", "/speakers/1", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSpeakerHandler_Delete(t *testing.T) {
	mockService := &MockSpeakerService{
		speakers: []*services.Speaker{
			{ID: "1", Name: "To Delete"},
		},
	}
	handler := &SpeakerHandler{service: mockService}
	
	router := setupRouter()
	router.DELETE("/speakers/:id", handler.Delete)
	
	req := httptest.NewRequest("DELETE", "/speakers/1", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

