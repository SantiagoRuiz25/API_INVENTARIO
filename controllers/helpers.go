package controllers

import (
	"encoding/json"
	"net/http"
)

// respondJSON estandariza todas las respuestas del API
func respondJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}