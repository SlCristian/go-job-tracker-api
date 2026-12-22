package application

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

// ErrNotFound is returned by stores when an application does not exist.
var ErrNotFound = errors.New("application not found")

// Store is the persistence boundary used by the HTTP handlers.
// MemoryStore and PostgresStore implement it, which keeps handlers easy to test.
type Store interface {
	List(ctx context.Context, status string) ([]Application, error)
	Get(ctx context.Context, id int64) (Application, error)
	Create(ctx context.Context, in ApplicationInput) (Application, error)
	Update(ctx context.Context, id int64, in ApplicationInput) (Application, error)
	Delete(ctx context.Context, id int64) error
	Stats(ctx context.Context) (map[string]int, error)
}

// MemoryStore is a concurrency-safe in-memory Store for local demos and tests.
type MemoryStore struct {
	mu    sync.RWMutex
	items map[int64]Application
	seq   int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{items: make(map[int64]Application)}
}

func (s *MemoryStore) List(ctx context.Context, status string) ([]Application, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Application, 0, len(s.items))
	for _, app := range s.items {
		if status == "" || app.Status == status {
			out = append(out, app)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *MemoryStore) Get(ctx context.Context, id int64) (Application, error) {
	if err := ctx.Err(); err != nil {
		return Application{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	app, ok := s.items[id]
	if !ok {
		return Application{}, ErrNotFound
	}
	return app, nil
}

func (s *MemoryStore) Create(ctx context.Context, in ApplicationInput) (Application, error) {
	if err := ctx.Err(); err != nil {
		return Application{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	s.seq++
	now := time.Now().UTC()
	app := Application{
		ID:        s.seq,
		Company:   in.Company,
		Role:      in.Role,
		Status:    in.Status,
		URL:       in.URL,
		Notes:     in.Notes,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.items[app.ID] = app
	return app, nil
}

func (s *MemoryStore) Update(ctx context.Context, id int64, in ApplicationInput) (Application, error) {
	if err := ctx.Err(); err != nil {
		return Application{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	app, ok := s.items[id]
	if !ok {
		return Application{}, ErrNotFound
	}
	app.Company = in.Company
	app.Role = in.Role
	app.Status = in.Status
	app.URL = in.URL
	app.Notes = in.Notes
	app.UpdatedAt = time.Now().UTC()
	s.items[id] = app
	return app, nil
}

func (s *MemoryStore) Delete(ctx context.Context, id int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}

func (s *MemoryStore) Stats(ctx context.Context) (map[string]int, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := make(map[string]int, len(ValidStatuses))
	for _, status := range ValidStatuses {
		stats[status] = 0
	}
	for _, app := range s.items {
		stats[app.Status]++
	}
	return stats, nil
}
