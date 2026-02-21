# HTTP Handlers Documentation

## Overview
HTTP handlers untuk SIAKAD backend menggunakan Fiber framework. Semua handlers mengikuti pattern yang konsisten dengan dependency injection, validasi, pagination, dan filter support.

## Structure

```
internal/delivery/http/
├── user_handler.go       # User authentication & management
├── student_handler.go    # Student CRUD operations
├── teacher_handler.go    # Teacher CRUD operations
├── class_handler.go      # Class CRUD operations
├── subject_handler.go    # Subject CRUD operations
└── routes.go            # Route definitions
```

## Handlers

### 1. User Handler

**Endpoints:**
- `POST /api/v1/users/register` - Register new user
- `POST /api/v1/users/login` - User login
- `GET /api/v1/users` - Get all users (with pagination)
- `GET /api/v1/users/:id` - Get user profile
- `PUT /api/v1/users/:id` - Update user profile
- `PUT /api/v1/users/:id/password` - Change password
- `DELETE /api/v1/users/:id` - Delete user

**Query Parameters (GetAll):**
- `page` - Page number (default: 1)
- `per_page` - Items per page (default: 10, max: 100)

### 2. Student Handler

**Endpoints:**
- `POST /api/v1/students` - Create new student
- `GET /api/v1/students` - Get all students (with pagination & filters)
- `GET /api/v1/students/:id` - Get student by ID
- `PUT /api/v1/students/:id` - Update student
- `DELETE /api/v1/students/:id` - Delete student

**Query Parameters (GetAll):**
- `page` - Page number (default: 1)
- `per_page` - Items per page (default: 10, max: 100)
- `class_id` - Filter by class ID
- `gender` - Filter by gender (L/P)
- `status` - Filter by status (aktif/pindah/mutasi/alumni)
- `religion` - Filter by religion
- `search` - Search by name, NISN, or NIK

### 3. Teacher Handler

**Endpoints:**
- `POST /api/v1/teachers` - Create new teacher
- `GET /api/v1/teachers` - Get all teachers (with pagination & filters)
- `GET /api/v1/teachers/:id` - Get teacher by ID
- `PUT /api/v1/teachers/:id` - Update teacher
- `DELETE /api/v1/teachers/:id` - Delete teacher

**Query Parameters (GetAll):**
- `page` - Page number (default: 1)
- `per_page` - Items per page (default: 10, max: 100)
- `user_id` - Filter by user ID
- `gender` - Filter by gender (L/P)
- `employment_status` - Filter by status (PNS/PPPK/GTY/GTT/Honorer)
- `is_active` - Filter by active status (true/false)
- `religion` - Filter by religion
- `search` - Search by name, NIP, or NIK

### 4. Class Handler

**Endpoints:**
- `POST /api/v1/classes` - Create new class
- `GET /api/v1/classes` - Get all classes (with pagination & filters)
- `GET /api/v1/classes/:id` - Get class by ID
- `PUT /api/v1/classes/:id` - Update class
- `DELETE /api/v1/classes/:id` - Delete class

**Query Parameters (GetAll):**
- `page` - Page number (default: 1)
- `per_page` - Items per page (default: 10, max: 100)
- `level` - Filter by level (1-6)
- `academic_year` - Filter by academic year
- `semester` - Filter by semester (1/2)
- `homeroom_teacher_id` - Filter by homeroom teacher ID
- `is_active` - Filter by active status (true/false)
- `search` - Search by class name

### 5. Subject Handler

**Endpoints:**
- `POST /api/v1/subjects` - Create new subject
- `GET /api/v1/subjects` - Get all subjects (with pagination & filters)
- `GET /api/v1/subjects/:id` - Get subject by ID
- `PUT /api/v1/subjects/:id` - Update subject
- `DELETE /api/v1/subjects/:id` - Delete subject

**Query Parameters (GetAll):**
- `page` - Page number (default: 1)
- `per_page` - Items per page (default: 10, max: 100)
- `category` - Filter by category (wajib/muatan_lokal/ekstrakurikuler)
- `curriculum` - Filter by curriculum (K13/Merdeka)
- `is_active` - Filter by active status (true/false)
- `search` - Search by code or name

## Response Format

### Success Response
```json
{
  "success": true,
  "message": "Operation successful",
  "data": {...}
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error message",
  "error": "Detailed error"
}
```

### Paginated Response
```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": [...],
  "meta": {
    "page": 1,
    "per_page": 10,
    "total": 100,
    "total_pages": 10
  }
}
```

## HTTP Status Codes

- `200 OK` - Successful GET/PUT operations
- `201 Created` - Successful POST operations
- `400 Bad Request` - Invalid request body or validation errors
- `401 Unauthorized` - Authentication failed
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

## Validation

All handlers use `pkg/validator` for request validation. Validation errors are returned in a structured format:

```json
{
  "success": false,
  "message": "Validation failed",
  "error": {
    "Email": "Invalid email format",
    "Password": "Password must be at least 6 characters"
  }
}
```

## Usage Example

### Initialize Handlers

```go
import (
    "siakad-backend/internal/delivery/http"
    "github.com/gofiber/fiber/v2"
)

func main() {
    app := fiber.New()
    
    // Initialize usecases (assuming they're already created)
    handlers := http.NewHandlers(
        userUsecase,
        studentUsecase,
        teacherUsecase,
        classUsecase,
        subjectUsecase,
    )
    
    // Setup routes
    http.SetupRoutes(app, handlers)
    
    app.Listen(":3000")
}
```

### Example Request

```bash
# Register user
curl -X POST http://localhost:3000/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@example.com",
    "password": "password123",
    "full_name": "Administrator",
    "role": "admin"
  }'

# Get students with filters
curl "http://localhost:3000/api/v1/students?page=1&per_page=20&class_id=5&status=aktif"

# Create subject
curl -X POST http://localhost:3000/api/v1/subjects \
  -H "Content-Type: application/json" \
  -d '{
    "code": "MTK101",
    "name": "Matematika",
    "category": "wajib",
    "kkm": 75.0,
    "hours_per_week": 4,
    "curriculum": "K13"
  }'
```

## Features

### ✅ Dependency Injection
All handlers accept usecase as dependency through constructor injection.

### ✅ Request Validation
Uses `validator` package with struct tags for comprehensive validation.

### ✅ Proper JSON Response
Consistent response format using `pkg/response`.

### ✅ Error Handling
Proper HTTP status codes for different error scenarios.

### ✅ Pagination Support
All GetAll endpoints support pagination via query parameters.

### ✅ Filter Support
GetAll endpoints support multiple filters via query parameters.

### ✅ Clean Code
Following Go best practices and clean architecture principles.
