// Задача 9 — Функция sum
package main

import "fmt"

func sum(a, b int) int {
	return a + b
}

// Усложнение: вариадическая версия
func sumAll(nums ...int) int {
	total := 0
	for _, v := range nums {
		total += v
	}
	return total
}

func main() {
	var a, b int
	fmt.Print("Введите два числа: ")
	fmt.Scan(&a, &b)

	fmt.Println(sum(a, b))

	// Демонстрация вариадической функции
	fmt.Println("sumAll(1,2,3,4,5) =", sumAll(1, 2, 3, 4, 5))
}
