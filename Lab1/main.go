package main

import (
	"fmt"
	"time"
)

func CalculateNumbers(x float32, y float32) {
	fmt.Printf("Сумма %v и %v: %v\n", x, y, x+y)
	fmt.Printf("Разность %v и %v: %v\n", x, y, x-y)
}

func CalculateAverage(x float32, y float32, z float32) float32 {
	return (x + y + z) / 3
}

func main() {
	fmt.Println("Текущее время:", time.Now())

	var num int = 3089
	var flt float64 = 3.4e+38
	var str string = "Hello World!"
	var flag bool = true
	fmt.Printf("Тип %T: %v\n", num, num)
	fmt.Printf("Тип %T: %v\n", flt, flt)
	fmt.Printf("Тип %T: %v\n", str, str)
	fmt.Printf("Тип %T: %v", flag, flag)

	number := 15
	fmt.Println(number)

	var first uint8 = 8
	var second uint8 = 4
	fmt.Println("Сложение:", first+second, "Вычитание:", first-second, "Умножение:", first*second, "Деление:", first/second)

	CalculateNumbers(15.76, 13.62)

	fmt.Printf("Среднее арифметическое %v, %v и %v: %v", 20, 50, 100, CalculateAverage(20, 50, 100))
}
