package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/gorilla/mux"
)

type User struct {
	id      int
	balance float64
	Name    string `json:"name"`
	Email   string `json:"email"`
}

var mu sync.Mutex
var nextUserID = 1
var users = []User{}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/users", createUsers).Methods("POST")
	r.HandleFunc("/users", getUsers).Methods("GET")
	r.HandleFunc("/users/{id}/balance", getBalance).Methods("GET")
	// r.HandleFunc("/users/{id}/deposit", deposit).Methods("POST")
	// r.HandleFunc("/users/{id}/withdraw", withdraw).Methods("POST")

	http.ListenAndServe(":8080", r)
}

func createUsers(w http.ResponseWriter, r *http.Request) {
	// Create a new user with an initial balance of 0
	var user User

	mu.Lock()
	user.id = nextUserID
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		// mu.Unlock()
		// return 
	}
	nextUserID++
	mu.Unlock()

	user.balance = 0.0
	users = append(users, user)

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("User Created"))
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	// Return the list of users as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
}

func getBalance(w http.ResponseWriter, r *http.Request) {
	// Return the balance of a specific user
	vars := mux.Vars(r)
	id := vars["id"]
	fmt.Print(id)
}
