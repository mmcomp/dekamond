# Dekamond OTP Authentication Service

A secure, production-ready OTP-based authentication and user management service built in Go.

## Features

- **OTP-based Authentication**: Secure one-time password generation and verification
- **User Registration & Login**: Automatic user creation for new phone numbers
- **Rate Limiting**: Configurable rate limiting for OTP requests
- **JWT Tokens**: Secure authentication tokens with configurable expiry
- **User Management**: RESTful API for user operations with pagination and search
- **Swagger Documentation**: Complete API documentation
- **Docker Support**: Containerized application with docker-compose
- **In-Memory Storage**: Fast, simple storage (can be easily replaced with database)

## Architecture

The service follows clean architecture principles with clear separation of concerns:

```
├── internal/
│   ├── api/          # HTTP handlers and middleware
│   ├── config/       # Configuration management
│   ├── models/       # Data models and DTOs
│   ├── service/      # Business logic layer
│   └── storage/      # Data storage layer (in-memory)
├── main.go           # Application entry point
├── Dockerfile        # Container configuration
└── docker-compose.yml # Local development setup
```

## Database Choice

**In-Memory Storage**: For simplicity and development purposes, this implementation uses in-memory storage with Go's built-in maps and mutexes for thread safety. This choice provides:

- **Fast Performance**: No network latency or disk I/O
- **Simple Setup**: No external dependencies required
- **Easy Development**: Quick iteration and testing
- **Easy Replacement**: Can be easily swapped with database implementations

For production use, consider implementing the storage interfaces with:
- **PostgreSQL**: For relational data with ACID compliance
- **Redis**: For high-performance caching and session management
- **MongoDB**: For document-based storage

## API Documentation

The service includes comprehensive Swagger/OpenAPI documentation that can be accessed at:

```
http://localhost:8080/swagger/index.html
```

### Features of the Documentation

- **Interactive API Explorer**: Test endpoints directly from the browser
- **Request/Response Examples**: Complete examples for all endpoints
- **Authentication Details**: Clear JWT token requirements
- **Error Responses**: All possible error scenarios documented
- **Parameter Validation**: Input constraints and examples
- **Response Models**: Complete data structure definitions

### Regenerating Documentation

After making changes to the API, regenerate the documentation:

```bash
# Install Swagger CLI
go install github.com/swaggo/swag/cmd/swag@latest

# Generate documentation
swag init -g main.go

# Or use the Makefile
make swagger
```

### Documentation Standards

The Swagger documentation follows industry best practices:
- Comprehensive endpoint coverage
- Detailed request/response examples
- Clear error handling documentation
- Security requirements specification
- Parameter validation and constraints
- Complete response model definitions

## Quick Start

### Prerequisites

- Go 1.24 or later
- Docker and Docker Compose (optional)

### Local Development

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd dekamond
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set environment variables** (optional)
   ```bash
   export JWT_SECRET="your-secret-key"
   export OTP_EXPIRY_MINUTES=2
   export RATE_LIMIT_MAX=3
   export RATE_LIMIT_WINDOW_MINUTES=10
   ```

4. **Run the application**
   ```bash
   go run main.go
   ```

5. **Access the service**
   - API: http://localhost:8080
   - Swagger Docs: http://localhost:8080/swagger/index.html
   - Health Check: http://localhost:8080/health

### Docker Deployment

1. **Build and run with Docker Compose**
   ```bash
   docker-compose up --build
   ```

2. **Run in background**
   ```bash
   docker-compose up -d
   ```

3. **View logs**
   ```bash
   docker-compose logs -f app
   ```

4. **Stop the service**
   ```bash
   docker-compose down
   ```

## API Endpoints

### Authentication

#### Request OTP
```http
POST /api/v1/auth/request-otp
Content-Type: application/json

{
  "phone_number": "+1234567890"
}
```

**Response:**
```json
{
  "message": "OTP sent successfully",
  "phone_number": "+1234567890"
}
```

#### Verify OTP
```http
POST /api/v1/auth/verify-otp
Content-Type: application/json

{
  "phone_number": "+1234567890",
  "otp": "123456"
}
```

**Response:**
```json
{
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "uuid-here",
    "phone_number": "+1234567890",
    "registered_at": "2024-01-01T00:00:00Z",
    "last_login_at": "2024-01-01T00:00:00Z"
  },
  "is_new_user": false
}
```

### User Management

#### Get User by ID
```http
GET /api/v1/users/{id}
Authorization: Bearer <jwt-token>
```

#### Get Users List
```http
GET /api/v1/users?page=1&page_size=10&phone_number=+123
Authorization: Bearer <jwt-token>
```

**Query Parameters:**
- `page`: Page number (default: 1)
- `page_size`: Items per page (default: 10, max: 100)
- `phone_number`: Filter by phone number (optional)

## Configuration

| Environment Variable | Default | Description |
|---------------------|---------|-------------|
| `PORT` | `8080` | Server port |
| `JWT_SECRET` | `your-secret-key-change-in-production` | JWT signing secret |
| `OTP_EXPIRY_MINUTES` | `2` | OTP expiration time in minutes |
| `RATE_LIMIT_MAX` | `3` | Maximum OTP requests per window |
| `RATE_LIMIT_WINDOW_MINUTES` | `10` | Rate limit window in minutes |

## Rate Limiting

The service implements rate limiting to prevent abuse:

- **Maximum 3 OTP requests** per phone number within **10 minutes**
- Rate limit window resets after 10 minutes
- Exceeded requests return HTTP 429 (Too Many Requests)

## OTP Generation

- **6-digit numeric codes** (100000-999999)
- **2-minute expiration** (configurable)
- **Console output** for development (no SMS integration)
- **Automatic cleanup** of expired OTPs

## Security Features

- **JWT tokens** with configurable expiry (default: 24 hours)
- **Rate limiting** to prevent brute force attacks
- **Input validation** and sanitization
- **Secure token storage** (not persisted)
- **Automatic OTP cleanup** after verification

## Development

### Project Structure
```
dekamond/
├── internal/
│   ├── api/          # HTTP layer
│   │   ├── auth_handler.go
│   │   ├── user_handler.go
│   │   └── common.go
│   ├── config/       # Configuration
│   │   └── config.go
│   ├── models/       # Data models
│   │   ├── user.go
│   │   └── auth.go
│   ├── service/      # Business logic
│   │   ├── auth_service.go
│   │   └── user_service.go
│   └── storage/      # Data persistence
│       ├── interfaces.go
│       ├── user_storage.go
│       └── otp_storage.go
├── main.go
├── go.mod
├── Dockerfile
├── docker-compose.yml
└── README.md
```

### Adding New Features

1. **Models**: Add new data structures in `internal/models/`
2. **Storage**: Implement storage interfaces in `internal/storage/`
3. **Services**: Add business logic in `internal/service/`
4. **API**: Create handlers in `internal/api/`
5. **Routes**: Register new endpoints in `main.go`

### Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/service
```

## Production Considerations

### Security
- Change default JWT secret
- Use HTTPS in production
- Implement proper logging and monitoring
- Add request/response validation middleware

### Performance
- Replace in-memory storage with database
- Add Redis for OTP caching
- Implement connection pooling
- Add metrics and monitoring

### Scalability
- Use load balancers
- Implement horizontal scaling
- Add caching layers
- Use message queues for async operations

## Troubleshooting

### Common Issues

1. **Port already in use**
   ```bash
   # Check what's using port 8080
   lsof -i :8080
   
   # Kill the process or change port
   export PORT=8081
   ```

2. **Docker build fails**
   ```bash
   # Clean Docker cache
   docker system prune -a
   
   # Rebuild without cache
   docker-compose build --no-cache
   ```

3. **OTP not working**
   - Check console logs for OTP generation
   - Verify rate limiting hasn't been exceeded
   - Check OTP expiration time

### Logs

The service logs important events to console:
- OTP generation and verification
- User registration and login
- Rate limit violations
- Error conditions

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For questions and support:
- Create an issue in the repository
- Check the Swagger documentation at `/swagger/index.html`
- Review the API examples in this README
