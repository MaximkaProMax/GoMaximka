// Задача 7 — Switch (оценки)
package main

import "fmt"

func main() {
	var score int
	fmt.Print("Введите оценку (0-100): ")
	fmt.Scan(&score)

	switch {
	case score >= 90 && score <= 100:
		fmt.Println("A")
	case score >= 80:
		fmt.Println("B")
	case score >= 70:
		fmt.Println("C")
	case score >= 60:
		fmt.Println("D")
	case score >= 0:
		fmt.Println("F")
	default:
		fmt.Println("invalid")
	}

	// Усложнение: через switch score/10
	switch score / 10 {
	case 10, 9:
		fmt.Println("A")
	case 8:
		fmt.Println("B")
	case 7:
		fmt.Println("C")
	case 6:
		fmt.Println("D")
	case 0, 1, 2, 3, 4, 5:
		fmt.Println("F")
	default:
		fmt.Println("invalid")
	}
}
