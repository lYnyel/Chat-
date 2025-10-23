package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/gorilla/websocket"
	"github.com/rs/cors"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Avatar string `json:"avatar"`
	Status string `json:"status"`
}

type Message struct {
	User string `json:"user"`
	Text string `json:"text"`
	Type string `json:"type"`
	Users []string `json:"users,omitempty"`
}


var users []User
var usernames = make(map[*websocket.Conn]string)

var upgrader = websocket.Upgrader{
	CheckOrigin: func (r *http.Request)bool {
		return true
	},
}

var clients = make(map[*websocket.Conn]string)
var broadcast = make(chan Message)

var messageHistory []Message
const maxMessages = 100


func loadUsers() {
	file, err := os.ReadFile("users.json")
	if err == nil {
		_ = json.Unmarshal(file, &users)
	}
}

func saveUsers() {
	file, _ := json.MarshalIndent(users, "", "  ")
	_ = os.WriteFile("users.json", file, 0644)
}


func registerHandler(w http.ResponseWriter, r *http.Request) {


	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if user.Avatar == "" {
		user.Avatar = "../public/avatar.jpg"
	}

	for _, u := range users {
		if u.Username == user.Username {
			http.Error(w, "user already exists", http.StatusConflict)
			return
		}
	}

	users = append(users, user)
	saveUsers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "registered"})
}


func loginHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	for _, u := range users {
		if u.Username == user.Username && u.Password == user.Password {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
			return
		}
		u.Status ="online"
	saveUsers()
	}
	

	http.Error(w, "invalid credentials", http.StatusUnauthorized)
}


func handleConnections(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Error connection:", err)
		return
	}
	defer ws.Close()

	var currentUser string

	if currentUser != " " {
		for i := range users {
			if users[i].Username == currentUser {
				users [i].Status = "offline"
			}
		}
		saveUsers()
	}

	for {
		var msg Message
		err := ws.ReadJSON(&msg)
		if err != nil {
			fmt.Println("Error read:", err)
			if currentUser != "" {
				delete(clients, ws)
				updateOnlineUsers()

				leaveMsg := Message {
					User: "System",
					Text: fmt.Sprintf("%s Leave the chat", currentUser),
				}
				broadcast <- leaveMsg
			}
			break
		}

		switch msg.Type {
		case "join":
			currentUser = msg.User
			clients[ws] = currentUser
			updateOnlineUsers()
			for _, m := range messageHistory{
				ws.WriteJSON(m)
			}
			joinMsg := Message{
				User: "System",
				Text: fmt.Sprintf("%s Connected", currentUser),
			}
			broadcast <-  joinMsg

		case "message":
			messageHistory =  append(messageHistory, msg)
			if len(messageHistory) > maxMessages {
				messageHistory = messageHistory[1:]
			}
			broadcast <- msg
		}
	}
}

func updateOnlineUsers() {
	var online []string
	for _, name := range clients {
		online = append(online, name)
	}
	data := Message{
		Type:  "users",
		Users: online,
	}
	for client := range clients {
		err := client.WriteJSON(data)
		if err != nil {
			fmt.Println("Error update users:", err)
			client.Close()
			delete(clients, client)
		}
	}
}

func handleMessages() {
	for {
		msg := <-broadcast
		for client := range clients {
			err := client.WriteJSON(msg)
			if err != nil {
				fmt.Println("Error write:", err)
				client.Close()
				delete(clients, client)
			}
		}
	}
}

func main() {
	loadUsers()
	mux := http.NewServeMux()
	mux.HandleFunc("/register", registerHandler)
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/ws", handleConnections)

	go handleMessages()

	c := cors.New(cors.Options {
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"POST", "GET", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := c.Handler(mux)

	fmt.Println("✅ Server running on http://localhost:8080")
	http.ListenAndServe(":8080", handler)
}
