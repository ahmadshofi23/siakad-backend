#!/bin/bash
echo "Quick API Test"

# Get old backend process (from previous run that was working)
curl -s http://localhost:8080/health && echo "Backend is running" || echo "Backend NOT running"

# Login
TOKEN=$(curl -s -X POST "http://localhost:8080/api/v1/auth/login" -H "Content-Type: application/json" -d '{"email":"admin@siakad.com","password":"admin123"}' | jq -r '.data.access_token // empty')

if [ -z "$TOKEN" ]; then
  echo "❌ Login failed - no token"
  exit 1
fi

echo "✅ Login OK - Token: ${TOKEN:0:30}..."

# Get data
curl -s -X GET "http://localhost:8080/api/v1/classes" -H "Authorization: Bearer $TOKEN" | jq '.success, .data | length'
