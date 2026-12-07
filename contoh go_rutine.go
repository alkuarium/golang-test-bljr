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
// Trace:
// main (17) membuat channel tanpa buffer (19), menjalankan send (21), lalu menunggu data (25).
// send (8) mencetak status (10), jeda 2 detik (11), lalu mengirim teks lewat channel (13).
// Kiriman di baris 13 membuka tunggu di baris 25; main lalu mencetak data yang diterima (27).
// send lanjut mencetak status di baris 14; urutan cetakan baris 14 dan 27 bisa berbeda.
