# API Endpoints Documentation

Base URL: `http://localhost:3000/api/v1`

## Authentication Endpoints

### Register User
```http
POST /users/register
Content-Type: application/json

{
  "username": "string (required, min: 3, max: 50)",
  "email": "string (required, valid email)",
  "password": "string (required, min: 6)",
  "full_name": "string (required, min: 3, max: 100)",
  "role": "string (required, enum: admin|kepala_sekolah|guru|staff_tu)",
  "phone": "string (optional)"
}
```

Response (201):
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "id": 1,
    "username": "admin",
    "email": "admin@example.com",
    "full_name": "Administrator",
    "role": "admin",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### Login
```http
POST /users/login
Content-Type: application/json

{
  "email": "string (required, valid email)",
  "password": "string (required, min: 6)"
}
```

Response (200):
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": { /* user object */ },
    "token": "jwt_token_here"
  }
}
```

## User Management Endpoints

### Get All Users
```http
GET /users?page=1&per_page=10
```

Response (200):
```json
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": [ /* array of user objects */ ],
  "meta": {
    "page": 1,
    "per_page": 10,
    "total": 100,
    "total_pages": 10
  }
}
```

### Get User Profile
```http
GET /users/:id
```

### Update Profile
```http
PUT /users/:id
Content-Type: application/json

{
  "full_name": "string (required, min: 3, max: 100)",
  "phone": "string (optional)"
}
```

### Change Password
```http
PUT /users/:id/password
Content-Type: application/json

{
  "old_password": "string (required)",
  "new_password": "string (required, min: 6)"
}
```

### Delete User
```http
DELETE /users/:id
```

## Student Endpoints

### Create Student
```http
POST /students
Content-Type: application/json

{
  "nisn": "string (required, len: 10)",
  "nik": "string (required, len: 16)",
  "full_name": "string (required, min: 3, max: 100)",
  "nickname": "string (optional)",
  "gender": "string (required, enum: L|P)",
  "birth_place": "string (optional)",
  "birth_date": "string (optional, format: YYYY-MM-DD)",
  "religion": "string (optional, enum: Islam|Kristen|Katolik|Hindu|Buddha|Konghucu)",
  "address": "string (optional)",
  "phone": "string (optional)",
  "email": "string (optional, valid email)",
  "class_id": "uint (optional)",
  "status": "string (optional, enum: aktif|pindah|mutasi|alumni)",
  "admission_date": "string (optional, format: YYYY-MM-DD)",
  "parent_name": "string (required)",
  "parent_phone": "string (required)",
  "parent_job": "string (optional)",
  "parent_education": "string (optional)"
}
```

### Get All Students
```http
GET /students?page=1&per_page=10&class_id=1&gender=L&status=aktif&religion=Islam&search=john
```

Query Parameters:
- `page` - Page number (default: 1)
- `per_page` - Items per page (default: 10, max: 100)
- `class_id` - Filter by class ID
- `gender` - Filter by gender (L/P)
- `status` - Filter by status (aktif/pindah/mutasi/alumni)
- `religion` - Filter by religion
- `search` - Search by name, NISN, or NIK

### Get Student by ID
```http
GET /students/:id
```

### Update Student
```http
PUT /students/:id
Content-Type: application/json

{
  "full_name": "string (required, min: 3, max: 100)",
  "nickname": "string (optional)",
  "gender": "string (required, enum: L|P)",
  "birth_place": "string (optional)",
  "birth_date": "string (optional, format: YYYY-MM-DD)",
  "religion": "string (optional)",
  "address": "string (optional)",
  "phone": "string (optional)",
  "email": "string (optional)",
  "class_id": "uint (optional)",
  "status": "string (optional)",
  "parent_name": "string (required)",
  "parent_phone": "string (required)",
  "parent_job": "string (optional)",
  "parent_education": "string (optional)"
}
```

### Delete Student
```http
DELETE /students/:id
```

## Teacher Endpoints

### Create Teacher
```http
POST /teachers
Content-Type: application/json

{
  "nip": "string (optional)",
  "nuptk": "string (optional)",
  "nik": "string (required, len: 16)",
  "user_id": "uint (optional)",
  "full_name": "string (required, min: 3, max: 100)",
  "gender": "string (required, enum: L|P)",
  "birth_place": "string (optional)",
  "birth_date": "string (optional, format: YYYY-MM-DD)",
  "religion": "string (optional, enum: Islam|Kristen|Katolik|Hindu|Buddha|Konghucu)",
  "address": "string (optional)",
  "phone": "string (required)",
  "email": "string (optional, valid email)",
  "education_level": "string (optional)",
  "major": "string (optional)",
  "certification": "string (optional)",
  "employment_status": "string (optional, enum: PNS|PPPK|GTY|GTT|Honorer)",
  "join_date": "string (optional, format: YYYY-MM-DD)"
}
```

### Get All Teachers
```http
GET /teachers?page=1&per_page=10&user_id=1&gender=L&employment_status=PNS&is_active=true&religion=Islam&search=john
```

Query Parameters:
- `page` - Page number
- `per_page` - Items per page
- `user_id` - Filter by user ID
- `gender` - Filter by gender
- `employment_status` - Filter by employment status
- `is_active` - Filter by active status
- `religion` - Filter by religion
- `search` - Search by name, NIP, or NIK

### Get Teacher by ID
```http
GET /teachers/:id
```

### Update Teacher
```http
PUT /teachers/:id
Content-Type: application/json

{
  "full_name": "string (required)",
  "gender": "string (required)",
  "birth_place": "string (optional)",
  "birth_date": "string (optional)",
  "religion": "string (optional)",
  "address": "string (optional)",
  "phone": "string (required)",
  "email": "string (optional)",
  "education_level": "string (optional)",
  "major": "string (optional)",
  "certification": "string (optional)",
  "employment_status": "string (optional)",
  "is_active": "bool"
}
```

### Delete Teacher
```http
DELETE /teachers/:id
```

## Class Endpoints

### Create Class
```http
POST /classes
Content-Type: application/json

{
  "name": "string (required, min: 1, max: 50)",
  "level": "int (required, min: 1, max: 6)",
  "academic_year": "string (required)",
  "semester": "string (required, enum: 1|2)",
  "homeroom_teacher_id": "uint (optional)",
  "capacity": "int (optional, min: 1, max: 50)",
  "room": "string (optional)"
}
```

### Get All Classes
```http
GET /classes?page=1&per_page=10&level=1&academic_year=2024/2025&semester=1&homeroom_teacher_id=5&is_active=true&search=A
```

Query Parameters:
- `page` - Page number
- `per_page` - Items per page
- `level` - Filter by level (1-6)
- `academic_year` - Filter by academic year
- `semester` - Filter by semester
- `homeroom_teacher_id` - Filter by homeroom teacher
- `is_active` - Filter by active status
- `search` - Search by class name

### Get Class by ID
```http
GET /classes/:id
```

### Update Class
```http
PUT /classes/:id
Content-Type: application/json

{
  "name": "string (required)",
  "homeroom_teacher_id": "uint (optional)",
  "capacity": "int (optional)",
  "room": "string (optional)",
  "is_active": "bool"
}
```

### Delete Class
```http
DELETE /classes/:id
```

## Subject Endpoints

### Create Subject
```http
POST /subjects
Content-Type: application/json

{
  "code": "string (required, min: 2, max: 20)",
  "name": "string (required, min: 3, max: 100)",
  "category": "string (optional, enum: wajib|muatan_lokal|ekstrakurikuler)",
  "kkm": "float64 (optional, min: 0, max: 100)",
  "hours_per_week": "int (optional, min: 1, max: 10)",
  "curriculum": "string (optional, enum: K13|Merdeka)",
  "description": "string (optional)"
}
```

### Get All Subjects
```http
GET /subjects?page=1&per_page=10&category=wajib&curriculum=K13&is_active=true&search=matematika
```

Query Parameters:
- `page` - Page number
- `per_page` - Items per page
- `category` - Filter by category
- `curriculum` - Filter by curriculum
- `is_active` - Filter by active status
- `search` - Search by code or name

### Get Subject by ID
```http
GET /subjects/:id
```

### Update Subject
```http
PUT /subjects/:id
Content-Type: application/json

{
  "name": "string (required)",
  "category": "string (optional)",
  "kkm": "float64 (optional)",
  "hours_per_week": "int (optional)",
  "curriculum": "string (optional)",
  "description": "string (optional)",
  "is_active": "bool"
}
```

### Delete Subject
```http
DELETE /subjects/:id
```

## Error Responses

### 400 Bad Request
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

### 401 Unauthorized
```json
{
  "success": false,
  "message": "Login failed",
  "error": "Invalid email or password"
}
```

### 404 Not Found
```json
{
  "success": false,
  "message": "Resource not found",
  "error": "User with ID 123 not found"
}
```

### 500 Internal Server Error
```json
{
  "success": false,
  "message": "Internal server error",
  "error": "Database connection failed"
}
```
