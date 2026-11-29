package ui

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

const ReadHeaderTimeout = time.Second * 2

type Handler interface {
	HandleIndex(w http.ResponseWriter, r *http.Request)
	HandleSensors(w http.ResponseWriter, r *http.Request)
}

type Server struct {
	server *http.Server
	stop   *sync.Once
}

func New(handler Handler) *Server {
	r := mux.NewRouter()

	r.HandleFunc("/", handler.HandleIndex).Methods("GET")
	r.HandleFunc("/sensors", handler.HandleSensors).Methods("GET")

	//nolint:exhaustruct_v5
	server := http.Server{
		Addr:              net.JoinHostPort("localhost", "8976"),
		Handler:           r,
		ReadHeaderTimeout: ReadHeaderTimeout,
	}

	return &Server{
		server: &server,
		stop:   &sync.Once{},
	}
}

func (s *Server) Start(ctx context.Context) error {
	errCh := make(chan error)

	go func(ch chan error) {
		err := s.server.ListenAndServe()
		if err != nil {
			ch <- fmt.Errorf("listen and serve: %w", err)
		}
	}(errCh)

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("run server: %w", err)
		}
	}

	return nil
}
func (s *Server) Stop(ctx context.Context) error {
	err := s.server.Shutdown(ctx)
	if err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	return nil
}
