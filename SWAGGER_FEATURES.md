# Swagger Documentation Features

This document showcases the comprehensive Swagger/OpenAPI documentation implemented in the Dekamond OTP Authentication Service.

## 🎯 Overview

The service includes fully automated Swagger documentation generation with comprehensive coverage of all API endpoints, request/response models, authentication requirements, and examples.

## 📚 Documentation Coverage

### 1. API Information
- **Title**: Dekamond OTP Authentication Service
- **Version**: 1.0
- **Description**: A secure OTP-based authentication and user management service built in Go
- **Base Path**: `/api/v1`
- **Host**: `localhost:8080`

### 2. Authentication
- **Type**: JWT (JSON Web Token)
- **Header**: `Authorization: Bearer <token>`
- **Security Definition**: `BearerAuth`

### 3. API Tags
- **auth**: Authentication operations
- **users**: User management operations  
- **health**: Health check endpoints

## 🔗 Endpoints Documentation

### Authentication Endpoints (`/api/v1/auth`)

#### POST /request-otp
- **Summary**: Request OTP for phone number
- **Description**: Generate and send OTP to the specified phone number
- **Request Body**: Phone number for OTP generation
- **Response**: Success message and phone number confirmation
- **Rate Limiting**: Max 3 requests per 10 minutes
- **Examples**: Complete request/response examples included

#### POST /verify-otp
- **Summary**: Verify OTP and authenticate user
- **Description**: Verify the provided OTP and authenticate/register the user
- **Request Body**: Phone number and OTP for verification
- **Response**: JWT token, user details, and authentication status
- **Auto-registration**: Creates new users automatically
- **Examples**: Complete request/response examples included

### User Management Endpoints (`/api/v1/users`)

#### GET /users
- **Summary**: Get list of users
- **Description**: Retrieve paginated list of users with optional filtering
- **Query Parameters**: 
  - `phone_number`: Filter by phone number
  - `page`: Page number (default: 1)
  - `page_size`: Items per page (default: 10, max: 100)
- **Authentication**: Required (JWT token)
- **Response**: Paginated user list with metadata
- **Examples**: Complete response examples included

#### GET /users/{id}
- **Summary**: Get user by ID
- **Description**: Retrieve detailed information about a specific user
- **Path Parameter**: User ID (UUID)
- **Authentication**: Required (JWT token)
- **Response**: Complete user details
- **Examples**: Complete response examples included

### Health Check Endpoint

#### GET /health
- **Summary**: Health check endpoint
- **Description**: Check if the service is running and healthy
- **Response**: Service status
- **Examples**: Response examples included

## 📋 Request/Response Models

### Authentication Models
- `RequestOTPRequest`: Phone number for OTP generation
- `RequestOTPResponse`: OTP request confirmation
- `VerifyOTPRequest`: Phone number and OTP for verification
- `VerifyOTPResponse`: Authentication result with JWT token and user details

### User Models
- `User`: Complete user entity
- `UserResponse`: User data for API responses
- `UserListResponse`: Paginated user list with metadata
- `SearchUsersRequest`: User search and pagination parameters

### Common Models
- `ErrorResponse`: Standardized error response format

## 🎨 Documentation Features

### 1. Interactive Examples
- **Request Examples**: Complete JSON examples for all endpoints
- **Response Examples**: Detailed response examples with realistic data
- **Parameter Examples**: Example values for path and query parameters

### 2. Error Documentation
- **HTTP Status Codes**: All possible response codes documented
- **Error Messages**: Clear error descriptions and examples
- **Validation Errors**: Input validation error details

### 3. Security Documentation
- **Authentication Requirements**: Clear JWT token requirements
- **Protected Endpoints**: Marked endpoints requiring authentication
- **Security Schemes**: Defined Bearer token authentication

### 4. Parameter Validation
- **Required Parameters**: Clearly marked required fields
- **Parameter Constraints**: Min/max values, formats, and examples
- **Query Parameters**: Pagination and filtering options documented

## 🛠️ Development Features

### 1. Auto-generation
- **Swagger CLI**: Automatic documentation generation
- **Go Comments**: Documentation extracted from code comments
- **Real-time Updates**: Regenerate docs after API changes

### 2. Code Integration
- **Go Modules**: Integrated with Go module system
- **Build Process**: Documentation included in build
- **Version Control**: Documentation versioned with code

### 3. Development Tools
- **Makefile Integration**: `make swagger` command
- **Installation Scripts**: Automatic tool installation
- **Documentation Standards**: Consistent formatting and structure

## 🚀 Usage

### Accessing Documentation
```
http://localhost:8080/swagger/index.html
```

### Regenerating Documentation
```bash
# Install Swagger CLI
go install github.com/swaggo/swag/cmd/swag@latest

# Generate documentation
swag init -g main.go

# Or use Makefile
make swagger
```

### Testing API
```bash
# Run comprehensive demo
make demo

# Run basic tests
make test-api
```

## 📖 Documentation Standards

### 1. Completeness
- All endpoints documented
- All request/response models defined
- All error scenarios covered
- All authentication requirements specified

### 2. Clarity
- Clear endpoint descriptions
- Detailed parameter explanations
- Comprehensive examples
- Consistent formatting

### 3. Usability
- Interactive testing interface
- Searchable documentation
- Organized by tags
- Mobile-friendly interface

### 4. Maintainability
- Auto-generated from code
- Version controlled
- Easy to update
- Consistent structure

## 🔍 Advanced Features

### 1. Swagger UI
- **Interactive Testing**: Test endpoints directly from browser
- **Request Builder**: Easy request construction
- **Response Viewer**: Formatted response display
- **Authentication**: Token input and management

### 2. OpenAPI Specification
- **Standards Compliant**: Follows OpenAPI 3.0 specification
- **Machine Readable**: Can be imported into other tools
- **API Client Generation**: Support for code generation
- **Integration Ready**: Works with CI/CD pipelines

### 3. Developer Experience
- **Quick Start**: Immediate API understanding
- **Error Handling**: Clear error explanations
- **Authentication Flow**: Step-by-step auth process
- **Testing Tools**: Built-in testing capabilities

## 📈 Benefits

### 1. For Developers
- **API Understanding**: Clear endpoint documentation
- **Testing**: Interactive testing interface
- **Integration**: Easy client implementation
- **Debugging**: Clear error explanations

### 2. For Users
- **Self-Service**: No need for external documentation
- **Interactive**: Test APIs without external tools
- **Comprehensive**: Complete API coverage
- **Up-to-date**: Always current with code

### 3. For Teams
- **Consistency**: Standardized documentation format
- **Collaboration**: Shared understanding of APIs
- **Onboarding**: Easy new developer integration
- **Maintenance**: Automated documentation updates

## 🎯 Best Practices Implemented

1. **Comprehensive Coverage**: All endpoints and models documented
2. **Clear Examples**: Realistic request/response examples
3. **Error Documentation**: All error scenarios covered
4. **Security Clarity**: Authentication requirements clearly specified
5. **Parameter Validation**: Constraints and examples provided
6. **Consistent Formatting**: Uniform documentation structure
7. **Interactive Testing**: Built-in API testing capabilities
8. **Auto-generation**: Documentation stays current with code
9. **Standards Compliance**: Follows OpenAPI specifications
10. **Developer Friendly**: Easy to use and maintain

This Swagger documentation provides a professional, comprehensive, and user-friendly way to explore and test the Dekamond OTP Authentication Service API.
