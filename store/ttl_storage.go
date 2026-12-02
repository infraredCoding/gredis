package store

import (
	"fmt"
	"sort"
	"sync"
	"time"
)

type TTLStore struct {
	mu   sync.RWMutex
	data map[string]ttlEntry
	ttl  time.Duration
}

type ttlEntry struct {
	value     string
	expiresAt time.Time
}

func NewTTLStore(ttl time.Duration) *TTLStore {
	return &TTLStore{
		data: make(map[string]ttlEntry),
		ttl:  ttl,
	}
}

func (s *TTLStore) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.data))

	for key := range s.data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (s *TTLStore) Get(key string) (string, error) {
	if err := checkEmptyKey(key); err != nil {
		return "", err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	val, ok := s.data[key]
	if !ok || time.Now().After(val.expiresAt) {
		delete(s.data, key)
		return "", fmt.Errorf("ERROR: key %s does not exist", key)
	}
	return val.value, nil
}

func (s *TTLStore) Set(key string, val string) error {
	if err := checkEmptyKey(key); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = ttlEntry{value: val, expiresAt: time.Now().Add(s.ttl)}
	return nil
}

func (s *TTLStore) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}

func (s *TTLStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.data)
}
