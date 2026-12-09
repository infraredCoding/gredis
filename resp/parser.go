package resp

import (
	"errors"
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

func errReply(err error) Reply {
	// Never echo arbitrary bytes into the wire error.
	switch {
	case errors.Is(err, store.ErrEmptyKey):
		return Err("ERR key is empty")
	case errors.Is(err, store.ErrBulkTooLarge):
		return Err("ERR request too large")
	default:
		return Err("ERR internal error")
	}
}

func Execute(s store.Storer, c Command) Reply {
	switch c.Op {
	case "SET":
		if err := s.Set(c.Key, c.Value); err != nil {
			return errReply(err)
		}
		return OK()
	case "GET":
		val, err := s.Get(c.Key)
		if errors.Is(err, store.ErrNotFound) {
			return Nil()
		}
		if err != nil {
			return errReply(err)
		}
		return Str(val)
	case "DELETE":
		s.Delete(c.Key)
		return Num(1)
	case "LEN":
		length := s.Len()
		return Num(int64(length))
	default:
		return Err("Unsupported Command")
	}
}

func Deserialize(d *Decoder) (*Command, error) {
	r := d.br
	line, err := d.readLine()
	if err != nil {
		return nil, err
	}

	if len(line) == 0 || line[0] != '*' {
		return nil, fmt.Errorf("expected RESP array")
	}

	count, err := strconv.Atoi(string(line[1:]))
	if err != nil {
		return nil, err
	}

	if count < 1 || count > 3 {
		return nil, fmt.Errorf("invalid argument count: %d", count)
	}

	args := make([]string, count)

	for i := 0; i < count; i++ {
		// Read bulk string header
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}

		if len(header) == 0 || header[0] != '$' {
			return nil, fmt.Errorf("expected bulk string")
		}

		n, err := strconv.ParseInt(strings.Replace(header[1:], "\r\n", "", 1), 10, 64)
		fmt.Println(n, err)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("[DESER ERROR]: length of item is invalid")
		}
		if n > maxBulkLen {
			return nil, fmt.Errorf("[DESER ERROR]: bulk item is too large")
		}
		length := int(n)
		data := make([]byte, length+2)

		if _, err := io.ReadFull(r, data); err != nil {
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
