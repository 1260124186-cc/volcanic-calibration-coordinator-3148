package api

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"net/http"
)

func (s *Server) readRun(writer http.ResponseWriter, request *http.Request) {
	value, err := s.coordinator.Read(request.Context(), request.PathValue("id"))
	if err != nil {
		if model.IsCanceled(err) {
			WriteError(writer, http.StatusBadRequest, err)
			return
		}
		WriteError(writer, http.StatusNotFound, err)
		return
	}
	WriteJSON(writer, http.StatusOK, value)
}
