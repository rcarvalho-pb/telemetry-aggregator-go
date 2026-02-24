# Telemetry Aggregator
## High-Performance Hybrid Ingestion Engine (Go + Zig)

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Zig](https://img.shields.io/badge/Zig-F7A41D?style=for-the-badge&logo=zig&logoColor=white)
![Architecture](https://img.shields.io/badge/Hybrid-CGO--Engine-blue?style=for-the-badge)
![Performance](https://img.shields.io/badge/Performance-Zero--Copy-green?style=for-the-badge)
![Observability](https://img.shields.io/badge/Observability-Prometheus%20%26%20Grafana-orange?style=for-the-badge)

This project is a **High-Performance Telemetry Ingestion Engine** featuring a hybrid architecture: **Go** handles the HTTP server and concurrency orchestration, while a core written in **Zig** performs heavy statistical calculations (P95/P99 Percentiles) via CGO, focusing on extreme memory and CPU efficiency.

The system was designed to solve common latency and Garbage Collector (GC) pressure issues in applications processing massive real-time metric streams.

---

## 🏗️ Architecture Overview

The system operates on a data pipeline optimized to eliminate contention:

1.  **Ingestion**: Multiple HTTP workers receive incoming JSON metrics.
2.  **Buffering**: Events are sent to a *Buffered Channel* (Fan-in pattern), decoupling reception from processing.
3.  **Batching**: A Manager drains the channel and groups data into batches (e.g., 10k events).
4.  **Zig Engine**: The batch is sent via CGO to the native Zig library, which sorts the data and calculates percentiles using high-performance algorithms.
5.  **Exporting**: Results are exposed via Prometheus and visualized in Grafana.



---

## 🚀 Performance Strategies

### 1. Hybrid Engine (Go + Zig)
While Go excels at I/O and networking, calculating percentiles requires array sorting, which can trigger excessive allocations and GC pressure in Go. **Zig** acts as an accelerator, performing heavy lifting in native memory with predictable costs and zero unwanted allocations.

### 2. Lock-Free Ingestion
We utilize **Native Go Channels** instead of global Mutexes for ingestion. This allows thousands of simultaneous connections to deliver data without blocking each other, effectively managing backpressure.

### 3. Zero-Copy Border
Through CGO, we pass only the memory pointer of the data slice to Zig. Zig interprets this memory space directly, eliminating the need to copy or serialize data across the language boundary.



---

## 🛠️ Installation & Build

### Prerequisites
- **Go** 1.21+
- **Zig** 0.15.2
- **Docker** & **Docker Compose**

### Automate Build (macOS & Linux)
The project includes a smart `Makefile` that detects the OS and automatically adjusts native dynamic linking flags (RPATH and Headerpad):

```bash
# Compiles the native library (.dylib/.so) and the Go binary
make all

# Starts the Observability stack (Prometheus/Grafana)
docker-compose up -d

# Runs the aggregator
./aggregator
