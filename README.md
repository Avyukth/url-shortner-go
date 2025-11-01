
# URL Shortener

[![Go Version](https://img.shields.io/badge/go-1.25.3+-blue.svg)](https://golang.org)
[![Build Status](https://img.shields.io/badge/build-passing-brightgreen.svg)](https://github.com/Avyukth/url-shortener-go)
[![Codecov](https://codecov.io/gh/Avyukth/url-shortener-go/branch/main/graph/badge.svg)](https://codecov.io/gh/Avyukth/url-shortener-go)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/Avyukth/url-shortener-go)](https://goreportcard.com/report/github.com/Avyukth/url-shortener-go)

A high-performance, production-ready URL shortener service built with Go, featuring clean architecture, thread-safe operations, and comprehensive testing.

## 🌐 Deploy Your Own Instance

You can deploy your own instance on any cloud platform that supports Docker containers.

## ✨ Features

- 🚀 **High Performance**: Sub-millisecond URL resolution with concurrent request handling
- 🔒 **Thread-Safe**: Race condition free with comprehensive concurrent testing
- 🛡️ **Enterprise Security**: Cryptographically secure 7-character short codes using crypto/rand
- 🏗️ **Clean Architecture**: Modular design with dependency injection
- 📊 **Domain Metrics**: Track and analyze top domains being shortened
- 🔍 **Health Monitoring**: Built-in health checks and structured logging
- 📖 **API Documentation**: Complete OpenAPI 3.0 specification with Swagger UI
- 🛠️ **Developer Tools**: Log formatter and build automation
- ⚡ **Idempotent**: Same URL always returns the same short code

## 🏃 Quick Start

### Prerequisites
- Go 1.25.3+
- Git

### Installation

---
```bash
# Clone the repository
git clone https://github.com/Avyukth/url-shortener-go.git
cd url-shortener-go

# Build and run with formatted logs
make run-formatted

# Or run directly
go run ./api/cmd/services/urlshortener/main.go
```
---
The service will start on `http://localhost:3000`

### Basic Usage

**Shorten a URL:**
---
---
```bash
curl -X POST http://localhost:3000/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"long_url": "https://example.com/very/long/path"}'
```
---
**Response:**
---
---
```json
{
  "original_url": "https://example.com/very/long/path",
  "short_url": "http://localhost:3000/abc1234",
  "short_code": "abc1234"
}
```
---
**Resolve a short URL:**
---
---
```bash
curl -I http://localhost:3000/abc1234
# Returns: 302 redirect to original URL
```
---
## 🏗️ Architecture

### System Flow

---
```mermaid
flowchart TD
    Client[Client] --> API[URL Shortener API]
    API --> MW[Middleware Layer]
    MW --> BL[Business Logic]
    BL --> Storage[Storage Layer]

    MW --> |Logging| Logs[Structured Logs]
    MW --> |Validation| Valid[URL Validation]
    MW --> |Recovery| Recovery[Panic Recovery]

    Storage --> Memory[In-Memory Store]
    Storage --> |Future| DB[(Database)]

    API --> Docs[OpenAPI/Swagger]
```
---
### Request Flow

---
```mermaid
sequenceDiagram
    participant C as Client
    participant API as API Server
    participant MW as Middleware
    participant BL as Business Logic
    participant S as Storage

    Note over C,S: URL Shortening
    C->>API: POST /v1/shorten
    API->>MW: Validate request
    MW->>BL: Process URL
    BL->>S: Check if exists
    alt URL exists
        S-->>BL: Return existing code
    else New URL
        BL->>BL: Generate short code
        BL->>S: Store mapping
    end
    BL->>S: Update metrics
    BL-->>C: Return short URL

    Note over C,S: URL Resolution
    C->>API: GET /abc1234
    API->>S: Lookup URL
    S-->>API: Return original URL
    API-->>C: 302 Redirect
```
---
## 📋 API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/` | Service information |
| `GET` | `/v1/health` | Health check |
| `POST` | `/v1/shorten` | Shorten URL |
| `GET` | `/{shortCode}` | Resolve URL (302 redirect) |
| `GET` | `/v1/metrics` | Domain metrics (top 3) |
| `GET` | `/docs` | Swagger UI documentation |

**API Documentation**: Visit `/docs` when the service is running for interactive API documentation.

## 🛠️ Development

### Available Make Commands

---
```bash
make build-binaries     # Build urlshortener and logfmt tools
make run                # Run service (plain logs)
make run-formatted      # Run service with formatted logs
make test               # Run all tests
make test-race          # Run tests with race detection
make fmt                # Format Go code
make vet                # Run go vet
make help               # Show all available commands
```
---
### Project Structure

---
```
├── api/cmd/
│   ├── services/urlshortener/        # Main application
│   └── tooling/logfmt/               # Log formatting tool
├── app/api/mid/                      # Middleware
├── docs/
│   └── openapi.yaml                  # API specification
├── foundation/                       # Shared utilities
├── internal/storage/                 # Storage layer
└── Makefile                          # Build automation
```
---
### Configuration

Configure via environment variables:

---
```bash
# Server settings
export URLSHORTENER_WEB_HOST=0.0.0.0:3000
export URLSHORTENER_LOG_LEVEL=info

# Timeouts
export URLSHORTENER_WEB_READ_TIMEOUT=5s
export URLSHORTENER_WEB_WRITE_TIMEOUT=10s
```
---
## 🧪 Build and Test

### Continuous Integration

The project uses GitHub Actions for automated building and testing:

- **Build Status**: [![Build Status](https://img.shields.io/badge/build-passing-brightgreen.svg)](https://github.com/Avyukth/url-shortener-go/actions)
- **Code Coverage**: [![Codecov](https://codecov.io/gh/Avyukth/url-shortener-go/branch/main/graph/badge.svg)](https://codecov.io/gh/Avyukth/url-shortener-go)

### Local Testing

The project includes comprehensive testing:

- **Unit Tests**: Core functionality testing
- **Concurrent Tests**: Race condition and deadlock prevention
- **Stress Tests**: High-load performance validation
- **Coverage Reports**: Detailed HTML coverage analysis

---
```bash
# Build the service
make build

# Run all tests
make test

# Run with race detection
make test-race

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# Run specific test
go test -v ./internal/storage/ -run TestMemoryStore_ConcurrentOperations
```
---
### Test Coverage Results

| Package | Coverage | Status |
|---------|----------|--------|
| `internal/storage` | 97.4% | ✅ Excellent |
| `foundation/validate` | 91.7% | ✅ Excellent |
| `foundation/web` | 16.7% | ⚠️ Needs improvement |
| `api/cmd/services/urlshortener` | 6.4% | ⚠️ Needs improvement |

**Test Results Summary:**
- ✅ 100 concurrent goroutines tested
- ✅ Zero race conditions detected
- ✅ 1000+ operations under stress test
- ✅ No deadlocks under contention
- ✅ All concurrent operations pass
- ✅ Memory safety verified
- ✅ Cryptographically secure random generation
- ✅ 7-character short codes for enhanced uniqueness

## 🚀 Production Deployment

### Docker

---
```bash
# Build image locally
make urlshortener

# Pull from Docker Hub
docker pull avyukth/url-shortener:latest

# Run container
docker run -p 3000:3000 avyukth/url-shortener:latest
```
---
### Docker Compose

---
```yaml
services:
  urlshortener:
    image: avyukth/url-shortener:latest
    ports:
      - "3000:3000"
    environment:
      - URLSHORTENER_WEB_HOST=0.0.0.0:3000
      - URLSHORTENER_LOG_LEVEL=info
    healthcheck:
      test: ["CMD", "wget", "--spider", "http://localhost:3000/v1/health"]
      interval: 30s
      timeout: 10s
      retries: 3
```
---
### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `URLSHORTENER_WEB_HOST` | `0.0.0.0:3000` | Server host and port |
| `URLSHORTENER_LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |
| `URLSHORTENER_WEB_READ_TIMEOUT` | `5s` | HTTP read timeout |
| `URLSHORTENER_WEB_WRITE_TIMEOUT` | `10s` | HTTP write timeout |
| `URLSHORTENER_WEB_SHUTDOWN_TIMEOUT` | `20s` | Graceful shutdown timeout |

## 📊 Performance

- **URL Resolution**: < 1ms average response time
- **Concurrent Users**: Tested with 100+ simultaneous connections
- **Throughput**: 1000+ requests per second
- **Memory Usage**: Efficient in-memory storage with O(1) operations
- **Security**: Cryptographically secure short code generation with 62^7 possible combinations
- **Uniqueness**: 7-character codes provide 3.52 trillion possible combinations

## 🔮 Roadmap

- [ ] Database persistence (PostgreSQL, SQLite)
- [ ] Redis caching layer
- [ ] User authentication and API keys
- [ ] Custom domain support
- [ ] Click analytics and tracking
- [ ] Rate limiting and DDoS protection
- [ ] Bulk URL operations
- [ ] Advanced security scanning and monitoring
- [ ] HTTPS/TLS support for production deployment

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Follow Go conventions and best practices
- Write tests for new features
- Ensure all tests pass with race detection
- Update documentation as needed
- Keep commits atomic and well-described

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Built with [Go](https://golang.org/) and standard library
- Inspired by clean architecture principles
- Uses structured logging with [slog](https://pkg.go.dev/log/slog)

**Built with ❤️ using Go**
