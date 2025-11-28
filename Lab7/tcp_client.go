package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

// TCP клиент для взаимодействия с сервером
type TCPClient struct {
	serverAddr string
}

func NewTCPClient(addr string) *TCPClient {
	return &TCPClient{serverAddr: addr}
}

// Выполнение запроса к серверу
func (c *TCPClient) SendMessage(message string) error {
	conn, err := net.Dial("tcp", c.serverAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	// Отправляем сообщение
	_, err = conn.Write([]byte(message + "\n"))
	if err != nil {
		return err
	}

	// Читаем ответ сервера
	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	fmt.Printf("Ответ сервера: %s", response)
	return nil
}

func main() {
	client := NewTCPClient("127.0.0.1:9000")

	fmt.Print("Введите текст сообщения: ")
	inputReader := bufio.NewReader(os.Stdin)
	userInput, err := inputReader.ReadString('\n')
	if err != nil {
		log.Fatalf("Ошибка чтения ввода: %v", err)
	}

	userInput = strings.TrimSpace(userInput)
	if userInput == "" {
		fmt.Println("Сообщение не может быть пустым")
		return
	}

	err = client.SendMessage(userInput)
	if err != nil {
		log.Fatalf("Ошибка связи с сервером: %v", err)
	}
}