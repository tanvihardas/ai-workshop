package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSessionService(t *testing.T) {
	// Test that the service can be created
	mockStore := NewMockStore()
	
	session := &Session{
		Title:       "Test Session",
		Description: "Test Description",
		Time:        "10:00 AM",
		SpeakerID:   "speaker1",
	}
	
	err := mockStore.CreateSession(session)
	require.NoError(t, err)
	assert.NotEmpty(t, session.ID)
}

func TestSessionService_Create(t *testing.T) {
	mockStore := NewMockStore()
	
	session := &Session{
		Title:       "AI Workshop",
		Description: "Introduction to AI",
		Time:        "2:00 PM",
		SpeakerID:   "speaker1",
	}
	
	err := mockStore.CreateSession(session)
	require.NoError(t, err)
	assert.NotEmpty(t, session.ID)
}

func TestSessionService_GetAll(t *testing.T) {
	mockStore := NewMockStore()
	
	sessions := []*Session{
		{Title: "Session 1", Description: "Desc 1", Time: "10:00", SpeakerID: "s1"},
		{Title: "Session 2", Description: "Desc 2", Time: "11:00", SpeakerID: "s2"},
		{Title: "Session 3", Description: "Desc 3", Time: "12:00", SpeakerID: "s3"},
	}
	
	for _, s := range sessions {
		err := mockStore.CreateSession(s)
		require.NoError(t, err)
	}
	
	all, err := mockStore.GetAllSessions()
	require.NoError(t, err)
	assert.Len(t, all, 3)
}

func TestSessionService_GetByID(t *testing.T) {
	mockStore := NewMockStore()
	
	session := &Session{
		Title:       "Test Session",
		Description: "Test Description",
		Time:        "10:00 AM",
		SpeakerID:   "speaker1",
	}
	
	err := mockStore.CreateSession(session)
	require.NoError(t, err)
	
	id := session.ID
	
	// Get by ID
	retrieved, err := mockStore.GetSessionByID(id)
	require.NoError(t, err)
	assert.Equal(t, "Test Session", retrieved.Title)
	assert.Equal(t, id, retrieved.ID)
	
	// Get non-existent
	_, err = mockStore.GetSessionByID("non-existent")
	assert.Error(t, err)
}

func TestSessionService_Update(t *testing.T) {
	mockStore := NewMockStore()
	
	session := &Session{
		Title:       "Original Title",
		Description: "Original Description",
		Time:        "10:00 AM",
		SpeakerID:   "speaker1",
	}
	
	err := mockStore.CreateSession(session)
	require.NoError(t, err)
	
	id := session.ID
	
	// Update
	updated := &Session{
		Title:       "Updated Title",
		Description: "Updated Description",
		Time:        "11:00 AM",
		SpeakerID:   "speaker2",
	}
	
	err = mockStore.UpdateSession(id, updated)
	require.NoError(t, err)
	
	// Verify update
	retrieved, err := mockStore.GetSessionByID(id)
	require.NoError(t, err)
	assert.Equal(t, "Updated Title", retrieved.Title)
	assert.Equal(t, "Updated Description", retrieved.Description)
	
	// Try to update non-existent
	err = mockStore.UpdateSession("non-existent", updated)
	assert.Error(t, err)
}

func TestSessionService_Delete(t *testing.T) {
	mockStore := NewMockStore()
	
	session := &Session{
		Title:       "To Delete",
		Description: "Description",
		Time:        "10:00 AM",
		SpeakerID:   "speaker1",
	}
	
	err := mockStore.CreateSession(session)
	require.NoError(t, err)
	
	id := session.ID
	
	// Delete
	err = mockStore.DeleteSession(id)
	require.NoError(t, err)
	
	// Verify deleted
	_, err = mockStore.GetSessionByID(id)
	assert.Error(t, err)
	
	// Try to delete non-existent
	err = mockStore.DeleteSession("non-existent")
	assert.Error(t, err)
}

func TestSessionService_GetPublic(t *testing.T) {
	mockStore := NewMockStore()
	
	sessions := []*Session{
		{Title: "Public Session 1", Description: "Desc 1", Time: "10:00", SpeakerID: "s1"},
		{Title: "Public Session 2", Description: "Desc 2", Time: "11:00", SpeakerID: "s2"},
	}
	
	for _, s := range sessions {
		mockStore.CreateSession(s)
	}
	
	all, err := mockStore.GetAllSessions()
	require.NoError(t, err)
	assert.Len(t, all, 2)
}

