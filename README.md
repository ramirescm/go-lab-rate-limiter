# Go Lab: Rate Limiter 🚀

A high-performance, distributed Rate Limiter developed in Go. This project implements a middleware that limits requests based on **IP Address** or **Access Token (API Key)**, featuring an agnostic storage strategy that supports both **Redis** and **In-Memory** fallback.

## 📌 Features

- **Dual Strategy:** Limit by Client IP or Access Token (`API_KEY` header).
- **Token Priority:** Access tokens override IP limits, allowing for custom tiers.
- **Agnostic Storage:** Supports Redis for distributed systems and an In-Memory map for standalone or fallback use.
- **Graceful Blocking:** Automatically blocks offenders for a configurable duration (status code 429).
- **Configurable:** All limits and durations are managed via `.env`.

---

## 🛠️ Technology Stack

- **Go (Golang)**: Core language.
- **Redis**: Distributed persistence and atomic counters.
- **Docker & Docker Compose**: Containerization and orchestration.
- **Go-Redis**: Redis client for Go.
- **Godotenv**: Environment variable management.

---

## ⚙️ Configuration (.env)

Customize the behavior of the rate limiter by editing the `.env` file:

```env
# Server Config
PORT=8080

# Redis Config
REDIS_HOST=redis-server
REDIS_PORT=6379
REDIS_PASSWORD=

# IP Limits
IP_LIMIT=5
IP_BLOCK_DURATION=300s

# Token Limits
TOKEN_LIMIT=10
TOKEN_BLOCK_DURATION=600s

```

---

## 🚀 How to Run

### Prerequisites

- Docker and Docker Compose installed.

### 1. Build and Start

Run the following command to build the API and start the Redis server:

```bash
docker-compose up --build

```

The server will be available at `http://localhost:8080`.

### 2. Testing the Rate Limit

**Test IP Limit (Default: 5 req/s):**
Run this loop in your terminal to see the 429 error:

```bash
for i in {1..7}; do curl -i http://localhost:8080/hello; done

```

**Test Token Limit (Default: 10 req/s):**

```bash
for i in {1..12}; do curl -i -H "API_KEY: my-secret-token" http://localhost:8080/hello; done

```

---

## 🏗️ Project Structure

- `config/`: Loads and parses `.env` variables into Go structs.
- `limiter/`:
- `storage.go`: Interface defining the storage strategy.
- `redis_storage.go`: Implementation of Redis persistence.
- `in_memory.go`: Safe in-memory map for local testing/fallback.
- `limiter.go`: Core logic that decides whether to allow or block.

- `middleware/`: HTTP interceptor that identifies the client and applies the rules.

---

## 📊 Logic Flow

1. **Identity**: The middleware checks for an `API_KEY` header. If missing, it uses the remote IP.
2. **Check**: It queries the storage to see if the key is currently blocked.
3. **Validate**: If not blocked, it increments the counter. If the counter > limit, it triggers a `Block` and returns `429`.
4. **Execution**: If within limits, the request proceeds to the `Hello World` handler.

---

## 🧪 Running Tests

To run the automated internal tests:

```bash
go test ./limiter/...

```
