// Задача 5 — Присвоение
package main

import "fmt"

func main() {
	x := 5

	x = x + 3
	x += 2
	x *= 4
	x -= 10

	fmt.Println(x) // финальное значение

	// Усложнение: ввод начального значения
	fmt.Print("Введите x: ")
	fmt.Scan(&x)

	x = x + 3
	fmt.Println("После x = x + 3:", x)

	x += 2
	fmt.Println("После x += 2:", x)

	x *= 4
	fmt.Println("После x *= 4:", x)

	x -= 10
	fmt.Println("После x -= 10:", x)
}
