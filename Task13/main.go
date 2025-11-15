// Задача 13 — Массив и срезы
package main

import "fmt"

func main() {
	var a [5]int
	for i := 0; i < 5; i++ {
		fmt.Scan(&a[i])
	}

	// Сумма
	sum := 0
	for _, v := range a {
		sum += v
	}
	fmt.Println(sum)

	// Максимум и индекс
	maxVal := a[0]
	maxIdx := 0
	for i, v := range a {
		if v > maxVal {
			maxVal = v
			maxIdx = i
		}
	}
	fmt.Println(maxIdx, maxVal)

	// Положительные элементы
	pos := []int{}
	for _, v := range a {
		if v > 0 {
			pos = append(pos, v)
		}
	}
	for i, v := range pos {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(v)
	}
	fmt.Println()
}
