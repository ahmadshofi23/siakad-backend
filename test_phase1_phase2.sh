#!/bin/bash

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

API_URL="http://localhost:8080"
TOKEN=""

# Counter
PASSED=0
FAILED=0

test_endpoint() {
    local name="$1"
    local method="$2"
    local endpoint="$3"
    local data="$4"
    local expected_status="${5:-200}"
    
    echo -n "Testing $name... "
    
    if [ "$method" = "GET" ]; then
        response=$(curl -s -w "\n%{http_code}" -H "Authorization: Bearer $TOKEN" "$API_URL$endpoint")
    else
        response=$(curl -s -w "\n%{http_code}" -X $method -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" -d "$data" "$API_URL$endpoint")
    fi
    
    status_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [[ "$status_code" =~ ^($expected_status|201)$ ]]; then
        echo -e "${GREEN}✓ PASS${NC} (Status: $status_code)"
        PASSED=$((PASSED + 1))
        return 0
    else
        echo -e "${RED}✗ FAIL${NC} (Status: $status_code)"
        echo "Response: $body" | head -3
        FAILED=$((FAILED + 1))
        return 1
    fi
}

echo "========================================="
echo "SIAKAD Backend Testing - Phase 1 & 2"
echo "========================================="
echo ""

# Phase 1 Tests
echo "=== PHASE 1: AUTHENTICATION & MASTER DATA ==="
echo ""

# 1. Health Check
echo "1. Health Check"
test_endpoint "Health" "GET" "/health" "" "200"
echo ""

# 2. Login
echo "2. Authentication"
response=$(curl -s -X POST "$API_URL/api/v1/auth/login" \
    -H "Content-Type: application/json" \
    -d '{"email":"admin@siakad.com","password":"admin123"}')

TOKEN=$(echo $response | grep -o '"access_token":"[^"]*"' | cut -d'"' -f4)

if [ -n "$TOKEN" ]; then
    echo -e "${GREEN}✓ Login successful${NC}"
    echo "Token: ${TOKEN:0:50}..."
    PASSED=$((PASSED + 1))
else
    echo -e "${RED}✗ Login failed${NC}"
    FAILED=$((FAILED + 1))
fi
echo ""

# 3. Students CRUD
echo "3. Students Module"
test_endpoint "Get all students" "GET" "/api/v1/students"
test_endpoint "Create student" "POST" "/api/v1/students" \
    '{"nisn":"1234567890","nik":"9876543210123456","full_name":"Test Student Phase 2","gender":"L","birth_place":"Jakarta","birth_date":"2010-01-01","address":"Jl. Test"}'
echo ""

# 4. Teachers CRUD
echo "4. Teachers Module"
test_endpoint "Get all teachers" "GET" "/api/v1/teachers"
test_endpoint "Create teacher" "POST" "/api/v1/teachers" \
    '{"nip":"198001012023011001","nik":"1234567890123456","full_name":"Test Teacher Phase 2","email":"teacher.test@siakad.com","password":"teacher123","gender":"L","birth_place":"Jakarta","birth_date":"1980-01-01","address":"Jl. Teacher Test"}'
echo ""

# 5. Classes CRUD
echo "5. Classes Module"
test_endpoint "Get all classes" "GET" "/api/v1/classes"
test_endpoint "Create class" "POST" "/api/v1/classes" \
    '{"name":"Kelas Test","grade":"1","academic_year":"2024/2025"}'
echo ""

# 6. Subjects CRUD
echo "6. Subjects Module"
test_endpoint "Get all subjects" "GET" "/api/v1/subjects"
test_endpoint "Create subject" "POST" "/api/v1/subjects" \
    '{"code":"MTK-TEST","name":"Matematika Test","description":"Testing subject"}'
echo ""

# Phase 2 Tests
echo "=== PHASE 2: SCHEDULES & ATTENDANCE ==="
echo ""

# 7. Schedules
echo "7. Schedules Module"
test_endpoint "Get all schedules" "GET" "/api/v1/schedules"
test_endpoint "Create schedule" "POST" "/api/v1/schedules" \
    '{"class_id":1,"subject_id":1,"teacher_id":1,"day_of_week":"senin","start_time":"08:00","end_time":"09:00","room":"Kelas 1A","semester":"ganjil","academic_year":"2024/2025"}'
echo ""

# 8. Student Attendances
echo "8. Student Attendances Module"
test_endpoint "Get all student attendances" "GET" "/api/v1/student-attendances"
test_endpoint "Create student attendance" "POST" "/api/v1/student-attendances" \
    '{"student_id":1,"class_id":1,"date":"2026-02-18","status":"hadir","time_in":"07:30","is_late":false}'
test_endpoint "Bulk create attendance" "POST" "/api/v1/student-attendances/bulk" \
    '{"class_id":1,"date":"2026-02-18","attendances":[{"student_id":1,"status":"hadir","is_late":false}]}'
echo ""

# 9. Teacher Attendances
echo "9. Teacher Attendances Module"
test_endpoint "Get all teacher attendances" "GET" "/api/v1/teacher-attendances"
test_endpoint "Check-in" "POST" "/api/v1/teacher-attendances/check-in" \
    '{"teacher_id":1,"location":"Ruang Guru"}'
echo ""

# 10. Leave Requests
echo "10. Leave Requests Module"
test_endpoint "Get all leave requests" "GET" "/api/v1/leave-requests"
test_endpoint "Get pending requests" "GET" "/api/v1/leave-requests/pending"
test_endpoint "Create leave request" "POST" "/api/v1/leave-requests" \
    '{"teacher_id":1,"leave_type":"cuti","start_date":"2026-03-01","end_date":"2026-03-03","reason":"Keperluan keluarga yang mendesak"}'
echo ""

# Summary
echo "========================================="
echo "TEST SUMMARY"
echo "========================================="
echo -e "${GREEN}Passed: $PASSED${NC}"
echo -e "${RED}Failed: $FAILED${NC}"
echo "Total: $((PASSED + FAILED))"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}✓ All tests passed!${NC}"
    exit 0
else
    echo -e "${YELLOW}⚠ Some tests failed${NC}"
    exit 1
fi
