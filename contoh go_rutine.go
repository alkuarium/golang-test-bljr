package main // Gunakan package main agar program dapat dijalankan.

import ( // Impor paket yang dibutuhkan program.
	"fmt"  // Menampilkan teks ke terminal.
	"time" // Memberi jeda sebelum goroutine mengirim data.
) // Akhir daftar paket.

func send(anjay chan string) { // Mengirim data melalui channel dari goroutine.

	fmt.Println("ambil data dari channel") // Menandai goroutine mulai bekerja.
	time.Sleep(2 * time.Second)            // Menunggu selama dua detik.

	anjay <- "data berhasil di ambil"      // Kirim data; pengiriman menunggu penerima.
	fmt.Println("data terkirim ke chanel") // Menandai data sudah dikirim.
} // Akhir fungsi send.

func main() { // Titik awal program.
	// Alur: buat channel, mulai goroutine, lalu main menunggu data.
	// Goroutine mengirim setelah jeda; penerimaan membuka blokir main.
	// Urutan dua pesan terakhir dapat berbeda karena keduanya berjalan konkuren.
	kuku := make(chan string) // Buat channel string tanpa buffer.

	go send(kuku) // Jalankan send secara konkuren.

	fmt.Println("tunggu dulu") // Tampilkan pesan sambil goroutine bekerja.

	data := <-kuku // Terima data dan tunggu jika belum tersedia.

	fmt.Println("hasil dari data ", data) // Tampilkan data yang diterima.

} // Akhir program utama.
