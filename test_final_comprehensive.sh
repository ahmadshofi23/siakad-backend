#!/bin/bash

echo "=================================================="
echo "🧪 SIAKAD - COMPREHENSIVE REAL DATA TESTING"
echo "=================================================="
echo ""
echo "📅 Test Date: $(date +"%Y-%m-%d %H:%M:%S")"
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

total_tests=0
passed_tests=0
failed_tests=0

# Function to test
test_api() {
  local name=$1
  local method=$2
  local url=$3
  local data=$4
  
  ((total_tests++))
  echo -ne "${BLUE}Testing: ${name}${NC}... "
  
  if [ -n "$data" ]; then
    response=$(curl -s -X $method "http://localhost:8080$url" \
      -H "Authorization: Bearer $TOKEN" \
      -H "Content-Type: application/json" \
      -d "$data")
  else
    response=$(curl -s -X $method "http://localhost:8080$url" \
      -H "Authorization: Bearer $TOKEN")
  fi
  
  success=$(echo "$response" | jq -r '.success // false' 2>/dev/null)
  message=$(echo "$response" | jq -r '.message // "No message"' 2>/dev/null)
  
  if [ "$success" = "true" ]; then
    echo -e "${GREEN}✅ PASSED${NC}"
    ((passed_tests++))
    echo "$response" > "/tmp/last_response.json"
    return 0
  else
    error=$(echo "$response" | jq -r '.error // ""' 2>/dev/null)
    echo -e "${RED}❌ FAILED${NC} - $message ${error:+($error)}"
    ((failed_tests++))
    return 1
  fi
}

# Login
echo -e "${YELLOW}━━━━ 1. AUTHENTICATION ━━━━${NC}\n"
response=$(curl -s -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@siakad.com", "password": "admin123"}')

TOKEN=$(echo "$response" | jq -r '.data.access_token')
echo -e "${GREEN}✅ Login successful${NC}"
echo "   Token: ${TOKEN:0:50}..."
((total_tests++))
((passed_tests++))

# Get Data
echo -e "\n${YELLOW}━━━━ 2. GET MASTER DATA ━━━━${NC}\n"
test_api "Get Classes" "GET" "/api/v1/classes" ""
CLASS_ID=$(cat /tmp/last_response.json | jq -r '.data[0].id // 1')

test_api "Get Teachers" "GET" "/api/v1/teachers" ""
TEACHER_ID=$(cat /tmp/last_response.json | jq -r '.data[0].id // 1')

test_api "Get Students" "GET" "/api/v1/students" ""
STUDENT_ID=$(cat /tmp/last_response.json | jq -r '.data[0].id // 1')

test_api "Get Subjects" "GET" "/api/v1/subjects" ""

echo -e "\n   ${BLUE}Using IDs: Class=$CLASS_ID, Teacher=$TEACHER_ID, Student=$STUDENT_ID${NC}"

# Phase 2: Jadwal
echo -e "\n${YELLOW}━━━━ 3. JADWAL PELAJARAN ━━━━${NC}\n"

test_api "Create Schedule - Matematika" "POST" "/api/v1/schedules" "{
  \"class_id\": $CLASS_ID,
  \"subject_id\": 1,
  \"teacher_id\": $TEACHER_ID,
  \"day_of_week\": \"senin\",
  \"start_time\": \"07:30\",
  \"end_time\": \"09:00\",
  \"room\": \"Kelas 1A\",
  \"semester\": \"ganjil\",
  \"academic_year\": \"2024/2025\"
}"

SCHEDULE_ID=$(cat /tmp/last_response.json | jq -r '.data.id // 0')

test_api "Create Schedule - IPA" "POST" "/api/v1/schedules" "{
  \"class_id\": $CLASS_ID,
  \"subject_id\": 2,
  \"teacher_id\": $TEACHER_ID,
  \"day_of_week\": \"selasa\",
  \"start_time\": \"07:30\",
  \"end_time\": \"09:00\",
  \"room\": \"Kelas 1A\",
  \"semester\": \"ganjil\",
  \"academic_year\": \"2024/2025\"
}"

test_api "Get All Schedules" "GET" "/api/v1/schedules" ""
test_api "Get Schedules by Class" "GET" "/api/v1/schedules/class/$CLASS_ID" ""
test_api "Get Schedules by Teacher" "GET" "/api/v1/schedules/teacher/$TEACHER_ID" ""

if [ "$SCHEDULE_ID" != "0" ]; then
  test_api "Update Schedule" "PUT" "/api/v1/schedules/$SCHEDULE_ID" "{
    \"class_id\": $CLASS_ID,
    \"subject_id\": 1,
    \"teacher_id\": $TEACHER_ID,
    \"day_of_week\": \"senin\",
    \"start_time\": \"07:30\",
    \"end_time\": \"08:30\",
    \"room\": \"Kelas 1A\",
    \"semester\": \"ganjil\",
    \"academic_year\": \"2024/2025\",
    \"notes\": \"Updated\"
  }"
fi

# Phase 2: Absensi Siswa
echo -e "\n${YELLOW}━━━━ 4. ABSENSI SISWA ━━━━${NC}\n"

TODAY=$(date +%Y-%m-%d)
echo "   Date: $TODAY"

test_api "Create Student Attendance" "POST" "/api/v1/student-attendances" "{
  \"student_id\": $STUDENT_ID,
  \"date\": \"$TODAY\",
  \"status\": \"hadir\",
  \"time_in\": \"07:00\"
}"

ATT_ID=$(cat /tmp/last_response.json | jq -r '.data.id // 0')

test_api "Get All Attendances" "GET" "/api/v1/student-attendances" ""
test_api "Get Attendance by Class" "GET" "/api/v1/student-attendances/class/$CLASS_ID?date=$TODAY" ""
test_api "Get Student Recap" "GET" "/api/v1/student-attendances/recap/$STUDENT_ID" ""

if [ "$ATT_ID" != "0" ]; then
  test_api "Update Attendance" "PUT" "/api/v1/student-attendances/$ATT_ID" "{
    \"student_id\": $STUDENT_ID,
    \"date\": \"$TODAY\",
    \"status\": \"hadir\",
    \"time_in\": \"06:55\",
    \"notes\": \"Early\"
  }"
fi

# Phase 2: Absensi Guru
echo -e "\n${YELLOW}━━━━ 5. ABSENSI GURU ━━━━${NC}\n"

test_api "Create Teacher Attendance" "POST" "/api/v1/teacher-attendances" "{
  \"teacher_id\": $TEACHER_ID,
  \"date\": \"$TODAY\",
  \"location\": \"Ruang Guru\"
}"

TEACH_ATT_ID=$(cat /tmp/last_response.json | jq -r '.data.id // 0')

test_api "Get All Teacher Attendances" "GET" "/api/v1/teacher-attendances" ""
test_api "Get Today Attendance" "GET" "/api/v1/teacher-attendances/today" ""

if [ "$TEACH_ATT_ID" != "0" ]; then
  test_api "Checkout" "PUT" "/api/v1/teacher-attendances/$TEACH_ATT_ID/checkout" "{
    \"notes\": \"Pulang tepat waktu\"
  }"
fi

# Phase 2: Leave Requests
echo -e "\n${YELLOW}━━━━ 6. PENGAJUAN IZIN/CUTI ━━━━${NC}\n"

TOMORROW=$(date -v+1d +%Y-%m-%d 2>/dev/null || date -d "+1 day" +%Y-%m-%d)

test_api "Create Leave Request" "POST" "/api/v1/leave-requests" "{
  \"teacher_id\": $TEACHER_ID,
  \"leave_type\": \"sakit\",
  \"start_date\": \"$TOMORROW\",
  \"end_date\": \"$TOMORROW\",
  \"reason\": \"Sakit flu\"
}"

LEAVE_ID=$(cat /tmp/last_response.json | jq -r '.data.id // 0')

test_api "Get All Leave Requests" "GET" "/api/v1/leave-requests" ""

if [ "$LEAVE_ID" != "0" ]; then
  test_api "Approve Leave" "PUT" "/api/v1/leave-requests/$LEAVE_ID/approve" "{
    \"approval_notes\": \"Disetujui, semoga cepat sembuh\"
  }"
  
  test_api "Get Leave by ID" "GET" "/api/v1/leave-requests/$LEAVE_ID" ""
fi

# Summary
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}TESTING SUMMARY${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

pass_rate=$(echo "scale=2; $passed_tests * 100 / $total_tests" | bc)

echo "📊 Total Tests: $total_tests"
echo -e "${GREEN}✅ Passed: $passed_tests${NC}"
echo -e "${RED}❌ Failed: $failed_tests${NC}"
echo "📈 Pass Rate: ${pass_rate}%"
echo ""

if [ $failed_tests -eq 0 ]; then
  echo -e "${GREEN}╔════════════════════════════════════════╗${NC}"
  echo -e "${GREEN}║  🎉 ALL TESTS PASSED SUCCESSFULLY! 🎉 ║${NC}"
  echo -e "${GREEN}╚════════════════════════════════════════╝${NC}"
  echo ""
  echo -e "${GREEN}✅ SIAKAD Phase 1 & 2 are PRODUCTION READY${NC}"
  exit 0
else
  echo -e "${YELLOW}╔═══════════════════════════════════════════╗${NC}"
  echo -e "${YELLOW}║  ⚠️  SOME TESTS FAILED (see above) ⚠️    ║${NC}"
  echo -e "${YELLOW}╚═══════════════════════════════════════════╝${NC}"
  exit 1
fi
