package conn

import (
	"bufio"
	"errors"
	"fmt"
	"gredis/parser"
	"gredis/store"
	"io"
	"net"
)

type GRedServer struct {
	addr     string
	listener net.Listener
	store    *store.Storer
}

func NewGRedServer(addr string, store *store.Storer) *GRedServer {
	return &GRedServer{
		addr:  addr,
		store: store,
	}
}

func (s *GRedServer) Start() error {
	listener, lerr := net.Listen("tcp", s.addr)
	if lerr != nil {
		return fmt.Errorf("[SERVER ERROR]: Server could not start -> %v", lerr)
	}

	s.listener = listener

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return fmt.Errorf("[SERVER ERROR]: %v", err)
		}

		fmt.Printf("[SERVER INFO]: client conn is accepted %v\n", conn.RemoteAddr())

		go s.handleConnection(conn)
	}
}

func (s *GRedServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		cmd, err := parser.Deserialize(reader)
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("[SERVER]: Client disconnected")
				return
			}
			fmt.Printf("[PARSER ERROR]: %v\n", err)
			return
		}

		result := parser.Execute(*s.store, *cmd)

		response, err := parser.Serialize(result)
		if err != nil {
			fmt.Printf("[SERIALIZER ERROR]: %v\n", err)
			continue
		}

		_, err = conn.Write(response)
		if err != nil {
			return
		}
	}
}

func (s *GRedServer) Close() error {
	if s.listener != nil {
		return s.listener.Close()
	}

	return nil
}
