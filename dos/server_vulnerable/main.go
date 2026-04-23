package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func handler(w http.ResponseWriter, r *http.Request) {
	// Add CORS headers for local HTML testing
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// імітація “важкої” обробки (наприклад, запит до БД або складна математика)
	time.Sleep(200 * time.Millisecond)

	fmt.Fprintf(w, "OK")
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Starting vulnerable DoS server on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
