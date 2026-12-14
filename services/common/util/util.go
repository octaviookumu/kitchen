package util

import (
	"encoding/json"
	"net/http"
)

func ParseJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		// The status may already be sent, so it can't be changed here.
		return
	}
}

func WriteError(w http.ResponseWriter, status int, err error) {
	message := "unknown error"
	if err != nil {
		message = err.Error()
	}

	WriteJSON(w, status, map[string]string{
		"error": message,
	})
}
