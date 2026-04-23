package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

// Обмежувач конкурентності (semaphore pattern)
var sem = make(chan struct{}, 10)

func limit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Спроба захопити ресурс
		select {
		case sem <- struct{}{}:
			// Захопили ресурс, виконуємо обробник і звільняємо після завершення
			defer func() { <-sem }()
			next(w, r)
		case <-time.After(1 * time.Second):
			// Не змогли захопити ресурс протягом 1 секунди (черга переповнена)
			w.Header().Set("Access-Control-Allow-Origin", "*")
			http.Error(w, "Server Too Busy", http.StatusServiceUnavailable)
		}
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// імітація “важкої” обробки
	time.Sleep(200 * time.Millisecond)

	fmt.Fprintf(w, "OK")
}

func main() {
	http.HandleFunc("/", limit(handler))

	// Захист від Slowloris та завислих клієнтів (timeouts)
	server := &http.Server{
		Addr:              ":8080",
		ReadTimeout:       3 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      3 * time.Second,
		IdleTimeout:       10 * time.Second,
	}

	fmt.Println("Starting secure DoS server on :8080...")
	log.Fatal(server.ListenAndServe())
}
