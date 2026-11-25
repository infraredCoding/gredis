package store

import "errors"

var ErrEmptyKey = errors.New("key is mandatory")
var ErrStoreFull = errors.New("store is full")

type Storer interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string)
	Keys() []string
	Len() int
}
