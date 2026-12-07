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
// Alur kerja:
// Program mulai dari fungsi main di baris 17. Channel dibuat di baris 19, lalu send dijalankan di baris 21.
// Fungsi send mulai di baris 8 dan berjalan bersamaan.
// main mencetak pesan tunggu di baris 23, lalu menunggu data di baris 25.
// Fungsi send mencetak status di baris 10, jeda di baris 11, lalu mengirim teks lewat channel di baris 13.
// Data dari baris 13 diterima di baris 25, kemudian hasilnya ditampilkan di baris 27.
// Fungsi send mencetak konfirmasi di baris 14; urutan cetak baris 14 dan baris 27 bisa berbeda.
