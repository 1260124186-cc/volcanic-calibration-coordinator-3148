package api

import (
	"example.com/volcanic-calibration-coordinator/internal/model"
	"fmt"
	"net/http"
)

func (s *Server) workflowCheck(writer http.ResponseWriter, request *http.Request) {
	name := request.PathValue("name")
	value, err := s.coordinator.Open(request.Context(), model.OpenRunRequest{Station: "Audit Ridge", Profile: "thermal"})
	if err != nil {
		WriteError(writer, http.StatusInternalServerError, err)
		return
	}
	if name == "open" {
		WriteJSON(writer, http.StatusOK, map[string]string{"workflow": "open-run", "id": value.ID})
		return
	}
	for _, sample := range []model.SubmitSampleRequest{{Channel: "core", Reading: 42}, {Channel: "rim", Reading: 43}} {
		if _, _, err = s.coordinator.Submit(request.Context(), value.ID, sample); err != nil {
			WriteError(writer, http.StatusInternalServerError, err)
			return
		}
	}
	if name == "submit" {
		WriteJSON(writer, http.StatusOK, map[string]string{"workflow": "submit-sample", "id": value.ID})
		return
	}
	if name != "seal" {
		WriteError(writer, http.StatusNotFound, fmt.Errorf("unknown workflow check %s", name))
		return
	}
	sealed, err := s.coordinator.Seal(request.Context(), value.ID)
	if err != nil {
		WriteError(writer, http.StatusInternalServerError, err)
		return
	}
	WriteJSON(writer, http.StatusOK, map[string]any{"workflow": "seal-run", "state": sealed.State})
}
