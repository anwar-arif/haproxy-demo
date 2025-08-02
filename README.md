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

4. **Multiple requests:**
```shell
sh ./backend/multi-requests.sh
```

## Key HAProxy Features Demonstrated

- **Multiple load balancing algorithms** (round-robin, least connections)
- **Health checking** with automatic failover
- **Path-based routing** to different backend pools
- **Real-time monitoring** via stats interface
- **Configurable timeouts** for different endpoints
- **Graceful handling** of backend failures

This demo provides a solid foundation for understanding HAProxy's capabilities and can be extended with additional features like SSL termination, rate limiting, or more complex routing rules.