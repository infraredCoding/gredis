package main

import (
	"fmt"
	"log"
	"log/slog"
	"net"
)

const defaultAddr = ":3040"

type Config struct {
	ListenAddress string
}

type Server struct {
	Config
	peers     map[*Peer]bool
	ln        net.Listener
	addPeerCh chan *Peer
	quitCh    chan struct{}
	msgCh     chan []byte
}

func NewServer(cfg Config) *Server {
	if len(cfg.ListenAddress) == 0 {
		cfg.ListenAddress = defaultAddr
	}
	return &Server{
		Config:    cfg,
		peers:     make(map[*Peer]bool),
		addPeerCh: make(chan *Peer),
		quitCh:    make(chan struct{}),
		msgCh:     make(chan []byte),
	}
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.Config.ListenAddress)
	if err != nil {
		return err
	}
	s.ln = ln
	go s.loop()

	slog.Info("Server running", "listenAddr ", s.ListenAddress)
	return s.AcceptLoop()
}

func (s *Server) handleRawMessage(rawMsg []byte) error {
	cmd := &Command{}

	//rawMsg := "*2\r\n$3\r\nGET\r\n$5\r\nmykey\r\n"
	//rawMsg := []byte{42, 51, 13, 10, 36, 51, 13, 10, 83, 69, 84, 13, 10, 36, 53, 13, 10, 109, 121, 107, 101, 121, 13, 10, 36, 55, 13, 10, 109, 121, 118, 97, 108, 117, 101, 13, 10}
	if err := Deserialize(rawMsg, cmd); err != nil {
		slog.Error("Error Deserializing Command", "err", err)
	}

	if cmd.Type == "GET" {
		fmt.Println("Simulate GET")
	} else if cmd.Type == "SET" {
		fmt.Println("Simulate SET")
	}
	return nil
}

func (s *Server) loop() {
	for {
		select {
		case rawMsg := <-s.msgCh:
			if err := s.handleRawMessage(rawMsg); err != nil {
				slog.Error("Raw message error", "err", err)
			}
			fmt.Println(rawMsg)
		case <-s.quitCh:
			return
		case peer := <-s.addPeerCh:
			s.peers[peer] = true
		}
	}
}

func (s *Server) AcceptLoop() error {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			slog.Error("accept error", "err", err)
			continue
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	peer := NewPeer(conn, s.msgCh)
	s.addPeerCh <- peer
	slog.Info("New peer connected", "remoteAddr", conn.RemoteAddr())
	if err := peer.readLoop(); err != nil {
		slog.Error("error reading peer", "err", err)
	}
}

func main() {
	server := NewServer(Config{})
	log.Fatal(server.Start())

}
