// Задача 8 — Циклы (for) — сумма чисел 1..N
package main

import "fmt"

func main() {
	var N int
	fmt.Print("Введите N: ")
	fmt.Scan(&N)

	sum := 0
	for i := 1; i <= N; i++ {
		sum += i
	}
	fmt.Println(sum)

	// Усложнение: вывод первых N чисел Фибоначчи
	fmt.Print("Фибоначчи: ")
	a, b := 0, 1
	for i := 0; i < N; i++ {
		fmt.Print(a, " ")
		a, b = b, a+b
	}
	fmt.Println()
}
