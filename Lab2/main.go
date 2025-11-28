package main

import (
	"fmt"
)

func CheckSign(num int32) {
	if num > 0 {
		fmt.Println("Positive")
	} else if num < 0 {
		fmt.Println("Negative")
	} else {
		fmt.Println("Zero")
	}
}

func CountChars(s string) int {
	return len(s)
}

type Rect struct {
	width  uint8
	height uint8
}

func CalculateRectArea(w int, h int) int {
	return w * h
}

func MidValue(x int, y int) int {
	return (x + y) / 2
}

func main() {
	var input int
	fmt.Print("Введите число: ")
	fmt.Scan(&input)
	if input%2 == 0 {
		fmt.Printf("Число %v четное\n", input)
	} else {
		fmt.Printf("Число %v нечетное\n", input)
	}

	var num1 int32 = 531
	var num2 int32 = -32
	var num3 int32 = 0
	fmt.Print("num1:  ", num1, " ")
	CheckSign(num1)
	fmt.Print("num2: ", num2, " ")
	CheckSign(num2)
	fmt.Print("num3: ", num3, " ")
	CheckSign(num3)

	for counter := 0; counter < 11; counter++ {
		fmt.Printf("[counter] = %v, ", counter)
	}
	fmt.Println()

	var message string = "Hello World!"
	fmt.Printf("Длина строки {%v}: %v\n", message, CountChars(message))

	var rect1 Rect
	var rect2 Rect
	rect1.width = 13
	rect1.height = 15
	rect2.width = 3
	rect2.height = 8
	fmt.Println("Площадь прямоугольника 1:", CalculateRectArea(int(rect1.width), int(rect1.height)))
	fmt.Println("Площадь прямоугольника 2:", CalculateRectArea(int(rect2.width), int(rect2.height)))

	valA := 50
	valB := 100
	fmt.Printf("Среднее значение %v и %v: %v", valA, valB, MidValue(valA, valB))
}
