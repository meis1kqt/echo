package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrade = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main(){
	mux := http.NewServeMux()

	mux.HandleFunc("/health", health)
	mux.HandleFunc("/ws", wsHandler)

	http.ListenAndServe(":8080", mux)
}
func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrade.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	defer conn.Close()


	for {
		messageType, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		conn.WriteMessage(messageType, data)
	}
}


