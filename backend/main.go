package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func main(){
	var err error

	// open db connection
	db, err = sql.Open("sqlite", "./data/todos.db")
	if err != nil {
		log.Fatal(err)
		return
	}
	defer db.Close()

	// create table if doesn't exist
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL
		);`)
		if err != nil {
			log.Fatal(err)
		}

	http.HandleFunc("/todos", handleTodos)

	fmt.Println("Backend listening to port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleTodos(w http.ResponseWriter, r *http.Request) {
	// Enable CORS for our frontend
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")

	// Tell the browser that HTMX's custom headers are allowed!
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, hx-request, hx-target, hx-trigger, hx-current-url")

	// Handle the browser's preflight OPTIONS request
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Handle POST request
	if r.Method == "POST" {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		title := r.FormValue("title")
		if title != "" {
			_, err = db.Exec("INSERT INTO todos (title) VALUES (?)", title)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
	}

	// Fetch all tasks from SQLite
	rows, err := db.Query("SELECT title FROM todos")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Return lists as HTML snippets
	var html string
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		html += fmt.Sprintf(`<li class="bg-gray-50 border border-gray-200 px-4 py-3 rounded-md text-gray-800">%s</li>`, title)
	}

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}
