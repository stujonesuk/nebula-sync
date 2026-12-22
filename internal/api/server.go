package api

import (
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"

	"github.com/lovelaze/nebula-sync/internal/sync"
)

const readHeaderTimeout = 10 * time.Second

type Server struct {
	state  *sync.State
	router *chi.Mux
	port   int
}

func NewServer(state *sync.State, port int) *Server {
	router := chi.NewRouter()
	server := &Server{
		state:  state,
		router: router,
		port:   port,
	}

	router.Get("/health", server.healthHandler)

	return server
}

func (s *Server) Start() {
	go func() {
		log.Debug().Msg("Starting http server")

		if err := s.httpServer().ListenAndServe(); err != nil {
			log.Fatal().Err(err).Msg("Failed to start http server")
		}
	}()
}

func (s *Server) httpServer() *http.Server {
	return &http.Server{
		Handler:           s.router,
		Addr:              fmt.Sprintf(":%d", s.port),
		ReadHeaderTimeout: readHeaderTimeout,
	}
}
