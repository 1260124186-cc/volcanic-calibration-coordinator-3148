package api

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"net/http"
)

func (s *Server) sealRun(writer http.ResponseWriter, request *http.Request) {
	identifier := request.PathValue("id")
	value, err := s.coordinator.StateTransition(request.Context(), identifier, model.RunSealed)
	if err != nil {
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	WriteJSON(writer, http.StatusOK, value)
}
