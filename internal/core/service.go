package core

import (
	"time"

	"github.com/vihaan404/revsys/internal/storage"

	"github.com/google/uuid"
)

type RevSysService struct {
	Repo storage.Repository
}

func NewService(repo storage.Repository) *RevSysService {
	return &RevSysService{Repo: repo}
}

func (s *RevSysService) Summon(topic, tag string) error {
	beyonder := Beyonder{
		ID:         uuid.New().String(),
		Topic:      topic,
		Tag:        tag,
		Sequence:   Seq9,
		NextReview: time.Now().Add(24 * time.Hour),
		Status:     "Active",
	}
	return s.Repo.Save(beyonder)
}

func (s *RevSysService) ListAll() ([]Beyonder, error) {
	return s.Repo.LoadAll()
}

func (s *RevSysService) GetCorrupted() ([]Beyonder, error) {
	all, err := s.Repo.LoadAll()
	if err != nil {
		return nil, err
	}

	var corrupted []Beyonder
	for _, b := range all {
		if b.IsCorrupted() {
			corrupted = append(corrupted, b)
		}
	}
	return corrupted, nil
}

// Digest advances the Beyonder to the next sequence
func (s *RevSysService) Digest(id string) error {
	beyonder, err := s.Repo.Find(id)
	if err != nil {
		return err
	}

	// Advance sequence
	if beyonder.Sequence > 0 {
		beyonder.Sequence--
	}

	// Calculate next interval based on new sequence
	days := 0
	switch beyonder.Sequence {
	case Seq9: // Should not happen if moving up, but safe fallback
		days = 1
	case Seq8:
		days = 3
	case Seq7:
		days = 7
	case Seq6:
		days = 14
	case Seq5:
		days = 30
	case Seq4:
		days = 60
	case Seq0:
		days = 365
		beyonder.Status = "Godhood"
	default:
		// For intermediate sequences 3, 2, 1 (not explicitly defined in prompt, defaulting to 90)
		days = 90
	}

	beyonder.NextReview = time.Now().Add(time.Duration(days) * 24 * time.Hour)

	// If it was sequence 0, we treat it differently or keep reviewing annually
	if beyonder.Sequence == 0 {
		beyonder.Status = "Godhood"
	}

	return s.Repo.Update(beyonder)
}
