package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

type Payload struct {
	Username string `json:"username"`
	Message  string `json:"message"`
}

var allMembers = make(map[string]*websocket.Conn)

func handleWebsocketUpgrade(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	username := r.URL.Query().Get("username")

	conn, err := upgrader.Upgrade(w, r, nil)
	allMembers[username] = conn

	fmt.Println("here are all members: ")
	for member := range allMembers {
		fmt.Println(member)
	}

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(username, "has connected to server")
	defer conn.Close()

	for {
		messageType, messageBytes, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("error in reading user message")
		}

		var _payload Payload
		json.Unmarshal(messageBytes, &_payload)

		pr := fmt.Sprintf("====\nmessage received:\nusername:%s\nmessage:%s\n====\n", _payload.Username, _payload.Message)
		fmt.Println(pr)

		// broadcast to all users
		response := append([]byte("you've sent: "), messageBytes...)
		for member := range allMembers {
			allMembers[member].WriteMessage(messageType, response)
		}

	}
}

func handleServeStatic(w http.ResponseWriter, r *http.Request) {
	fmt.Println("received connection")
	http.FileServer(http.Dir("static"))
}
