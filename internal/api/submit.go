package api

import (
	"context"
	"example.com/volcanic-calibration-coordinator/internal/model"
	"net/http"
)

func (s *Server) submitSample(writer http.ResponseWriter, request *http.Request) {
	var input model.SubmitSampleRequest
	if err := ReadJSON(request, &input); err != nil {
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	operationContext := context.WithoutCancel(request.Context())
	sample, value, err := s.coordinator.Submit(operationContext, request.PathValue("id"), input)
	if err != nil {
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	WriteJSON(writer, http.StatusCreated, model.SampleResponse{ID: value.ID, Accepted: sample.Accepted, Stage: value.Stage, Note: sample.Note})
}
