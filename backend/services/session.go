package services

type Session struct {
	ID          string  `json:"id" firestore:"-"`
	Title       string  `json:"title" firestore:"title"`
	Description string  `json:"description" firestore:"description"`
	Time        string  `json:"time" firestore:"time"`
	SpeakerID   string  `json:"speakerId" firestore:"speakerId"`
	Speaker     *Speaker `json:"speaker,omitempty" firestore:"-"`
}

type SessionService struct {
	fs         *FirestoreService
	speakerSvc *SpeakerService
}

func NewSessionService(fs *FirestoreService) *SessionService {
	return &SessionService{
		fs:         fs,
		speakerSvc: NewSpeakerService(fs),
	}
}

func (s *SessionService) Create(session *Session) error {
	ref := s.fs.GetCollection("sessions").NewDoc()
	session.ID = ref.ID
	_, err := ref.Set(s.fs.ctx, session)
	return err
}

func (s *SessionService) GetAll() ([]*Session, error) {
	docs, err := s.fs.GetCollection("sessions").Documents(s.fs.ctx).GetAll()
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
		
		// Populate speaker if speakerId exists
		if session.SpeakerID != "" {
			speaker, _ := s.speakerSvc.GetByID(session.SpeakerID)
			session.Speaker = speaker
		}
		
		sessions = append(sessions, &session)
	}

	return sessions, nil
}

func (s *SessionService) GetPublic() ([]*Session, error) {
	return s.GetAll()
}

func (s *SessionService) GetByID(id string) (*Session, error) {
	doc, err := s.fs.GetCollection("sessions").Doc(id).Get(s.fs.ctx)
	if err != nil {
		return nil, err
	}

	var session Session
	if err := doc.DataTo(&session); err != nil {
		return nil, err
	}
	session.ID = doc.Ref.ID
	
	if session.SpeakerID != "" {
		speaker, _ := s.speakerSvc.GetByID(session.SpeakerID)
		session.Speaker = speaker
	}
	
	return &session, nil
}

func (s *SessionService) Update(id string, session *Session) error {
	session.ID = id
	_, err := s.fs.GetCollection("sessions").Doc(id).Set(s.fs.ctx, session)
	return err
}

func (s *SessionService) Delete(id string) error {
	_, err := s.fs.GetCollection("sessions").Doc(id).Delete(s.fs.ctx)
	return err
}

