package httpserver

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log"
	"net"
	"time"
)

type Handler func(*Request) *Response

type Server struct {
	Addr           string
	Handler        Handler
	Logger         *log.Logger
	MaxHeaderBytes int64
	MaxBodyBytes   int64
	ReadTimeout    time.Duration
}

func (s *Server) ListenAndServe(ctx context.Context) error {
	addr := s.Addr
	if addr == "" {
		addr = ":8080"
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	return s.Serve(ctx, listener)
}

func (s *Server) Serve(ctx context.Context, listener net.Listener) error {
	if listener == nil {
		return errors.New("listener cannot be nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	logger := s.logger()
	logger.Printf("listening on %s", listener.Addr())

	go func() {
		<-ctx.Done()
		_ = listener.Close()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()

	if timeout := s.readTimeout(); timeout > 0 {
		_ = conn.SetReadDeadline(time.Now().Add(timeout))
	}

	reader := bufio.NewReader(conn)
	request, err := ParseRequest(reader, s.maxHeaderBytes(), s.maxBodyBytes())
	if err != nil {
		s.logger().Printf("rejected %s: %s", conn.RemoteAddr(), formatProtocolError(err))
		_ = errorResponse(err).WriteTo(conn)
		return
	}
	request.RemoteAddr = conn.RemoteAddr().String()

	response := s.handler()(request)
	if response == nil {
		response = NewResponse(StatusNoContent, nil)
	}
	if err := response.WriteTo(conn); err != nil && !errors.Is(err, io.EOF) {
		s.logger().Printf("write response to %s: %v", conn.RemoteAddr(), err)
		return
	}
	s.logger().Printf("%s %s -> %d", request.Method, request.Target, response.StatusCode)
}

func (s *Server) handler() Handler {
	if s.Handler != nil {
		return s.Handler
	}
	return func(*Request) *Response {
		return TextResponse(StatusNotFound, "not found\n")
	}
}

func (s *Server) logger() *log.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return log.New(io.Discard, "", 0)
}

func (s *Server) maxHeaderBytes() int64 {
	if s.MaxHeaderBytes > 0 {
		return s.MaxHeaderBytes
	}
	return DefaultMaxHeaderBytes
}

func (s *Server) maxBodyBytes() int64 {
	if s.MaxBodyBytes > 0 {
		return s.MaxBodyBytes
	}
	return DefaultMaxBodyBytes
}

func (s *Server) readTimeout() time.Duration {
	if s.ReadTimeout > 0 {
		return s.ReadTimeout
	}
	return 5 * time.Second
}

func errorResponse(err error) *Response {
	var protocolErr *ProtocolError
	if errors.As(err, &protocolErr) {
		return TextResponse(protocolErr.StatusCode, protocolErr.Message+"\n")
	}
	return TextResponse(StatusInternalServerError, "internal server error\n")
}
