package main

import (
	"encoding/json"
	"net/http"
)

var tasks []Task

type Message struct {
	Text string `json:"text"`
}
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

func hello(w http.ResponseWriter, r *http.Request) {
	response := Message{
		Text: "Servidor funcionando",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
func createTask(w http.ResponseWriter, r *http.Request) {
	var task Task

	if r.Method != "POST" {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	json.NewDecoder(r.Body).Decode(&task)

	tasks = append(tasks, task)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}
func main() {
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/tasks", createTask)

	http.ListenAndServe(":8080", nil)
}
