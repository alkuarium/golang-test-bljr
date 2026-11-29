package main

import "fmt"

const NMAX = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}
func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Print(A[i])
		if i < n-1 {
			fmt.Print(",")
		}
	}
	fmt.Print(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	for i := *n; i > p; i--{
		A[i] = A[i - 1]
	}
	A[p] = x
	*n++
}
func hapusData(A *arrString, n *int, q int) {
	for i := q; i < *n-1; i++{
		A[i] = A[i+1]
	}
	*n = *n-1
}

func main() {
	var n, b, q int
	var k string
	var A arrString

	fmt.Scan(&n)
	bacaData(&A, n)
	fmt.Scan(&b)
	fmt.Print("\nData awal : ")
	cetakData(A, n)

	fmt.Println("")
	fmt.Scan(&k)
	sisipData(&A, &n, b, k)
	fmt.Print("\nData sisipan : ")
	cetakData(A, n)
	
	fmt.Println("")
	fmt.Scan(&q)
	hapusData(&A,&n,q)
	fmt.Print("data setelah dihapus : ")
	cetakData(A, n)
}
