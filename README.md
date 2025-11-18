# Subscription-Based Streaming Platform

A scalable backend for a subscription-based video streaming platform built with Go.

## Features

- **User Authentication**: JWT-based authentication with refresh tokens
- **User Profiles**: Complete profile management with bio, picture, and phone number
- **Subscription Plans**: Multiple tiers (Free, Basic, Premium) with different access levels
- **Content Management**: Movies, series, documentaries with episodes and seasons
- **Access Control**: Content restricted based on subscription level
- **Watch History**: Track viewing progress, continue watching, recently watched
- **Device Management**: Concurrent streaming limits per subscription
- **Rate Limiting**: Protection against abuse for both anonymous and authenticated users
- **Content Recommendations**: Personalized suggestions based on watch history

## Quick Start

```bash
# Install dependencies
go mod tidy

# Run the server
go run cmd/api/main.go

# Run tests
go test ./...
```

Server starts at `http://localhost:8080`

## API Documentation

See [API_DOCUMENTATION.md](API_DOCUMENTATION.md) for complete API reference.

## Architecture

See [Architecture.md](Architecture.md) for:
- Setup instructions
- Architecture overview
- Project structure
- Scalability considerations
- Think pieces (scaling, partitioning, cost optimization)

## Tech Stack

- **Language**: Go 1.21+
- **Web Framework**: Chi router
- **Database**: SQLite (easily switchable to PostgreSQL)
- **ORM**: GORM
- **Authentication**: JWT (golang-jwt/jwt)
- **Validation**: Custom validator
- **Rate Limiting**: go-chi/httprate

## Project Structure

```
├── cmd/api/          # Application entry point
├── internal/
│   ├── config/       # Configuration
│   ├── database/     # Database setup
│   ├── handlers/     # HTTP handlers
│   ├── middleware/   # Auth, rate limiting
│   ├── models/       # Data models
│   ├── services/     # Business logic
│   └── utils/        # Utilities
├── pkg/
│   ├── jwt/          # JWT management
│   └── validator/    # Request validation
└── test/             # Test fixtures
```

## Testing

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Run specific package tests
go test ./internal/services -v
go test ./pkg/validator -v
go test ./pkg/jwt -v
```

## Environment Variables

```bash
PORT=8080                    # Server port
DATABASE_URL=./streaming.db  # Database path
JWT_SECRET=your-secret       # JWT signing key
JWT_EXPIRY_HOURS=24          # Access token expiry
ANON_RATE_LIMIT=100          # Anonymous rate limit/hour
USER_RATE_LIMIT=1000         # User rate limit/hour
```

## License

MIT
