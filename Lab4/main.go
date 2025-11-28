package main

import (
	"fmt"
	"strings"
)

func CalculateAverageAge(personData map[string]int) int {
	total := 0
	for _, age := range personData {
		total += age
	}
	return total / len(personData)
}

func RemovePerson(personData map[string]int, personName string) map[string]int {
	delete(personData, personName)
	return personData
}

func SortArrayDesc(arr []int) []int {
	for i := 0; i < len(arr)-1; i++ {
		if arr[i] < arr[i+1] {
			temp := arr[i]
			arr[i] = arr[i+1]
			arr[i+1] = temp
			i = -1
		}
	}
	return arr
}

func main() {
	personMap := map[string]int{"Елизавета": 21, "Никита": 21, "Дмитрий": 29, "Антон": 16}
	personMap["Денис"] = 23
	fmt.Println("Карта людей:", personMap)

	fmt.Println("Средний возраст:", CalculateAverageAge(personMap))

	RemovePerson(personMap, "Антон")
	fmt.Println("Обновленная карта:", personMap)

	var userInput string
	fmt.Print("Введите текст для преобразования: ")
	fmt.Scan(&userInput)
	fmt.Println("Результат:", strings.ToUpper(userInput))

	var num1, num2 int
	fmt.Print("Введите первое число: ")
	fmt.Scan(&num1)
	fmt.Print("Введите второе число: ")
	fmt.Scan(&num2)
	fmt.Printf("Результат сложения: %v\n", num1+num2)

	numbers := [5]int{1, 2, 3, 4, 5}
	fmt.Printf("Отсортированный массив: %v", SortArrayDesc(numbers[:]))
}
