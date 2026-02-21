# Quick Start Guide - HTTP Handlers

## 🚀 Quick Setup (3 Steps)

### Step 1: Initialize Handlers

```go
import "siakad-backend/internal/delivery/http"

handlers := http.NewHandlers(
    userUsecase,
    studentUsecase,
    teacherUsecase,
    classUsecase,
    subjectUsecase,
)
```

### Step 2: Setup Routes

```go
app := fiber.New()
http.SetupRoutes(app, handlers)
```

### Step 3: Start Server

```go
app.Listen(":3000")
```

## 📌 Quick Examples

### Register User
```bash
curl -X POST http://localhost:3000/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@example.com",
    "password": "password123",
    "full_name": "Administrator",
    "role": "admin"
  }'
```

### Login
```bash
curl -X POST http://localhost:3000/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "password123"
  }'
```

### Create Student
```bash
curl -X POST http://localhost:3000/api/v1/students \
  -H "Content-Type: application/json" \
  -d '{
    "nisn": "1234567890",
    "nik": "1234567890123456",
    "full_name": "John Doe",
    "gender": "L",
    "parent_name": "Jane Doe",
    "parent_phone": "081234567890"
  }'
```

### Get All Students (with filters)
```bash
curl "http://localhost:3000/api/v1/students?page=1&per_page=20&status=aktif&class_id=5"
```

### Create Teacher
```bash
curl -X POST http://localhost:3000/api/v1/teachers \
  -H "Content-Type: application/json" \
  -d '{
    "nik": "1234567890123456",
    "full_name": "John Teacher",
    "gender": "L",
    "phone": "081234567890"
  }'
```

### Create Class
```bash
curl -X POST http://localhost:3000/api/v1/classes \
  -H "Content-Type: application/json" \
  -d '{
    "name": "1A",
    "level": 1,
    "academic_year": "2024/2025",
    "semester": "1",
    "capacity": 30
  }'
```

### Create Subject
```bash
curl -X POST http://localhost:3000/api/v1/subjects \
  -H "Content-Type: application/json" \
  -d '{
    "code": "MTK101",
    "name": "Matematika",
    "category": "wajib",
    "kkm": 75.0,
    "hours_per_week": 4
  }'
```

## 🎯 All Available Endpoints

### Users
- `POST /api/v1/users/register` - Register
- `POST /api/v1/users/login` - Login
- `GET /api/v1/users` - Get all
- `GET /api/v1/users/:id` - Get by ID
- `PUT /api/v1/users/:id` - Update
- `PUT /api/v1/users/:id/password` - Change password
- `DELETE /api/v1/users/:id` - Delete

### Students
- `POST /api/v1/students` - Create
- `GET /api/v1/students` - Get all
- `GET /api/v1/students/:id` - Get by ID
- `PUT /api/v1/students/:id` - Update
- `DELETE /api/v1/students/:id` - Delete

### Teachers
- `POST /api/v1/teachers` - Create
- `GET /api/v1/teachers` - Get all
- `GET /api/v1/teachers/:id` - Get by ID
- `PUT /api/v1/teachers/:id` - Update
- `DELETE /api/v1/teachers/:id` - Delete

### Classes
- `POST /api/v1/classes` - Create
- `GET /api/v1/classes` - Get all
- `GET /api/v1/classes/:id` - Get by ID
- `PUT /api/v1/classes/:id` - Update
- `DELETE /api/v1/classes/:id` - Delete

### Subjects
- `POST /api/v1/subjects` - Create
- `GET /api/v1/subjects` - Get all
- `GET /api/v1/subjects/:id` - Get by ID
- `PUT /api/v1/subjects/:id` - Update
- `DELETE /api/v1/subjects/:id` - Delete

## 📝 Common Query Parameters

All `GET /api/v1/{resource}` endpoints support:
- `page` - Page number (default: 1)
- `per_page` - Items per page (default: 10, max: 100)

### Additional Filters

**Students:**
- `class_id`, `gender`, `status`, `religion`, `search`

**Teachers:**
- `user_id`, `gender`, `employment_status`, `is_active`, `religion`, `search`

**Classes:**
- `level`, `academic_year`, `semester`, `homeroom_teacher_id`, `is_active`, `search`

**Subjects:**
- `category`, `curriculum`, `is_active`, `search`

## ✅ Response Format

### Success
```json
{
  "success": true,
  "message": "Operation successful",
  "data": { /* your data */ }
}
```

### Success with Pagination
```json
{
  "success": true,
  "message": "Data retrieved",
  "data": [ /* array */ ],
  "meta": {
    "page": 1,
    "per_page": 10,
    "total": 100,
    "total_pages": 10
  }
}
```

### Error
```json
{
  "success": false,
  "message": "Error message",
  "error": "Detailed error"
}
```

## 📚 More Info

- **Full Documentation:** See `README.md`
- **API Reference:** See `API_ENDPOINTS.md`
- **Implementation Details:** See `SUMMARY.md`
- **Integration Example:** See `example_main.go`
