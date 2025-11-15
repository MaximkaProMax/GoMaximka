// Задача 11 — Указатели: swap
package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

// Усложнение: reverse массива
func reverse(arr []int) {
	for i, j := 0, len(arr)-1; i < j; i, j = i+1, j-1 {
		arr[i], arr[j] = arr[j], arr[i]
	}
}

func main() {
	var a, b int
	fmt.Print("Введите два числа: ")
	fmt.Scan(&a, &b)

	swap(&a, &b)
	fmt.Println(a, b)

	// Усложнение: разворот массива
	arr := []int{1, 2, 3, 4, 5}
	reverse(arr)
	fmt.Println("reverse:", arr)
}
