package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"go-rest-api/handlers"
	"go-rest-api/models"

	"github.com/gorilla/mux"
)

func main() {
	// Инициализация обработчиков и тестовых данных
	handlers.InitHandlers()

	// Запуск HTTP сервера в горутине
	go startHTTPServer()

	// Запуск консольного меню
	startConsoleMenu()
}

func startHTTPServer() {
	// Создание маршрутизатора
	router := mux.NewRouter()

	// Маршруты API
	router.HandleFunc("/users", handlers.GetUsers).Methods("GET")
	router.HandleFunc("/users/{id}", handlers.GetUser).Methods("GET")
	router.HandleFunc("/users", handlers.CreateUser).Methods("POST")
	router.HandleFunc("/users/{id}", handlers.UpdateUser).Methods("PUT")
	router.HandleFunc("/users/{id}", handlers.DeleteUser).Methods("DELETE")

	// Health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status": "ok", "message": "Server is running"}`))
	}).Methods("GET")

	// Middleware для логирования
	router.Use(loggingMiddleware)

	// Запуск сервера
	log.Println("HTTP Server starting on :8080")
	log.Println("Access the API at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}

func startConsoleMenu() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		printMenu()
		fmt.Print("Выберите действие (1-7): ")

		if !scanner.Scan() {
			break
		}

		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			getAllUsers()
		case "2":
			getUserByID(scanner)
		case "3":
			createUser(scanner)
		case "4":
			updateUser(scanner)
		case "5":
			deleteUser(scanner)
		case "6":
			fmt.Println("Выход из программы...")
			return
		case "7":
			testAllEndpoints()
		default:
			fmt.Println("Пожалуйста, выберите олин из пунктов меню (1-7).")
		}

		fmt.Println("\n" + strings.Repeat("-", 50))
		fmt.Print("Нажмите Enter для продолжения...")
		scanner.Scan()
	}
}

func printMenu() {
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("        REST API МЕНЮ ДЛЯ ТЕСТИРОВАНИЯ")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("1. Получить всех пользователей")
	fmt.Println("2. Получить пользователя по ID")
	fmt.Println("3. Создать нового пользователя")
	fmt.Println("4. Обновить пользователя")
	fmt.Println("5. Удалить пользователя)")
	fmt.Println("6. Выход")
	fmt.Println("7. Протестировать все endpoints автоматически")
	fmt.Println(strings.Repeat("=", 50))
}

func getAllUsers() {
	fmt.Println("\n **Получение всех пользователей**")

	// Параметры для пагинации и фильтрации
	fmt.Print("Номер страницы (по умолчанию 1): ")
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	page := strings.TrimSpace(scanner.Text())
	if page == "" {
		page = "1"
	}

	fmt.Print("Лимит на странице (по умолчанию 10): ")
	scanner.Scan()
	limit := strings.TrimSpace(scanner.Text())
	if limit == "" {
		limit = "10"
	}

	fmt.Print("Фильтр по имени (по умолчанию отсутствует): ")
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())

	fmt.Print("Фильтр по возрасту (по умолчанию отсутствует): ")
	scanner.Scan()
	age := strings.TrimSpace(scanner.Text())

	// Формируем URL с параметрами
	url := "http://localhost:8080/users?page=" + page + "&limit=" + limit
	if name != "" {
		url += "&name=" + name
	}
	if age != "" {
		url += "&age=" + age
	}

	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Ошибка при запросе: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Println("\nРезультат:")
	prettyPrint(result)
}

func getUserByID(scanner *bufio.Scanner) {
	fmt.Println("\n **Получение пользователя по ID**")
	fmt.Print("Введите ID пользователя: ")
	scanner.Scan()
	id := strings.TrimSpace(scanner.Text())

	resp, err := http.Get("http://localhost:8080/users/" + id)
	if err != nil {
		fmt.Printf("Ошибка при запросе: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Println("\nРезультат:")
	prettyPrint(result)
}

func createUser(scanner *bufio.Scanner) {
	fmt.Println("\n **Создание нового пользователя**")

	var user models.User

	fmt.Print("Введите имя: ")
	scanner.Scan()
	user.Name = strings.TrimSpace(scanner.Text())

	fmt.Print("Введите email: ")
	scanner.Scan()
	user.Email = strings.TrimSpace(scanner.Text())

	fmt.Print("Введите возраст: ")
	scanner.Scan()
	ageStr := strings.TrimSpace(scanner.Text())
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		fmt.Println("Ошибка: возраст должен быть числом")
		return
	}
	user.Age = age

	// Преобразуем в JSON
	jsonData, err := json.Marshal(user)
	if err != nil {
		fmt.Printf("Ошибка при создании JSON: %v\n", err)
		return
	}

	resp, err := http.Post("http://localhost:8080/users", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Ошибка при запросе: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Println("\nРезультат:")
	prettyPrint(result)
}

func updateUser(scanner *bufio.Scanner) {
	fmt.Println("\n **Обновление пользователя**")

	fmt.Print("Введите ID пользователя для обновления: ")
	scanner.Scan()
	id := strings.TrimSpace(scanner.Text())

	var user models.User

	fmt.Print("Введите новое имя: ")
	scanner.Scan()
	user.Name = strings.TrimSpace(scanner.Text())

	fmt.Print("Введите новый email: ")
	scanner.Scan()
	user.Email = strings.TrimSpace(scanner.Text())

	fmt.Print("Введите новый возраст: ")
	scanner.Scan()
	ageStr := strings.TrimSpace(scanner.Text())
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		fmt.Println("Ошибка: возраст должен быть числом")
		return
	}
	user.Age = age

	// Преобразуем в JSON
	jsonData, err := json.Marshal(user)
	if err != nil {
		fmt.Printf("Ошибка при создании JSON: %v\n", err)
		return
	}

	// Создаем PUT запрос
	client := &http.Client{}
	req, err := http.NewRequest("PUT", "http://localhost:8080/users/"+id, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Ошибка при создании запроса: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Ошибка при запросе: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Println("\nРезультат:")
	prettyPrint(result)
}

func deleteUser(scanner *bufio.Scanner) {
	fmt.Println("\n **Удаление пользователя**")
	fmt.Print("Введите ID пользователя для удаления: ")
	scanner.Scan()
	id := strings.TrimSpace(scanner.Text())

	// Создаем DELETE запрос
	client := &http.Client{}
	req, err := http.NewRequest("DELETE", "http://localhost:8080/users/"+id, nil)
	if err != nil {
		fmt.Printf("Ошибка при создании запроса: %v\n", err)
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Ошибка при запросе: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	fmt.Println("\nРезультат:")
	prettyPrint(result)
}

func testAllEndpoints() {
	fmt.Println("\n **Автоматическое тестирование всех endpoints**")

	fmt.Println("\n1. Тестируем GET /users...")
	resp, err := http.Get("http://localhost:8080/users")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	} else {
		fmt.Printf("Статус: %d\n", resp.StatusCode)
		resp.Body.Close()
	}

	fmt.Println("\n2. Тестируем GET /users/1...")
	resp, err = http.Get("http://localhost:8080/users/1")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	} else {
		fmt.Printf("Статус: %d\n", resp.StatusCode)
		resp.Body.Close()
	}

	fmt.Println("\n3. Тестируем POST /users...")
	testUser := models.User{
		Name:  "Test User",
		Email: "test@example.com",
		Age:   25,
	}
	jsonData, _ := json.Marshal(testUser)
	resp, err = http.Post("http://localhost:8080/users", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	} else {
		fmt.Printf("Статус: %d\n", resp.StatusCode)
		resp.Body.Close()
	}

	fmt.Println("\n4. Тестируем PUT /users/1...")
	updateUser := models.User{
		Name:  "Updated User",
		Email: "updated@example.com",
		Age:   30,
	}
	jsonData, _ = json.Marshal(updateUser)
	client := &http.Client{}
	req, _ := http.NewRequest("PUT", "http://localhost:8080/users/1", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	resp, err = client.Do(req)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	} else {
		fmt.Printf("Статус: %d\n", resp.StatusCode)
		resp.Body.Close()
	}

	fmt.Println("\n5. Тестируем DELETE /users/2...")
	req, _ = http.NewRequest("DELETE", "http://localhost:8080/users/2", nil)
	resp, err = client.Do(req)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	} else {
		fmt.Printf("Статус: %d\n", resp.StatusCode)
		resp.Body.Close()
	}

	fmt.Println("\n6. Тестируем Health Check...")
	resp, err = http.Get("http://localhost:8080/health")
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	} else {
		fmt.Printf("Статус: %d\n", resp.StatusCode)
		resp.Body.Close()
	}

	fmt.Println("\n **Автоматическое тестирование завершено**")
}

func prettyPrint(data map[string]interface{}) {
	prettyJSON, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Printf("Ошибка при форматировании JSON: %v\n", err)
		fmt.Printf("Raw data: %+v\n", data)
		return
	}
	fmt.Println(string(prettyJSON))
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.RequestURI)
		next.ServeHTTP(w, r)
	})
}
