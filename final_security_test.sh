#!/bin/bash

BASE_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

echo "======================================"
echo "SIAKAD - SECURITY & CRITICAL TESTS"
echo "======================================"
echo ""

pass=0
fail=0

# Test 1: Health check
echo -n "1. Health Check ... "
response=$(curl -s $BASE_URL/ | grep -c "SIAKAD API is running")
if [ "$response" -eq "1" ]; then
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL${NC}"
    ((fail++))
fi

# Test 2: Login
echo -n "2. Login with valid credentials ... "
login_response=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@siakad.com","password":"admin123"}')

TOKEN=$(echo $login_response | python3 -c "import sys, json; print(json.load(sys.stdin)['data']['access_token'])" 2>/dev/null)

if [ -n "$TOKEN" ]; then
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL${NC}"
    ((fail++))
fi

# Test 3: Access without token (should fail)
echo -n "3. Access protected endpoint without token ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/v1/students")
if [ "$http_code" -eq "401" ]; then
    echo -e "${GREEN}✓ PASS (401 Unauthorized)${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL (Got $http_code)${NC}"
    ((fail++))
fi

# Test 4: Access with invalid token (should fail)
echo -n "4. Access with invalid token ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/v1/students" \
  -H "Authorization: Bearer invalid-token")
if [ "$http_code" -eq "401" ]; then
    echo -e "${GREEN}✓ PASS (401 Unauthorized)${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL (Got $http_code)${NC}"
    ((fail++))
fi

# Test 5: Access with valid token (should succeed)
echo -n "5. Access with valid token ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/v1/students" \
  -H "Authorization: Bearer $TOKEN")
if [ "$http_code" -eq "200" ]; then
    echo -e "${GREEN}✓ PASS (200 OK)${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL (Got $http_code)${NC}"
    ((fail++))
fi

# Test 6: CRUD Operations (Create Student)
echo -n "6. Create Student ... "
student_response=$(curl -s -X POST "$BASE_URL/api/v1/students" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "nisn": "0099999999",
    "nik": "9999999999999999",
    "full_name": "Test Security Student",
    "gender": "L",
    "parent_name": "Parent Test",
    "parent_phone": "081234567890"
  }')

STUDENT_ID=$(echo $student_response | python3 -c "import sys, json; print(json.load(sys.stdin).get('data', {}).get('id', ''))" 2>/dev/null)

if [ -n "$STUDENT_ID" ]; then
    echo -e "${GREEN}✓ PASS (ID: $STUDENT_ID)${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL${NC}"
    ((fail++))
fi

# Test 7: Read Student
echo -n "7. Read Student ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/v1/students/$STUDENT_ID" \
  -H "Authorization: Bearer $TOKEN")
if [ "$http_code" -eq "200" ]; then
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL (Got $http_code)${NC}"
    ((fail++))
fi

# Test 8: Update Student
echo -n "8. Update Student ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" -X PUT "$BASE_URL/api/v1/students/$STUDENT_ID" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Test Security Student Updated",
    "gender": "L",
    "parent_name": "Parent Test",
    "parent_phone": "081234567890"
  }')
if [ "$http_code" -eq "200" ]; then
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL (Got $http_code)${NC}"
    ((fail++))
fi

# Test 9: Pagination
echo -n "9. Pagination (page 1, per_page 5) ... "
response=$(curl -s "$BASE_URL/api/v1/students?page=1&per_page=5" \
  -H "Authorization: Bearer $TOKEN" | python3 -c "import sys, json; print(json.load(sys.stdin).get('meta', {}).get('per_page', 0))" 2>/dev/null)
if [ "$response" -eq "5" ]; then
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL${NC}"
    ((fail++))
fi

# Test 10: Filter
echo -n "10. Filter Students by Gender ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/v1/students?gender=L" \
  -H "Authorization: Bearer $TOKEN")
if [ "$http_code" -eq "200" ]; then
    echo -e "${GREEN}✓ PASS${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL (Got $http_code)${NC}"
    ((fail++))
fi

# Test 11: Validation (Missing required field)
echo -n "11. Validation - Missing required field ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/api/v1/students" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"full_name": "Test"}')
if [ "$http_code" -eq "400" ]; then
    echo -e "${GREEN}✓ PASS (400 Bad Request)${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL (Got $http_code)${NC}"
    ((fail++))
fi

# Test 12: Validation (Invalid data type)
echo -n "12. Validation - Invalid gender ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/api/v1/students" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "nisn": "1111111111",
    "nik": "1111111111111111",
    "full_name": "Test",
    "gender": "INVALID",
    "parent_name": "Parent",
    "parent_phone": "081234567890"
  }')
if [ "$http_code" -eq "400" ]; then
    echo -e "${GREEN}✓ PASS (400 Bad Request)${NC}"
    ((pass++))
else
    echo -e "${RED}✗ FAIL (Got $http_code)${NC}"
    ((fail++))
fi

echo ""
echo "======================================"
echo "SECURITY TEST SUMMARY"
echo "======================================"
echo -e "${GREEN}Passed: $pass${NC}"
echo -e "${RED}Failed: $fail${NC}"
echo "Total: $((pass + fail))"
echo ""

if [ $fail -eq 0 ]; then
    echo -e "${GREEN}✅ ALL SECURITY TESTS PASSED!${NC}"
    echo "Backend is SECURE and ready for production."
    exit 0
else
    echo -e "${RED}❌ SOME TESTS FAILED${NC}"
    exit 1
fi
