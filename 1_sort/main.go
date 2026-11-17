package main

import "fmt"

// bubbleSort сортирует срез целых чисел по возрастанию.
func bubbleSort(arr []int) {
	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr)-1-i; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}

func main() {
	arr := []int{542, -565, 531, -294, -56, 14, 270, -51}

	bubbleSort(arr)

	for _, value := range arr {
		fmt.Println(value)
	}
}
