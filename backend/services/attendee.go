package services

import (
	"time"

	"cloud.google.com/go/firestore"
)

type Attendee struct {
	ID          string    `json:"id" firestore:"-"`
	Name        string    `json:"name" firestore:"name"`
	Email       string    `json:"email" firestore:"email"`
	Designation string    `json:"designation" firestore:"designation"`
	CreatedAt   time.Time `json:"createdAt" firestore:"createdAt"`
}

type AttendeeService struct {
	fs *FirestoreService
}

func NewAttendeeService(fs *FirestoreService) *AttendeeService {
	return &AttendeeService{fs: fs}
}

func (s *AttendeeService) Create(attendee *Attendee) error {
	attendee.CreatedAt = time.Now()
	ref := s.fs.GetCollection("attendees").NewDoc()
	attendee.ID = ref.ID
	_, err := ref.Set(s.fs.ctx, attendee)
	return err
}

func (s *AttendeeService) GetAll() ([]*Attendee, error) {
	docs, err := s.fs.GetCollection("attendees").OrderBy("createdAt", firestore.Desc).Documents(s.fs.ctx).GetAll()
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

func (s *AttendeeService) GetCount() (int, error) {
	docs, err := s.fs.GetCollection("attendees").Documents(s.fs.ctx).GetAll()
	return len(docs), err
}

func (s *AttendeeService) Delete(id string) error {
	_, err := s.fs.GetCollection("attendees").Doc(id).Delete(s.fs.ctx)
	return err
}

func (s *AttendeeService) GetByDesignation() (map[string]int, error) {
	docs, err := s.fs.GetCollection("attendees").Documents(s.fs.ctx).GetAll()
	if err != nil {
		return nil, err
	}

	breakdown := make(map[string]int)
	for _, doc := range docs {
		var attendee Attendee
		if err := doc.DataTo(&attendee); err != nil {
			continue
		}
		breakdown[attendee.Designation]++
	}

	return breakdown, nil
}

