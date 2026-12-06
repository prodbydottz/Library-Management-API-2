#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
ADMIN_EMAIL="${ADMIN_EMAIL:-admin@example.com}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:-admin-password}"

pass=0
fail=0

check() {
  local name="$1" expected="$2" actual="$3"
  if [[ "$actual" == "$expected" ]]; then
    echo "PASS  $name -> $actual"
    pass=$((pass + 1))
  else
    echo "FAIL  $name -> expected $expected, got $actual"
    fail=$((fail + 1))
  fi
}

status() {
  curl -s -o /dev/null -w "%{http_code}" "$@"
}

check "1. Health" 200 "$(status "$BASE_URL/api/health")"
check "2. Health DB" 200 "$(status "$BASE_URL/api/health/db")"

EMAIL="user-$(date +%s)@example.com"
check "3. Register user" 201 "$(status -X POST -H 'Content-Type: application/json' -d '{"username":"testuser","email":"'$EMAIL'","password":"password123"}' "$BASE_URL/api/auth/register")"
check "4. Duplicate email" 409 "$(status -X POST -H 'Content-Type: application/json' -d '{"username":"testuser2","email":"'$EMAIL'","password":"password123"}' "$BASE_URL/api/auth/register")"

TOKEN=$(curl -s -X POST -H 'Content-Type: application/json' -d '{"login":"'$EMAIL'","password":"password123"}' "$BASE_URL/api/auth/login" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
ADMIN_TOKEN=$(curl -s -X POST -H 'Content-Type: application/json' -d '{"login":"'$ADMIN_EMAIL'","password":"'$ADMIN_PASSWORD'"}' "$BASE_URL/api/auth/login" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

check "5. Login correct" 200 "$(status -X POST -H 'Content-Type: application/json' -d '{"login":"'$EMAIL'","password":"password123"}' "$BASE_URL/api/auth/login")"
check "6. Login wrong password" 401 "$(status -X POST -H 'Content-Type: application/json' -d '{"login":"'$EMAIL'","password":"wrong"}' "$BASE_URL/api/auth/login")"
check "7. Protected without token" 401 "$(status "$BASE_URL/api/books")"
check "8. Invalid JWT" 401 "$(status -H 'Authorization: Bearer invalid.jwt.token' "$BASE_URL/api/books")"
check "9. Expired JWT" 401 "$(status -H 'Authorization: Bearer expired.jwt.token' "$BASE_URL/api/books")"
check "10. Books as USER" 200 "$(status -H "Authorization: Bearer $TOKEN" "$BASE_URL/api/books")"
check "11. Create book as USER" 403 "$(status -X POST -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"title":"Test","author":"Author","year":2024,"genre":"test","total_copies":1,"available_copies":1}' "$BASE_URL/api/books")"
check "12. Create book as ADMIN" 201 "$(status -X POST -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' -d '{"title":"Test Book","author":"Test Author","year":2024,"genre":"test","total_copies":1,"available_copies":1}' "$BASE_URL/api/books")"
check "13. Get book from PostgreSQL" 200 "$(status -H "Authorization: Bearer $ADMIN_TOKEN" "$BASE_URL/api/books/1")"
check "14. Update book" 200 "$(status -X PUT -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' -d '{"title":"Updated Book","author":"Test Author","year":2024,"genre":"test","total_copies":1,"available_copies":1}' "$BASE_URL/api/books/1")"
check "15. Data persistence" 200 "$(status -H "Authorization: Bearer $ADMIN_TOKEN" "$BASE_URL/api/books/1")"
check "16. Borrow transaction" 201 "$(status -X POST -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' -d '{"book_id":1,"reader_id":1,"days":14}' "$BASE_URL/api/loans")"
check "17. Return loan" 200 "$(status -X PUT -H "Authorization: Bearer $ADMIN_TOKEN" "$BASE_URL/api/loans/1/return")"
check "18. Second return" 409 "$(status -X PUT -H "Authorization: Bearer $ADMIN_TOKEN" "$BASE_URL/api/loans/1/return")"
check "19. SQL injection search" 200 "$(status -H "Authorization: Bearer $ADMIN_TOKEN" "$BASE_URL/api/books/search?q=%27%20OR%201%3D1%20--")"
check "20. Statistics" 200 "$(status -H "Authorization: Bearer $ADMIN_TOKEN" "$BASE_URL/api/statistics")"

echo
echo "Passed: $pass, Failed: $fail"
[[ "$fail" -eq 0 ]]
