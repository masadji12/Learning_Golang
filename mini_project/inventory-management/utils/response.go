package utils

import (
	"encoding/json"
	"net/http"
)

// JSON mengirim response dalam format JSON.
func JSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	// json.NewEncoder membuat encoder untuk menulis JSON ke ResponseWriter.
	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}

// Error mengirim response error.
func Error(w http.ResponseWriter, statusCode int, message string) {
	JSON(w, statusCode, map[string]any{
		"success": false,
		"message": message,
	})
}

// Success mengirim response berhasil.
func Success(w http.ResponseWriter, statusCode int, message string, data any) {
	JSON(w, statusCode, map[string]any{
		"success": true,
		"message": message,
		"data": data,
	})
}