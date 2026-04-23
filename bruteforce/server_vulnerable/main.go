package main

import (
	"fmt"
	"log"
	"net/http"
)

var correctLogin = "admin"
var correctPassword = "1234"

func loginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method == http.MethodPost {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		
		login := r.FormValue("login")
		password := r.FormValue("password")

		// ❌ ВРАЗЛИВІСТЬ: немає обмежень спроб, немає затримки
		if login == correctLogin && password == correctPassword {
			fmt.Fprintf(w, "Welcome! Authentication successful.")
			return
		}

		fmt.Fprintf(w, "Invalid credentials")
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func main() {
	http.HandleFunc("/login", loginHandler)
	fmt.Println("Starting vulnerable Brute Force server on :8081...")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
