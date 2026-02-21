#!/bin/bash
set -e

API="http://localhost:8080"
echo "=== Comprehensive Backend Testing ==="
echo ""

# Login first
echo "1. Login..."
LOGIN=$(curl -s -X POST "$API/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@siakad.com","password":"admin123"}')
TOKEN=$(echo $LOGIN | python3 -c "import sys, json; print(json.load(sys.stdin)['data']['access_token'])" 2>/dev/null)

if [ -z "$TOKEN" ]; then
  echo "❌ Login failed"
  exit 1
fi
echo "✅ Login successful"
echo ""

# Test with real data that exists
echo "2. Testing Phase 1 - GET endpoints..."
echo -n "  - Students: "
curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/students" | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌')" 2>/dev/null

echo -n "  - Teachers: "
curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/teachers" | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌')" 2>/dev/null

echo -n "  - Classes: "
curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/classes" | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌')" 2>/dev/null

echo -n "  - Subjects: "
curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/subjects" | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌')" 2>/dev/null

echo ""
echo "3. Testing Phase 2 - GET endpoints..."
echo -n "  - Schedules: "
curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/schedules" | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌')" 2>/dev/null

echo -n "  - Student Attendances: "
curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/student-attendances" | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌')" 2>/dev/null

echo -n "  - Teacher Attendances: "
curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/teacher-attendances" | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌')" 2>/dev/null

echo -n "  - Leave Requests: "
curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/leave-requests" | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌')" 2>/dev/null

echo ""
echo "4. Testing Phase 2 - CREATE operations..."

# Get first student, teacher, class, subject IDs if exist
STUDENTS=$(curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/students")
STUDENT_ID=$(echo $STUDENTS | python3 -c "import sys, json; d=json.load(sys.stdin); print(d['data'][0]['id'] if len(d['data'])>0 else 0)" 2>/dev/null)

TEACHERS=$(curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/teachers")
TEACHER_ID=$(echo $TEACHERS | python3 -c "import sys, json; d=json.load(sys.stdin); print(d['data'][0]['id'] if len(d['data'])>0 else 0)" 2>/dev/null)

CLASSES=$(curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/classes")
CLASS_ID=$(echo $CLASSES | python3 -c "import sys, json; d=json.load(sys.stdin); print(d['data'][0]['id'] if len(d['data'])>0 else 0)" 2>/dev/null)

SUBJECTS=$(curl -s -H "Authorization: Bearer $TOKEN" "$API/api/v1/subjects")
SUBJECT_ID=$(echo $SUBJECTS | python3 -c "import sys, json; d=json.load(sys.stdin); print(d['data'][0]['id'] if len(d['data'])>0 else 0)" 2>/dev/null)

echo "  Using IDs: Student=$STUDENT_ID, Teacher=$TEACHER_ID, Class=$CLASS_ID, Subject=$SUBJECT_ID"

if [ "$CLASS_ID" != "0" ] && [ "$SUBJECT_ID" != "0" ] && [ "$TEACHER_ID" != "0" ]; then
  echo -n "  - Create Schedule: "
  SCHEDULE=$(curl -s -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -d "{\"class_id\":$CLASS_ID,\"subject_id\":$SUBJECT_ID,\"teacher_id\":$TEACHER_ID,\"day_of_week\":\"senin\",\"start_time\":\"08:00\",\"end_time\":\"09:00\",\"room\":\"Test Room\",\"semester\":\"ganjil\",\"academic_year\":\"2024/2025\"}" \
    "$API/api/v1/schedules")
  echo $SCHEDULE | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌ ' + d['message'])" 2>/dev/null
else
  echo "  - Create Schedule: ⏭️  Skipped (no master data)"
fi

if [ "$STUDENT_ID" != "0" ] && [ "$CLASS_ID" != "0" ]; then
  echo -n "  - Create Student Attendance: "
  ATT=$(curl -s -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -d "{\"student_id\":$STUDENT_ID,\"class_id\":$CLASS_ID,\"date\":\"2026-02-18\",\"status\":\"hadir\",\"time_in\":\"07:30\"}" \
    "$API/api/v1/student-attendances")
  echo $ATT | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌ ' + d.get('message','error'))" 2>/dev/null
else
  echo "  - Create Student Attendance: ⏭️  Skipped (no master data)"
fi

if [ "$TEACHER_ID" != "0" ]; then
  echo -n "  - Teacher Check-in: "
  CHECKIN=$(curl -s -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -d "{\"teacher_id\":$TEACHER_ID,\"location\":\"Ruang Guru\"}" \
    "$API/api/v1/teacher-attendances/check-in")
  echo $CHECKIN | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌ ' + d.get('message','error'))" 2>/dev/null
else
  echo "  - Teacher Check-in: ⏭️  Skipped (no teacher data)"
fi

if [ "$TEACHER_ID" != "0" ]; then
  echo -n "  - Create Leave Request: "
  LEAVE=$(curl -s -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
    -d "{\"teacher_id\":$TEACHER_ID,\"leave_type\":\"cuti\",\"start_date\":\"2026-03-01\",\"end_date\":\"2026-03-03\",\"reason\":\"Testing leave request with minimum 10 characters\"}" \
    "$API/api/v1/leave-requests")
  echo $LEAVE | python3 -c "import sys, json; d=json.load(sys.stdin); print('✅' if d['success'] else '❌ ' + d.get('message','error'))" 2>/dev/null
else
  echo "  - Create Leave Request: ⏭️  Skipped (no teacher data)"
fi

echo ""
echo "✅ All available tests completed!"
