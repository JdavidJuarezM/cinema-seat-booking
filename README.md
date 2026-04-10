<div align="center">

# 🎬 Cinema Seat Booking API

**A high-performance, concurrent seat reservation system built with Go**

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](#)
[![Redis](https://img.shields.io/badge/Redis-DC382D?style=for-the-badge&logo=redis&logoColor=white)](#)
[![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)](#)

*A specialized backend service designed to handle real-time cinema seat reservations, ensuring data consistency and high performance through Go's concurrency primitives and Redis persistence.*

</div>

<br />

## 📑 Table of Contents
- [✨ Key Features](#-key-features)
- [🏗️ Architecture & Structure](#️-architecture--structure)
- [🚀 Getting Started](#-getting-started)
  - [Prerequisites](#prerequisites)
  - [Option 1: Run with Docker (Recommended)](#option-1-run-with-docker-recommended)
  - [Option 2: Manual Setup](#option-2-manual-setup)
- [🛠️ Tech Stack](#️-tech-stack)

---

## ✨ Key Features

* **✔️ Concurrent Booking Logic:** Robust handling of simultaneous reservation attempts to prevent double-booking using Go's `sync` primitives and thread-safe stores.
* **✔️ Multi-Store Support:** Flexible architecture that supports both in-memory concurrent storage and persistent Redis integration.
* **✔️ Hexagonal-Inspired Design:** Clean separation between business logic (`internal/booking`), adapters (`adapters/redis`), and transport layers (HTTP handlers).
* **✔️ RESTful Endpoints:** Clean API interface for seat availability checking and reservation processing.
* **✔️ Containerized Environment:** Ready for deployment with Docker and Docker Compose, including pre-configured networking between the API and Redis.

---

## 🏗️ Architecture & Structure

The project follows a modular internal structure to ensure the core booking logic remains independent of external dependencies:

```text
cinema-seat-booking/
├── cmd/
│   └── main.go                # Application entry point and dependency injection
├── internal/
│   ├── adapters/
│   │   └── redis/             # External Redis client configuration
│   ├── booking/
│   │   ├── domain.go          # Core entities and interface definitions
│   │   ├── service.go         # Business logic implementation
│   │   ├── handler.go         # HTTP/REST delivery layer
│   │   ├── redis_store.go     # Redis persistence adapter
│   │   └── concurrent_store.go # Thread-safe in-memory storage
│   └── utils/                 # Shared helper functions
├── static/                    # Basic frontend for API interaction testing
├── docker-compose.yaml        # Local infrastructure orchestration
└── go.mod                     # Go dependency management
```

---

## 🚀 Getting Started

### Prerequisites

Ensure you have the following installed on your machine:
* **Go:** Version 1.21 or higher (if running manually)
* **Docker & Docker Compose:** *(Recommended for easiest setup)*

---

### Option 1: Run with Docker (Recommended)

This project includes a `docker-compose.yaml` that sets up both the API and a Redis instance automatically.

1. Clone the repository and navigate to the folder:
   ```bash
   git clone <your-repository-url>
   cd cinema-seat-booking
   ```
2. Build and start the services:
   ```bash
   docker-compose up --build
   ```
*The API will be available at `http://localhost:8080`.*

---

### Option 2: Manual Setup

1. **Start a local Redis instance** (default port `6379`).
2. Install dependencies:
   ```bash
   go mod download
   ```
3. Run the application:
   ```bash
   go run cmd/main.go
   ```

---

## 🛠️ Tech Stack

**Backend:**
* [Go (Golang)](https://go.dev/) - Core language and runtime
* [Redis](https://redis.io/) - Fast, atomic key-value store for session/seat state
* [Standard Library](https://pkg.go.dev/std) - High-performance HTTP server and concurrency

**Infrastructure:**
* Docker & Docker Compose

<br />

<div align="center">
  <i>Developed with ☕ to master concurrency and high-performance APIs in Go.</i>
</div>
