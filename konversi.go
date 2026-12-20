package main

import "fmt"

func main() {
    var celcius float64
    var fahrenheit float64

    fmt.Print("riski masukkan suhu celcius yang ingin di konversi ke fahrenheit: ")
    fmt.Scan(&celcius)

    fahrenheit = (celcius * 9 / 5) + 32

    fmt.Println("hasil konversi nya adalah", fahrenheit, "Fahrenheit")
}