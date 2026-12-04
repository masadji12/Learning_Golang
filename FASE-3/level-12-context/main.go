// Context adalah package bawaan Go yang digunakan untuk mengelola pembatalan pekerjaan (cancellation), deadline, timeout, dan meneruskan informasi antar proses.


// context.Background() -> Membuat context dasar.
// context.TODO() -> Context sementara ketika belum menentukan context yang tepat
// context.WithCancel() -> Membuat context yang dapat dibatalkan 
// context.WithTimeout() -> Membuat context dengan batas waktu.
// context.WithDeadline() -> Membuat context dengan waktu deadline tertentu.
// ctx.Done() -> Mengembalikan channel yang ditutup ketika context dibatalkan atau deadline tercapai 
// ctx.Err() -> Mengambil alasan context dihentikan 

package main

import (
	"context"
	"fmt"
	"time"
)

func processTask(ctx context.Context) {
	fmt.Println("Task started....")

	for i := 1; i <= 10; i++ {
		// Memeriksa apakah context sudah dibatalkan
		select {
		case <- ctx.Done():
			// Err() memberikan alasan context dihentikan
			fmt.Println("Task cancelled:", ctx.Err())
			return	

		default:
			fmt.Println("Processing task:", i)

			// Simulasi pekerjaan selama 500ms
			time.Sleep(500 * time.Millisecond)
		}
	}

	fmt.Println("Task completed!")
}

func main() {
	// Background() membuat context dasar yang tidak memiliki deadline
	// atau mekanisme pembatalan dari dirinya sendiri
	ctx, cancel := context.WithCancel(context.Background())

	// defer memastikan cancel() dipanggil saat main selesai
	defer cancel()

	// Menjalankan pekerjaan menggunakan goroutine
	go processTask(ctx)

	// Simulasi pembatalan setelah 2 detik
	time.Sleep(2 * time.Second)

	fmt.Println("Cancelling tasks")

	// Cancel() memberis sinyal pembatalan kepada context
	cancel() 

	// Memberi waktu agar goroutine menampilkan hasil pembatalan
	time.Sleep(500 * time.Millisecond)
}