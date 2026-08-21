package api

import "net/http"

func (s *Server) sealRun(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("X-Calibration-Seal", "attempted")
	identifier := request.PathValue("id")
	value, err := s.coordinator.Seal(request.Context(), identifier)
	if err != nil {
		WriteError(writer, http.StatusBadRequest, err)
		return
	}
	WriteJSON(writer, http.StatusOK, value)
}
