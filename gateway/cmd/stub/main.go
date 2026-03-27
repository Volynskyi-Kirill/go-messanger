package main

import (
	"io"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)

		log.Printf("[STUB] %s %s | X-User-ID: %s | body: %s",
			r.Method, r.URL.Path,
			r.Header.Get("X-User-ID"),
			string(body))

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte(`{"id": 1, "content": "stub response"}`))
	})
	log.Fatal(http.ListenAndServe(":8081", nil))
}
