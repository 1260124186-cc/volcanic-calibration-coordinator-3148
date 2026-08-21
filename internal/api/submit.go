package api

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"net/http"
)

func decodeSample(request *http.Request) (model.SubmitSampleRequest, error) {
	var input model.SubmitSampleRequest
	if err := ReadJSON(request, &input); err != nil {
		return model.SubmitSampleRequest{}, err
	}
	return input, nil
}

func (s *Server) submitSample(writer http.ResponseWriter, request *http.Request) {
	input, err := decodeSample(request)
	if err != nil {
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	sample, value, err := s.coordinator.Submit(request.Context(), request.PathValue("id"), input)
	if err != nil {
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	WriteJSON(writer, http.StatusCreated, model.SampleResponse{ID: value.ID, Accepted: sample.Accepted, Stage: value.Stage, Note: sample.Note})
}
