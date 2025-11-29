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
- The database client in `clients` package provides the functions to interact with the database.
- Kafka and handlers in `internal/app` should call database client functions directly for DB operations.

### Cache Access Pattern
- **Redis caching logic should be in the `internal/clients/redis.go` file**
- Expose functions per use case with TTL in redis client. Eg: getPostCounters, setPostCounters.
- Handlers in `internal/app` should call Redis client functions for caching.
- Use short redis keys to save space. Eg: use "p:c:1123" instead of post:counter:1123.
- Do not make Redis to interact with any database unless specially mentioned in prompt.

### Kafka Access Pattern
- **Kafka consumer logic should be in the `internal/clients/kafka.go` file**
- Expose functions to start consumers for different topics in kafka client.

### Package Structure
```
internal/
├── clients/       # Client initialization (ScyllaDB, Redis, Kafka)
├── app/           # gRPC handlers and business logic
├── models/        # Data models
├── config/        # Configuration management
├── converter/     # Proto message to model conversion functions
└── telemetry/     # OpenTelemetry setup
```

### Configuration
- All configuration values should be defined in `internal/config/config.go`
- Load configuration from environment variables
- Support `.env`, `.env.local`, and `.env.{environment}` files
- Never hardcode timeouts, connection settings, or TTLs

### Code Conventions
- Use Redis for caching with configurable TTL. Use latest go-redis lib.
- Use Kafka for async message processing, Use latest go-kafka lib.
- Use gocqlx v3 or above for scylladb driver, and not gocql directly
- Handler methods should call repository methods, not access database directly
- Kafka consumers should call handler methods for business logic (avoid duplication)
- Use status based error handling for gRPC methods
- When config is edited, add entries to `.env.development` and `.env.production` files also
- Do not create any new documentation files. Update existing README.md only.
- Use converter package for proto<->model conversions.

### ScyllaDB Best Practices
- **Use gocqlx v3+** with `github.com/scylladb/gocqlx/v3` package
- **Wrap gocql.Session**: Use `gocqlx.WrapSession(session, err)` to create gocqlx session
- **Batch operations**: Use `session.Session.Batch(gocql.LoggedBatch)` (NOT deprecated `NewBatch`)
  - Always set consistency: `batch.Cons = gocql.LocalQuorum` as default for writes
  - Always set consistency: `batch.Cons = gocql.One` for reads
- **Column types matter**: 
  - Regular `bigint` columns: Cannot use `column = column + 1` syntax
  - Must use read-modify-write pattern: SELECT value, calculate, UPDATE with new value
  - Counter columns use different syntax (but does not work with tablets)
- **LWT limitations**: ScyllaDB Cloud with tablets does NOT support Lightweight Transactions
  - Do NOT use `IF NOT EXISTS` or `IF column > 0` in queries
  - Use SELECT-first pattern instead: check existence, then INSERT/UPDATE
- **Consistency levels**: 
  - Writes: `gocql.LocalQuorum` for batches and updates
  - Reads: `gocql.One` for lists, `gocql.LocalQuorum` for relationship checks
- **Query building**: Use named parameters with `[]string{"param1", "param2"}` and `.BindStruct()`
- **Execute methods**: Use `GetRelease()`, `SelectRelease()`, `ExecRelease()` for auto-release
