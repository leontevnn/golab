package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

/*
Команды для запуска:
  go run main.go -task=1
  go run main.go -task=2
  go run main.go -task=3
  go run main.go -task=4 -with-mutex=true
  go run main.go -task=5
  go run main.go -task=6 -workers=3 -input="data.txt" -output="Results/Lab6/processed.txt"
*/

// Задание 1: Параллельное выполнение 3 функций

func computeFactorial(num int) int {
	if num < 2 {
		return 1
	}
	result := 1
	for i := 2; i <= num; i++ {
		time.Sleep(55 * time.Millisecond)
		result *= i
	}
	return result
}

func generateRandomNumbers(amount int) []int {
	numbers := make([]int, 0, amount)
	for i := 0; i < amount; i++ {
		time.Sleep(45 * time.Millisecond)
		numbers = append(numbers, rand.Intn(100))
	}
	return numbers
}

func calculateSum(limit int) int {
	total := 0
	for i := 1; i <= limit; i++ {
		time.Sleep(35 * time.Millisecond)
		total += i
	}
	return total
}

func executeTask1() {
	fmt.Println(">>> Задание 1: параллельные вычисления <<<")
	var waitGroup sync.WaitGroup
	waitGroup.Add(3)

	go func() {
		defer waitGroup.Done()
		fmt.Println("[факториал] запуск")
		value := computeFactorial(5)
		fmt.Printf("[факториал] итог=%d\n", value)
	}()

	go func() {
		defer waitGroup.Done()
		fmt.Println("[генератор случайного числа] запуск")
		numbers := generateRandomNumbers(8)
		fmt.Printf("[генератор случайного числа] итог=%v\n", numbers)
	}()

	go func() {
		defer waitGroup.Done()
		fmt.Println("[сумма] запуск")
		total := calculateSum(20)
		fmt.Printf("[сумма] итог=%d\n", total)
	}()

	waitGroup.Wait()
	fmt.Println(">>> Задание 1: завершено <<<")
}

// Задание 2: Передача данных через каналы

func generateFibonacci(count int, channel chan<- int) {
	defer close(channel) // закрытие канала - сигнал окончания данных
	x, y := 0, 1
	for i := 0; i < count; i++ {
		channel <- x
		x, y = y, x+y
		time.Sleep(65 * time.Millisecond) // искусственная задержка
	}
}

func executeTask2() {
	fmt.Println(">>> Задание 2: работа с каналами <<<")
	dataChannel := make(chan int)
	go generateFibonacci(10, dataChannel)

	// Чтение данных пока канал не закрыт
	for value := range dataChannel {
		fmt.Printf("число Фибоначчи: %d\n", value)
	}

	/*
	   Назначение close():
	     - Сигнализирует получателям о завершении передачи
	     - Без закрытия операция range заблокируется навсегда
	     - Закрывать канал должен только отправитель
	*/
	fmt.Println(">>> Задание 2: завершено <<<")
}

// Задание 3: Управление каналами через select

func produceNumbers(output chan<- int, quantity int) {
	defer close(output)
	for i := 0; i < quantity; i++ {
		output <- rand.Intn(1000)
		time.Sleep(42 * time.Millisecond)
	}
}

func analyzeParity(input <-chan int, output chan<- string) {
	defer close(output)
	for num := range input {
		if num%2 == 0 {
			output <- fmt.Sprintf("число %d - чётное", num)
		} else {
			output <- fmt.Sprintf("число %d - нечётное", num)
		}
		time.Sleep(38 * time.Millisecond)
	}
}

func executeTask3() {
	fmt.Println(">>> Задание 3: управление несколькими каналами <<<")
	numbersChannel := make(chan int)
	parityChannel := make(chan string)

	go produceNumbers(numbersChannel, 12)
	go func() {
		analyzeParity(numbersChannel, parityChannel)
	}()

	timer := time.After(3 * time.Second) // защита от зависания
	for {
		select {
		case message, active := <-parityChannel:
			if !active {
				fmt.Println("канал анализа закрыт")
				fmt.Println(">>> Задание 3: завершено <<<")
				return
			}
			fmt.Println("[select]", message)
		case <-timer:
			fmt.Println("[select] превышено время ожидания")
			fmt.Println(">>> Задание 3: завершено <<<")
			return
		}
	}
}

// Задание 4: Синхронизация мьютексами

func executeTask4(useMutex bool) {
	fmt.Printf(">>> Задание 4: синхронизация (мьютекс=%v) <<<\n", useMutex)
	var (
		sharedCounter int
		waitGroup     sync.WaitGroup
		mutex         sync.Mutex
	)

	goroutinesCount := 7
	iterations := 7000

	worker := func(id int) {
		defer waitGroup.Done()
		for i := 0; i < iterations; i++ {
			if useMutex {
				mutex.Lock()
				sharedCounter++
				mutex.Unlock()
			} else {
				// без синхронизации - возможна конкуренция данных
				sharedCounter++
			}
		}
	}

	waitGroup.Add(goroutinesCount)
	for i := 0; i < goroutinesCount; i++ {
		go worker(i)
	}
	waitGroup.Wait()

	expectedValue := goroutinesCount * iterations
	fmt.Printf("Финальное значение=%d; ожидалось=%d\n", sharedCounter, expectedValue)
	if !useMutex {
		fmt.Println("(!) Для обнаружения гонки данных используйте флаг -race или -with-mutex=true")
	}
	fmt.Println(">>> Задание 4: завершено <<<")
}

// Задание 5: Многопоточный калькулятор

type Operation string

const (
	Addition       Operation = "+"
	Subtraction    Operation = "-"
	Multiplication Operation = "*"
	Division       Operation = "/"
)

type CalculationRequest struct {
	Operation Operation
	X, Y      float64
	Response  chan CalculationResult
}

type CalculationResult struct {
	Value float64
	Error error
}

func calculationEngine(requests <-chan CalculationRequest) {
	for req := range requests {
		var result CalculationResult
		switch req.Operation {
		case Addition:
			result.Value = req.X + req.Y
		case Subtraction:
			result.Value = req.X - req.Y
		case Multiplication:
			result.Value = req.X * req.Y
		case Division:
			if req.Y == 0 {
				result.Error = errors.New("деление на ноль")
			} else {
				result.Value = req.X / req.Y
			}
		default:
			result.Error = fmt.Errorf("неизвестная операция: %s", req.Operation)
		}
		req.Response <- result
		close(req.Response)
	}
}

func calculationClient(id int, server chan<- CalculationRequest, op Operation, x, y float64, wg *sync.WaitGroup) {
	defer wg.Done()
	responseChannel := make(chan CalculationResult)
	server <- CalculationRequest{Operation: op, X: x, Y: y, Response: responseChannel}
	result := <-responseChannel
	if result.Error != nil {
		fmt.Printf("[клиент %d] %.1f %s %.1f = ошибка: %v\n", id, x, op, y, result.Error)
		return
	}
	fmt.Printf("[клиент %d] %.1f %s %.1f = %.2f\n", id, x, op, y, result.Value)
}

func executeTask5() {
	fmt.Println(">>> Задание 5: многопоточный калькулятор <<<")
	requestChannel := make(chan CalculationRequest)
	go calculationEngine(requestChannel)

	var waitGroup sync.WaitGroup
	waitGroup.Add(6)
	go calculationClient(1, requestChannel, Addition, 12, 4, &waitGroup)
	go calculationClient(2, requestChannel, Subtraction, 12, 4, &waitGroup)
	go calculationClient(3, requestChannel, Multiplication, 12, 4, &waitGroup)
	go calculationClient(4, requestChannel, Division, 12, 4, &waitGroup)
	go calculationClient(5, requestChannel, Division, 12, 0, &waitGroup)
	go calculationClient(6, requestChannel, Operation("^"), 12, 42, &waitGroup)
	waitGroup.Wait()

	close(requestChannel)
	fmt.Println(">>> Задание 5: завершено <<<")
}

// Задание 6: Пул обработчиков

type Task struct {
	ID   int
	Line string
}

type Processed struct {
	ID   int
	Line string
}

func stringWorker(id int, tasks <-chan Task, results chan<- Processed, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		// разворот строки
		chars := []rune(task.Line)
		for left, right := 0, len(chars)-1; left < right; left, right = left+1, right-1 {
			chars[left], chars[right] = chars[right], chars[left]
		}
		reversed := string(chars)
		time.Sleep(25 * time.Millisecond)
		results <- Processed{ID: task.ID, Line: reversed}
	}
}

func loadStrings(filename string) ([]string, bool, error) {
	if filename == "" {
		return []string{
			"программирование на Go",
			"проверка работы",
			"переворот строки наоборот",
			"запись в файл processed",
			"пример пула обработчиков",
		}, true, nil
	}
	file, err := os.Open(filename)
	if err != nil {
		return nil, false, err
	}
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, false, scanner.Err()
}

func saveStrings(filename string, lines []string) error {
	if dir := filepath.Dir(filename); dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	for _, line := range lines {
		if _, err := writer.WriteString(line + "\n"); err != nil {
			return err
		}
	}
	return writer.Flush()
}

func executeTask6(workerCount int, inputFile, outputFile string) {
	fmt.Println(">>> Задание 6: пул обработчиков строк <<<")
	lines, usingSample, err := loadStrings(inputFile)
	if err != nil {
		fmt.Printf("Ошибка чтения '%s': %v\n", inputFile, err)
		fmt.Println("Используются стандартные строки.")
		lines = []string{
			"резервная строка 1",
			"резервная строка 2",
			"резервная строка 3",
			"резервная строка 4",
		}
		usingSample = true
	}

	tasks := make(chan Task)
	results := make(chan Processed)

	var workersGroup sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		workersGroup.Add(1)
		go stringWorker(i, tasks, results, &workersGroup)
	}

	// сбор результатов
	var collectorGroup sync.WaitGroup
	output := make([]string, len(lines))
	collectorGroup.Add(1)
	go func() {
		defer collectorGroup.Done()
		for result := range results {
			output[result.ID] = result.Line
		}
	}()

	// отправка заданий
	go func() {
		for id, line := range lines {
			tasks <- Task{ID: id, Line: line}
		}
		close(tasks)
	}()

	// закрытие канала результатов после завершения работ
	go func() {
		workersGroup.Wait()
		close(results)
	}()

	collectorGroup.Wait()

	if outputFile == "" {
		outputFile = filepath.FromSlash("Results/Lab6/processed.txt")
	}

	if err := saveStrings(outputFile, output); err != nil {
		fmt.Printf("Ошибка записи в '%s': %v\n", outputFile, err)
		fmt.Println("Вывод результатов в консоль:")
		for id, line := range output {
			fmt.Printf("%02d: %s\n", id, line)
		}
	} else {
		fmt.Printf("Результаты сохранены в: %s\n", outputFile)
		if usingSample {
			fmt.Println("(Использованы тестовые данные - входной файл не найден)")
		}
	}
	fmt.Println(">>> Задание 6: завершено <<<")
}

func main() {
	rand.Seed(time.Now().UnixNano())

	taskNumber := flag.Int("task", 1, "Номер задания (1-6)")
	useMutex := flag.Bool("with-mutex", true, "Задание 4: использовать мьютекс")
	workerCount := flag.Int("workers", 3, "Задание 6: количество обработчиков")
	inputFile := flag.String("input", "", "Задание 6: входной файл")
	outputFile := flag.String("output", "", "Задание 6: выходной файл")
	flag.Parse()

	switch *taskNumber {
	case 1:
		executeTask1()
	case 2:
		executeTask2()
	case 3:
		executeTask3()
	case 4:
		executeTask4(*useMutex)
	case 5:
		executeTask5()
	case 6:
		executeTask6(*workerCount, strings.TrimSpace(*inputFile), strings.TrimSpace(*outputFile))
	default:
		fmt.Println("Неверный номер задания. Используйте -task=1..6")
	}
}
