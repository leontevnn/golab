package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// TCP сервер с поддержкой множественных подключений
type TCPServer struct {
	listener net.Listener
	clients  map[net.Conn]bool
	mutex    sync.RWMutex
	wg       sync.WaitGroup
}

// Создание нового TCP сервера
func NewTCPServer(port string) (*TCPServer, error) {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		return nil, err
	}
	
	return &TCPServer{
		listener: listener,
		clients:  make(map[net.Conn]bool),
	}, nil
}

// Обработка клиентского подключения
func (s *TCPServer) handleConnection(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()

	// Регистрируем клиента
	s.mutex.Lock()
	s.clients[conn] = true
	s.mutex.Unlock()

	// Удаляем клиента при завершении
	defer func() {
		s.mutex.Lock()
		delete(s.clients, conn)
		s.mutex.Unlock()
	}()

	reader := bufio.NewReader(conn)
	message, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("Ошибка чтения от %s: %v", conn.RemoteAddr(), err)
		return
	}

	log.Printf("Получено сообщение от %s: %q", conn.RemoteAddr(), message)

	// Отправляем подтверждение клиенту
	response := fmt.Sprintf("Сервер получил: %d байт\n", len(message))
	_, err = conn.Write([]byte(response))
	if err != nil {
		log.Printf("Ошибка отправки ответа: %v", err)
	}
}

// Запуск сервера
func (s *TCPServer) Start() {
	log.Printf("TCP сервер запущен на %s", s.listener.Addr())
	
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			// Проверяем, не был ли закрыт listener
			if opErr, ok := err.(*net.OpError); ok && opErr.Err.Error() == "use of closed network connection" {
				break
			}
			log.Printf("Ошибка принятия соединения: %v", err)
			continue
		}

		s.wg.Add(1)
		go s.handleConnection(conn)
	}
}

// Graceful shutdown сервера
func (s *TCPServer) Stop() {
	log.Println("Остановка TCP сервера...")
	
	// Закрываем listener
	s.listener.Close()
	
	// Закрываем все активные соединения
	s.mutex.Lock()
	for conn := range s.clients {
		conn.Close()
	}
	s.mutex.Unlock()
	
	// Ждем завершения всех обработчиков
	s.wg.Wait()
	log.Println("TCP сервер остановлен")
}

func main() {
	server, err := NewTCPServer(":9000")
	if err != nil {
		log.Fatalf("Ошибка создания сервера: %v", err)
	}

	// Обработка сигналов остановки
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Запуск сервера в горутине
	go server.Start()

	// Ожидание сигнала остановки
	<-ctx.Done()
	server.Stop()
}