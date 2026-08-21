package api

import "net/http"

func (s *Server) readRun(writer http.ResponseWriter, request *http.Request) {
	value, err := s.coordinator.Read(request.Context(), request.PathValue("id"))
	if err != nil {
		WriteError(writer, http.StatusNotFound, err)
		return
	}
	WriteJSON(writer, http.StatusOK, value)
}
