#!/bin/bash

echo "==================================="
echo "SIAKAD SIMPLE REAL DATA TESTING"
echo "==================================="
echo ""

# Login first
echo "1. Login..."
RESPONSE=$(curl -s -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@siakad.com", "password": "admin123"}')

TOKEN=$(echo "$RESPONSE" | jq -r '.data.access_token')
echo "✅ Token: ${TOKEN:0:50}..."
echo ""

# Get current data
echo "2. Get Current Master Data..."
CLASSES=$(curl -s -X GET "http://localhost:8080/api/v1/classes" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data | length')
echo "   Classes: $CLASSES"

TEACHERS=$(curl -s -X GET "http://localhost:8080/api/v1/teachers" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data | length')
echo "   Teachers: $TEACHERS"

STUDENTS=$(curl -s -X GET "http://localhost:8080/api/v1/students" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data | length')
echo "   Students: $STUDENTS"

SUBJECTS=$(curl -s -X GET "http://localhost:8080/api/v1/subjects" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data | length')
echo "   Subjects: $SUBJECTS"
echo ""

# Get actual IDs
CLASS_ID=$(curl -s -X GET "http://localhost:8080/api/v1/classes" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data[0].id // 1')
TEACHER_ID=$(curl -s -X GET "http://localhost:8080/api/v1/teachers" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data[0].id // 1')
STUDENT_ID=$(curl -s -X GET "http://localhost:8080/api/v1/students" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.data[0].id // 1')

echo "Using IDs: Class=$CLASS_ID, Teacher=$TEACHER_ID, Student=$STUDENT_ID"
echo ""

# Test Phase 2 features
echo "3. Test Jadwal Pelajaran..."
SCHEDULE_RESP=$(curl -s -X POST "http://localhost:8080/api/v1/schedules" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"class_id\": $CLASS_ID,
    \"subject_id\": 1,
    \"teacher_id\": $TEACHER_ID,
    \"day_of_week\": \"senin\",
    \"start_time\": \"07:30\",
    \"end_time\": \"09:00\",
    \"room\": \"Kelas 1A\",
    \"semester\": \"ganjil\",
    \"academic_year\": \"2024/2025\"
  }")

echo "   Create Schedule: $(echo "$SCHEDULE_RESP" | jq -r '.message')"
SCHEDULE_ID=$(echo "$SCHEDULE_RESP" | jq -r '.data.id // 0')
echo "   Schedule ID: $SCHEDULE_ID"
echo ""

echo "4. Test Absensi Siswa..."
TODAY=$(date +%Y-%m-%d)
ATT_RESP=$(curl -s -X POST "http://localhost:8080/api/v1/student-attendances" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"student_id\": $STUDENT_ID,
    \"date\": \"$TODAY\",
    \"status\": \"hadir\",
    \"time_in\": \"07:00\"
  }")

echo "   Create Attendance: $(echo "$ATT_RESP" | jq -r '.message')"
echo ""

echo "5. Test Absensi Guru..."
TEACH_ATT_RESP=$(curl -s -X POST "http://localhost:8080/api/v1/teacher-attendances" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"date\": \"$TODAY\",
    \"location\": \"Ruang Guru\"
  }")

echo "   Create Teacher Attendance: $(echo "$TEACH_ATT_RESP" | jq -r '.message')"
echo ""

echo "6. Test Pengajuan Izin..."
TOMORROW=$(date -v+1d +%Y-%m-%d 2>/dev/null || date -d "+1 day" +%Y-%m-%d)
LEAVE_RESP=$(curl -s -X POST "http://localhost:8080/api/v1/leave-requests" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"leave_type\": \"sakit\",
    \"start_date\": \"$TOMORROW\",
    \"end_date\": \"$TOMORROW\",
    \"reason\": \"Sakit flu\"
  }")

echo "   Create Leave Request: $(echo "$LEAVE_RESP" | jq -r '.message')"
LEAVE_ID=$(echo "$LEAVE_RESP" | jq -r '.data.id // 0')
echo ""

# Test GET endpoints  
echo "7. Test GET Endpoints..."
echo "   Get Schedules by Class..."
curl -s -X GET "http://localhost:8080/api/v1/schedules/class/$CLASS_ID" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.message'

echo "   Get Today Teacher Attendance..."
curl -s -X GET "http://localhost:8080/api/v1/teacher-attendances/today" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.message'

echo "   Get Student Attendance Recap..."
curl -s -X GET "http://localhost:8080/api/v1/student-attendances/recap/$STUDENT_ID" \
  -H "Authorization: Bearer $TOKEN" | jq -r '.message'
echo ""

# Test UPDATE & DELETE
if [ "$LEAVE_ID" != "0" ] && [ "$LEAVE_ID" != "null" ]; then
  echo "8. Test Approval Workflow..."
  echo "   Approve Leave Request..."
  curl -s -X PUT "http://localhost:8080/api/v1/leave-requests/$LEAVE_ID/approve" \
    -H "Authorization: Bearer $TOKEN" \
    -H "Content-Type: application/json" \
    -d '{"approval_notes": "Disetujui"}' | jq -r '.message'
fi

echo ""
echo "==================================="
echo "✅ TESTING COMPLETE"
echo "==================================="
