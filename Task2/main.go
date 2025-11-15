// Задача 2 — Переменные и типы
package main

import "fmt"

func main() {
	a := 10
	b := 3.14
	s := "golang"
	ok := true

	fmt.Println(a, b, s, ok)

	// Усложнение: вывод b с двумя знаками после запятой
	fmt.Printf("%.2f\n", b)
}
