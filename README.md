# Minimal Wear Go API

A simple Go API with health check and database connection testing endpoints.

## Project Structure

```
minimal-wear/
├── bin/
│   └── main.go          # Main application entry point
├── cmd/                 # Binary file folder
├── config/
│   └── config.go        # Environment configuration
├── controllers/
│   └── health.go        # Health and database test controllers
├── database/
│   └── database.go      # Database connection and utilities
├── routes/
│   └── routes.go        # Route definitions
├── .env                 # Environment variables
├── .gitignore          # Git ignore file
├── go.mod              # Go module file
└── README.md           # This file
```

## Environment Variables

Create a `.env` file in the root directory with the following variables:

```env
# Server Configuration
PORT=8080
HOST=localhost

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=database name
DB_SSLMODE=disable

# Environment
ENV=development
```

## API Endpoints

- `GET /` - Health check endpoint
- `GET /testdb` - Database connection test endpoint

## Getting Started

1. Install dependencies:
   ```bash
   go mod tidy
   ```

2. Set up your environment variables in `.env` file

3. Run the application:
   ```bash
   go run bin/main.go
   ```

4. The API will be available at `http://localhost:8080`

## Testing the Endpoints

### Health Check
```bash
curl http://localhost:8080/
```

### Database Test
```bash
curl http://localhost:8080/testdb
```

## Dependencies

- [Gin](https://github.com/gin-gonic/gin) - HTTP web framework
- [godotenv](https://github.com/joho/godotenv) - Environment variable loader
- [pq](https://github.com/lib/pq) - PostgreSQL driver