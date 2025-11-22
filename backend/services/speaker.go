package services

type Speaker struct {
	ID          string `json:"id" firestore:"-"`
	Name        string `json:"name" firestore:"name"`
	Designation string `json:"designation" firestore:"designation"`
	Bio         string `json:"bio" firestore:"bio"`
	Photo       string `json:"photo" firestore:"photo"`
}

type SpeakerService struct {
	fs *FirestoreService
}

func NewSpeakerService(fs *FirestoreService) *SpeakerService {
	return &SpeakerService{fs: fs}
}

func (s *SpeakerService) Create(speaker *Speaker) error {
	ref := s.fs.GetCollection("speakers").NewDoc()
	speaker.ID = ref.ID
	_, err := ref.Set(s.fs.ctx, speaker)
	return err
}

func (s *SpeakerService) GetAll() ([]*Speaker, error) {
	docs, err := s.fs.GetCollection("speakers").Documents(s.fs.ctx).GetAll()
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

func (s *SpeakerService) GetByID(id string) (*Speaker, error) {
	doc, err := s.fs.GetCollection("speakers").Doc(id).Get(s.fs.ctx)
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

func (s *SpeakerService) Update(id string, speaker *Speaker) error {
	speaker.ID = id
	_, err := s.fs.GetCollection("speakers").Doc(id).Set(s.fs.ctx, speaker)
	return err
}

func (s *SpeakerService) Delete(id string) error {
	_, err := s.fs.GetCollection("speakers").Doc(id).Delete(s.fs.ctx)
	return err
}

