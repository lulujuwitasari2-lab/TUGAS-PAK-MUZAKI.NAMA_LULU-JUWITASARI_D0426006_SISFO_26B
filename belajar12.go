package main

import "fmt"
type Mahasiswa struct {
    Nama string
    Umur int
}

func (m *Mahasiswa) UbahNamaBaru(nama string) {
    m.Nama = nama
}

func main() {
    mhs := Mahasiswa{Nama: "Rudi", Umur: 22}
    mhs.UbahNamaBaru("Santi")
    fmt.Println(mhs.Nama) // Output: Santi
}



