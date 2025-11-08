# API Examples

This document provides example API requests for testing the application.

## Health Endpoints

### Health Check
```bash
curl http://localhost:8080/health
```

Response:
```json
{
  "data": {
    "status": "ok"
  },
  "message": "Service is healthy"
}
```

### Ready Check
```bash
curl http://localhost:8080/ready
```

Response:
```json
{
  "data": {
    "status": "ready"
  },
  "message": "Service is ready"
}
```

## Users API

### Create a User
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "name": "John Doe"
  }'
```

Response:
```json
{
  "data": {
    "id": 1,
    "email": "john.doe@example.com",
    "name": "John Doe",
    "created_at": "2025-11-08T10:30:00Z",
    "updated_at": "2025-11-08T10:30:00Z"
  },
  "message": "User created successfully"
}
```

### List All Users
```bash
curl http://localhost:8080/api/v1/users
```

Response:
```json
{
  "data": [
    {
      "id": 1,
      "email": "john.doe@example.com",
      "name": "John Doe",
      "created_at": "2025-11-08T10:30:00Z",
      "updated_at": "2025-11-08T10:30:00Z"
    }
  ]
}
```

### Get a User by ID
```bash
curl http://localhost:8080/api/v1/users/1
```

Response:
```json
{
  "data": {
    "id": 1,
    "email": "john.doe@example.com",
    "name": "John Doe",
    "created_at": "2025-11-08T10:30:00Z",
    "updated_at": "2025-11-08T10:30:00Z"
  }
}
```

### Update a User
```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe"
  }'
```

Response:
```json
{
  "data": {
    "id": 1,
    "email": "john.doe@example.com",
    "name": "Jane Doe",
    "created_at": "2025-11-08T10:30:00Z",
    "updated_at": "2025-11-08T10:35:00Z"
  },
  "message": "User updated successfully"
}
```

### Delete a User
```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

Response:
```json
{
  "message": "User deleted successfully"
}
```

## Error Responses

### 400 Bad Request
```json
{
  "error": "Invalid request body"
}
```

### 404 Not Found
```json
{
  "error": "User not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "Failed to fetch users"
}
```
