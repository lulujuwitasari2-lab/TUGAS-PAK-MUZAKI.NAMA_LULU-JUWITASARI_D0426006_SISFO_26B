package main

import "fmt"

func main() {
	sapa()
	halo("lulu")
	tambah(3, 4)
	fmt.Println("Hasil perkalian:", kali(3, 4))
}
func sapa() {
	fmt.Println("Halo dari lulu!")
}
func halo(nama string) {
	fmt.Println("halo", nama)
}
func tambah(a, b int) {
	fmt.Println("hasil:", a+b)
	return
}
func kali(a, b int) int {
	return a * b
}
