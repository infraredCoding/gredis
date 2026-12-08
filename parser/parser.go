package parser

import (
	"bufio"
	"fmt"
	"gredis/store"
	"io"
	"strconv"
	"strings"
)

type Command struct {
	Op    string
	Key   string
	Value string
}

type Result struct {
	Value any
	Err   error
}

func Execute(s store.Storer, c Command) Result {
	switch c.Op {
	case "SET":
		if err := s.Set(c.Key, c.Value); err != nil {
			return Result{Err: err}
		}
		return Result{Value: "OK"}
	case "GET":
		val, err := s.Get(c.Key)
		if err != nil {
			return Result{Err: err}
		}
		return Result{Value: val}
	case "DELETE":
		s.Delete(c.Key)
		return Result{Value: "OK"}
	case "LEN":
		length := s.Len()
		return Result{Value: strconv.Itoa(length)}
	default:
		return Result{
			Err: fmt.Errorf("unsupported command: %s", c.Op),
		}
	}
}

func Deserialize(r io.Reader) (*Command, error) {
	reader := bufio.NewReader(r)
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	if len(line) == 0 || line[0] != '*' {
		return nil, fmt.Errorf("expected RESP array")
	}

	count, err := strconv.Atoi(strings.TrimSpace(line[1:]))
	if err != nil {
		return nil, err
	}

	if count < 1 || count > 3 {
		return nil, fmt.Errorf("invalid argument count: %d", count)
	}

	args := make([]string, count)

	for i := 0; i < count; i++ {
		// Read bulk string header
		header, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		if len(header) == 0 || header[0] != '$' {
			return nil, fmt.Errorf("expected bulk string")
		}

		length, err := strconv.Atoi(strings.TrimSpace(header[1:]))
		if err != nil {
			return nil, err
		}

		if length < 0 {
			return nil, fmt.Errorf("invalid bulk string length")
		}

		// Read exactly the specified number of bytes
		data := make([]byte, length+2)

		if _, err := io.ReadFull(reader, data); err != nil {
			return nil, err
		}

		// Validate trailing CRLF
		if data[length] != '\r' || data[length+1] != '\n' {
			return nil, fmt.Errorf("invalid bulk string terminator")
		}

		args[i] = string(data[:length])
	}

	// Convert parsed arguments into Command
	switch strings.ToUpper(args[0]) {
	case "SET":
		if count != 3 {
			return nil, fmt.Errorf("SET expects 2 arguments")
		}

		return &Command{
			Op:    "SET",
			Key:   args[1],
			Value: args[2],
		}, nil

	case "GET", "DELETE":
		if count != 2 {
			return nil, fmt.Errorf("%s expects 1 argument", args[0])
		}

		return &Command{
			Op:  strings.ToUpper(args[0]),
			Key: args[1],
		}, nil

	case "LEN":
		if count != 1 {
			return nil, fmt.Errorf("LEN expects no arguments")
		}

		return &Command{Op: "LEN"}, nil

	default:
		return nil, fmt.Errorf("unsupported command: %s", args[0])
	}
}

func Serialize(r Result) ([]byte, error) {
	if r.Err != nil {
		return []byte(fmt.Sprintf("-ERR %s\r\n", r.Err.Error())), nil
	}

	switch v := r.Value.(type) {
	case string:
		return []byte(fmt.Sprintf("+%s\r\n", v)), nil

	case int:
		return []byte(fmt.Sprintf(":%d\r\n", v)), nil

	case nil:
		return []byte("$-1\r\n"), nil

	default:
		return nil, fmt.Errorf("unsupported response type")
	}
}
