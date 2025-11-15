// Задача 6 — Условные выражения (if)
package main

import "fmt"

func main() {
	var n int
	fmt.Print("Введите число: ")
	fmt.Scan(&n)

	if n%2 == 0 {
		fmt.Println("even")
	} else {
		fmt.Println("odd")
	}

	// Усложнение: расширенные условия
	if n == 0 {
		fmt.Println("zero")
	} else if n > 0 && n%2 == 0 {
		fmt.Println("positive even")
	} else if n > 0 {
		fmt.Println("positive odd")
	} else if n < 0 && n%2 == 0 {
		fmt.Println("negative even")
	} else {
		fmt.Println("negative odd")
	}
}
