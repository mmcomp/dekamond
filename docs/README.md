# API Documentation

This directory contains the auto-generated Swagger/OpenAPI documentation for the Dekamond OTP Authentication Service.

## Files

- `docs.go` - Go package containing the Swagger specification
- `swagger.json` - OpenAPI specification in JSON format
- `swagger.yaml` - OpenAPI specification in YAML format

## Accessing the Documentation

When the service is running, you can access the Swagger UI at:

```
http://localhost:8080/swagger/index.html
```

## Regenerating Documentation

To regenerate the Swagger documentation after making changes to the API:

```bash
# Install Swagger CLI (if not already installed)
go install github.com/swaggo/swag/cmd/swag@latest

# Generate documentation
swag init -g main.go
```

## Documentation Standards

The Swagger documentation follows these standards:

1. **Comprehensive Coverage**: All API endpoints are documented
2. **Request/Response Examples**: Each endpoint includes example requests and responses
3. **Error Handling**: All possible error responses are documented
4. **Authentication**: JWT token requirements are clearly specified
5. **Parameter Validation**: Input parameters include examples and constraints
6. **Response Models**: All response structures are fully defined

## API Endpoints

### Authentication (`/api/v1/auth`)
- `POST /request-otp` - Request OTP for phone number
- `POST /verify-otp` - Verify OTP and authenticate user

### User Management (`/api/v1/users`)
- `GET /` - List users with pagination and search
- `GET /{id}` - Get user by ID

### Health Check
- `GET /health` - Service health status

## Security

The API uses JWT (JSON Web Token) authentication for protected endpoints. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Rate Limiting

OTP requests are rate-limited to prevent abuse:
- Maximum 3 requests per phone number within 10 minutes
- Rate limit window resets after 10 minutes

## Development

For development purposes, OTPs are printed to the console instead of being sent via SMS. Check the server logs to see generated OTPs.
