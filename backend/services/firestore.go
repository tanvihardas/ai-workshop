package services

import (
	"context"
	"os"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/option"
)

type FirestoreService struct {
	client         *firestore.Client
	subcollectionID string
	ctx            context.Context
}

func NewFirestoreService(ctx context.Context, opt option.ClientOption, subcollectionID string) (*FirestoreService, error) {
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" {
		projectID = "ai-workshop"
	}
	
	client, err := firestore.NewClient(ctx, projectID, opt)
	if err != nil {
		return nil, err
	}

	return &FirestoreService{
		client:         client,
		subcollectionID: subcollectionID,
		ctx:            ctx,
	}, nil
}

func (fs *FirestoreService) GetCollection(collectionName string) *firestore.CollectionRef {
	// Use subcollection pattern: mainCollection/subcollectionID/collectionName
	mainCollection := fs.client.Collection("workshop")
	subcollectionDoc := mainCollection.Doc(fs.subcollectionID)
	
	// Ensure the parent document exists (required for subcollections)
	_, err := subcollectionDoc.Get(fs.ctx)
	if err != nil {
		// Document doesn't exist, create it
		_, _ = subcollectionDoc.Set(fs.ctx, map[string]interface{}{
			"createdAt": time.Now(),
		})
	}
	
	return subcollectionDoc.Collection(collectionName)
}

func (fs *FirestoreService) Close() error {
	return fs.client.Close()
}

