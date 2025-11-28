package main

import (
	"fmt"
)

type Human struct {
	Name string
	Age  int
}

func (h Human) DisplayInfo() {
	fmt.Printf("Человек: '%v', возраст: %v лет\n", h.Name, h.Age)
}

func (h *Human) HaveBirthday() {
	h.Age++
}

type Round struct {
	Radius float32
}

func (r Round) CalculateArea() float32 {
	const Pi = 3.14
	return Pi * (r.Radius * r.Radius)
}

type AreaCalculator interface {
	CalculateArea() float32
}

type Square struct {
	Width  float32
	Height float32
}

func (s Square) CalculateArea() float32 {
	return s.Width * s.Height
}

func DisplayAllAreas(figures []AreaCalculator) {
	for index, figure := range figures {
		fmt.Printf("Фигура №%v - площадь: %v\n", index+1, figure.CalculateArea())
	}
}

type Literature struct {
	Title  string
	Writer string
	Pages  int
}

func (l Literature) String() string {
	return fmt.Sprintf("'%v' - автор: %v (страниц: %v)", l.Title, l.Writer, l.Pages)
}

func main() {
	var human1 Human
	var human2 Human
	human1.Name = "Вероника"
	human1.Age = 35
	human2.Name = "Денис"
	human2.Age = 21
	human1.DisplayInfo()
	human2.DisplayInfo()

	fmt.Println("У Вероники день рождения!")
	human1.HaveBirthday()
	human1.DisplayInfo()

	var circle1 Round
	circle1.Radius = 10.47
	fmt.Printf("Площадь круга (радиус %v): %v\n", circle1.Radius, circle1.CalculateArea())

	var square1 Square
	square1.Width = 15.8
	square1.Height = 5.3
	figures := []AreaCalculator{circle1, square1}
	DisplayAllAreas(figures)

	book := Literature{"Герой нашего времени", "Михаил Лермонтов", 320}
	fmt.Println(book)
}
