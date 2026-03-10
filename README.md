# Go gRPC Template

A production-ready Go gRPC template with best practices, modern tooling, and Protocol Buffers. Perfect for starting new gRPC microservices quickly.

[![CI](https://github.com/gosupa/hiring-service/actions/workflows/ci.yml/badge.svg)](https://github.com/gosupa/hiring-service/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/gosupa/hiring-service)](https://goreportcard.com/report/github.com/gosupa/hiring-service)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## ✨ Features

- 🏗️ **Clean Architecture** - Well-organized project structure following Go best practices
- 🔧 **Configuration Management** - Environment-based configuration with sensible defaults
- 🌐 **gRPC Server** - High-performance gRPC server with interceptors (middleware)
- 📦 **Protocol Buffers** - Strongly-typed API contracts with proto files
- 📝 **Structured Logging** - Using Go's standard `log/slog` package
- 🐳 **Docker Support** - Multi-stage Dockerfile ready for containerization
- 🧪 **Testing Ready** - Structure prepared for unit and integration tests
- 🔄 **CI/CD** - GitHub Actions workflow for testing and linting
- 🛠️ **Developer Tools** - Makefile, hot reload with Air, and more

## 📁 Project Structure

```
.
├── proto/
│   └── go-template/             # Service-specific proto definitions
│       ├── gen/                 # Generated Go code
│       │   ├── *.pb.go
│       │   └── *_grpc.pb.go
│       └── user_service.proto
├── cmd/
│   └── app/
│       └── main.go              # Application entry point
├── internal/
│   ├── app/                     # Application server
│   │   ├── server.go            # Server with interceptors
│   │   └── user_handler.go     # User service handlers
│   ├── clients/                 # External service clients
│   │   └── example.go
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── converter/               # Model converters
│   │   └── user.go
│   ├── logger/
│   │   └── logger.go            # Structured logging
│   └── models/                  # Database models
│       └── user.go
├── charts/                      # Helm charts
│   └── go-template/
│       ├── values-dev.yaml
│       └── values-prod.yaml
├── .air.toml                    # Hot reload configuration
├── .env.example                 # Example environment variables
├── .gitignore
├── .golangci.yml               # Linter configuration
├── Dockerfile                  # Multi-stage Docker build
├── go.mod                      # Go modules
├── Makefile                    # Build and dev commands
└── README.md
```

## 🚀 Getting Started

### Prerequisites

- Go 1.22 or higher
- Protocol Buffers compiler (protoc)
- Make (optional, but recommended)

### Installation

1. **Clone or fork this repository:**

   ```bash
   git clone https://github.com/gosupa/hiring-service.git my-project
   cd my-project
   ```

2. **Update the module name:**

   ```bash
   # Replace github.com/gosupa/hiring-service with your module name
   go mod edit -module github.com/yourusername/your-project
   find . -type f -name "*.go" -exec sed -i '' 's|github.com/gosupa/hiring-service|github.com/yourusername/your-project|g' {} +
   find . -type f -name "*.proto" -exec sed -i '' 's|github.com/gosupa/hiring-service|github.com/yourusername/your-project|g' {} +
   ```

3. **Install dependencies and tools:**

   ```bash
   go mod download
   make install-tools
   ```

4. **Generate code from proto files:**

   ```bash
   make proto
   ```

5. **Set up environment variables:**

   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

6. **Run the application:**

   ```bash
   make run
   # or
   go run cmd/app/main.go
   ```

The gRPC server will start on `localhost:50051`

## 🛠️ Development

### Using Make

```bash
make help              # Display all available commands
make build             # Build the application
make run               # Run the application
make test              # Run tests
make test-coverage     # Run tests with coverage report
make lint              # Run linter
make fmt               # Format code
make proto             # Generate Go code from proto files
make proto-clean       # Clean generated proto files
make docker-build      # Build Docker image
```

### Hot Reload

For development with hot reload, install [Air](https://github.com/cosmtrek/air):

```bash
go install github.com/cosmtrek/air@latest
make dev
```

### Working with Protocol Buffers

After modifying `.proto` files in `api/proto/v1/`, regenerate Go code:

```bash
make proto
```

This will create/update files in `api/v1/` directory.

## 🧪 Testing

Run tests:

```bash
make test
```

Run tests with coverage:

```bash
make test-coverage
```

### Testing gRPC Services

You can test gRPC services using tools like:

- **grpcurl** - Command-line tool for interacting with gRPC servers
- **BloomRPC** - GUI client for gRPC services
- **Postman** - Now supports gRPC

Example using grpcurl:

```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List services (reflection must be enabled)
grpcurl -plaintext localhost:50051 list

# Create a user
grpcurl -plaintext -d '{"email": "test@example.com", "name": "Test User"}' \
  localhost:50051 go_template.v1.UserService/CreateUser

# List users
grpcurl -plaintext -d '{}' localhost:50051 go_template.v1.UserService/ListUsers

# Get a user by ID
grpcurl -plaintext -d '{"id": 1}' localhost:50051 go_template.v1.UserService/GetUser
```

## 📚 API Documentation

The API is defined using Protocol Buffers in the `proto/hiring-service/` directory.

### Services

#### UserService

- `CreateUser(CreateUserRequest)` - Creates a new user
- `GetUser(GetUserRequest)` - Retrieves a user by ID
- `ListUsers(ListUsersRequest)` - Lists all users with pagination
- `UpdateUser(UpdateUserRequest)` - Updates an existing user
- `DeleteUser(DeleteUserRequest)` - Deletes a user

See proto files for complete message definitions.

## ⚙️ Configuration

Configuration is managed through **environment-specific `.env` files**:

### Environment Files (Priority Order)

1. **`.env`** - Base defaults (committed to git)
2. **`.env.local`** - Local developer overrides (gitignored)
3. **`.env.{environment}`** - Environment-specific settings (committed to git)

Available environments:
- `.env.development` - Local development settings
- `.env.production` - Production settings

### How It Works

Set `APP_ENV` to control which environment file is loaded:

```bash
# Development (default)
APP_ENV=development go run cmd/app/main.go

# Production
APP_ENV=production go run cmd/app/main.go

# Or via .env.local
echo "APP_ENV=production" > .env.local
go run cmd/app/main.go
```

**Load order** (last loaded wins):
1. `.env` → `.env.local` → `.env.development`

### Configuration Areas

- **Application**: Name, environment, port (default: 50051 for gRPC), shutdown timeout
- **Logging**: Level (debug/info/warn/error), format (json/text)
- **Telemetry**: OpenTelemetry for distributed tracing and APM

**Pro tip**: Use `.env.local` (gitignored) for developer-specific settings like custom ports or local database URLs.

### OpenTelemetry (OTEL) Configuration

The template includes built-in support for OpenTelemetry distributed tracing and metrics:

```env
# Traces require external endpoint (Jaeger, etc.)
TELEMETRY_TRACES_ENABLED=false

# Metrics are in-memory, always safe to enable
TELEMETRY_METRICS_ENABLED=true

TELEMETRY_SERVICE_NAME=go-template
TELEMETRY_SERVICE_VERSION=1.0.0
TELEMETRY_ENDPOINT=localhost:4317
```

**Note**: 
- **Traces** are **disabled by default** in development (requires Jaeger/OTLP endpoint)
- **Metrics** are **enabled by default** (no external dependencies, safe to use always)

#### Running with Jaeger Locally

1. **Start Jaeger using Docker Compose:**

   ```bash
   docker-compose -f docker-compose.otel.yaml up -d
   ```

   This starts:
   - Jaeger UI at http://localhost:16686
   - OTLP gRPC receiver at localhost:4317
   - OTLP HTTP receiver at localhost:4318

2. **Enable traces and run your application:**

   ```bash
   # Option 1: Set in .env.local (recommended)
   echo "TELEMETRY_TRACES_ENABLED=true" >> .env.local
   make run
   
   # Option 2: Set via environment variable
   TELEMETRY_TRACES_ENABLED=true make run
   ```

3. **View traces in Jaeger UI:**

   Open http://localhost:16686 and select your service from the dropdown.

#### OpenTelemetry Features

- **Automatic trace propagation** - Traces are propagated across gRPC calls using W3C Trace Context
- **gRPC interceptor** - All gRPC requests are automatically traced with span attributes
- **Custom metrics** - Emit counters, histograms, and gauges with simplified API (see `docs/METRICS.md`)
- **OTLP exporter** - Traces and metrics sent via OTLP protocol (compatible with Jaeger, Grafana Tempo, etc.)
- **Configurable sampling** - Adjust sampling rate in `internal/telemetry/telemetry.go`
- **Resource attributes** - Service name, version, and environment automatically added to traces

**Example metrics** (simplified API from `internal/app/example_handler.go`):
```go
// Always safe to call - no nil checks needed!
m := s.Telemetry.Metrics()

// Counter: Track request count
m.Counter(ctx, "user.create.requests", 1, "operation", "create_user")

// Timer: Track request duration (automatic)
defer m.Timer(ctx, "user.create.duration", "operation", "create_user")()
```

**Just 3 clean lines** for full metrics instrumentation!

#### Supported Backends

The OTLP exporter is compatible with various observability backends:
- [Jaeger](https://www.jaegertracing.io/) - Open source distributed tracing
- [Grafana Tempo](https://grafana.com/oss/tempo/) - High-scale distributed tracing
- [Honeycomb](https://www.honeycomb.io/) - Observability platform
- [Datadog](https://www.datadoghq.com/) - Monitoring and APM
- [New Relic](https://newrelic.com/) - Full-stack observability

## 🔒 Security

- gRPC interceptors for logging and recovery
- Request tracking and structured logging
- Input validation in service methods
- Graceful shutdown handling

## 📝 Logging

The template uses Go's standard `log/slog` package for structured logging:

- Structured JSON or text output
- Configurable log levels
- Request/response logging via interceptors
- Error tracking with context

## 📦 Project Organization

### `/api`
Protocol Buffer definitions and generated code

### `/internal/clients`
External service clients (HTTP, gRPC, message queues, etc.)

### `/internal/config`
Application configuration management

### `/internal/grpc`
gRPC server setup and interceptors (middleware)

### `/internal/logger`
Logging configuration and setup

### `/internal/models`
Database models and data structures

### `/internal/services`
gRPC service implementations (business logic)

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [gRPC-Go](https://github.com/grpc/grpc-go) - Go implementation of gRPC
- [Protocol Buffers](https://protobuf.dev/) - Google's data interchange format
- [Air](https://github.com/cosmtrek/air) - Live reload for Go apps
- [grpcurl](https://github.com/fullstorydev/grpcurl) - Command-line tool for gRPC

## 📞 Support

If you have any questions or need help, please open an issue in the GitHub repository.

---

**Happy coding with gRPC! 🚀**