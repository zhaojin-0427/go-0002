package filedb

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"seed-germination-inspection/internal/domain"
)

type Repository struct {
	mu   sync.Mutex
	path string
	data state
}

func Open(path string) (*Repository, error) {
	if path == "" {
		path = "seed_germination.json"
	}
	repo := &Repository{path: path, data: newState()}
	if err := repo.load(); err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *Repository) Close() error { return nil }

func (r *Repository) load() error {
	content, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(content) == 0 {
		return nil
	}
	return json.Unmarshal(content, &r.data)
}

func (r *Repository) persistLocked() error {
	if err := os.MkdirAll(filepath.Dir(r.path), 0755); err != nil && filepath.Dir(r.path) != "." {
		return err
	}
	tmp := r.path + ".tmp"
	content, err := json.MarshalIndent(r.data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, content, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, r.path)
}

func (r *Repository) id() int64 {
	id := r.data.NextID
	r.data.NextID++
	return id
}

func (r *Repository) CreateBatch(_ context.Context, batch domain.Batch) (domain.Batch, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.data.Batches {
		if existing.Number == batch.Number {
			return domain.Batch{}, domain.NewError(domain.ErrDuplicateSubmit, "batch number already exists")
		}
	}
	batch.ID = r.id()
	r.data.Batches[batch.ID] = batch
	return batch, r.persistLocked()
}
