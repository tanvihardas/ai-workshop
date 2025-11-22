package services

import (
	"context"

	"cloud.google.com/go/firestore"
	"github.com/stretchr/testify/mock"
)

// MockFirestoreService is a mock implementation of FirestoreService for testing
type MockFirestoreService struct {
	mock.Mock
	ctx context.Context
}

func NewMockFirestoreService(ctx context.Context) *MockFirestoreService {
	return &MockFirestoreService{ctx: ctx}
}

func (m *MockFirestoreService) GetCollection(collectionName string) *firestore.CollectionRef {
	args := m.Called(collectionName)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*firestore.CollectionRef)
}

func (m *MockFirestoreService) Close() error {
	args := m.Called()
	return args.Error(0)
}

