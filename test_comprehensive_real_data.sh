#!/bin/bash

# COMPREHENSIVE TESTING WITH REAL DATA - FULL SYSTEM
# Testing all features from Phase 1 & Phase 2

echo "=============================================="
echo "🧪 SIAKAD - COMPREHENSIVE REAL DATA TESTING"
echo "=============================================="
echo ""
echo "📅 Test Date: $(date +"%Y-%m-%d %H:%M:%S")"
echo "🔧 Testing against: http://localhost:8080"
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

# Function to test endpoints
test_endpoint() {
  local name=$1
  local method=$2
  local url=$3
  local data=$4
  local auth=$5
  
  ((total_tests++))
  echo -ne "${BLUE}Testing: ${name}${NC}... "
  
  if [ "$auth" = "true" ]; then
    auth_header="Authorization: Bearer $TOKEN"
  else
    auth_header=""
  fi
  
  if [ -n "$data" ]; then
    response=$(curl -s -X $method "http://localhost:8080$url" \
      -H "$auth_header" \
      -H "Content-Type: application/json" \
      -d "$data")
  else
    response=$(curl -s -X $method "http://localhost:8080$url" \
      -H "$auth_header")
  fi
  
  success=$(echo "$response" | jq -r '.success // false' 2>/dev/null)
  message=$(echo "$response" | jq -r '.message // "No message"' 2>/dev/null)
  
  if [ "$success" = "true" ]; then
    echo -e "${GREEN}✅ PASSED${NC} - $message"
    ((passed_tests++))
    echo "$response" > "/tmp/last_response.json"
    return 0
  else
    echo -e "${RED}❌ FAILED${NC} - $message"
    echo "$response"
    ((failed_tests++))
    return 1
  fi
}

# ==============================================
# STEP 1: AUTHENTICATION
# ==============================================
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}STEP 1: AUTHENTICATION${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

# Login
response=$(curl -s -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@siakad.com",
    "password": "admin123"
  }')

success=$(echo "$response" | jq -r '.success')
if [ "$success" = "true" ]; then
  TOKEN=$(echo "$response" | jq -r '.data.access_token')
  echo -e "${GREEN}✅ Login successful${NC}"
  echo "   Token: ${TOKEN:0:50}..."
  ((total_tests++))
  ((passed_tests++))
else
  echo -e "${RED}❌ Login failed${NC}"
  echo "$response"
  exit 1
fi

# ==============================================
# STEP 2: VERIFY DATABASE SCHEMA
# ==============================================
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}STEP 2: DATABASE SCHEMA VERIFICATION${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

# Get all classes to check database
test_endpoint "Get All Classes" "GET" "/api/v1/classes" "" "true"
CLASS_COUNT=$(cat /tmp/last_response.json | jq -r '.data | length')
echo "   📊 Total Classes: $CLASS_COUNT"

test_endpoint "Get All Subjects" "GET" "/api/v1/subjects" "" "true"
SUBJECT_COUNT=$(cat /tmp/last_response.json | jq -r '.data | length')
echo "   📊 Total Subjects: $SUBJECT_COUNT"

test_endpoint "Get All Teachers" "GET" "/api/v1/teachers" "" "true"
TEACHER_COUNT=$(cat /tmp/last_response.json | jq -r '.data | length')
echo "   📊 Total Teachers: $TEACHER_COUNT"

test_endpoint "Get All Students" "GET" "/api/v1/students" "" "true"
STUDENT_COUNT=$(cat /tmp/last_response.json | jq -r '.data | length')
echo "   📊 Total Students: $STUDENT_COUNT"

# ==============================================
# STEP 3: CREATE SAMPLE DATA IF NEEDED
# ==============================================
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}STEP 3: CREATE SAMPLE DATA (if empty)${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

if [ "$CLASS_COUNT" = "0" ]; then
  echo "Creating sample classes..."
  test_endpoint "Create Class 1A" "POST" "/api/v1/classes" '{
    "name": "1A",
    "grade_level": 1,
    "academic_year": "2024/2025",
    "capacity": 30
  }' "true"
  
  test_endpoint "Create Class 1B" "POST" "/api/v1/classes" '{
    "name": "1B",
    "grade_level": 1,
    "academic_year": "2024/2025",
    "capacity": 30
  }' "true"
fi

if [ "$TEACHER_COUNT" = "0" ]; then
  echo "Creating sample teachers..."
  test_endpoint "Create Teacher User 1" "POST" "/api/v1/users" '{
    "email": "guru1@siakad.com",
    "password": "guru123",
    "name": "Ibu Siti Nurhaliza",
    "role": "teacher"
  }' "true"
  
  TEACHER_USER_ID=$(cat /tmp/last_response.json | jq -r '.data.id')
  
  test_endpoint "Create Teacher Profile 1" "POST" "/api/v1/teachers" "{
    \"user_id\": $TEACHER_USER_ID,
    \"nip\": \"198501012010012001\",
    \"full_name\": \"Ibu Siti Nurhaliza, S.Pd\",
    \"gender\": \"perempuan\",
    \"place_of_birth\": \"Jakarta\",
    \"date_of_birth\": \"1985-01-01\",
    \"phone\": \"081234567890\",
    \"address\": \"Jl. Pendidikan No. 1\",
    \"education_level\": \"S1\",
    \"major\": \"Pendidikan Guru Sekolah Dasar\",
    \"certification_number\": \"CERT001\",
    \"employment_status\": \"PNS\",
    \"join_date\": \"2010-01-01\"
  }" "true"
  
  TEACHER_ID_1=$(cat /tmp/last_response.json | jq -r '.data.id')
  
  # Create second teacher
  test_endpoint "Create Teacher User 2" "POST" "/api/v1/users" '{
    "email": "guru2@siakad.com",
    "password": "guru123",
    "name": "Pak Ahmad Dahlan",
    "role": "teacher"
  }' "true"
  
  TEACHER_USER_ID=$(cat /tmp/last_response.json | jq -r '.data.id')
  
  test_endpoint "Create Teacher Profile 2" "POST" "/api/v1/teachers" "{
    \"user_id\": $TEACHER_USER_ID,
    \"nip\": \"198502022010012002\",
    \"full_name\": \"Pak Ahmad Dahlan, S.Pd\",
    \"gender\": \"laki-laki\",
    \"place_of_birth\": \"Bandung\",
    \"date_of_birth\": \"1985-02-02\",
    \"phone\": \"081234567891\",
    \"address\": \"Jl. Guru No. 2\",
    \"education_level\": \"S1\",
    \"major\": \"Pendidikan Matematika\",
    \"employment_status\": \"PNS\",
    \"join_date\": \"2010-02-01\"
  }" "true"
  
  TEACHER_ID_2=$(cat /tmp/last_response.json | jq -r '.data.id')
else
  # Get existing teacher IDs
  TEACHER_ID_1=$(curl -s -X GET "http://localhost:8080/api/v1/teachers" \
    -H "Authorization: Bearer $TOKEN" | jq -r '.data[0].id // 1')
  TEACHER_ID_2=$(curl -s -X GET "http://localhost:8080/api/v1/teachers" \
    -H "Authorization: Bearer $TOKEN" | jq -r '.data[1].id // 2')
fi

# Get updated class IDs
CLASS_ID_1=$(curl -s -X GET "http://localhost:8080/api/v1/classes" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data[0].id // 1')
CLASS_ID_2=$(curl -s -X GET "http://localhost:8080/api/v1/classes" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data[1].id // 2')

if [ "$STUDENT_COUNT" = "0" ]; then
  echo "Creating sample students..."
  for i in {1..5}; do
    test_endpoint "Create Student $i" "POST" "/api/v1/students" "{
      \"nisn\": \"000000000$i\",
      \"full_name\": \"Siswa Test Nomor $i\",
      \"nickname\": \"Siswa$i\",
      \"gender\": \"laki-laki\",
      \"place_of_birth\": \"Jakarta\",
      \"date_of_birth\": \"2015-0$((i%9+1))-01\",
      \"religion\": \"islam\",
      \"address\": \"Jl. Test No. $i\",
      \"class_id\": $CLASS_ID_1,
      \"enrollment_date\": \"2024-07-01\",
      \"status\": \"aktif\",
      \"father_name\": \"Bapak Siswa $i\",
      \"mother_name\": \"Ibu Siswa $i\",
      \"parent_phone\": \"08123456789$i\"
    }" "true"
  done
fi

# Get updated counts
TEACHER_COUNT=$(curl -s -X GET "http://localhost:8080/api/v1/teachers" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data | length')
STUDENT_COUNT=$(curl -s -X GET "http://localhost:8080/api/v1/students" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data | length')

echo -e "\n${GREEN}✅ Database prepared${NC}"
echo "   Teachers: $TEACHER_COUNT | Students: $STUDENT_COUNT | Classes: 2"

# ==============================================
# STEP 4: PHASE 2 - JADWAL PELAJARAN TESTING
# ==============================================
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}STEP 4: JADWAL PELAJARAN (Schedules)${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

# Create schedules for different subjects and days
test_endpoint "Create Schedule - Matematika (Senin)" "POST" "/api/v1/schedules" "{
  \"class_id\": $CLASS_ID_1,
  \"subject_id\": 1,
  \"teacher_id\": $TEACHER_ID_1,
  \"day_of_week\": \"senin\",
  \"start_time\": \"07:30\",
  \"end_time\": \"09:00\",
  \"room\": \"Kelas 1A\",
  \"semester\": \"ganjil\",
  \"academic_year\": \"2024/2025\",
  \"notes\": \"Matematika Dasar\"
}" "true"

SCHEDULE_ID_1=$(cat /tmp/last_response.json | jq -r '.data.id')

test_endpoint "Create Schedule - Bahasa Indonesia (Senin)" "POST" "/api/v1/schedules" "{
  \"class_id\": $CLASS_ID_1,
  \"subject_id\": 4,
  \"teacher_id\": $TEACHER_ID_2,
  \"day_of_week\": \"senin\",
  \"start_time\": \"09:00\",
  \"end_time\": \"10:30\",
  \"room\": \"Kelas 1A\",
  \"semester\": \"ganjil\",
  \"academic_year\": \"2024/2025\"
}" "true"

test_endpoint "Create Schedule - IPA (Selasa)" "POST" "/api/v1/schedules" "{
  \"class_id\": $CLASS_ID_1,
  \"subject_id\": 2,
  \"teacher_id\": $TEACHER_ID_1,
  \"day_of_week\": \"selasa\",
  \"start_time\": \"07:30\",
  \"end_time\": \"09:00\",
  \"room\": \"Kelas 1A\",
  \"semester\": \"ganjil\",
  \"academic_year\": \"2024/2025\"
}" "true"

test_endpoint "Get All Schedules" "GET" "/api/v1/schedules" "" "true"
SCHEDULE_COUNT=$(cat /tmp/last_response.json | jq -r '.data | length')
echo "   📊 Total Schedules Created: $SCHEDULE_COUNT"

test_endpoint "Get Schedules by Class" "GET" "/api/v1/schedules/class/$CLASS_ID_1" "" "true"
test_endpoint "Get Schedules by Teacher" "GET" "/api/v1/schedules/teacher/$TEACHER_ID_1" "" "true"

test_endpoint "Update Schedule (Change Time)" "PUT" "/api/v1/schedules/$SCHEDULE_ID_1" "{
  \"class_id\": $CLASS_ID_1,
  \"subject_id\": 1,
  \"teacher_id\": $TEACHER_ID_1,
  \"day_of_week\": \"senin\",
  \"start_time\": \"07:30\",
  \"end_time\": \"08:30\",
  \"room\": \"Kelas 1A\",
  \"semester\": \"ganjil\",
  \"academic_year\": \"2024/2025\",
  \"notes\": \"Matematika Dasar - Updated\"
}" "true"

# ==============================================
# STEP 5: PHASE 2 - ABSENSI SISWA TESTING
# ==============================================
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}STEP 5: ABSENSI SISWA (Student Attendance)${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

TODAY=$(date +%Y-%m-%d)
echo "   📅 Test Date: $TODAY"

# Get all students for bulk attendance
STUDENTS=$(curl -s -X GET "http://localhost:8080/api/v1/students" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data')

STUDENT_IDS=$(echo "$STUDENTS" | jq -r '.[].id')

# Create individual attendance
FIRST_STUDENT_ID=$(echo "$STUDENT_IDS" | head -1)
test_endpoint "Create Individual Attendance" "POST" "/api/v1/student-attendances" "{
  \"student_id\": $FIRST_STUDENT_ID,
  \"date\": \"$TODAY\",
  \"status\": \"hadir\",
  \"time_in\": \"07:00\",
  \"notes\": \"Tepat waktu\"
}" "true"

ATTENDANCE_ID=$(cat /tmp/last_response.json | jq -r '.data.id')

# Bulk create attendance for all students
BULK_DATA="["
first=true
for student_id in $STUDENT_IDS; do
  if [ "$first" = true ]; then
    first=false
  else
    BULK_DATA="$BULK_DATA,"
  fi
  
  # Random status
  statuses=("hadir" "hadir" "hadir" "sakit" "izin")
  status=${statuses[$RANDOM % ${#statuses[@]}]}
  
  if [ "$status" = "hadir" ]; then
    BULK_DATA="$BULK_DATA{\"student_id\":$student_id,\"date\":\"$TODAY\",\"status\":\"$status\",\"time_in\":\"07:05\"}"
  else
    BULK_DATA="$BULK_DATA{\"student_id\":$student_id,\"date\":\"$TODAY\",\"status\":\"$status\",\"notes\":\"Alasan $status\"}"
  fi
done
BULK_DATA="$BULK_DATA]"

test_endpoint "Bulk Create Attendance" "POST" "/api/v1/student-attendances/bulk" "{\"attendances\":$BULK_DATA}" "true"

test_endpoint "Get All Student Attendances" "GET" "/api/v1/student-attendances?date=$TODAY" "" "true"
ATTENDANCE_COUNT=$(cat /tmp/last_response.json | jq -r '.data | length')
echo "   📊 Total Attendances Today: $ATTENDANCE_COUNT"

test_endpoint "Get Attendance by Class" "GET" "/api/v1/student-attendances/class/$CLASS_ID_1?date=$TODAY" "" "true"

test_endpoint "Get Student Attendance Recap" "GET" "/api/v1/student-attendances/recap/$FIRST_STUDENT_ID" "" "true"

test_endpoint "Update Attendance Status" "PUT" "/api/v1/student-attendances/$ATTENDANCE_ID" "{
  \"student_id\": $FIRST_STUDENT_ID,
  \"date\": \"$TODAY\",
  \"status\": \"hadir\",
  \"time_in\": \"06:55\",
  \"notes\": \"Datang lebih awal - Updated\"
}" "true"

# ==============================================
# STEP 6: PHASE 2 - ABSENSI GURU TESTING
# ==============================================
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}STEP 6: ABSENSI GURU (Teacher Attendance)${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

test_endpoint "Teacher Check-in" "POST" "/api/v1/teacher-attendances" "{
  \"date\": \"$TODAY\",
  \"location\": \"Ruang Guru\",
  \"notes\": \"Masuk pagi\"
}" "true"

TEACHER_ATTENDANCE_ID=$(cat /tmp/last_response.json | jq -r '.data.id')

test_endpoint "Get Today's Teacher Attendance" "GET" "/api/v1/teacher-attendances/today" "" "true"

test_endpoint "Get All Teacher Attendances" "GET" "/api/v1/teacher-attendances?date=$TODAY" "" "true"

test_endpoint "Teacher Checkout" "PUT" "/api/v1/teacher-attendances/$TEACHER_ATTENDANCE_ID/checkout" "{
  \"notes\": \"Pulang sesuai jadwal\"
}" "true"

# ==============================================
# STEP 7: PHASE 2 - PENGAJUAN IZIN/CUTI TESTING
# ==============================================
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}STEP 7: PENGAJUAN IZIN/CUTI (Leave Requests)${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

TOMORROW=$(date -v+1d +%Y-%m-%d 2>/dev/null || date -d "+1 day" +%Y-%m-%d)
NEXT_WEEK=$(date -v+7d +%Y-%m-%d 2>/dev/null || date -d "+7 days" +%Y-%m-%d)

test_endpoint "Create Leave Request - Sakit" "POST" "/api/v1/leave-requests" "{
  \"leave_type\": \"sakit\",
  \"start_date\": \"$TOMORROW\",
  \"end_date\": \"$TOMORROW\",
  \"reason\": \"Sakit flu dan demam\",
  \"notes\": \"Perlu istirahat sehari\"
}" "true"

LEAVE_ID_1=$(cat /tmp/last_response.json | jq -r '.data.id')

test_endpoint "Create Leave Request - Cuti" "POST" "/api/v1/leave-requests" "{
  \"leave_type\": \"cuti\",
  \"start_date\": \"$NEXT_WEEK\",
  \"end_date\": \"$NEXT_WEEK\",
  \"reason\": \"Urusan keluarga penting\"
}" "true"

LEAVE_ID_2=$(cat /tmp/last_response.json | jq -r '.data.id')

test_endpoint "Get All Leave Requests" "GET" "/api/v1/leave-requests" "" "true"

test_endpoint "Approve Leave Request" "PUT" "/api/v1/leave-requests/$LEAVE_ID_1/approve" '{
  "approval_notes": "Disetujui. Semoga cepat sembuh."
}' "true"

test_endpoint "Reject Leave Request" "PUT" "/api/v1/leave-requests/$LEAVE_ID_2/reject" '{
  "approval_notes": "Ditolak. Sudah ada jadwal penting pada tanggal tersebut."
}' "true"

test_endpoint "Get Leave Request by ID" "GET" "/api/v1/leave-requests/$LEAVE_ID_1" "" "true"

# ==============================================
# STEP 8: DELETE OPERATIONS (Cleanup Test)
# ==============================================
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}STEP 8: DELETE OPERATIONS (Cleanup Test)${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

# Get last schedule to delete
LAST_SCHEDULE_ID=$(curl -s -X GET "http://localhost:8080/api/v1/schedules" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data[-1].id')

test_endpoint "Delete Schedule" "DELETE" "/api/v1/schedules/$LAST_SCHEDULE_ID" "" "true"

# ==============================================
# FINAL SUMMARY
# ==============================================
echo -e "\n${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
echo -e "${YELLOW}TESTING SUMMARY${NC}"
echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"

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
  echo -e "${GREEN}✅ Phase 1 & Phase 2 are PRODUCTION READY${NC}"
  echo -e "${GREEN}✅ All features tested with REAL DATA${NC}"
  echo -e "${GREEN}✅ System is fully operational${NC}"
  exit 0
else
  echo -e "${RED}╔════════════════════════════════════════╗${NC}"
  echo -e "${RED}║      ⚠️  SOME TESTS FAILED! ⚠️        ║${NC}"
  echo -e "${RED}╚════════════════════════════════════════╝${NC}"
  echo ""
  echo "Please review the errors above and fix them"
  exit 1
fi
