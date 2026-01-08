# Go CRUD Application with Docker

A complete CRUD (Create, Read, Update, Delete) application built with Go, featuring user registration, authentication, and user management. The application is fully containerized using Docker and Docker Compose.

## Features

- **User Registration**: Create new user accounts with username, email, and password
- **User Authentication**: JWT-based login system
- **User Management**: List, view, update, and delete users (authenticated users only)
- **Secure**: Password hashing with bcrypt, JWT token authentication
- **Dockerized**: Complete Docker setup with PostgreSQL database

## Project Structure

.
├── main.go                     # Main application code
├── go.mod                      # Go module dependencies
├── go.sum                      # Go module checksums (auto-generated)
├── Dockerfile                  # Docker configuration for Go app
├── docker-compose.yml          # Docker Compose setup
├── queries                     # Folder for database query files
│   ├── auth.go                 # All auth-related database queries
├── handlers                    # Folder for HTTP handler files
│   ├── handlers.go             # Handler for user registration and all
└── README.md                   # This file
```


## Prerequisites

- Docker (version 20.10 or higher)
- Docker Compose (version 1.29 or higher)

## Quick Start

### 1. Create the project directory and files

```bash
mkdir go-crud-app
cd go-crud-app
```

Copy all the provided files into this directory:
- `main.go`
- `go.mod`
- `Dockerfile`
- `docker-compose.yml`

### 2. Build and run with Docker Compose

```bash
# Build and start the containers
docker-compose up --build

# Or run in detached mode
docker-compose up --build -d
```

The application will be available at `http://localhost:8080`

Swagger API documentation (once running) is available at: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

### 3. Stop the application

```bash
docker-compose down

# To also remove volumes (database data)
docker-compose down -v
```

## API Endpoints

### Public Endpoints (No Authentication Required)

#### Register a new user
```bash
POST /api/register
Content-Type: application/json

{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "securepassword123"
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "securepassword123"
  }'
```

#### Login
```bash
POST /api/login
Content-Type: application/json

{
  "username": "john_doe",
  "password": "securepassword123"
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "securepassword123"
  }'
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "message": "Login successful"
}
```

### Protected Endpoints (Authentication Required)

All protected endpoints require a valid JWT token in the Authorization header:
```
Authorization: Bearer <your-token>
```

#### List all users
```bash
GET /api/users
Authorization: Bearer <token>
```

**Example:**
```bash
curl -X GET http://localhost:8080/api/users \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### Get a specific user
```bash
GET /api/users/{id}
Authorization: Bearer <token>
```

**Example:**
```bash
curl -X GET http://localhost:8080/api/users/1 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### Update a user
```bash
PUT /api/users/{id}
Authorization: Bearer <token>
Content-Type: application/json

{
  "email": "newemail@example.com"
}
```

**Example:**
```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newemail@example.com"
  }'
```

#### Delete a user
```bash
DELETE /api/users/{id}
Authorization: Bearer <token>
```

**Example:**
```bash
curl -X DELETE http://localhost:8080/api/users/1 \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

#### Health check
```bash
GET /health
```

## Testing the Application

### Complete Test Flow

1. **Register a new user:**
```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123"
  }'
```

2. **Login to get a token:**
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

Copy the token from the response.

3. **List all users (use the token from step 2):**
```bash
curl -X GET http://localhost:8080/api/users \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

## Configuration

### Environment Variables

You can modify these in `docker-compose.yml`:

- `DB_HOST`: Database host (default: `db`)
- `DB_PORT`: Database port (default: `5432`)
- `DB_USER`: Database user (default: `postgres`)
- `DB_PASSWORD`: Database password (default: `postgres`)
- `DB_NAME`: Database name (default: `cruddb`)
- `JWT_SECRET`: Secret key for JWT tokens (change in production!)
- `PORT`: Application port (default: `8080`)

## Database

The application uses PostgreSQL 15 running in a separate container. The database schema is automatically created on startup:

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### Accessing the Database

```bash
# Connect to PostgreSQL container
docker exec -it crud_postgres psql -U postgres -d cruddb

# View users table
SELECT * FROM users;
```

## Development

### Running without Docker

1. Install PostgreSQL locally
2. Create a database named `cruddb`
3. Set environment variables:
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=cruddb
export JWT_SECRET=your-secret-key
export PORT=8080
```

4. Run the application:
```bash
go mod download
go run main.go
```

## Troubleshooting

### Application won't start
- Ensure Docker and Docker Compose are installed and running
- Check if ports 8080 and 5432 are available
- View logs: `docker-compose logs app`

### Database connection issues
- Wait a few seconds for PostgreSQL to initialize
- Check database logs: `docker-compose logs db`
- Verify database is healthy: `docker-compose ps`

### Authentication issues
- Ensure you're using the correct token format: `Bearer <token>`
- Tokens expire after 24 hours - login again to get a new token
- Check if JWT_SECRET is set correctly

## Security Notes

⚠️ **Important for Production:**

1. Change `JWT_SECRET` to a strong, random value
2. Use environment variables or secrets management for sensitive data
3. Enable HTTPS/TLS
4. Implement rate limiting
5. Add input validation and sanitization
6. Use strong passwords and enforce password policies
7. Regular security updates for dependencies

## License

This project is provided as-is for educational and development purposes.