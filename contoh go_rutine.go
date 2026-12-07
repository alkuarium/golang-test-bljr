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
// Cara kerja:
// Program membuat channel sebagai jalur pengiriman data, lalu menjalankan send bersamaan.
// Program utama menampilkan pesan tunggu dan menunggu sampai ada data yang dikirim.
// Sambil menunggu, send mencetak status, jeda 2 detik, lalu mengirim teks lewat channel.
// Setelah menerima teks, program utama menampilkan hasilnya; dua pesan terakhir bisa tertukar urutannya.
