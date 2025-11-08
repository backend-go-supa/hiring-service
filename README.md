# Go Template

A production-ready Go template repository with best practices, modern tooling, and comprehensive examples. Perfect for starting new Go projects quickly.

[![CI](https://github.com/gosupa/go-template/actions/workflows/ci.yml/badge.svg)](https://github.com/gosupa/go-template/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/gosupa/go-template)](https://goreportcard.com/report/github.com/gosupa/go-template)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## ✨ Features

- 🏗️ **Clean Architecture** - Well-organized project structure following Go best practices
- 🔧 **Configuration Management** - Environment-based configuration with sensible defaults
- 🗄️ **Database Integration** - PostgreSQL with connection pooling and migrations
- 🌐 **HTTP Server** - Chi router with middleware (CORS, logging, recovery)
- 📝 **Structured Logging** - Using Go's standard `log/slog` package
- 🐳 **Docker Support** - Multi-stage Dockerfile and docker-compose setup
- 🧪 **Testing** - Example tests with mocking utilities
- 🔄 **CI/CD** - GitHub Actions workflow for testing and linting
- 🛠️ **Developer Tools** - Makefile, hot reload with Air, and more

## 📁 Project Structure

```
.
├── cmd/
│   └── app/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── database/
│   │   ├── database.go          # Database connection & migrations
│   │   └── migrations/          # SQL migrations
│   ├── handlers/
│   │   ├── handler.go           # HTTP handler setup
│   │   ├── health.go            # Health check endpoints
│   │   └── users.go             # Example CRUD endpoints
│   ├── logger/
│   │   └── logger.go            # Structured logging
│   ├── server/
│   │   ├── server.go            # HTTP server setup
│   │   └── middleware.go        # Custom middleware
│   └── testutil/
│       └── database.go          # Testing utilities
├── .github/
│   └── workflows/
│       └── ci.yml               # CI/CD pipeline
├── .air.toml                    # Hot reload configuration
├── .env.example                 # Example environment variables
├── .gitignore
├── .golangci.yml               # Linter configuration
├── docker-compose.yml          # Docker Compose setup
├── Dockerfile                  # Multi-stage Docker build
├── go.mod                      # Go modules
├── Makefile                    # Build and dev commands
└── README.md
```

## 🚀 Getting Started

### Prerequisites

- Go 1.22 or higher
- PostgreSQL 14+ (or use Docker Compose)
- Make (optional, but recommended)

### Installation

1. **Clone or fork this repository:**

   ```bash
   git clone https://github.com/gosupa/go-template.git my-project
   cd my-project
   ```

2. **Update the module name:**

   ```bash
   # Replace github.com/gosupa/go-template with your module name
   go mod edit -module github.com/yourusername/your-project
   find . -type f -name "*.go" -exec sed -i '' 's|github.com/gosupa/go-template|github.com/yourusername/your-project|g' {} +
   ```

3. **Install dependencies:**

   ```bash
   go mod download
   go mod tidy
   ```

4. **Set up environment variables:**

   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

5. **Start PostgreSQL (using Docker):**

   ```bash
   docker-compose up -d postgres
   ```

6. **Run the application:**

   ```bash
   make run
   # or
   go run cmd/app/main.go
   ```

The server will start on `http://localhost:8080`

## 🛠️ Development

### Using Make

```bash
make help              # Display available commands
make build             # Build the application
make run               # Run the application
make test              # Run tests
make test-coverage     # Run tests with coverage report
make lint              # Run linter
make fmt               # Format code
make docker-build      # Build Docker image
make docker-up         # Start all services with Docker Compose
make docker-down       # Stop all services
```

### Hot Reload

For development with hot reload, install [Air](https://github.com/cosmtrek/air):

```bash
go install github.com/cosmtrek/air@latest
make dev
```

## 🧪 Testing

Run tests:

```bash
make test
```

Run tests with coverage:

```bash
make test-coverage
```

The template includes example tests with mocking utilities in `internal/testutil/`.

## 🗄️ Database Migrations

Migrations are managed using [Goose](https://github.com/pressly/goose) and are embedded in the binary.

### Create a new migration:

```bash
make migrate-create name=add_new_table
```

### Run migrations:

```bash
make migrate-up
```

### Rollback migration:

```bash
make migrate-down
```

## 🐳 Docker

### Build and run with Docker Compose:

```bash
docker-compose up --build
```

This will start both the application and PostgreSQL database.

### Build Docker image only:

```bash
make docker-build
```

## 📚 API Endpoints

### Health Checks

- `GET /health` - Basic health check
- `GET /ready` - Readiness check (includes database connectivity)

### Users API (Example)

- `GET /api/v1/users` - List all users
- `POST /api/v1/users` - Create a new user
- `GET /api/v1/users/{id}` - Get a user by ID
- `PUT /api/v1/users/{id}` - Update a user
- `DELETE /api/v1/users/{id}` - Delete a user

Example request:

```bash
# Create a user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","name":"John Doe"}'

# List users
curl http://localhost:8080/api/v1/users
```

## ⚙️ Configuration

Configuration is managed through environment variables. See `.env.example` for all available options.

Key configuration areas:

- **Application**: Name, environment, port
- **Database**: Connection settings, pool configuration
- **Server**: Timeouts, shutdown grace period
- **Logging**: Level (debug/info/warn/error), format (json/text)
- **CORS**: Allowed origins, methods, headers

## 🔒 Security

- CORS middleware configured
- Recovery middleware for panic handling
- Request ID tracking
- Input validation on API endpoints
- SQL injection prevention through parameterized queries

## 📝 Logging

The template uses Go's standard `log/slog` package for structured logging:

- Structured JSON or text output
- Configurable log levels
- Request/response logging
- Error tracking with context

## 🤝 Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🙏 Acknowledgments

- [Chi](https://github.com/go-chi/chi) - Lightweight HTTP router
- [Goose](https://github.com/pressly/goose) - Database migrations
- [Air](https://github.com/cosmtrek/air) - Live reload for Go apps
- [sqlmock](https://github.com/DATA-DOG/go-sqlmock) - SQL mock driver for testing

## 📞 Support

If you have any questions or need help, please open an issue in the GitHub repository.

---

**Happy coding! 🚀**