package main

import (
	"fmt"
	"time"
)

func send(anjay chan string) {

	fmt.Println("ambil data dari channel")
	time.Sleep(2 * time.Second)

	anjay <- "data berhasil di ambil"
	fmt.Println("data terkirim ke chanel")
}

func main() {
	kuku := make(chan string)

	go send(kuku)

	fmt.Println("tunggu dulu")

	data := <-kuku

	fmt.Println("hasil dari data ", data)

}
