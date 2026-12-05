package main

import "fmt"

// How to find the maximum value?
func main() {
	x := []int{6, 1, 4, 7, 11, 5, 9, 4}

	result := getMin(x)

	fmt.Println("result is:", result)
}

func getMin(arr []int) int {
	currentMax := arr[0]

	for _, value := range arr {
		if value < currentMax {
			currentMax = value
		}
	}

	return currentMax
}
