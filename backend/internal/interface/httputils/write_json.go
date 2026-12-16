package httputils

import (
	"encoding/json"
	"log"
	"net/http"
)

func WriteJson(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Fatal("error on write response", "err", err)
	}
}

func WriteValidationError(w http.ResponseWriter, err error) {
	WriteJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}

func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJson(w, status, map[string]string{"error": msg})
}
