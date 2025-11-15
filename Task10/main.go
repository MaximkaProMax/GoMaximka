// Задача 10 — Деление с остатком
package main

import "fmt"

func divmod(a, b int) (int, int) {
	return a / b, a % b
}

// Усложнение: версия с ошибкой
func divmodErr(a, b int) (int, int, error) {
	if b == 0 {
		return 0, 0, fmt.Errorf("division by zero")
	}
	return a / b, a % b, nil
}

func main() {
	var a, b int
	fmt.Print("Введите два числа: ")
	fmt.Scan(&a, &b)

	if b == 0 {
		fmt.Println("division by zero")
	} else {
		q, r := divmod(a, b)
		fmt.Println(q, r)
	}

	// Усложнение: обработка ошибки
	q, r, err := divmodErr(a, b)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("divmodErr:", q, r)
	}
}
