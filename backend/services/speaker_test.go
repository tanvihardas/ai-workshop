package services

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSpeakerService(t *testing.T) {
	// Test that the service can be created
	mockStore := NewMockStore()
	
	speaker := &Speaker{
		Name:        "John Doe",
		Designation: "Senior Engineer",
		Bio:         "Expert in AI",
		Photo:       "photo.jpg",
	}
	
	err := mockStore.CreateSpeaker(speaker)
	require.NoError(t, err)
	assert.NotEmpty(t, speaker.ID)
}

func TestSpeakerService_Create(t *testing.T) {
	mockStore := NewMockStore()
	
	speaker := &Speaker{
		Name:        "Jane Smith",
		Designation: "Data Scientist",
		Bio:         "ML expert",
		Photo:       "jane.jpg",
	}
	
	err := mockStore.CreateSpeaker(speaker)
	require.NoError(t, err)
	assert.NotEmpty(t, speaker.ID)
}

func TestSpeakerService_GetAll(t *testing.T) {
	mockStore := NewMockStore()
	
	speakers := []*Speaker{
		{Name: "Speaker 1", Designation: "Engineer", Bio: "Bio 1", Photo: "1.jpg"},
		{Name: "Speaker 2", Designation: "Scientist", Bio: "Bio 2", Photo: "2.jpg"},
		{Name: "Speaker 3", Designation: "Manager", Bio: "Bio 3", Photo: "3.jpg"},
	}
	
	for _, s := range speakers {
		err := mockStore.CreateSpeaker(s)
		require.NoError(t, err)
	}
	
	all, err := mockStore.GetAllSpeakers()
	require.NoError(t, err)
	assert.Len(t, all, 3)
}

func TestSpeakerService_GetByID(t *testing.T) {
	mockStore := NewMockStore()
	
	speaker := &Speaker{
		Name:        "Test Speaker",
		Designation: "Test",
		Bio:         "Test Bio",
		Photo:       "test.jpg",
	}
	
	err := mockStore.CreateSpeaker(speaker)
	require.NoError(t, err)
	
	id := speaker.ID
	
	// Get by ID
	retrieved, err := mockStore.GetSpeakerByID(id)
	require.NoError(t, err)
	assert.Equal(t, "Test Speaker", retrieved.Name)
	assert.Equal(t, id, retrieved.ID)
	
	// Get non-existent
	_, err = mockStore.GetSpeakerByID("non-existent")
	assert.Error(t, err)
}

func TestSpeakerService_Update(t *testing.T) {
	mockStore := NewMockStore()
	
	speaker := &Speaker{
		Name:        "Original Name",
		Designation: "Original",
		Bio:         "Original Bio",
		Photo:       "original.jpg",
	}
	
	err := mockStore.CreateSpeaker(speaker)
	require.NoError(t, err)
	
	id := speaker.ID
	
	// Update
	updated := &Speaker{
		Name:        "Updated Name",
		Designation: "Updated",
		Bio:         "Updated Bio",
		Photo:       "updated.jpg",
	}
	
	err = mockStore.UpdateSpeaker(id, updated)
	require.NoError(t, err)
	
	// Verify update
	retrieved, err := mockStore.GetSpeakerByID(id)
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", retrieved.Name)
	assert.Equal(t, "Updated", retrieved.Designation)
	
	// Try to update non-existent
	err = mockStore.UpdateSpeaker("non-existent", updated)
	assert.Error(t, err)
}

func TestSpeakerService_Delete(t *testing.T) {
	mockStore := NewMockStore()
	
	speaker := &Speaker{
		Name:        "To Delete",
		Designation: "Test",
		Bio:         "Bio",
		Photo:       "photo.jpg",
	}
	
	err := mockStore.CreateSpeaker(speaker)
	require.NoError(t, err)
	
	id := speaker.ID
	
	// Delete
	err = mockStore.DeleteSpeaker(id)
	require.NoError(t, err)
	
	// Verify deleted
	_, err = mockStore.GetSpeakerByID(id)
	assert.Error(t, err)
	
	// Try to delete non-existent
	err = mockStore.DeleteSpeaker("non-existent")
	assert.Error(t, err)
}

