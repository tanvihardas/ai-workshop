package services

import (
	"context"
	"time"

	"cloud.google.com/go/firestore"
)

// DataStore interface for abstracting data operations
type DataStore interface {
	CreateAttendee(ctx context.Context, attendee *Attendee) error
	GetAllAttendees(ctx context.Context) ([]*Attendee, error)
	GetAttendeeCount(ctx context.Context) (int, error)
	DeleteAttendee(ctx context.Context, id string) error
	
	CreateSpeaker(ctx context.Context, speaker *Speaker) error
	GetAllSpeakers(ctx context.Context) ([]*Speaker, error)
	GetSpeakerByID(ctx context.Context, id string) (*Speaker, error)
	UpdateSpeaker(ctx context.Context, id string, speaker *Speaker) error
	DeleteSpeaker(ctx context.Context, id string) error
	
	CreateSession(ctx context.Context, session *Session) error
	GetAllSessions(ctx context.Context) ([]*Session, error)
	GetSessionByID(ctx context.Context, id string) (*Session, error)
	UpdateSession(ctx context.Context, id string, session *Session) error
	DeleteSession(ctx context.Context, id string) error
}

// FirestoreDataStore implements DataStore using Firestore
type FirestoreDataStore struct {
	fs *FirestoreService
}

func NewFirestoreDataStore(fs *FirestoreService) *FirestoreDataStore {
	return &FirestoreDataStore{fs: fs}
}

func (d *FirestoreDataStore) CreateAttendee(ctx context.Context, attendee *Attendee) error {
	attendee.CreatedAt = time.Now()
	ref := d.fs.GetCollection("attendees").NewDoc()
	attendee.ID = ref.ID
	_, err := ref.Set(ctx, attendee)
	return err
}

func (d *FirestoreDataStore) GetAllAttendees(ctx context.Context) ([]*Attendee, error) {
	docs, err := d.fs.GetCollection("attendees").OrderBy("createdAt", firestore.Desc).Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}

	attendees := make([]*Attendee, 0, len(docs))
	for _, doc := range docs {
		var attendee Attendee
		if err := doc.DataTo(&attendee); err != nil {
			continue
		}
		attendee.ID = doc.Ref.ID
		attendees = append(attendees, &attendee)
	}

	return attendees, nil
}

func (d *FirestoreDataStore) GetAttendeeCount(ctx context.Context) (int, error) {
	docs, err := d.fs.GetCollection("attendees").Documents(ctx).GetAll()
	return len(docs), err
}

func (d *FirestoreDataStore) DeleteAttendee(ctx context.Context, id string) error {
	_, err := d.fs.GetCollection("attendees").Doc(id).Delete(ctx)
	return err
}

func (d *FirestoreDataStore) CreateSpeaker(ctx context.Context, speaker *Speaker) error {
	ref := d.fs.GetCollection("speakers").NewDoc()
	speaker.ID = ref.ID
	_, err := ref.Set(ctx, speaker)
	return err
}

func (d *FirestoreDataStore) GetAllSpeakers(ctx context.Context) ([]*Speaker, error) {
	docs, err := d.fs.GetCollection("speakers").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}

	speakers := make([]*Speaker, 0, len(docs))
	for _, doc := range docs {
		var speaker Speaker
		if err := doc.DataTo(&speaker); err != nil {
			continue
		}
		speaker.ID = doc.Ref.ID
		speakers = append(speakers, &speaker)
	}

	return speakers, nil
}

func (d *FirestoreDataStore) GetSpeakerByID(ctx context.Context, id string) (*Speaker, error) {
	doc, err := d.fs.GetCollection("speakers").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var speaker Speaker
	if err := doc.DataTo(&speaker); err != nil {
		return nil, err
	}
	speaker.ID = doc.Ref.ID
	return &speaker, nil
}

func (d *FirestoreDataStore) UpdateSpeaker(ctx context.Context, id string, speaker *Speaker) error {
	speaker.ID = id
	_, err := d.fs.GetCollection("speakers").Doc(id).Set(ctx, speaker)
	return err
}

func (d *FirestoreDataStore) DeleteSpeaker(ctx context.Context, id string) error {
	_, err := d.fs.GetCollection("speakers").Doc(id).Delete(ctx)
	return err
}

func (d *FirestoreDataStore) CreateSession(ctx context.Context, session *Session) error {
	ref := d.fs.GetCollection("sessions").NewDoc()
	session.ID = ref.ID
	_, err := ref.Set(ctx, session)
	return err
}

func (d *FirestoreDataStore) GetAllSessions(ctx context.Context) ([]*Session, error) {
	docs, err := d.fs.GetCollection("sessions").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}

	sessions := make([]*Session, 0, len(docs))
	for _, doc := range docs {
		var session Session
		if err := doc.DataTo(&session); err != nil {
			continue
		}
		session.ID = doc.Ref.ID
		sessions = append(sessions, &session)
	}

	return sessions, nil
}

func (d *FirestoreDataStore) GetSessionByID(ctx context.Context, id string) (*Session, error) {
	doc, err := d.fs.GetCollection("sessions").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var session Session
	if err := doc.DataTo(&session); err != nil {
		return nil, err
	}
	session.ID = doc.Ref.ID
	return &session, nil
}

func (d *FirestoreDataStore) UpdateSession(ctx context.Context, id string, session *Session) error {
	session.ID = id
	_, err := d.fs.GetCollection("sessions").Doc(id).Set(ctx, session)
	return err
}

func (d *FirestoreDataStore) DeleteSession(ctx context.Context, id string) error {
	_, err := d.fs.GetCollection("sessions").Doc(id).Delete(ctx)
	return err
}

