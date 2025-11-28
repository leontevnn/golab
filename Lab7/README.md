в# Лабораторная работа 7 — минимальные примеры на Go

## Структура
- `tcp_server.go` — TCP-сервер с горутинами и graceful shutdown
- `tcp_client.go` — TCP-клиент
- `http_server.go` — HTTP-сервер (GET /hello, POST /data) + middleware логирования
- `ws_chat.go` — WebSocket-чат на `gorilla/websocket`
- `go.mod` — модуль

## Быстрый старт
```bash
go mod tidy
```

### TCP
```bash
go run tcp_server.go
go run tcp_client.go
```

### HTTP
```bash
go run http_server.go
curl http://localhost:8080/hello
вместо курл
$body = @{ name="Nikita"; msg="Hello!" } | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/data" -Method Post -ContentType "application/json" -Body $body
'
```

### WebSocket
```bash
go run ws_chat.go
# http://localhost:8090 
```
