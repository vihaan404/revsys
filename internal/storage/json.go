// Package storage
package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/vihaan404/revsys/internal/core"
)

// Ensure JSONRepository implements core.Repository
var _ core.Repository = (*JSONRepository)(nil)

type JSONRepository struct {
	FilePath string
}

func NewJSONRepository() (*JSONRepository, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".revsys.json")
	return &JSONRepository{FilePath: path}, nil
}

func (r *JSONRepository) LoadAll() ([]core.Beyonder, error) {
	if _, err := os.Stat(r.FilePath); os.IsNotExist(err) {
		return []core.Beyonder{}, nil
	}

	data, err := os.ReadFile(r.FilePath)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return []core.Beyonder{}, nil
	}

	var beyonders []core.Beyonder
	if err := json.Unmarshal(data, &beyonders); err != nil {
		return nil, err
	}
	return beyonders, nil
}

func (r *JSONRepository) Save(b core.Beyonder) error {
	list, err := r.LoadAll()
	if err != nil {
		return err
	}
	list = append(list, b)
	return r.write(list)
}

func (r *JSONRepository) Find(id string) (core.Beyonder, error) {
	list, err := r.LoadAll()
	if err != nil {
		return core.Beyonder{}, err
	}
	for _, b := range list {
		if b.ID == id {
			return b, nil
		}
	}
	return core.Beyonder{}, fmt.Errorf("beyonder not found")
}

func (r *JSONRepository) Update(b core.Beyonder) error {
	list, err := r.LoadAll()
	if err != nil {
		return err
	}

	for i, item := range list {
		if item.ID == b.ID {
			list[i] = b
			return r.write(list)
		}
	}
	return fmt.Errorf("beyonder not found for update")
}

func (r *JSONRepository) write(list []core.Beyonder) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.FilePath, data, 0o644)
}
