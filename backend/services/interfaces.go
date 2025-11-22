package services

// Service interfaces for dependency injection and testing

type AttendeeServiceInterface interface {
	Create(attendee *Attendee) error
	GetAll() ([]*Attendee, error)
	GetCount() (int, error)
	Delete(id string) error
	GetByDesignation() (map[string]int, error)
}

type SpeakerServiceInterface interface {
	Create(speaker *Speaker) error
	GetAll() ([]*Speaker, error)
	GetByID(id string) (*Speaker, error)
	Update(id string, speaker *Speaker) error
	Delete(id string) error
}

type SessionServiceInterface interface {
	Create(session *Session) error
	GetAll() ([]*Session, error)
	GetPublic() ([]*Session, error)
	GetByID(id string) (*Session, error)
	Update(id string, session *Session) error
	Delete(id string) error
}

type AdminServiceInterface interface {
	ValidatePassword(password string) bool
	GenerateToken() (string, error)
	ValidateToken(tokenString string) bool
}

