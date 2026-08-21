package api

import "net/http"

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	WriteJSON(writer, http.StatusOK, map[string]any{"status": "ok", "active_runs": s.coordinator.OpenedCount(), "event_listeners": s.coordinator.EventListenerCount()})
}
