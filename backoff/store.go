package backoff

import (
	"sync"
	"example.com/go46/attempt"
)

type Store struct {
	mu sync.RWMutex
	items map[string]attempt.RetryPlan
}

func New() *Store { return &Store{items: make(map[string]attempt.RetryPlan)} }

func (s *Store) Save(e attempt.RetryPlan) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (attempt.RetryPlan, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
