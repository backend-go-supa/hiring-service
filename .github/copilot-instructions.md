# GitHub Copilot Instructions

## Project Architecture Guidelines

### Client Initialization
- **Keep all client initialization code in the `internal/clients` package**
- Do NOT initialize clients (ScyllaDB, Redis, Kafka, etc.) directly in `main.go`
- Each client should have its own file in `internal/clients/`. Example:
  - `scylladb.go` - ScyllaDB client initialization
  - `redis.go` - Redis client initialization
  - `kafka.go` - Kafka consumer initialization
- `main.go` should only call functions from the `clients` package

### Database Access Pattern
- **Database client should expose functions, NOT repositories**
- Repository pattern should not be used as a separate layer (`internal/repository`)
- The database client in `clients` package provides the functions to interact with the database

### Package Structure
```
internal/
├── clients/       # Client initialization (ScyllaDB, Redis, Kafka)
├── cache/         # Redis caching layer
├── app/           # gRPC handlers and business logic
├── models/        # Data models
├── config/        # Configuration management
└── telemetry/     # OpenTelemetry setup
```

### Configuration
- All configuration values should be defined in `internal/config/config.go`
- Load configuration from environment variables
- Support `.env`, `.env.local`, and `.env.{environment}` files
- Never hardcode timeouts, connection settings, or TTLs

### Code Conventions
- Use Redis for caching with configurable TTL
- Use Kafka for async message processing
- Use gocqlx v3 or above for scylladb driver, and not gocql directly
- Handler methods should call repository methods, not access database directly
- Kafka consumers should call handler methods for business logic (avoid duplication)
