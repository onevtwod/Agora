# agora E-Commerce Backend

A comprehensive e-commerce backend API built with Golang, featuring cryptocurrency payments, cloud storage, and real-time exchange rates.

## Tech Stack

- **Web Framework**: Gin
- **Database**: PostgreSQL with GORM
- **Migrations**: golang-migrate/migrate
- **Configuration**: Viper
- **Validation**: go-playground/validator
- **Authentication**: golang-jwt/jwt
- **CORS**: gin-contrib/cors
- **Cloud Storage**: AWS S3
- **Blockchain**: Bitcoin, Ethereum, USDT integration
- **Exchange Rates**: CoinGecko API

## Features

- Product management with categories, search, and filtering
- Order management with crypto payment support
- User reviews and ratings
- Seller dashboard and product management
- Image upload to cloud storage
- Real-time cryptocurrency exchange rates
- Blockchain payment verification
- JWT-based authentication with role-based access control

## Setup

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- AWS S3 account (for image uploads)
- Blockchain RPC nodes (for payment processing)

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd backend
```

2. Install dependencies:
```bash
go mod download
```

3. Configure the application:
   - Copy `configs/config.yaml` and update with your settings
   - Set environment variables (see `.env.example`)

4. Run migrations:
```bash
# Migrations run automatically on server start
```

5. Start the server:
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080` by default.

## API Documentation

All API endpoints are prefixed with `/api`. See the API documentation for detailed endpoint specifications.

### Base URL
```
http://localhost:8080/api
```

### Authentication
Most endpoints require a Bearer token in the Authorization header:
```
Authorization: Bearer <jwt-token>
```

## Project Structure

```
backend/
├── cmd/
│   └── server/          # Main application entry point
├── internal/
│   ├── config/          # Configuration management
│   ├── database/        # Database connection and migrations
│   ├── models/          # Data models
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic layer
│   ├── handler/         # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   └── utils/           # Utility functions
├── migrations/          # Database migration files
└── configs/             # Configuration files
```

## Configuration

Configuration is managed through:
- `configs/config.yaml` - YAML configuration file
- Environment variables (prefixed with `APP_`)

See `configs/config.yaml` for all available configuration options.

## Development

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o bin/server cmd/server/main.go
```

## License

MIT

