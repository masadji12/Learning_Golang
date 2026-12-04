package main

import (
	"fmt"
	"sync"
)

func main() {
	// Stock awal product
	// Initial stock product
	stock := 100

	// Mutex melindungi akses terhadap stock
	// A mutext protects access to the stock
	var mu sync.Mutex

	// WaitGroup untuk menunggu seluruh goroutine
	// A WaitGroup to wait for all goroutine
	var wg sync.WaitGroup

	// Mendaftarkan 5 pekerjaan
	// Register 5 jobs
	wg.Add(5)

	for i := 1; i <= 5; i++ {
		go func() {
			defer wg.Done()

			// Lock() mengunci akses ke bagian kode ini
			// Lock() locks access to this section of code
			mu.Lock()

			// Membaca stok saat ini
			// Read the current stock
			currentStock := stock

			// Mengurangi stock sebanyak 10
			// Reduce inventory by 10
			currentStock -= 10

			// Menyimpan kembali stock
			// Restore the new stock
			stock = currentStock

			// Unlock() membuka kembali akses untuk goroutine lain
			// Unlock() reopens access for other goroutine
			mu.Unlock()
		} ()
	}

	// Menunggu semua goroutine selesai
	// Waiting for all goroutine to finish
	wg.Wait()

	fmt.Println("Final Stock:", stock)
}