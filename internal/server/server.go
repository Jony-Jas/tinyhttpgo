package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/jony-jas/gohttp/internal/request"
	"github.com/jony-jas/gohttp/internal/response"
)

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w *response.Writer, req *request.Request)

type Server struct {
	listener net.Listener
	closed   atomic.Bool // Thread-safe boolean to track closed state
	handler Handler
}

func Serve(port int, handler Handler) (*Server, error) {
	addr := fmt.Sprintf(":%d", port)
	
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: l,
		handler: handler,
	}
	
	s.closed.Store(false)

	go s.listen()

	return s, nil
}

func (s *Server) Close() error {
	s.closed.Store(true)
	return s.listener.Close()
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			// If we intentionally closed the server, net.Listener will return an error.
			// We check our atomic bool to safely ignore it and break the loop.
			if s.closed.Load() {
				return
			}
			log.Println("Error accepting connection:", err)
			continue
		}

		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	w := response.NewWriter(conn)

	req, err := request.RequestFromReader(conn)
	if err != nil {
		w.WriteStatusLine(response.StatusBadRequest)
		w.WriteHeaders(response.GetDefaultHeaders(0))
		return
	}

	s.handler(w, req)
}