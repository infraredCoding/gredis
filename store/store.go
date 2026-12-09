package store

import "errors"

var ErrEmptyKey = errors.New("key is mandatory")
var ErrNotFound = errors.New("key is not found")
var ErrBulkTooLarge = errors.New("bulk is too large")
var ErrStoreFull = errors.New("store is full")

type Storer interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string)
	Keys() []string
	Len() int
}
