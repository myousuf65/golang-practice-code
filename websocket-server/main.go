package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/ws", handleWebsocketUpgrade)
	http.Handle("/", http.FileServer(http.Dir("static")))

	fmt.Println("http server started on port 8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}

}
