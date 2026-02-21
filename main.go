package main

import (
	"encoding/json"
	// "fmt"
	"log"
	"net/http"
	"time"
)

type Response struct {
	Status string `json:"status"`
	Message string `json:"message"`
	Code int `json:"code"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		response := Response{
			Status: "ok",
			Message: "everything is fine",
			Code: 200,
		}

		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		// err := json.NewEncoder(w).Encode(response)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			log.Printf("Error encoding response: %v", err)
		}

	})

	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		response := Response{
			Status: "ok",
			Message: "everything is fine",
			Code: 200,
		}

		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(response); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			log.Printf("Error encoding response: %v", err)
		}

	})

	addr := ":8080"
	log.Printf("Starting server on %s at time: %s", addr, time.Now().Format(time.RFC3339Nano))

	err := http.ListenAndServe(addr, mux)
	if err != nil {
		log.Fatal(err)
	}
}


