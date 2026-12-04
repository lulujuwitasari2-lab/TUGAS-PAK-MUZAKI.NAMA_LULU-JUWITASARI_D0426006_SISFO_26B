package main

import "fmt"

func ubah(x *int) {
    *x = 100
}

func main() {
    a := 10
    ubah(&a)
    fmt.Println(a) // Jadi 100
}




