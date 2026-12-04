package main

import "fmt"
type BisaBerjalan interface {
    Jalan()
}

type Manusia struct {
    Nama string
}

func (m Manusia) Jalan() {
    fmt.Println(m.Nama, "berjalan menggunakan kaki")
}
type Robot struct {
    Kode string
}
func (r Robot) Jalan() {
    fmt.Println("Robot", r.Kode, "berjalan otomatis")
}
func Gerakkan(b BisaBerjalan) {
    b.Jalan()
}
func main() {
    m := Manusia{Nama: "Andi"}
    r := Robot{Kode: "RX-01"}

    Gerakkan(m)
    Gerakkan(r)
}
func CetakData(data interface{}) {
    fmt.Println(data)
}
