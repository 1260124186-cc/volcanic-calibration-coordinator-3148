package api

import (
	"errors"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"net/http"
)

func (s *Server) submitSample(writer http.ResponseWriter, request *http.Request) {
	var input model.SubmitSampleRequest
	if err := ReadJSON(request, &input); err != nil {
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	sample, value, err := s.coordinator.Submit(request.Context(), request.PathValue("id"), input)
	if err != nil {
		var stateErr model.StateError
		if errors.As(err, &stateErr) {
			WriteError(writer, http.StatusNotFound, err)
			return
		}
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	WriteJSON(writer, http.StatusCreated, model.SampleResponse{ID: value.ID, Accepted: sample.Accepted, Stage: value.Stage, Note: sample.Note})
}
