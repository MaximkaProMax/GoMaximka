// Задача 3 — Константы
package main

import "fmt"

func main() {
	const PI = 3.14159
	var r float64 = 5

	area := PI * r * r
	fmt.Println("Area =", area)

	// Усложнение: ввод радиуса
	fmt.Print("Введите радиус: ")
	fmt.Scan(&r)
	area = PI * r * r
	fmt.Printf("Area = %.3f\n", area)
}
