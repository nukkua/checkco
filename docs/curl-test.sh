#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
COOKIE_A="${COOKIE_A:-/tmp/checkco-a.cookie}"
COOKIE_B="${COOKIE_B:-/tmp/checkco-b.cookie}"
EMAIL_A="${EMAIL_A:-alice@example.com}"
EMAIL_B="${EMAIL_B:-bob@example.com}"
PASSWORD="${PASSWORD:-password123}"
TASK_FILE="${TASK_FILE:-/tmp/checkco-task.png}"

rm -f "$COOKIE_A" "$COOKIE_B"

echo "== health =="
curl -sS "$BASE_URL/health"
echo

echo "== signup user A =="
curl -sS -c "$COOKIE_A" \
  -H 'Content-Type: application/json' \
  -d '{"email":"'"$EMAIL_A"'","password":"'"$PASSWORD"'","display_name":"Alice"}' \
  "$BASE_URL/auth/signup"
echo

echo "== auth/me user A =="
curl -sS -b "$COOKIE_A" "$BASE_URL/auth/me"
echo

echo "== create couple user A =="
curl -sS -b "$COOKIE_A" \
  -H 'Content-Type: application/json' \
  -d '{}' \
  "$BASE_URL/couples"
echo

echo "== invite user B by email =="
INVITE_JSON=$(curl -sS -b "$COOKIE_A" \
  -H 'Content-Type: application/json' \
  -d '{"email":"'"$EMAIL_B"'"}' \
  "$BASE_URL/couples/invite")
echo "$INVITE_JSON"
echo

TOKEN=$(printf '%s' "$INVITE_JSON" | python3 -c 'import sys,json; print(json.load(sys.stdin)["invite"]["token"])')
echo "invite token: $TOKEN"
echo

echo "== signup user B =="
curl -sS -c "$COOKIE_B" \
  -H 'Content-Type: application/json' \
  -d '{"email":"'"$EMAIL_B"'","password":"'"$PASSWORD"'","display_name":"Bob"}' \
  "$BASE_URL/auth/signup"
echo

echo "== user B joins couple =="
curl -sS -b "$COOKIE_B" \
  -H 'Content-Type: application/json' \
  -d '{"token":"'"$TOKEN"'"}' \
  "$BASE_URL/couples/join"
echo

echo "== view couple as user A =="
curl -sS -b "$COOKIE_A" "$BASE_URL/couples/me"
echo

echo "== view couple as user B =="
curl -sS -b "$COOKIE_B" "$BASE_URL/couples/me"
echo

printf '\x89PNG\r\n\x1a\n' > "$TASK_FILE"

echo "== create daily task as user A =="
TASK_JSON=$(curl -sS -b "$COOKIE_A" \
  -H 'Content-Type: application/json' \
  -d '{"title":"Exercise","description":"30 minutes","period":"daily","price_cents":500,"completion_limit":1}' \
  "$BASE_URL/tasks")
echo "$TASK_JSON"
echo

TASK_ID=$(printf '%s' "$TASK_JSON" | python3 -c 'import sys,json; print(json.load(sys.stdin)["task"]["id"])')
echo "task id: $TASK_ID"
echo

echo "== list daily tasks as user A =="
TASKS_JSON=$(curl -sS -b "$COOKIE_A" "$BASE_URL/tasks?period=daily")
echo "$TASKS_JSON"
echo

INSTANCE_ID=$(printf '%s' "$TASKS_JSON" | python3 -c 'import sys,json; data=json.load(sys.stdin); print(data["tasks"][0]["instances"][0]["id"])')
echo "first instance id: $INSTANCE_ID"
echo

echo "== list daily tasks as user B (couple visibility) =="
curl -sS -b "$COOKIE_B" "$BASE_URL/tasks?period=daily"
echo

echo "== user B cannot mark user A task done =="
curl -sS -i -b "$COOKIE_B" \
  -X PATCH \
  -H 'Content-Type: application/json' \
  -d '{"done":true}' \
  "$BASE_URL/tasks/$TASK_ID/instances/$INSTANCE_ID/done"
echo

echo "== user A marks task instance done =="
curl -sS -b "$COOKIE_A" \
  -X PATCH \
  -H 'Content-Type: application/json' \
  -d '{"done":true}' \
  "$BASE_URL/tasks/$TASK_ID/instances/$INSTANCE_ID/done"
echo

echo "== user A marks task instance paid =="
curl -sS -b "$COOKIE_A" \
  -X PATCH \
  -H 'Content-Type: application/json' \
  -d '{"paid":true}' \
  "$BASE_URL/tasks/$TASK_ID/instances/$INSTANCE_ID/paid"
echo

echo "== upload PNG attachment to task =="
curl -sS -b "$COOKIE_A" \
  -F "file=@$TASK_FILE;type=image/png" \
  "$BASE_URL/tasks/$TASK_ID/attachments"
echo

echo "== couple debts =="
curl -sS -b "$COOKIE_A" "$BASE_URL/debts/couple"
echo

echo "== SSE events smoke test =="
timeout 2 curl -sS -N -b "$COOKIE_B" "$BASE_URL/events" >/tmp/checkco-events.out 2>/dev/null || true
cat /tmp/checkco-events.out || true
echo

echo "== logout user A =="
curl -sS -b "$COOKIE_A" -c "$COOKIE_A" -X POST "$BASE_URL/auth/logout"
echo

echo "== auth/me after logout should fail =="
curl -sS -i -b "$COOKIE_A" "$BASE_URL/auth/me"
echo
