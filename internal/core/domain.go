package core

import (
	"time"
)

// Sequence constants representing the path to Godhood
const (
	Seq9 int = 9
	Seq8 int = 8
	Seq7 int = 7
	Seq6 int = 6
	Seq5 int = 5
	Seq4 int = 4
	Seq0 int = 0
)

// Beyonder represents a topic you are learning
type Beyonder struct {
	ID         string    `json:"id"`
	Topic      string    `json:"topic"`
	Tag        string    `json:"tag"`
	Sequence   int       `json:"sequence"`
	NextReview time.Time `json:"next_review"`
	Status     string    `json:"status"` // "Active", "Digested", "Godhood"
}

// IsCorrupted checks if the Beyonder is overdue for a review
func (b *Beyonder) IsCorrupted() bool {
	return time.Now().After(b.NextReview)
}
