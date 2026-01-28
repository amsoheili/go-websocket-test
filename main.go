package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

// We define an Upgrader to handle the handshake
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// CheckOrigin allows us to accept requests from different domains (CORS)
	CheckOrigin: func(r *http.Request) bool {
		return true // Warning: Use a proper domain check in production!
	},
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// 1. Upgrade HTTP to WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("Upgrade error: %v\n", err)
		return
	}
	defer conn.Close()

	fmt.Println("Client Connected")

	// 2. Continuous Loop for Messages
	for {
		messageType, p, err := conn.ReadMessage()
		fmt.Println(messageType, p, err)
		if err != nil {
			fmt.Printf("Read error: %v\n", err)
			break
		}

		// 3. Echo the message back to the client
		fmt.Printf("Received: %s\n", string(p))
		if err := conn.WriteMessage(messageType, p); err != nil {
			break
		}
	}
}

func main() {
	http.HandleFunc("/ws", handleWebSocket)
	fmt.Println("Server started on :8080")
	http.ListenAndServe(":8080", nil)
}
