package main

import (
	"errors"
	"fmt"
)

/*
===============================================================================
MATERI: FUNCTION RECEIVER (METHOD) DI GOLANG
===============================================================================
Definisi:
Receiver adalah parameter khusus yang diletakkan di antara keyword `func` dan nama fungsi. Adanya receiver mengubah "Function" biasa menjadi "Method" yang menempel pada sebuah tipe data (biasanya struct).

func (namaVariabel TipeStruct) NamaMethod(parameter) tipeReturn { ... }
      └──────────┬──────────┘
              RECEIVER

Jenis Receiver:
1. Value Receiver	: (p Product)	-> Menerima SALINAN (copy) data.
2. Pointer Receiver	: (p *Product)	-> Menerima ALAMAT MEMORI asli.const
==============================================================================
*/

type Product struct {
	ID		int
	Name	string
	Price	float64
}

type ProductRepository struct {
	products []Product
}

// ============================================================================
// CONTOH A: VALUE RECEIVER (Tanpa tanda *)
// ============================================================================
// Digunakan jika method hanya membaca data atau tidak perlu mengubah isi asli.

// Info menampilkan detail produk (hanya membaca field)
func (p Product) Info() string {
	return	fmt.Sprintf("[%d] %s - Rp %.0f", p.ID, p.Name, p.Price)
}

// UbahHargaGagal mencoba mengubah harge, tapi menggunakan Value Receiver.
// Perubahan ini TIDAK akan berdampak pada struct aslinya karena yang diubah hanyalah data salinan (copy) di dalam method ini saja.
func (p Product) UbahHargaGagal(hargaBaru float64) {
	p.Price = hargaBaru
}

// ============================================================================
// CONTOH B: POINTER RECEIVER (Menggunakan tanda *)
// ============================================================================
// wajib digunakan jika method ingin MENGUBAH data asli di dalam struct.
// atau jika struct berukuran besar agar tidak berat menyalin memori.

// UbahHargaBerhasil mengubah harga langsung ke alamat memori struct aslinya. 
func (p *Product) UbahHargaBerhasil(hargaBaru float64) {
	p.Price = hargaBaru
}

// ============================================================================
// CONTOH C: STUDI KASUS REPOSITORY (Seperti kode Anda)
// ============================================================================

// TambahProduk memodifikasi slice (products) milik ProductRepository asli
func (r *ProductRepository) TambahProduk(p Product) {
	r.products = append(r.products, p)
}

// FindByID	mencari produk berdasarkan ID dan mengembalikan pointer produknya
func (r *ProductRepository) FindByID(id int) (*Product, error) {
	for i := range r.products {
		if r.products[i].ID == id {
			return &r.products[i], nil
		}
	}
	return nil, errors.New("Product not found")
}

func main() {
	fmt.Println("=== 1. PEMBUKTIAN VALUE VS POINTER RECEIVER ===")
	item := Product{ID: 1, Name: "Keyboard Mechanical", Price: 500000}
	fmt.Println("Awal	:", item.Info())	

	// Mencoba ubah harga dengan value receiver
	item.UbahHargaGagal(999000)
	fmt.Println("Setelah Value Receiver:", item.Info(), "-> (Harga tidak berubah!)")

	// Mengubah harga dengan Pointer Receiver
	item.UbahHargaBerhasil(750000)
	fmt.Println("Setelah Ptr Receiver:", item.Info(), "-> (Harga berhasil berubah!)")

	fmt.Println("\n=== 2. PENERAPAN PADA REPOSITORY ===")
	// Membuat instance repository
	repo := &ProductRepository{}

	// Menambah data menggunakan pointer receiver (r *ProductRepository)
	repo.TambahProduk(item)
	repo.TambahProduk(Product{ID: 2, Name: "Mouse Gaming", Price: 350000})

	// Mencari data dengan FindByID
	hasil, err := repo.FindByID(2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Ditemukan:", hasil.Info())
	}

	// Mencari ID yang tidak terdaftar
	_, err = repo.FindByID(99)
	if err != nil {
		fmt.Println("Cari ID 99:", err)
	}
}