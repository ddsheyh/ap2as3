package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"
)

type NotifyRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	Channel        string `json:"channel"`
	Recipient      string `json:"recipient"`
	Message        string `json:"message"`
}

var (
	seen   = map[string]bool{}
	seenMu sync.Mutex
)

func main() {
	port := os.Getenv("GATEWAY_PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/notify", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Симулируем transient failure 20% времени
		if rand.Float32() < 0.20 {
			logRequest(r, "", "transient_failure")
			http.Error(w, "service temporarily unavailable", http.StatusServiceUnavailable)
			return
		}

		var req NotifyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		seenMu.Lock()
		isDuplicate := seen[req.IdempotencyKey]
		if !isDuplicate {
			seen[req.IdempotencyKey] = true
		}
		seenMu.Unlock()

		respStatus := "accepted"
		if isDuplicate {
			respStatus = "duplicate"
		}

		logRequest(r, req.IdempotencyKey, respStatus)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": respStatus})
	})

	log.Printf("mock-gateway listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func logRequest(r *http.Request, key, status string) {
	entry := map[string]interface{}{
		"time":            time.Now().UTC().Format(time.RFC3339),
		"method":          r.Method,
		"path":            r.URL.Path,
		"idempotency_key": key,
		"status":          status,
	}
	data, _ := json.Marshal(entry)
	log.Println(string(data))
}
