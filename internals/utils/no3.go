package utils

import "fmt"

func ArrayAndSlice() {
	arr := [5]int{14, 55, 37, 67, 99}

	slice := arr[1:4]

	max := arr[0]
	for _, val := range arr {
		if val > max {
			max = val
		}
	}

	fmt.Println("Array:", arr)
	fmt.Println("Slice:", slice)
	fmt.Println("Max value in slice:", max)
}
