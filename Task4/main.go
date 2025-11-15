// Задача 4 — Арифметические операции
package main

import "fmt"

func main() {
	var a, b int
	fmt.Print("Введите два числа: ")
	fmt.Scan(&a, &b)

	fmt.Println(a + b) // сумма
	fmt.Println(a - b) // разность
	fmt.Println(a * b) // произведение

	if b != 0 {
		fmt.Println(a / b)                          // целочисленное деление
		fmt.Println(a % b)                          // остаток
		fmt.Printf("%.4f\n", float64(a)/float64(b)) // деление как float64
	} else {
		fmt.Println("Деление на ноль невозможно")
	}
}
