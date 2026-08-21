package api

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"net/http"
)

func (s *Server) openRun(writer http.ResponseWriter, request *http.Request) {
	var input model.OpenRunRequest
	if err := ReadJSON(request, &input); err != nil {
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	value, err := s.coordinator.Open(request.Context(), input)
	if err != nil {
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	WriteJSON(writer, http.StatusCreated, model.OpenRunResponse{ID: value.ID, State: value.State, Stage: value.Stage})
}
