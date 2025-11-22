package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAttendeeService(t *testing.T) {
	// For testing, we'll use the mock store directly
	mockStore := NewMockStore()
	
	// Test Create
	attendee := &Attendee{
		Name:        "Test User",
		Email:       "test@example.com",
		Designation: "Developer",
	}
	
	err := mockStore.CreateAttendee(attendee)
	require.NoError(t, err)
	assert.NotEmpty(t, attendee.ID)
	assert.False(t, attendee.CreatedAt.IsZero())
	
	// Test GetAll
	attendees, err := mockStore.GetAllAttendees()
	require.NoError(t, err)
	assert.Len(t, attendees, 1)
	assert.Equal(t, "Test User", attendees[0].Name)
	
	// Test GetCount
	count, err := mockStore.GetAttendeeCount()
	require.NoError(t, err)
	assert.Equal(t, 1, count)
	
	// Test GetByDesignation
	breakdown, err := mockStore.GetByDesignation()
	require.NoError(t, err)
	assert.Equal(t, 1, breakdown["Developer"])
	
	// Test Delete
	err = mockStore.DeleteAttendee(attendee.ID)
	require.NoError(t, err)
	
	count, err = mockStore.GetAttendeeCount()
	require.NoError(t, err)
	assert.Equal(t, 0, count)
}

func TestAttendeeService_Create(t *testing.T) {
	mockStore := NewMockStore()
	
	attendee := &Attendee{
		Name:        "John Doe",
		Email:       "john@example.com",
		Designation: "Engineer",
	}
	
	err := mockStore.CreateAttendee(attendee)
	require.NoError(t, err)
	assert.NotEmpty(t, attendee.ID)
	assert.WithinDuration(t, time.Now(), attendee.CreatedAt, time.Second)
}

func TestAttendeeService_GetAll(t *testing.T) {
	mockStore := NewMockStore()
	
	// Create multiple attendees
	attendees := []*Attendee{
		{Name: "User 1", Email: "user1@example.com", Designation: "Dev"},
		{Name: "User 2", Email: "user2@example.com", Designation: "Designer"},
		{Name: "User 3", Email: "user3@example.com", Designation: "Dev"},
	}
	
	for _, a := range attendees {
		err := mockStore.CreateAttendee(a)
		require.NoError(t, err)
	}
	
	all, err := mockStore.GetAllAttendees()
	require.NoError(t, err)
	assert.Len(t, all, 3)
}

func TestAttendeeService_GetCount(t *testing.T) {
	mockStore := NewMockStore()
	
	// Initially empty
	count, err := mockStore.GetAttendeeCount()
	require.NoError(t, err)
	assert.Equal(t, 0, count)
	
	// Add attendees
	for i := 0; i < 5; i++ {
		attendee := &Attendee{
			Name:        "User",
			Email:       "user@example.com",
			Designation: "Dev",
		}
		mockStore.CreateAttendee(attendee)
	}
	
	count, err = mockStore.GetAttendeeCount()
	require.NoError(t, err)
	assert.Equal(t, 5, count)
}

func TestAttendeeService_GetByDesignation(t *testing.T) {
	mockStore := NewMockStore()
	
	designations := []string{"Developer", "Designer", "Developer", "Manager", "Developer"}
	
	for _, d := range designations {
		attendee := &Attendee{
			Name:        "User",
			Email:       "user@example.com",
			Designation: d,
		}
		mockStore.CreateAttendee(attendee)
	}
	
	breakdown, err := mockStore.GetByDesignation()
	require.NoError(t, err)
	assert.Equal(t, 3, breakdown["Developer"])
	assert.Equal(t, 1, breakdown["Designer"])
	assert.Equal(t, 1, breakdown["Manager"])
}

func TestAttendeeService_Delete(t *testing.T) {
	mockStore := NewMockStore()
	
	attendee := &Attendee{
		Name:        "Test User",
		Email:       "test@example.com",
		Designation: "Dev",
	}
	
	err := mockStore.CreateAttendee(attendee)
	require.NoError(t, err)
	
	id := attendee.ID
	
	// Delete
	err = mockStore.DeleteAttendee(id)
	require.NoError(t, err)
	
	// Verify deleted
	count, err := mockStore.GetAttendeeCount()
	require.NoError(t, err)
	assert.Equal(t, 0, count)
	
	// Try to delete non-existent
	err = mockStore.DeleteAttendee("non-existent")
	assert.Error(t, err)
}
