package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

type Server struct {
	server *http.Server
}

func NewServer(port int, deviceRepo domain.DeviceRepository) *Server {
	h := NewHandler(deviceRepo)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/messages", h.GetMessagesByUnitGUID)
	return &Server{
		server: &http.Server{
			Addr:         fmt.Sprintf(":%d", port),
			Handler:      mux,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}
}

func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
