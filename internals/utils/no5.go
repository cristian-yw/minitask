package utils

import "fmt"

func Append() {
	slice := []int{50, 75, 66, 20, 32, 90}
	fmt.Println("Sebelum Ditambahkan:", slice)

	var result []int
	for _, v := range slice {
		result = append(result, v)
		if v == 66 {
			result = append(result, 88)
		}
	}
	fmt.Println("Setelah Ditambahkan:", result)
}
