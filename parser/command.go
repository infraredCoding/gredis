package parser

import (
	"fmt"
	"gredis/store"
)

type Command struct {
	Op    string
	Key   string
	Value string
}

func dispatch(s store.Storer, c Command) {
	switch c.Op {
	case "SET":
		if err := s.Set(c.Key, c.Value); err != nil {
			fmt.Printf("[ERROR]: while executing SET - %v", err)
			return
		}
	case "GET":
		_, err := s.Get(c.Key)
		if err != nil {
			fmt.Printf("[ERROR]: while executing GET - %v", err)
			return
		}
	case "DELETE":
		s.Delete(c.Key)
	case "LEN":
		_ = s.Len()
	}

}
