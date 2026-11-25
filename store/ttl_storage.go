package store

import (
	"fmt"
	"sort"
	"time"
)

type TTLStore struct {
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

	s.data[key] = ttlEntry{value: val, expiresAt: time.Now().Add(s.ttl)}
	return nil
}

func (s *TTLStore) Delete(key string) { delete(s.data, key) }
func (s *TTLStore) Len() int          { return len(s.data) }
