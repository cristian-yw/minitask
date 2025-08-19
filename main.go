package main

import (
	"fmt"

	"github.com/cristian-yw/minitask/internals/utils"
)

func main() {
	utils.DataDiri()
	fmt.Println(utils.Login("user1", "pass1"))
	fmt.Println(utils.Login("user2", "salah"))
	utils.ArrayAndSlice()

	var value float64
	var from, to string

	fmt.Print("Masukkan nilai suhu: ")
	fmt.Scan(&value)
	fmt.Print("Masukkan satuan asal (C/F/K/R): ")
	fmt.Scan(&from)
	fmt.Print("Masukkan satuan tujuan (C/F/K/R): ")
	fmt.Scan(&to)

	result, err := utils.ConvertTemperature(value, from, to)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("Hasil konversi: %.2f %s\n", result, to)
	}
	utils.Append()
}
