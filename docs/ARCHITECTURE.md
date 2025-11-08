# Architecture and Design Decisions

This document explains the architectural choices and design decisions made in this Go template.

## Project Structure

### Why `cmd/app/`?
- Follows Go project layout standards
- Allows for multiple binaries in the future (e.g., `cmd/worker/`, `cmd/migrate/`)
- Keeps main package small and focused

### Why `internal/` instead of `pkg/`?
- `internal/` packages cannot be imported by external projects
- Prevents premature API commitment
- Use `pkg/` only for code explicitly meant to be imported by others

### Directory Layout
```
internal/
├── config/      # Configuration management (env vars, defaults)
├── database/    # Database connection, migrations
├── handlers/    # HTTP request handlers
├── logger/      # Logging setup
├── server/      # HTTP server setup, middleware
└── testutil/    # Testing utilities
```

This follows the principle of **grouping by feature/concern** rather than by type.

## Key Design Choices

### 1. Configuration Management

**Decision**: Environment-based configuration with sensible defaults

**Why**:
- 12-factor app compliance
- Easy to configure in different environments (dev, staging, prod)
- No need to rebuild for config changes
- Defaults make local development frictionless

**Implementation**: `internal/config/config.go`

### 2. Database Layer

**Decision**: Embedded migrations with Goose

**Why**:
- Migrations bundled with binary (no external files needed)
- Version control for schema changes
- Easy rollback capabilities
- No manual SQL script management

**Trade-offs**:
- Binary size slightly larger
- Cannot edit migrations after embedding

### 3. HTTP Router

**Decision**: Chi router

**Why**:
- Lightweight and idiomatic
- Compatible with standard library
- Good middleware ecosystem
- Route grouping and sub-routing
- Better than standard library mux for REST APIs

**Alternatives considered**:
- Standard library: Too basic for real apps
- Gin: More opinionated, not standard library compatible
- Gorilla Mux: Heavier, less actively maintained

### 4. Logging

**Decision**: Standard library `log/slog`

**Why**:
- No external dependencies
- Structured logging built-in
- JSON and text formats
- Configurable log levels
- Official Go standard (Go 1.21+)

**Note**: Previously popular loggers like Zap and Zerolog are still valid choices for specific performance needs.

### 5. Graceful Shutdown

**Decision**: Implement graceful shutdown with context timeout

**Why**:
- Prevents data loss during deployment
- Allows in-flight requests to complete
- Clean resource cleanup
- Production-ready behavior

### 6. Middleware Stack

**Chosen middleware**:
1. RequestID - Request tracking
2. RealIP - Correct client IP behind proxies
3. Logger - Request/response logging
4. Recoverer - Panic recovery
5. Timeout - Request timeout
6. CORS - Cross-origin requests

**Order matters**: Most specific to least specific, with recovery near the top.

### 7. Testing Strategy

**Decision**: Table-driven tests with mocks

**Why**:
- Standard Go testing practices
- sqlmock for database mocking
- No test framework dependencies
- Easy to run and maintain

### 8. Error Handling

**Decision**: Wrap errors with context using `fmt.Errorf` with `%w`

**Why**:
- Standard library approach
- Preserves error chain
- Easy debugging
- No external dependencies

### 9. API Response Format

**Decision**: Consistent JSON response structure

```go
{
  "data": {...},
  "message": "...",
  "error": "..."
}
```

**Why**:
- Predictable client-side handling
- Clear success/error distinction
- Room for metadata

### 10. Docker Strategy

**Decision**: Multi-stage builds

**Why**:
- Smaller final image (Alpine-based)
- Faster deployments
- Build tools not in production image
- Security benefits

## Dependency Choices

### Direct Dependencies
- `chi` - HTTP router
- `cors` - CORS middleware
- `godotenv` - .env file loading
- `lib/pq` - PostgreSQL driver
- `goose/v3` - Database migrations

### Test Dependencies
- `go-sqlmock` - Database mocking

**Principle**: Minimize dependencies, prefer standard library when possible.

## Security Considerations

1. **SQL Injection**: Parameterized queries throughout
2. **CORS**: Configurable, restrictive defaults
3. **Panic Recovery**: Middleware prevents crashes
4. **Input Validation**: Handler-level validation
5. **Secrets**: Environment variables, never committed

## Performance Considerations

1. **Connection Pooling**: Configured for optimal database performance
2. **Timeouts**: Request, read, write, idle timeouts all configured
3. **Graceful Shutdown**: Configurable timeout
4. **Logging**: Minimal overhead with structured logging

## Scalability

### Horizontal Scaling
- Stateless design
- Database connection pooling
- No in-memory session storage

### Vertical Scaling
- Configurable connection pool sizes
- Timeout configurations
- Resource cleanup

## Development Experience

**Hot Reload**: Air for development
**Make Commands**: Common operations in Makefile
**Docker Compose**: Full local stack
**Examples**: Working CRUD endpoints
**Documentation**: Comprehensive README and guides

## Production Readiness

✅ Health checks (liveness and readiness)
✅ Graceful shutdown
✅ Structured logging
✅ Error handling
✅ Database migrations
✅ Docker support
✅ CI/CD pipeline
✅ Configuration management
✅ Security best practices

## Future Considerations

Potential additions for specific use cases:

1. **Authentication/Authorization**: JWT, OAuth2
2. **Rate Limiting**: Per-user or per-IP
3. **Caching**: Redis integration
4. **Message Queue**: RabbitMQ, Kafka
5. **Observability**: Prometheus metrics, OpenTelemetry
6. **GraphQL**: Alternative to REST
7. **gRPC**: For service-to-service communication

## Contributing

When adding features, maintain these principles:

1. **Simplicity**: Prefer simple solutions
2. **Standard Library**: Use when possible
3. **Minimal Dependencies**: Every dependency is a liability
4. **Documentation**: Document non-obvious decisions
5. **Testing**: Test important behavior
6. **Idiomatic Go**: Follow Go conventions

---

These decisions prioritize:
- ✅ Simplicity over cleverness
- ✅ Explicit over implicit
- ✅ Standard library over frameworks
- ✅ Production-readiness over features
- ✅ Developer experience over premature optimization
