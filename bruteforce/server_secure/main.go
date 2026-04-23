package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

var correctLogin = "admin"
var correctPassword = "1234"

// Зберігання кількості спроб для кожної IP-адреси
var attempts = make(map[string]int)
var mutex = &sync.Mutex{}

func getIP(r *http.Request) string {
	ip := r.Header.Get("X-Forwarded-For")
	if ip == "" {
		ip = r.RemoteAddr
	}
	// Відрізаємо порт, якщо є
	return strings.Split(ip, ":")[0]
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method == http.MethodPost {
		ip := getIP(r)

		mutex.Lock()
		attempts[ip]++
		currentAttempts := attempts[ip]
		mutex.Unlock()

		// Захист 1: Блокування після 5 невдалих спроб
		if currentAttempts > 5 {
			http.Error(w, "Blocked: Too many attempts", http.StatusForbidden)
			return
		}

		// Захист 2: Затримка для уповільнення перебору (Rate Limiting)
		time.Sleep(1 * time.Second)

		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}

		login := r.FormValue("login")
		password := r.FormValue("password")

		if login == correctLogin && password == correctPassword {
			// Скидаємо спроби при успішному логіні
			mutex.Lock()
			attempts[ip] = 0
			mutex.Unlock()
			fmt.Fprintf(w, "Welcome! Authentication successful.")
			return
		}

		// Захист 3: Однакові повідомлення про помилку (не вказуємо, що саме неправильне)
		fmt.Fprintf(w, "Invalid credentials")
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func main() {
	http.HandleFunc("/login", loginHandler)
	fmt.Println("Starting secure Brute Force server on :8081...")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
