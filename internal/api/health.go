package api

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"net/http"
)

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	WriteJSON(writer, http.StatusOK, map[string]any{"status": "ok", "active_runs": s.coordinator.OpenedCount(), "workflow_checks": []model.WorkflowCheck{{Name: "open"}, {Name: "submit"}, {Name: "seal"}}})
}
