
package main

import (
    "log"
    "net/http"

    "inventory-management/routes"
)

func main() {
    // Menginisialisasi semua routes dan dependencies.
    router := routes.SetupRoutes()

    // Menjalankan HTTP server pada port 8080.
    log.Println("Inventory Management API running on http://localhost:8080")

    // ListenAndServe menjalankan HTTP server.
    // Nilai error dikembalikan jika server gagal berjalan atau berhenti.
    if err := http.ListenAndServe(":8080", router); err != nil {
        log.Fatal("Server failed:", err)
    }
}
