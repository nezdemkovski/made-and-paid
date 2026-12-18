package mcpoauth

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"app/mcpoauth/clients"
)

const maxRegistrationBytes = 16 << 10

func (s *Server) Register(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Content-Type", "application/json")
	fail := func(status int, code string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" || r.URL.RawQuery != "" {
		fail(http.StatusBadRequest, "invalid_client_metadata")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxRegistrationBytes))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			fail(http.StatusRequestEntityTooLarge, "invalid_client_metadata")
		} else {
			fail(http.StatusBadRequest, "invalid_client_metadata")
		}
		return
	}
	result, err := clients.Register(r.Context(), data, s.clients.Scopes())
	switch {
	case errors.Is(err, clients.ErrInvalidRedirect):
		fail(http.StatusBadRequest, "invalid_redirect_uri")
	case errors.Is(err, clients.ErrInvalidMetadata):
		fail(http.StatusBadRequest, "invalid_client_metadata")
	case err != nil:
		fail(http.StatusInternalServerError, "server_error")
	default:
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(result)
	}
}
