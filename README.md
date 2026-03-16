# Warehouse Management System

A robust, secure, and containerized Warehouse Management System (WMS) built with Golang and the Gin framework.

## Features

- **Inventory Management**: Full CRUD operations for stocks with price and quantity tracking.
- **Order Processing**: Atomically handle orders with automatic stock decrement.
- **User Authentication**: Secure password hashing with Bcrypt and JWT-based session management.
- **Persistent Storage**: SQLite database integration.
- **Containerized**: Multi-stage Docker build ready for deployment.

## Getting Started

### Prerequisites

- [Docker](https://www.docker.com/) and [Docker Compose](https://docs.docker.com/compose/)
- [Go 1.25+](https://golang.org/dl/) (for local development)

### Running with Docker (Recommended)

```bash
docker-compose up --build
```
The server will be available at `http://localhost:8080`.

### Running Locally

1. Install dependencies:
   ```bash
   go mod tidy
   ```
2. Create the data directory:
   ```bash
   mkdir -p data
   ```
3. Start the server:
   ```bash
   go run cmd/server/main.go
   ```

## API Documentation

| Endpoint | Method | Description | Auth Required |
| :--- | :--- | :--- | :--- |
| `/api/register` | `POST` | Register a new user | No |
| `/api/login` | `POST` | Login and get JWT token | No |
| `/api/stocks` | `GET` | List all inventory items | Yes |
| `/api/stocks` | `POST` | Add new stock | Yes |
| `/api/orders` | `POST` | Place a new order | Yes |
| `/health` | `GET` | API Health Check | No |

## License
MIT
