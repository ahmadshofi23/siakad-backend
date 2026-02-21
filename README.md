# SIAKAD Backend API

Backend application for SIAKAD (Sistem Informasi Akademik Sekolah Dasar) built with Golang, Clean Architecture, and MySQL.

## 🚀 Features

### Phase 1 - Core Features
- ✅ Authentication & Authorization (JWT)
- ✅ User Management (Multi-role: Admin, Kepala Sekolah, Guru, Staff TU)
- ✅ Student Management (CRUD + Filters)
- ✅ Teacher Management (CRUD + Filters)
- ✅ Class Management (CRUD + Filters)
- ✅ Subject Management (CRUD + Filters)

## 🏗️ Architecture

This project follows **Clean Architecture** principles:

```
backend/
├── cmd/api/                    # Application entry point
├── internal/
│   ├── domain/                # Business entities & interfaces
│   ├── usecase/               # Business logic
│   ├── repository/            # Data access layer
│   ├── delivery/http/         # HTTP handlers (Controllers)
│   ├── middleware/            # HTTP middleware
│   └── infrastructure/        # External services (DB, Config)
├── pkg/                       # Shared utilities
└── migrations/                # Database migrations
```

## 🛠️ Tech Stack

- **Language:** Go 1.26+
- **Framework:** Fiber v2
- **ORM:** GORM
- **Database:** MySQL 8.0
- **Authentication:** JWT (golang-jwt/jwt)
- **Validation:** go-playground/validator
- **Configuration:** godotenv

## 📋 Prerequisites

- Go 1.21 or higher
- MySQL 8.0
- XAMPP (for local MySQL)

## 🚦 Getting Started

### 1. Clone & Navigate
```bash
cd /Users/mac/Documents/WEBSITE/SIAKAD/backend
```

### 2. Install Dependencies
```bash
go mod download
```

### 3. Setup Environment
```bash
cp .env.example .env
```

Edit `.env` with your configuration:
```env
APP_PORT=8080
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=siakad_sd
JWT_SECRET=your-secret-key
```

### 4. Run Database Migrations

Start XAMPP MySQL, then run migrations:

```bash
# Login to MySQL
mysql -u root -p

# Create database
CREATE DATABASE siakad_sd;
USE siakad_sd;

# Run migrations
source migrations/001_create_users_table.sql;
source migrations/002_create_classes_table.sql;
source migrations/003_create_teachers_table.sql;
source migrations/004_create_students_table.sql;
source migrations/005_create_subjects_table.sql;
source migrations/006_create_class_subjects_table.sql;
```

### 5. Run Application
```bash
go run cmd/api/main.go
```

Server will start on `http://localhost:8080`

## 📚 API Documentation

### Base URL
```
http://localhost:8080/api/v1
```

### Authentication Endpoints

#### Register
```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "admin",
  "email": "admin@siakad.com",
  "password": "admin123",
  "full_name": "Administrator",
  "role": "admin",
  "phone": "08123456789"
}
```

#### Login
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "admin@siakad.com",
  "password": "admin123"
}
```

Response:
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": { ... },
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc..."
  }
}
```

### Protected Endpoints

All endpoints below require `Authorization: Bearer {token}` header.

#### Users
- `GET /api/v1/users` - Get all users (paginated)
- `GET /api/v1/users/profile` - Get current user profile
- `PUT /api/v1/users/profile` - Update profile
- `PUT /api/v1/users/change-password` - Change password
- `DELETE /api/v1/users/:id` - Delete user (Admin only)

#### Students
- `POST /api/v1/students` - Create student
- `GET /api/v1/students` - Get all students (with filters)
- `GET /api/v1/students/:id` - Get student by ID
- `PUT /api/v1/students/:id` - Update student
- `DELETE /api/v1/students/:id` - Delete student

**Filters:**
- `?class_id=1`
- `?status=aktif`
- `?gender=L`
- `?religion=Islam`
- `?search=nama`
- `?page=1&per_page=10`

#### Teachers
- `POST /api/v1/teachers` - Create teacher
- `GET /api/v1/teachers` - Get all teachers (with filters)
- `GET /api/v1/teachers/:id` - Get teacher by ID
- `PUT /api/v1/teachers/:id` - Update teacher
- `DELETE /api/v1/teachers/:id` - Delete teacher

**Filters:**
- `?employment_status=PNS`
- `?is_active=true`
- `?gender=P`
- `?search=nama`

#### Classes
- `POST /api/v1/classes` - Create class
- `GET /api/v1/classes` - Get all classes (with filters)
- `GET /api/v1/classes/:id` - Get class by ID
- `PUT /api/v1/classes/:id` - Update class
- `DELETE /api/v1/classes/:id` - Delete class

**Filters:**
- `?level=1`
- `?academic_year=2024/2025`
- `?semester=1`
- `?is_active=true`

#### Subjects
- `POST /api/v1/subjects` - Create subject
- `GET /api/v1/subjects` - Get all subjects (with filters)
- `GET /api/v1/subjects/:id` - Get subject by ID
- `PUT /api/v1/subjects/:id` - Update subject
- `DELETE /api/v1/subjects/:id` - Delete subject

**Filters:**
- `?category=wajib`
- `?curriculum=K13`
- `?is_active=true`

## 🔐 Authentication & Authorization

### Roles
- `admin` - Full access
- `kepala_sekolah` - School principal access
- `guru` - Teacher access
- `staff_tu` - Administration staff access

### JWT Token
- **Access Token:** Expires in 24 hours
- **Refresh Token:** Expires in 7 days

### Role-Based Access Control (RBAC)

Some endpoints are protected by role:
```go
// Only admin can delete users
router.Delete("/users/:id", 
    middleware.AuthMiddleware(),
    middleware.RoleMiddleware("admin"),
    handler.DeleteUser,
)
```

## 📊 Response Format

### Success Response
```json
{
  "success": true,
  "message": "Operation successful",
  "data": { ... }
}
```

### Paginated Response
```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": [ ... ],
  "meta": {
    "page": 1,
    "per_page": 10,
    "total": 100,
    "total_pages": 10
  }
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error message",
  "error": { ... }
}
```

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/usecase/...
```

## 📁 Project Structure Details

### Domain Layer (`internal/domain/`)
Contains business entities and interfaces:
- `user.go` - User entity & interfaces
- `student.go` - Student entity & interfaces
- `teacher.go` - Teacher entity & interfaces
- `class.go` - Class entity & interfaces
- `subject.go` - Subject entity & interfaces

### Usecase Layer (`internal/usecase/`)
Business logic implementation:
- Input validation
- Business rules
- Orchestration between repositories

### Repository Layer (`internal/repository/`)
Data access implementation:
- GORM operations
- Query building
- Pagination & filtering

### Delivery Layer (`internal/delivery/http/`)
HTTP handlers:
- Request parsing
- Response formatting
- Error handling

## 🔧 Development

### Run with hot reload (using Air)
```bash
# Install Air
go install github.com/cosmtrek/air@latest

# Run with hot reload
air
```

### Format code
```bash
go fmt ./...
```

### Lint code
```bash
golangci-lint run
```

## 📝 Database Migrations

Migrations are located in `migrations/` directory. Run them in order:
1. `001_create_users_table.sql`
2. `002_create_classes_table.sql`
3. `003_create_teachers_table.sql`
4. `004_create_students_table.sql`
5. `005_create_subjects_table.sql`
6. `006_create_class_subjects_table.sql`

## 🚀 Deployment

### Build for production
```bash
go build -o bin/siakad-api cmd/api/main.go
```

### Run production binary
```bash
./bin/siakad-api
```

## 📦 Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_NAME` | Application name | SIAKAD Backend |
| `APP_ENV` | Environment (development/production) | development |
| `APP_PORT` | Server port | 8080 |
| `DB_HOST` | Database host | localhost |
| `DB_PORT` | Database port | 3306 |
| `DB_USER` | Database user | root |
| `DB_PASSWORD` | Database password | |
| `DB_NAME` | Database name | siakad_sd |
| `JWT_SECRET` | JWT secret key | (required) |
| `JWT_EXPIRATION` | Access token expiration | 24h |
| `JWT_REFRESH_EXPIRATION` | Refresh token expiration | 168h |
| `CORS_ALLOWED_ORIGINS` | Allowed CORS origins | http://localhost:3000 |

## 👥 Default Users

After running migrations, you can login with:
- **Username:** admin
- **Email:** admin@siakad.com
- **Password:** admin123

## 📞 Support

For issues or questions, please contact the development team.

## 📄 License

Proprietary - All rights reserved

---

**Made with ❤️ for Indonesian Education**
