// Задача 12 — Производные типы: type и методы
package main

import "fmt"

type Celsius float64

func (c Celsius) ToFahrenheit() float64 {
	return float64(c)*9/5 + 32
}

// Усложнение: метод Add
func (c *Celsius) Add(d Celsius) {
	*c += d
}

func main() {
	var temp float64
	fmt.Print("Введите температуру в °C: ")
	fmt.Scan(&temp)

	c := Celsius(temp)
	fmt.Printf("%.2f\n", c.ToFahrenheit())

	// Усложнение: демонстрация Add
	c.Add(10)
	fmt.Printf("После Add(10): %.2f°C\n", c)
}
