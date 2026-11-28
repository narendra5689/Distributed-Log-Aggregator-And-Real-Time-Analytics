# Distributed Log Aggregator & Real-Time Analytics Engine

A Go-based distributed log aggregation system that simulates multiple independent services generating application logs and sending them to a centralized HTTP ingestion server.

## 🚀 Project Overview

Modern applications consist of multiple services that generate logs independently. Managing logs across these services can become difficult.

This project aims to build a centralized log aggregation system where multiple services send their logs to a single ingestion server for centralized processing and analysis.

The project is being developed incrementally, starting with log generation and HTTP-based ingestion.

## 🏗️ Current Architecture

```text
  Auth Service ───────┐
                      │
  Payment Service ────┼──── HTTP POST
                      │          │
  Order Service ──────┘          ▼
                         Go Ingestion Server
                                  |
                                  ▼
                            SQL Database
                                  |
                                  ▼
                            Go Get Server
                                  │
                                  ▼
                           Received JSON Logs
```

## ✨ Implemented Features

- Multiple simulated services: Auth, Payment, and Order.
- Random log-level generation.
- Timestamped log events.
- JSON serialization using Go's `encoding/json` package.
- HTTP POST requests using Go's `net/http` package.
- Centralized log ingestion through a Go HTTP server.
- Configurable delays between generated log events.

## 🛠️ Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend development |
| net/http | HTTP communication |
| encoding/json | JSON serialization |
| math/rand | Random log generation |
| time | Timestamps and delays |
| Git & GitHub | Version control |

## 📦 Log Event Structure

Each service generates log events using a common structure:

```go
type LogEvent struct {
    Application string    `json:"application"`
    Level       string    `json:"level"`
    Message     string    `json:"message"`
    TimeStamp   time.Time `json:"timestamp"`
}
```

Example JSON:

```json
{
  "application": "Auth Service",
  "level": "Error",
  "message": "Invalid Credentials",
  "timestamp": "2026-11-26T10:30:00Z"
}
```

## 🔌 API Endpoint

The ingestion server exposes the following endpoint:

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/api/v1/ingest` | Receive application logs |

Local development URL:

```text
http://localhost:8080/api/v1/ingest
```

The server currently receives incoming JSON log events and prints them to the terminal.

## ▶️ Running the Project

1. Clone the repository:

```bash
git clone <YOUR_REPOSITORY_URL>
```

2. Navigate to the project directory:

```bash
cd distributed-log-aggregator
```

3. Start the ingestion server.

4. Start the Auth, Payment, and Order services in separate terminals.

Each service will generate log events and send them to the centralized ingestion endpoint.

*Note: Update the run commands according to the final project directory structure.*

## 🗺️ Development Roadmap

- [x] Create log event structure.
- [x] Generate random log levels.
- [x] Serialize log events into JSON.
- [x] Implement HTTP POST log transmission.
- [x] Build centralized Go HTTP ingestion server.
- [x] Simulate multiple log-generating services.
- [ ] Decode incoming JSON at the ingestion server.
- [ ] Implement log validation.
- [ ] Integrate MySQL for persistent storage.
- [ ] create GET endpoints server
- [ ] Build real-time analytics.
- [ ] Develop a React-based monitoring dashboard.
- [ ] Containerize services using Docker.
- [ ] Implement CI/CD.

## 🎯 Project Goal

Build a scalable distributed log aggregation and real-time analytics platform while exploring Go, distributed systems, concurrent programming, message queues, database integration, and system design.

---

**Status:** Active Development 🚧
