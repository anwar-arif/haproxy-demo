# HAProxy Load Balancer Demo

This demo project demonstrates HAProxy load balancing with multiple Go backend servers.

## Project Structure
```
haproxy-demo/
├── docker-compose.yml
├── haproxy.cfg
├── backend/
│   ├── main.go
│   ├── go.mod
│   └── Dockerfile
└── README.md
```

## Backend Go Server

### backend/go.mod
```go
module backend

go 1.21
```

### backend/main.go
```go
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
```

### backend/Dockerfile
```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY main.go ./
RUN go build -o backend main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/backend .

EXPOSE 8080
CMD ["./backend"]
```

## HAProxy Configuration

### haproxy.cfg
```
global
    daemon
    log stdout local0
    maxconn 4096

defaults
    mode http
    log global
    option httplog
    option dontlognull
    timeout connect 5000ms
    timeout client 50000ms
    timeout server 50000ms
    retries 3

frontend http_frontend
    bind *:80
    # Route API requests to API backend
    acl is_api path_beg /api
    use_backend api_servers if is_api
    
    # Route health checks to health backend
    acl is_health path_beg /health
    use_backend health_servers if is_health
    
    # Route slow requests to specific backend
    acl is_slow path_beg /slow
    use_backend slow_servers if is_slow
    
    # Default backend for all other requests
    default_backend web_servers

# Main web backend with round-robin
backend web_servers
    balance roundrobin
    option httpchk GET /health
    server web1 backend1:8080 check
    server web2 backend2:8080 check
    server web3 backend3:8080 check

# API backend with least connections
backend api_servers
    balance leastconn
    option httpchk GET /health
    server api1 backend1:8080 check
    server api2 backend2:8080 check
    server api3 backend3:8080 check

# Health check backend
backend health_servers
    balance roundrobin
    server health1 backend1:8080 check
    server health2 backend2:8080 check
    server health3 backend3:8080 check

# Slow endpoint backend with longer timeouts
backend slow_servers
    balance roundrobin
    timeout server 10000ms
    option httpchk GET /health
    server slow1 backend1:8080 check
    server slow2 backend2:8080 check
    server slow3 backend3:8080 check

# HAProxy Stats Page
listen stats
    bind *:8404
    stats enable
    stats uri /stats
    stats refresh 10s
    stats admin if TRUE

```

## Docker Compose

### docker-compose.yml
```yaml
version: '3.8'

services:
  # HAProxy Load Balancer
  haproxy:
    image: haproxy:2.8-alpine
    container_name: haproxy
    ports:
      - "80:80"      # Main application port
      - "8404:8404"  # HAProxy stats page
    volumes:
      - ./haproxy.cfg:/usr/local/etc/haproxy/haproxy.cfg:ro
    depends_on:
      - backend1
      - backend2
      - backend3
    networks:
      - demo-network

  # Backend Server 1
  backend1:
    build: ./backend
    container_name: backend1
    environment:
      - SERVER_ID=server-1
      - PORT=8080
    networks:
      - demo-network

  # Backend Server 2
  backend2:
    build: ./backend
    container_name: backend2
    environment:
      - SERVER_ID=server-2
      - PORT=8080
    networks:
      - demo-network

  # Backend Server 3
  backend3:
    build: ./backend
    container_name: backend3
    environment:
      - SERVER_ID=server-3
      - PORT=8080
    networks:
      - demo-network

networks:
  demo-network:
    driver: bridge
```

## Setup Instructions

1. **Create the project structure:**
```bash
mkdir haproxy-demo
cd haproxy-demo
mkdir backend
```

2. **Create all the files** as shown above in their respective directories.

3. **Build and run the demo:**
```bash
docker-compose up --build
```

4. **Test the load balancer:**

```bash
# Test basic load balancing (should rotate between servers)
curl http://localhost/

# Test API endpoint
curl http://localhost/api/data

# Test health checks
curl http://localhost/health

# Test slow endpoint
curl http://localhost/slow

# Multiple requests to see load balancing in action
for i in {1..10}; do curl -s http://localhost/ | jq .server_id; done
```

5. **View HAProxy Stats:**
   Open http://localhost:8404/stats in your browser to see real-time statistics.

## What This Demo Shows

**Load Balancing Algorithms:**
- Round-robin for web requests
- Least connections for API requests
- Different backends for different URL paths

**Health Checking:**
- HAProxy automatically removes unhealthy servers
- Built-in health monitoring via `/health` endpoint

**Advanced Routing:**
- Path-based routing (API vs web vs health requests)
- Different timeout configurations for slow endpoints

**Monitoring:**
- Real-time statistics dashboard
- Request logging and metrics

**High Availability:**
- Automatic failover if a backend goes down
- Graceful handling of server failures

## Testing Scenarios

1. **Load Distribution:**
```bash
# Run this to see requests distributed across servers
for i in {1..20}; do 
    curl -s http://localhost/ | jq -r '.server_id'
done
```

2. **Simulate Server Failure:**
```bash
# Stop one backend server
docker stop backend2

# Continue making requests - HAProxy will route around the failed server
curl http://localhost/
```

3. **Performance Testing:**
```bash
# Use curl or ab for basic load testing
ab -n 1000 -c 10 http://localhost/
```

## Key HAProxy Features Demonstrated

- **Multiple load balancing algorithms** (round-robin, least connections)
- **Health checking** with automatic failover
- **Path-based routing** to different backend pools
- **Real-time monitoring** via stats interface
- **Configurable timeouts** for different endpoints
- **Graceful handling** of backend failures

This demo provides a solid foundation for understanding HAProxy's capabilities and can be extended with additional features like SSL termination, rate limiting, or more complex routing rules.