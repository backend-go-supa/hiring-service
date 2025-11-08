# Quick Start Guide

This guide will help you get started with the Go Template in under 5 minutes.

## Prerequisites

Ensure you have:
- Go 1.22+ installed
- Docker and Docker Compose (for database)

## Quick Setup

### 1. Fork/Clone the Repository

```bash
git clone https://github.com/gosupa/go-template.git my-project
cd my-project
```

### 2. Initialize Your Project

Use the automated setup script:

```bash
./scripts/setup.sh github.com/yourusername/your-project
```

This will:
- Update the module name
- Update all import paths
- Download dependencies
- Initialize a new git repository

### 3. Configure Environment

```bash
cp .env.example .env
```

The default configuration works out of the box with Docker Compose.

### 4. Start the Database

```bash
docker-compose up -d postgres
```

Wait a few seconds for PostgreSQL to initialize.

### 5. Run the Application

```bash
make run
```

Or manually:
```bash
go run cmd/app/main.go
```

The server will start on `http://localhost:8080`

### 6. Test the API

```bash
# Health check
curl http://localhost:8080/health

# Create a user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","name":"Test User"}'

# List users
curl http://localhost:8080/api/v1/users
```

## Development Workflow

### With Hot Reload

Install Air:
```bash
go install github.com/cosmtrek/air@latest
```

Run with hot reload:
```bash
make dev
```

### Run Tests

```bash
make test
```

### Format and Lint

```bash
make fmt
make lint
```

## Project Customization

### Adding New Endpoints

1. Create handler in `internal/handlers/`
2. Register route in `internal/handlers/handler.go`
3. Add tests in corresponding `*_test.go` file

### Adding Database Tables

1. Create migration: `make migrate-create name=your_migration`
2. Edit migration file in `internal/database/migrations/`
3. Run migrations: `make migrate-up`

### Configuration

All configuration is in `.env` file. See `.env.example` for all options.

## Common Commands

```bash
make help              # Show all available commands
make build             # Build binary
make run               # Run application
make test              # Run tests
make docker-up         # Start all services
make docker-down       # Stop all services
```

## Next Steps

- Read the full [README.md](../README.md)
- Check out [API Examples](API.md)
- Review [Contributing Guidelines](../CONTRIBUTING.md)
- Customize for your use case

## Troubleshooting

### Database Connection Issues

Ensure PostgreSQL is running:
```bash
docker-compose ps
```

Check logs:
```bash
docker-compose logs postgres
```

### Port Already in Use

Change the port in `.env`:
```
APP_PORT=8081
```

### Import Path Issues

Ensure you ran the setup script or manually updated all import paths from `github.com/gosupa/go-template` to your module name.

---

Need help? Open an issue on GitHub!
