// Задача 14 — Пузырьковая сортировка
package main

import "fmt"

func bubbleSort(a *[5]int) {
	const n = 5
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-i-1; j++ {
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
}

func main() {
	var arr [5]int
	for i := 0; i < 5; i++ {
		fmt.Scan(&arr[i])
	}

	bubbleSort(&arr)

	for i, v := range arr {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(v)
	}
	fmt.Println()
}
