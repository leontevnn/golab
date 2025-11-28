package main

import (
	"Lab3/mathutils"
	"Lab3/stringutils"
	"fmt"
	"math/rand"
)

func main() {
	var num int
	fmt.Print("Введите число для вычисления факториала: ")
	fmt.Scan(&num)
	fmt.Printf("Факториал %v: %v\n", num, mathutils.Factorial(num))

	var inputText string
	fmt.Print("Введите текст для переворота: ")
	fmt.Scan(&inputText)
	fmt.Printf("Результат переворота: %v\n", stringutils.ReverseString(inputText))

	var numbers [5]int
	for index := 0; index < len(numbers); index++ {
		numbers[index] = rand.Intn(100)
		fmt.Printf("[%v] = %v\n", index, numbers[index])
	}

	fmt.Println("Исходный слайс:")
	sliceData := []int{1, 2, 3, 4, 5}
	for idx, val := range sliceData {
		fmt.Printf("Элемент %v: %v\n", idx, val)
	}

	fmt.Println("Слайс после расширения:")
	sliceData = append(sliceData, 6)
	for idx, val := range sliceData {
		fmt.Printf("Элемент %v: %v\n", idx, val)
	}

	fmt.Println("Слайс после обрезки:")
	sliceData = append(sliceData[:2], sliceData[4:]...)
	for idx, val := range sliceData {
		fmt.Printf("Элемент %v: %v\n", idx, val)
	}

	maxLength := 0
	longestWord := ""
	words := []string{"BMW", "Subaru", "Mitsubishi", "Porsche"}
	for _, word := range words {
		currentLength := len(word)
		if currentLength > maxLength {
			maxLength = currentLength
			longestWord = word
		}
	}
	fmt.Printf("Самое длинное слово: %v (%v символов)", longestWord, maxLength)
}
