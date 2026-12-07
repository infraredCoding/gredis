package parser

import (
	"fmt"
	"gredis/store"
	"strings"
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

func Deserialize(payload []byte) (*Command, error) {
	if payload[0] == '*' {
		bytesStr := string(payload)
		splits := strings.Split(bytesStr, "\r\n")

		// identify command
		command := splits[2]
		switch command {
		case "GET":
			return &Command{
				Op:    command,
				Key:   splits[4],
				Value: "",
			}, nil
		case "SET":
			return &Command{
				Op:    command,
				Key:   splits[4],
				Value: splits[6],
			}, nil
		case "DELETE":
			return &Command{
				Op:    command,
				Key:   splits[4],
				Value: "",
			}, nil
		case "LEN":
			return &Command{
				Op:    command,
				Key:   "",
				Value: "",
			}, nil
		default:
			return nil, fmt.Errorf("[ERROR DESER]: command %s not supported", command)
		}

	} else {
		return nil, fmt.Errorf("[ERROR DESER]: cannot deserialize command")
	}
}

func Serialize(c *Command) ([]byte, error) {
	switch c.Op {
	case "GET":
		key := c.Key
		keyLen := len(c.Key)
		body := fmt.Sprintf("*2\r\n$3\r\nGET\r\n$%d\r\n%s\r\n", keyLen, key)
		return []byte(body), nil

	case "SET":
		key := c.Key
		keyLen := len(c.Key)
		val := c.Value
		valLen := len(c.Value)
		body := fmt.Sprintf("*3\r\n$3\r\nGET\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", keyLen, key, valLen, val)
		return []byte(body), nil

	case "DELETE":
		key := c.Key
		keyLen := len(c.Key)
		body := fmt.Sprintf("*2\r\n$6\r\nDELETE\r\n$%d\r\n%s\r\n", keyLen, key)
		return []byte(body), nil

	case "LEN":
		return []byte("*1\r\n$3\r\nLEN\r\n"), nil

	default:
		return nil, fmt.Errorf("[ERROR SER]: command %s not supported", c.Op)
	}
}
