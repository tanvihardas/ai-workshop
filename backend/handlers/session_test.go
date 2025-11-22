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

// MockSessionService is a mock for SessionService
type MockSessionService struct {
	sessions   []*services.Session
	createErr  error
	getAllErr  error
	getPublicErr error
	updateErr  error
	deleteErr  error
}

func (m *MockSessionService) Create(session *services.Session) error {
	if m.createErr != nil {
		return m.createErr
	}
	session.ID = "test-id"
	m.sessions = append(m.sessions, session)
	return nil
}

func (m *MockSessionService) GetAll() ([]*services.Session, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	return m.sessions, nil
}

func (m *MockSessionService) GetPublic() ([]*services.Session, error) {
	if m.getPublicErr != nil {
		return nil, m.getPublicErr
	}
	return m.sessions, nil
}

func (m *MockSessionService) GetByID(id string) (*services.Session, error) {
	for _, s := range m.sessions {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, nil
}

func (m *MockSessionService) Update(id string, session *services.Session) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	for i, s := range m.sessions {
		if s.ID == id {
			session.ID = id
			m.sessions[i] = session
			return nil
		}
	}
	return nil
}

func (m *MockSessionService) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	for i, s := range m.sessions {
		if s.ID == id {
			m.sessions = append(m.sessions[:i], m.sessions[i+1:]...)
			return nil
		}
	}
	return nil
}

func TestSessionHandler_GetSessions(t *testing.T) {
	mockService := &MockSessionService{
		sessions: []*services.Session{
			{ID: "1", Title: "Session 1"},
			{ID: "2", Title: "Session 2"},
		},
	}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.GET("/sessions", handler.GetSessions)
	
	req := httptest.NewRequest("GET", "/sessions", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSessionHandler_GetAll(t *testing.T) {
	mockService := &MockSessionService{
		sessions: []*services.Session{
			{ID: "1", Title: "Session 1"},
		},
	}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.GET("/admin/sessions", handler.GetAll)
	
	req := httptest.NewRequest("GET", "/admin/sessions", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSessionHandler_Create(t *testing.T) {
	mockService := &MockSessionService{}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.POST("/sessions", handler.Create)
	
	body := map[string]interface{}{
		"title":       "Test Session",
		"description": "Test Description",
		"time":        "10:00 AM",
		"speakerId":   "speaker1",
	}
	
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/sessions", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestSessionHandler_Update(t *testing.T) {
	mockService := &MockSessionService{
		sessions: []*services.Session{
			{ID: "1", Title: "Original"},
		},
	}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.PUT("/sessions/:id", handler.Update)
	
	body := map[string]interface{}{
		"title":       "Updated",
		"description": "Updated Description",
		"time":        "11:00 AM",
		"speakerId":   "speaker2",
	}
	
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("PUT", "/sessions/1", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSessionHandler_Delete(t *testing.T) {
	mockService := &MockSessionService{
		sessions: []*services.Session{
			{ID: "1", Title: "To Delete"},
		},
	}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.DELETE("/sessions/:id", handler.Delete)
	
	req := httptest.NewRequest("DELETE", "/sessions/1", nil)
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

// MockSessionService is a mock for SessionService
type MockSessionService struct {
	sessions   []*services.Session
	createErr  error
	getAllErr  error
	getPublicErr error
	updateErr  error
	deleteErr  error
}

func (m *MockSessionService) Create(session *services.Session) error {
	if m.createErr != nil {
		return m.createErr
	}
	session.ID = "test-id"
	m.sessions = append(m.sessions, session)
	return nil
}

func (m *MockSessionService) GetAll() ([]*services.Session, error) {
	if m.getAllErr != nil {
		return nil, m.getAllErr
	}
	return m.sessions, nil
}

func (m *MockSessionService) GetPublic() ([]*services.Session, error) {
	if m.getPublicErr != nil {
		return nil, m.getPublicErr
	}
	return m.sessions, nil
}

func (m *MockSessionService) GetByID(id string) (*services.Session, error) {
	for _, s := range m.sessions {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, nil
}

func (m *MockSessionService) Update(id string, session *services.Session) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	for i, s := range m.sessions {
		if s.ID == id {
			session.ID = id
			m.sessions[i] = session
			return nil
		}
	}
	return nil
}

func (m *MockSessionService) Delete(id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	for i, s := range m.sessions {
		if s.ID == id {
			m.sessions = append(m.sessions[:i], m.sessions[i+1:]...)
			return nil
		}
	}
	return nil
}

func TestSessionHandler_GetSessions(t *testing.T) {
	mockService := &MockSessionService{
		sessions: []*services.Session{
			{ID: "1", Title: "Session 1"},
			{ID: "2", Title: "Session 2"},
		},
	}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.GET("/sessions", handler.GetSessions)
	
	req := httptest.NewRequest("GET", "/sessions", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSessionHandler_GetAll(t *testing.T) {
	mockService := &MockSessionService{
		sessions: []*services.Session{
			{ID: "1", Title: "Session 1"},
		},
	}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.GET("/admin/sessions", handler.GetAll)
	
	req := httptest.NewRequest("GET", "/admin/sessions", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSessionHandler_Create(t *testing.T) {
	mockService := &MockSessionService{}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.POST("/sessions", handler.Create)
	
	body := map[string]interface{}{
		"title":       "Test Session",
		"description": "Test Description",
		"time":        "10:00 AM",
		"speakerId":   "speaker1",
	}
	
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/sessions", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestSessionHandler_Update(t *testing.T) {
	mockService := &MockSessionService{
		sessions: []*services.Session{
			{ID: "1", Title: "Original"},
		},
	}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.PUT("/sessions/:id", handler.Update)
	
	body := map[string]interface{}{
		"title":       "Updated",
		"description": "Updated Description",
		"time":        "11:00 AM",
		"speakerId":   "speaker2",
	}
	
	bodyBytes, _ := json.Marshal(body)
	req := httptest.NewRequest("PUT", "/sessions/1", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSessionHandler_Delete(t *testing.T) {
	mockService := &MockSessionService{
		sessions: []*services.Session{
			{ID: "1", Title: "To Delete"},
		},
	}
	handler := &SessionHandler{service: mockService}
	
	router := setupRouter()
	router.DELETE("/sessions/:id", handler.Delete)
	
	req := httptest.NewRequest("DELETE", "/sessions/1", nil)
	w := httptest.NewRecorder()
	
	router.ServeHTTP(w, req)
	
	assert.Equal(t, http.StatusOK, w.Code)
}

