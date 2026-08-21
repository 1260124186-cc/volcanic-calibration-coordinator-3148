package api

import (
	"example.com/volcanic-calibration-coordinator/internal/workflow"
	"net/http"
)

type Server struct {
	coordinator *workflow.Coordinator
	mux         *http.ServeMux
}

func NewServer(coordinator *workflow.Coordinator) *Server {
	server := &Server{coordinator: coordinator, mux: http.NewServeMux()}
	server.routes()
	return server
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("POST /api/calibration-runs", s.openRun)
	s.mux.HandleFunc("GET /api/calibration-runs/{id}", s.readRun)
	s.mux.HandleFunc("POST /api/calibration-runs/{id}/samples", s.submitSample)
	s.mux.HandleFunc("POST /api/calibration-runs/{id}/seal", s.sealRun)
	s.mux.HandleFunc("GET /api/workflow-check/{name}", s.workflowCheck)
}
