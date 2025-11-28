package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

// Структура для JSON данных
type RequestData struct {
	Username string `json:"username"`
	Message  string `json:"message"`
}

type ResponseData struct {
	Status   string      `json:"status"`
	Received RequestData `json:"received"`
}

// Middleware для логирования запросов
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()
		next.ServeHTTP(w, r)
		duration := time.Since(startTime)
		log.Printf("Запрос: %s %s - Время выполнения: %v", r.Method, r.URL.Path, duration)
	})
}

// Обработчик для GET /hello
func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Добро пожаловать! Сервер работает корректно 🚀"))
}

// Обработчик для POST /data
func dataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Требуется POST запрос", http.StatusMethodNotAllowed)
		return
	}

	var requestData RequestData
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&requestData); err != nil {
		http.Error(w, "Неверный JSON формат", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	log.Printf("Получены данные - Пользователь: %s, Сообщение: %s", 
		requestData.Username, requestData.Message)

	response := ResponseData{
		Status:   "success",
		Received: requestData,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Настройка маршрутов
func setupRoutes() http.Handler {
	router := http.NewServeMux()
	
	router.HandleFunc("/hello", helloHandler)
	router.HandleFunc("/data", dataHandler)
	
	return requestLogger(router)
}

func main() {
	serverConfig := &http.Server{
		Addr:         ":8080",
		Handler:      setupRoutes(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Канал для сигналов ОС
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	// Запуск сервера в отдельной горутине
	go func() {
		log.Println("HTTP сервер запущен на порту :8080")
		if err := serverConfig.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка сервера: %v", err)
		}
	}()

	// Ожидание сигнала прерывания
	<-interrupt
	log.Println("Получен сигнал остановки...")

	// Graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := serverConfig.Shutdown(shutdownCtx); err != nil {
		log.Printf("Ошибка при остановке сервера: %v", err)
	} else {
		log.Println("HTTP сервер корректно остановлен")
	}
}