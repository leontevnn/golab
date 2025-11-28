package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// Конфигурация WebSocket соединения
var wsConfig = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Разрешаем все origin для разработки
	},
}

// Структура для управления чат-комнатой
type ChatRoom struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan []byte
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	mutex      sync.RWMutex
}

// Создание новой чат-комнаты
func NewChatRoom() *ChatRoom {
	return &ChatRoom{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
	}
}

// Запуск управления чат-комнатой
func (cr *ChatRoom) Run() {
	for {
		select {
		case client := <-cr.register:
			cr.mutex.Lock()
			cr.clients[client] = true
			cr.mutex.Unlock()
			log.Printf("Новый участник чата: %s", client.RemoteAddr())

		case client := <-cr.unregister:
			cr.mutex.Lock()
			if _, exists := cr.clients[client]; exists {
				delete(cr.clients, client)
				client.Close()
				log.Printf("Участник вышел из чата: %s", client.RemoteAddr())
			}
			cr.mutex.Unlock()

		case message := <-cr.broadcast:
			cr.mutex.RLock()
			for client := range cr.clients {
				err := client.WriteMessage(websocket.TextMessage, message)
				if err != nil {
					log.Printf("Ошибка отправки: %v", err)
					client.Close()
					delete(cr.clients, client)
				}
			}
			cr.mutex.RUnlock()
		}
	}
}

// Обработчик WebSocket соединений
func (cr *ChatRoom) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := wsConfig.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Ошибка установки WebSocket: %v", err)
		return
	}
	defer conn.Close()

	// Регистрируем клиента
	cr.register <- conn
	defer func() {
		cr.unregister <- conn
	}()

	// Обработка входящих сообщений
	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			break
		}

		if messageType == websocket.TextMessage {
			log.Printf("Сообщение чата от %s: %s", conn.RemoteAddr(), string(message))
			cr.broadcast <- message
		}
	}
}

// HTML страница для чата
func chatPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <title>WebSocket Чат</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        #chatLog { border: 1px solid #ccc; height: 300px; overflow-y: scroll; padding: 10px; margin-bottom: 10px; }
        #messageInput { width: 70%%; padding: 5px; }
        button { padding: 5px 15px; }
    </style>
</head>
<body>
    <h2>WebSocket Чат</h2>
    <div id="chatLog"></div>
    <input type="text" id="messageInput" placeholder="Введите сообщение..." />
    <button onclick="sendMessage()">Отправить</button>

    <script>
        const chatLog = document.getElementById('chatLog');
        const messageInput = document.getElementById('messageInput');
        
        // Подключаемся к WebSocket
        const ws = new WebSocket('ws://' + window.location.host + '/ws');
        
        ws.onmessage = function(event) {
            const message = event.data;
            chatLog.innerHTML += '<div>' + message + '</div>';
            chatLog.scrollTop = chatLog.scrollHeight;
        };
        
        function sendMessage() {
            const message = messageInput.value.trim();
            if (message) {
                ws.send(message);
                messageInput.value = '';
            }
        }
        
        messageInput.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                sendMessage();
            }
        });
    </script>
</body>
</html>`)
}

func main() {
	chatRoom := NewChatRoom()
	go chatRoom.Run()

	http.HandleFunc("/", chatPage)
	http.HandleFunc("/ws", chatRoom.HandleWebSocket)

	port := ":8090"
	log.Printf("Чат сервер запущен: http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}