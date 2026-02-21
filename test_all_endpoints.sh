#!/bin/bash

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api/v1"

echo "======================================"
echo "SIAKAD API - COMPREHENSIVE TESTING"
echo "======================================"
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

pass_count=0
fail_count=0

test_endpoint() {
    local name=$1
    local method=$2
    local endpoint=$3
    local data=$4
    local headers=$5
    local expected_code=$6
    
    echo -n "Testing: $name ... "
    
    if [ -z "$headers" ]; then
        response=$(curl -s -w "\n%{http_code}" -X $method "$API_URL$endpoint" -H "Content-Type: application/json" -d "$data")
    else
        response=$(curl -s -w "\n%{http_code}" -X $method "$API_URL$endpoint" -H "Content-Type: application/json" -H "$headers" -d "$data")
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -eq "$expected_code" ]; then
        echo -e "${GREEN}✓ PASS${NC} (HTTP $http_code)"
        ((pass_count++))
        return 0
    else
        echo -e "${RED}✗ FAIL${NC} (Expected: $expected_code, Got: $http_code)"
        echo "Response: $body"
        ((fail_count++))
        return 1
    fi
}

echo "=== 1. HEALTH CHECK ==="
test_endpoint "Health Check" "GET" "/" "" "" 200
echo ""

echo "=== 2. AUTHENTICATION TESTS ==="

# Test Register
test_endpoint "Register New User" "POST" "/auth/register" '{
  "username": "guru1",
  "email": "guru1@siakad.com",
  "password": "password123",
  "full_name": "Budi Guru",
  "role": "guru",
  "phone": "081234567890"
}' "" 201

# Test Login
echo -n "Login Admin ... "
login_response=$(curl -s -X POST "$API_URL/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@siakad.com","password":"admin123"}')

TOKEN=$(echo $login_response | python3 -c "import sys, json; print(json.load(sys.stdin)['data']['access_token'])" 2>/dev/null)

if [ -z "$TOKEN" ]; then
    echo -e "${RED}✗ FAIL${NC} - Could not get token"
    ((fail_count++))
else
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass_count++))
fi

# Test Login with wrong password
test_endpoint "Login - Wrong Password" "POST" "/auth/login" '{
  "email": "admin@siakad.com",
  "password": "wrongpassword"
}' "" 400

# Test Login with invalid email
test_endpoint "Login - Invalid Email" "POST" "/auth/login" '{
  "email": "notexist@siakad.com",
  "password": "password123"
}' "" 400

echo ""
echo "=== 3. USER ENDPOINTS ==="

# Get all users
test_endpoint "Get All Users" "GET" "/users?page=1&per_page=10" "" "Authorization: Bearer $TOKEN" 200

# Get user profile
test_endpoint "Get User Profile" "GET" "/users/1" "" "Authorization: Bearer $TOKEN" 200

# Update profile
test_endpoint "Update Profile" "PUT" "/users/1" '{
  "full_name": "Administrator Updated",
  "phone": "081999999999"
}' "Authorization: Bearer $TOKEN" 200

# Change password
test_endpoint "Change Password" "PUT" "/users/1/password" '{
  "old_password": "admin123",
  "new_password": "newpassword123"
}' "Authorization: Bearer $TOKEN" 200

# Change back to original password
test_endpoint "Change Password Back" "PUT" "/users/1/password" '{
  "old_password": "newpassword123",
  "new_password": "admin123"
}' "Authorization: Bearer $TOKEN" 200

echo ""
echo "=== 4. CLASS ENDPOINTS ==="

# Create class
echo -n "Create Class 1A ... "
class_response=$(curl -s -X POST "$API_URL/classes" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "1A",
    "level": 1,
    "academic_year": "2024/2025",
    "semester": "1",
    "capacity": 30,
    "room": "Ruang 101"
  }')

CLASS_ID=$(echo $class_response | python3 -c "import sys, json; print(json.load(sys.stdin)['data']['id'])" 2>/dev/null)

if [ -z "$CLASS_ID" ]; then
    # Might already exist, try to get it
    CLASS_ID=1
    echo -e "${YELLOW}⚠ Using existing${NC}"
else
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass_count++))
fi

# Get all classes
test_endpoint "Get All Classes" "GET" "/classes?page=1&per_page=10" "" "Authorization: Bearer $TOKEN" 200

# Get class by ID
test_endpoint "Get Class by ID" "GET" "/classes/$CLASS_ID" "" "Authorization: Bearer $TOKEN" 200

# Update class
test_endpoint "Update Class" "PUT" "/classes/$CLASS_ID" '{
  "name": "1A Updated",
  "capacity": 35,
  "room": "Ruang 101",
  "is_active": true
}' "Authorization: Bearer $TOKEN" 200

# Filter classes
test_endpoint "Filter Classes by Level" "GET" "/classes?level=1" "" "Authorization: Bearer $TOKEN" 200

echo ""
echo "=== 5. TEACHER ENDPOINTS ==="

# Create teacher
echo -n "Create Teacher ... "
teacher_response=$(curl -s -X POST "$API_URL/teachers" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "nip": "199001012015011001",
    "nik": "3201011990010001",
    "full_name": "Andi Wijaya, S.Pd",
    "gender": "L",
    "birth_place": "Jakarta",
    "birth_date": "1990-01-01",
    "religion": "Islam",
    "address": "Jl. Test No. 1",
    "phone": "081234567890",
    "email": "andi@siakad.com",
    "education_level": "S1",
    "major": "PGSD",
    "employment_status": "GTY",
    "join_date": "2015-01-01"
  }')

TEACHER_ID=$(echo $teacher_response | python3 -c "import sys, json; print(json.load(sys.stdin)['data']['id'])" 2>/dev/null)

if [ -z "$TEACHER_ID" ]; then
    TEACHER_ID=1
    echo -e "${YELLOW}⚠ Using existing${NC}"
else
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass_count++))
fi

# Get all teachers
test_endpoint "Get All Teachers" "GET" "/teachers?page=1&per_page=10" "" "Authorization: Bearer $TOKEN" 200

# Get teacher by ID
test_endpoint "Get Teacher by ID" "GET" "/teachers/$TEACHER_ID" "" "Authorization: Bearer $TOKEN" 200

# Update teacher
test_endpoint "Update Teacher" "PUT" "/teachers/$TEACHER_ID" '{
  "full_name": "Andi Wijaya Updated, S.Pd",
  "gender": "L",
  "phone": "081234567890",
  "address": "Jl. Updated No. 1",
  "education_level": "S1",
  "major": "PGSD",
  "employment_status": "GTY",
  "is_active": true
}' "Authorization: Bearer $TOKEN" 200

# Filter teachers
test_endpoint "Filter Teachers by Gender" "GET" "/teachers?gender=L" "" "Authorization: Bearer $TOKEN" 200

echo ""
echo "=== 6. STUDENT ENDPOINTS ==="

# Create student
echo -n "Create Student ... "
student_response=$(curl -s -X POST "$API_URL/students" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "nisn": "0012345679",
    "nik": "3201012010010002",
    "full_name": "Siti Aisyah",
    "nickname": "Siti",
    "gender": "P",
    "birth_place": "Bandung",
    "birth_date": "2010-05-15",
    "religion": "Islam",
    "address": "Jl. Siswa No. 2",
    "phone": "081234567891",
    "email": "siti@example.com",
    "class_id": '$CLASS_ID',
    "status": "aktif",
    "admission_date": "2024-07-15",
    "parent_name": "Bu Siti",
    "parent_phone": "081234567892",
    "parent_job": "Guru",
    "parent_education": "S1"
  }')

STUDENT_ID=$(echo $student_response | python3 -c "import sys, json; print(json.load(sys.stdin)['data']['id'])" 2>/dev/null)

if [ -z "$STUDENT_ID" ]; then
    STUDENT_ID=1
    echo -e "${YELLOW}⚠ Using existing${NC}"
else
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass_count++))
fi

# Get all students
test_endpoint "Get All Students" "GET" "/students?page=1&per_page=10" "" "Authorization: Bearer $TOKEN" 200

# Get student by ID
test_endpoint "Get Student by ID" "GET" "/students/$STUDENT_ID" "" "Authorization: Bearer $TOKEN" 200

# Update student
test_endpoint "Update Student" "PUT" "/students/$STUDENT_ID" '{
  "full_name": "Siti Aisyah Updated",
  "nickname": "Siti",
  "gender": "P",
  "birth_place": "Bandung",
  "birth_date": "2010-05-15",
  "religion": "Islam",
  "address": "Jl. Updated No. 2",
  "phone": "081234567891",
  "email": "siti@example.com",
  "class_id": '$CLASS_ID',
  "status": "aktif",
  "parent_name": "Bu Siti",
  "parent_phone": "081234567892",
  "parent_job": "Guru",
  "parent_education": "S1"
}' "Authorization: Bearer $TOKEN" 200

# Filter students
test_endpoint "Filter Students by Class" "GET" "/students?class_id=$CLASS_ID" "" "Authorization: Bearer $TOKEN" 200
test_endpoint "Filter Students by Gender" "GET" "/students?gender=P" "" "Authorization: Bearer $TOKEN" 200
test_endpoint "Filter Students by Status" "GET" "/students?status=aktif" "" "Authorization: Bearer $TOKEN" 200

echo ""
echo "=== 7. SUBJECT ENDPOINTS ==="

# Get all subjects
test_endpoint "Get All Subjects" "GET" "/subjects?page=1&per_page=10" "" "Authorization: Bearer $TOKEN" 200

# Create subject
echo -n "Create Subject ... "
subject_response=$(curl -s -X POST "$API_URL/subjects" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "ING",
    "name": "Bahasa Inggris",
    "category": "muatan_lokal",
    "kkm": 70,
    "hours_per_week": 2,
    "curriculum": "K13",
    "description": "Bahasa Inggris untuk SD"
  }')

SUBJECT_ID=$(echo $subject_response | python3 -c "import sys, json; print(json.load(sys.stdin)['data']['id'])" 2>/dev/null)

if [ -z "$SUBJECT_ID" ]; then
    SUBJECT_ID=1
    echo -e "${YELLOW}⚠ Using existing${NC}"
else
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass_count++))
fi

# Get subject by ID
test_endpoint "Get Subject by ID" "GET" "/subjects/$SUBJECT_ID" "" "Authorization: Bearer $TOKEN" 200

# Update subject
test_endpoint "Update Subject" "PUT" "/subjects/$SUBJECT_ID" '{
  "name": "Bahasa Inggris Updated",
  "category": "muatan_lokal",
  "kkm": 75,
  "hours_per_week": 3,
  "curriculum": "K13",
  "description": "Updated description",
  "is_active": true
}' "Authorization: Bearer $TOKEN" 200

# Filter subjects
test_endpoint "Filter Subjects by Category" "GET" "/subjects?category=wajib" "" "Authorization: Bearer $TOKEN" 200
test_endpoint "Filter Subjects by Curriculum" "GET" "/subjects?curriculum=K13" "" "Authorization: Bearer $TOKEN" 200

echo ""
echo "=== 8. VALIDATION TESTS ==="

# Invalid email format
test_endpoint "Register - Invalid Email" "POST" "/auth/register" '{
  "username": "test",
  "email": "invalid-email",
  "password": "password123",
  "full_name": "Test User",
  "role": "guru"
}' "" 400

# Missing required field
test_endpoint "Create Student - Missing NISN" "POST" "/students" '{
  "nik": "1234567890123456",
  "full_name": "Test Student",
  "gender": "L",
  "parent_name": "Parent",
  "parent_phone": "081234567890"
}' "Authorization: Bearer $TOKEN" 400

# Invalid gender
test_endpoint "Create Student - Invalid Gender" "POST" "/students" '{
  "nisn": "9999999999",
  "nik": "9999999999999999",
  "full_name": "Test Student",
  "gender": "X",
  "parent_name": "Parent",
  "parent_phone": "081234567890"
}' "Authorization: Bearer $TOKEN" 400

echo ""
echo "=== 9. AUTHORIZATION TESTS ==="

# Access without token
test_endpoint "Get Students - No Token" "GET" "/students" "" "" 401

# Invalid token
test_endpoint "Get Students - Invalid Token" "GET" "/students" "" "Authorization: Bearer invalid-token" 401

echo ""
echo "=== 10. PAGINATION TESTS ==="

test_endpoint "Pagination - Page 1, Per Page 5" "GET" "/students?page=1&per_page=5" "" "Authorization: Bearer $TOKEN" 200
test_endpoint "Pagination - Page 2, Per Page 5" "GET" "/students?page=2&per_page=5" "" "Authorization: Bearer $TOKEN" 200

echo ""
echo "======================================"
echo "TEST SUMMARY"
echo "======================================"
echo -e "${GREEN}Passed: $pass_count${NC}"
echo -e "${RED}Failed: $fail_count${NC}"
echo "Total: $((pass_count + fail_count))"
echo ""

if [ $fail_count -eq 0 ]; then
    echo -e "${GREEN}✓ ALL TESTS PASSED!${NC}"
    exit 0
else
    echo -e "${RED}✗ SOME TESTS FAILED${NC}"
    exit 1
fi
