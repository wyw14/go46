package backoff

import (
	"errors"
	"example.com/go46/attempt"
)

var ErrNotFound = errors.New("retryplanner item not found")

func (s *Store) Update(id string, fn func(*attempt.RetryPlan) error) error {
	s.mu.Lock(); defer s.mu.Unlock()
	current, ok := s.items[id]
	if !ok { return ErrNotFound }
	work := current.Clone()
	if err := fn(&work); err != nil { s.items[id] = work.Clone(); return err }
	s.items[id] = work.Clone()
	return nil
}
