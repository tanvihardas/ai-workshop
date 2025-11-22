package services

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// MockStore is an in-memory store for testing
type MockStore struct {
	mu         sync.RWMutex
	attendees  map[string]*Attendee
	speakers   map[string]*Speaker
	sessions   map[string]*Session
	nextID     int
}

// NewMockStore creates a new mock store
func NewMockStore() *MockStore {
	return &MockStore{
		attendees: make(map[string]*Attendee),
		speakers:  make(map[string]*Speaker),
		sessions:  make(map[string]*Session),
		nextID:    1,
	}
}

func (m *MockStore) generateID() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := m.nextID
	m.nextID++
	// Generate a simple ID
	return fmt.Sprintf("id%d", id)
}

// Attendee operations
func (m *MockStore) CreateAttendee(attendee *Attendee) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if attendee.ID == "" {
		attendee.ID = m.generateID()
	}
	attendee.CreatedAt = time.Now()
	m.attendees[attendee.ID] = attendee
	return nil
}

func (m *MockStore) GetAllAttendees() ([]*Attendee, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	attendees := make([]*Attendee, 0, len(m.attendees))
	for _, a := range m.attendees {
		attendees = append(attendees, a)
	}
	return attendees, nil
}

func (m *MockStore) GetAttendeeCount() (int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.attendees), nil
}

func (m *MockStore) DeleteAttendee(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.attendees[id]; !exists {
		return errors.New("attendee not found")
	}
	delete(m.attendees, id)
	return nil
}

func (m *MockStore) GetByDesignation() (map[string]int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	breakdown := make(map[string]int)
	for _, a := range m.attendees {
		breakdown[a.Designation]++
	}
	return breakdown, nil
}

// Speaker operations
func (m *MockStore) CreateSpeaker(speaker *Speaker) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if speaker.ID == "" {
		speaker.ID = m.generateID()
	}
	m.speakers[speaker.ID] = speaker
	return nil
}

func (m *MockStore) GetAllSpeakers() ([]*Speaker, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	speakers := make([]*Speaker, 0, len(m.speakers))
	for _, s := range m.speakers {
		speakers = append(speakers, s)
	}
	return speakers, nil
}

func (m *MockStore) GetSpeakerByID(id string) (*Speaker, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	speaker, exists := m.speakers[id]
	if !exists {
		return nil, errors.New("speaker not found")
	}
	return speaker, nil
}

func (m *MockStore) UpdateSpeaker(id string, speaker *Speaker) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.speakers[id]; !exists {
		return errors.New("speaker not found")
	}
	speaker.ID = id
	m.speakers[id] = speaker
	return nil
}

func (m *MockStore) DeleteSpeaker(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.speakers[id]; !exists {
		return errors.New("speaker not found")
	}
	delete(m.speakers, id)
	return nil
}

// Session operations
func (m *MockStore) CreateSession(session *Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if session.ID == "" {
		session.ID = m.generateID()
	}
	m.sessions[session.ID] = session
	return nil
}

func (m *MockStore) GetAllSessions() ([]*Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	sessions := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		sessions = append(sessions, s)
	}
	return sessions, nil
}

func (m *MockStore) GetSessionByID(id string) (*Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	session, exists := m.sessions[id]
	if !exists {
		return nil, errors.New("session not found")
	}
	return session, nil
}

func (m *MockStore) UpdateSession(id string, session *Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.sessions[id]; !exists {
		return errors.New("session not found")
	}
	session.ID = id
	m.sessions[id] = session
	return nil
}

func (m *MockStore) DeleteSession(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if _, exists := m.sessions[id]; !exists {
		return errors.New("session not found")
	}
	delete(m.sessions, id)
	return nil
}

// MockFirestoreService wraps MockStore to work with existing service code
type MockFirestoreServiceWrapper struct {
	store *MockStore
	ctx   context.Context
}

func NewMockFirestoreServiceWrapper(ctx context.Context) *MockFirestoreServiceWrapper {
	return &MockFirestoreServiceWrapper{
		store: NewMockStore(),
		ctx:   ctx,
	}
}

func (m *MockFirestoreServiceWrapper) GetCollection(collectionName string) interface{} {
	return m.store
}

func (m *MockFirestoreServiceWrapper) Close() error {
	return nil
}

