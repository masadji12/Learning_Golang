package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logger mencatat informasi setiap HTTP request.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mencatat waktu ketika request dimulai.
		start := time.Now()

		// Meneruskan request ke handler berikutnya.
		next.ServeHTTP(w, r)

		// Menghitung durasi request.
		duration := time.Since(start)

		log.Printf(
			"%s %s | %v",
			r.Method,
			r.URL.Path,
			duration,
		)
	})
}