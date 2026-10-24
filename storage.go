package main

import (
	"errors"
	"fmt"
)

type Store struct {
	data map[string]string
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

// helper functions
func checkEmptyKey(key string) error {
	if key == "" {
		return errors.New("ERROR: key cannot be empty")
	}
	return nil
}

func (s *Store) Get(key string) (string, error) {
	if err := checkEmptyKey(key); err != nil {
		return "", err
	}

	val, ok := s.data[key]
	if !ok {
		err := fmt.Errorf("ERROR: key %s does not exist", key)
		return "", err
	}
	return val, nil
}

func (s *Store) Set(key, val string) error {
	if err := checkEmptyKey(key); err != nil {
		return err
	}

	s.data[key] = val
	return nil
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}
