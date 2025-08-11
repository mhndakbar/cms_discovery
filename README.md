# CMS Discovery

A Go-based Content Management System (CMS) for managing and search fo shows.

## 🚀 Features

- **User Management**: Registration, login, and JWT authentication
- **Show Management**: Create, read, update, delete shows
- **Show Search**: Search for shows with filters
- **RESTful API**: Clean HTTP endpoints for all operations
- **Database**: PostgreSQL with migrations using Goose
- **Type Safety**: SQL code generation with sqlc
- **Testing**: Comprehensive unit tests with table-driven tests
- **Containerization**: Docker and Docker Compose setup

## 🛠️ Tech Stack

- **Language**: Go
- **Database**: PostgreSQL
- **ORM**: sqlc
- **Authentication**: JWT
- **Password Hashing**: bcrypt
- **Containerization**: Docker

## 📋 Prerequisites

- Go 1.23+
- Docker & Docker Compose
- PostgreSQL (if running locally)

## 🚀 Quick Start

### Using Docker (Recommended)

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd cms-discovery
   ```

2. **Start all services**
   ```bash
   make up
   ```
   This will:
   - Start PostgreSQL database
   - Run database migrations
   - Build and start the application

3. **Access the API**
   - API Base URL: `http://localhost:8080`
   - Database: `localhost:5433` (PostgreSQL)

### Manual Setup

1. **Install Go and PostgreSQL**
   ```bash
   # Install Go (https://golang.org/doc/install)
   # Install PostgreSQL (https://www.postgresql.org/download/)
   ```

2. **Set up environment**
   ```bash
   # Create .env file
   cp .env.example .env
   # Edit .env with your configuration
   ```
   Example:
    ```bash
      DATABASE_URL=postgres://postgres:postgres@localhost:5432/cms_discovery?sslmode=disable
      PORT=8080
      JWT_SECRET=your_jwt_secret
      JWT_ISSUER=your_jwt_issuer
   ```

3. **Set up database**
   ```bash
   # Create database
   createdb cms_discovery
   
   # Run migrations
   ./scripts/migrate.sh
   ```

4. **Run the application**
   ```bash
   go run ./cmd/api/main.go
   ```

## 📚 API Endpoints

### Authentication

#### Register User
```http
POST /v1/cms/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123",
  "role": "editor"
}
```

**Allowed Roles:**
- `editor`
- `admin`

**Response:**
```json
{
  "user_id": 1
}
```

#### Login
```http
POST /v1/cms/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### Shows (Requires Authentication)

#### Create Show
```http
POST /v1/cms/shows
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "The Future of AI",
  "description": "Exploring the latest developments in artificial intelligence",
  "type": "podcast",
  "category": "Technology",
  "language": "en",
  "duration_sec": 1800,
  "publish_date": "2024-01-15T10:00:00Z",
  "media_url": "https://example.com/audio.mp3",
  "source": "internal"
}
```

**Allowed Types:**
- `podcast`
- `documentary`

**Response:**
```json
{
  "id": 1
}
```

#### Get Show
```http
GET /v1/cms/shows/1
Authorization: Bearer <token>
```

**Response:**
```json
{
  "id": 1,
  "title": "The Future of AI",
  "description": "Exploring the latest developments in artificial intelligence",
  "type": "podcast",
  "category": "Technology",
  "language": "en",
  "duration_sec": 1800,
  "publish_date": "2024-01-15T10:00:00Z",
  "media_url": "https://example.com/audio.mp3",
  "source": "internal",
  "created_at": "2024-01-15T09:00:00Z",
  "updated_at": "2024-01-15T09:00:00Z"
}
```

#### Update Show (Partial)
```http
PATCH /v1/cms/shows/1
Authorization: Bearer <token>
Content-Type: application/json

{
  "title": "The Future of AI - Updated",
  "duration_sec": 2000
}
```

**Response:**
```json
{
  "id": 1,
  "title": "The Future of AI - Updated",
  "description": "Exploring the latest developments in artificial intelligence",
  "type": "podcast",
  "category": "Technology",
  "language": "en",
  "duration_sec": 2000,
  "publish_date": "2024-01-15T10:00:00Z",
  "media_url": "https://example.com/audio.mp3",
  "source": "internal",
  "created_at": "2024-01-15T09:00:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### Delete Show
```http
DELETE /v1/cms/shows/1
Authorization: Bearer <token>
```

**Response:**
```json
{
  "message": "show deleted successfully"
}
```

### Discovery (Public)

#### List/Search Shows
```http
GET /v1/discovery/shows?type=podcast&category=Technology&keyword=AI&language=en&limit=10&offset=0
```

**Response:**
```json
[
  {
    "id": 1,
    "title": "The Future of AI",
    "description": "Exploring the latest developments in artificial intelligence",
    "type": "podcast",
    "category": "Technology",
    "language": "en",
    "duration_sec": 1800,
    "publish_date": "2024-01-15T10:00:00Z",
    "media_url": "https://example.com/audio.mp3",
    "source": "internal",
    "created_at": "2024-01-15T09:00:00Z",
    "updated_at": "2024-01-15T09:00:00Z"
  }
]
```

**Query Parameters:**
- `type` (optional): Filter by show type (`podcast`, `documentary`)
- `category` (optional): Filter by category name
- `keyword` (optional): Search in title and description
- `language` (optional): Filter by language code
- `limit` (optional): Number of results (default: 20, max: 100)
- `offset` (optional): Number of results to skip (default: 0)

## 🗄️ Database Schema

### Users
- `id` (BIGSERIAL PRIMARY KEY)
- `email` (VARCHAR UNIQUE)
- `password_hash` (VARCHAR)
- `role` (ENUM: admin, editor)
- `created_at`, `updated_at` (TIMESTAMP)

### Shows
- `id` (BIGSERIAL PRIMARY KEY)
- `type` (ENUM: podcast, documentary)
- `title` (VARCHAR)
- `description` (TEXT)
- `category` (VARCHAR)
- `language` (VARCHAR)
- `duration` (INTEGER) - in seconds
- `publish_date` (TIMESTAMP NULL)
- `media_url` (VARCHAR)
- `source` (ENUM: internal, external)
- `created_at`, `updated_at` (TIMESTAMP)

## 🧪 Testing

Run all tests:
```bash
go test ./...
```

## 📁 Project Structure

```
cms-discovery/
├── cmd/
│   └── api/
│       └── main.go                    # Application entry point
├── internal/
│   ├── api/
│   │   ├── cms_handler.go             # CMS operations handlers
│   │   ├── discovery_handler.go       # Public discovery handlers
│   │   ├── user_handler.go            # User authentication handlers
│   │   ├── middleware.go              # Authentication middleware
│   │   └── router.go                  # HTTP routing setup
│   ├── app/
│   │   ├── show_service.go            # Show business logic
│   │   ├── show_service_test.go       # Show service tests
│   │   ├── user_service.go            # User business logic
│   │   └── user_service_test.go       # User service tests
│   ├── domain/
│   │   ├── show.go                    # Show domain model
│   │   ├── show_repository.go         # Show repository interface
│   │   ├── user.go                    # User domain model
│   │   ├── user_repository.go         # User repository interface
│   │   ├── token_service.go           # Token service interface
│   │   └── filters.go                 # Search filters
│   ├── dto/
│   │   ├── show_dto.go                # Show DTOs
│   │   └── user_dto.go                # User DTOs
│   ├── repository/
│   │   └── postgres/
│   │       ├── show_repo.go           # Show repository implementation
│   │       └── user_repo.go           # User repository implementation
│   ├── services/
│   │   ├── jwt_service.go             # JWT authentication service
│   │   ├── jwt_service_test.go        # JWT service tests
│   │   ├── password.go                # Password hashing service
│   │   └── password_test.go           # Password service tests
│   ├── db/
│   │   ├── db.go                      # Database connection
│   │   ├── models.go                  # Generated database models
│   │   ├── shows.sql.go               # Generated show queries
│   │   └── users.sql.go               # Generated user queries
│   └── config/                        # Configuration (empty)
├── db/
│   ├── queries/
│   │   ├── shows.sql                  # Show SQL queries
│   │   └── users.sql                  # User SQL queries
│   └── schema/
│       ├── 001_create_users.sql       # Users table migration
│       └── 002_create_shows.sql       # Shows table migration
├── scripts/
│   └── migrate.sh                     # Migration script
├── docker-compose.yaml                # Docker services
├── Dockerfile                         # Application container
├── Makefile                           # Build commands
├── go.mod                             # Go modules
├── go.sum                             # Go dependencies
├── sqlc.yaml                          # SQL code generation config
└── README.md                          # Project documentation
```
