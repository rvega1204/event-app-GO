# Go Event App API

This is a robust REST API built with **Go** and **Gin**, designed for managing events, users, and attendees. It features **JWT** authentication, **SQLite** persistence, and interactive documentation with **Swagger**.

![Swagger Documentation 1](./imgs/swagger1.png)

## Core Features

- **Event Management**: Full CRUD for creating, editing, and deleting events.
- **JWT Authentication**: User registration and login with password hashing using **bcrypt**.
- **Attendance Control**: Users can register for events and view attendee lists.
- **Clean Architecture**: Separation of concerns between handlers (`cmd/api`) and the data layer (`internal/database`).
- **Swagger Documentation**: Automatic documentation for all endpoints.
- **Testing Suite**: Comprehensive unit and integration test coverage (using in-memory databases).

![Swagger Documentation 2](./imgs/swagger2.png)

## Project Structure

- `cmd/api/`: Handlers, middleware, routes, and server configuration.
- `internal/database/`: Data models and persistence logic.
- `tests/`: Global integration tests.
- `imgs/`: Visual assets for documentation.

## Installation and Usage

### Prerequisites

- Go 1.25+
- SQLite

### Getting Started

1. Clone the repository.
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Run the application:
   ```bash
   go run ./cmd/api/
   ```
   The API will be available at `http://localhost:8080`.

### API Documentation

Access the interactive Swagger UI at:
`http://localhost:8080/swagger/index.html`

## Testing

To run the complete test suite:

```powershell
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./cmd/api/
go test -v ./internal/database/
```

## License

This project is licensed under the MIT License. Ricardo Vega 2026
