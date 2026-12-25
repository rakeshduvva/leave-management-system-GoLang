package utils

import (
	"encoding/json"
	"net/http"
)

func Decode(
	w http.ResponseWriter,
	r *http.Request,
	data any,
) error {

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)

	return decoder.Decode(data)
}

func JSON(
	w http.ResponseWriter,
	status int,
	data any,
) {

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(status)

	json.NewEncoder(w).Encode(data)
}

func Error(
	w http.ResponseWriter,
	status int,
	message string,
) {

	JSON(w, status, map[string]string{
		"error": message,
	})
}
