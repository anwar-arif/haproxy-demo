package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type Response struct {
	ServerID  string    `json:"server_id"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
	RequestID string    `json:"request_id"`
}

type HealthCheck struct {
	Status    string    `json:"status"`
	ServerID  string    `json:"server_id"`
	Uptime    string    `json:"uptime"`
	Timestamp time.Time `json:"timestamp"`
}

var startTime = time.Now()

func main() {
	serverID := os.Getenv("SERVER_ID")
	if serverID == "" {
		serverID = "unknown"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/api/data", handleAPI)
	http.HandleFunc("/slow", handleSlow)

	fmt.Printf("Server %s starting on port %s\n", serverID, port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	serverID := os.Getenv("SERVER_ID")

	response := Response{
		ServerID:  serverID,
		Timestamp: time.Now(),
		Message:   fmt.Sprintf("Hello from backend server %s!", serverID),
		RequestID: fmt.Sprintf("%s-%d", serverID, time.Now().UnixNano()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	serverID := os.Getenv("SERVER_ID")
	uptime := time.Since(startTime).String()

	health := HealthCheck{
		Status:    "healthy",
		ServerID:  serverID,
		Uptime:    uptime,
		Timestamp: time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

func handleAPI(w http.ResponseWriter, r *http.Request) {
	serverID := os.Getenv("SERVER_ID")

	data := map[string]interface{}{
		"server_id": serverID,
		"endpoint":  "/api/data",
		"method":    r.Method,
		"timestamp": time.Now(),
		"data": map[string]interface{}{
			"users":    []string{"alice", "bob", "charlie"},
			"products": []string{"laptop", "phone", "tablet"},
			"orders":   42,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func handleSlow(w http.ResponseWriter, r *http.Request) {
	// Simulate a slow endpoint
	time.Sleep(2 * time.Second)

	serverID := os.Getenv("SERVER_ID")
	response := Response{
		ServerID:  serverID,
		Timestamp: time.Now(),
		Message:   fmt.Sprintf("Slow response from server %s after 2s delay", serverID),
		RequestID: fmt.Sprintf("slow-%s-%d", serverID, time.Now().UnixNano()),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
