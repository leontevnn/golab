.PHONY: all tcp-server tcp-client http ws tidy

all: tidy

tidy:
	go mod tidy

tcp-server:
	go run tcp_server.go

tcp-client:
	go run tcp_client.go

http:
	go run http_server.go

ws:
	go run ws_chat.go
