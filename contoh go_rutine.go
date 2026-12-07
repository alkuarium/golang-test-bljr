package main

import (
	"fmt"
	"time"
)

func send(anjay chan string) {

	fmt.Println("ambil data dari channel") // Tampilkan status mulai.
	time.Sleep(2 * time.Second)            // Jeda sebelum mengirim data.

	anjay <- "data berhasil di ambil"      // Kirim data lewat channel.
	fmt.Println("data terkirim ke chanel") // Tampilkan status kirim.
}

func main() {
	// Alur: jalankan goroutine, tunggu data, lalu tampilkan hasil.
	kuku := make(chan string) // Buat channel komunikasi.

	go send(kuku) // Jalankan goroutine pengirim.

	fmt.Println("tunggu dulu") // Tampilkan status menunggu.

	data := <-kuku // Tunggu data dari goroutine.

	fmt.Println("hasil dari data ", data) // Tampilkan data yang diterima.

}
// Alur kerja (nomor dalam kurung menunjukkan baris kode):
// Program mulai dari main (17): membuat channel (19) sebagai jalur data, lalu menjalankan send (21).
// send berjalan sebagai goroutine, sementara main mencetak pesan tunggu (23) lalu menunggu data (25).
// Bersamaan, send (8) mencetak status (10), jeda (11), lalu mengirim teks lewat channel (13).
// Kiriman di (13) diterima di (25), lalu main menampilkan hasilnya di (27).
// send mencetak konfirmasi di (14); urutan cetakan di (14) dan (27) bisa berbeda.
