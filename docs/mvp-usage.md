# Checkco MVP Usage

## Start server

```bash
make migrate-up
make run
```

Server uses `.env`:

```env
HTTP_ADDR=:8080
DATABASE_URL=./data/app.db
SESSION_COOKIE_NAME=session_id
SESSION_TTL_HOURS=720
```

## Run full curl test

```bash
chmod +x docs/curl-test.sh
./docs/curl-test.sh
```

Optional custom base URL:

```bash
BASE_URL=http://localhost:18080 ./docs/curl-test.sh
```

Optional custom emails:

```bash
EMAIL_A=a@test.com EMAIL_B=b@test.com ./docs/curl-test.sh
```

## Commands explained

### 1. Health check

```bash
curl http://localhost:8080/health
```

Expected:

```txt
ok
```

Confirms server running.

### 2. Signup first user

```bash
curl -c /tmp/checkco-a.cookie \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"password123","display_name":"Alice"}' \
  http://localhost:8080/auth/signup
```

Creates user and stores HTTP-only session cookie in `/tmp/checkco-a.cookie`.

### 3. Check current user

```bash
curl -b /tmp/checkco-a.cookie http://localhost:8080/auth/me
```

Uses saved session cookie. Returns authenticated user.

### 4. Create couple

```bash
curl -b /tmp/checkco-a.cookie \
  -H 'Content-Type: application/json' \
  -d '{}' \
  http://localhost:8080/couples
```

Creates couple for authenticated user. User now belongs to one couple.

### 5. Invite partner by email

```bash
curl -b /tmp/checkco-a.cookie \
  -H 'Content-Type: application/json' \
  -d '{"email":"bob@example.com"}' \
  http://localhost:8080/couples/invite
```

Creates invite for exact email. Response includes `invite.token`. MVP returns token directly; later app can send email.

### 6. Signup partner

```bash
curl -c /tmp/checkco-b.cookie \
  -H 'Content-Type: application/json' \
  -d '{"email":"bob@example.com","password":"password123","display_name":"Bob"}' \
  http://localhost:8080/auth/signup
```

Partner must use same email as invite.

### 7. Join couple

```bash
curl -b /tmp/checkco-b.cookie \
  -H 'Content-Type: application/json' \
  -d '{"token":"PASTE_INVITE_TOKEN_HERE"}' \
  http://localhost:8080/couples/join
```

Adds partner to couple if:

- token exists
- invite email matches logged-in user email
- user is not already in couple
- couple has fewer than two members
- invite not expired or accepted

### 8. View couple and members

```bash
curl -b /tmp/checkco-a.cookie http://localhost:8080/couples/me
curl -b /tmp/checkco-b.cookie http://localhost:8080/couples/me
```

Both users should see same couple and both members.

### 9. Login existing user

```bash
curl -c /tmp/checkco-a.cookie \
  -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"password123"}' \
  http://localhost:8080/auth/login
```

Creates new session cookie for existing user.

### 10. Logout

```bash
curl -b /tmp/checkco-a.cookie -c /tmp/checkco-a.cookie \
  -X POST http://localhost:8080/auth/logout
```

Deletes server session and clears cookie.

## Reset local database

```bash
rm -f data/app.db data/app.db-shm data/app.db-wal
make migrate-up
```

Use this when emails already exist from prior tests.
