package storage

import "github.com/vihaan404/revsys/internal/core"

type Repository interface {
	Save(b core.Beyonder) error
	LoadAll() ([]core.Beyonder, error)
	Find(id string) (core.Beyonder, error)
	Update(b core.Beyonder) error
}
