package main

import "fmt"

func main() {
	type Mahasiswa struct {
		Nama  string
		Umur  int
		Aktif bool
	}
	var mhs1 Mahasiswa
	mhs1.Nama = "novi"
	mhs1.Umur = 18
	mhs1.Aktif = true

	fmt.Println(mhs1)
	mhs2 := Mahasiswa{
		Nama:  "lulu",
		Umur:  19,  
		Aktif: false,
	}
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)

}
