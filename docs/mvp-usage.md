# Checkco MVP Usage

## Start server

With Go 1.26.3 and Docker Compose installed, run these commands from the Checkco repository root:

```bash
docker compose up -d postgres
docker compose exec -T postgres pg_isready -h 127.0.0.1 -U checkco -d checkco
```

Once PostgreSQL reports that it is accepting connections, apply the migrations and start the API:

```bash
export DATABASE_URL='postgres://checkco:checkco_local@127.0.0.1:5432/checkco?sslmode=disable'
make migrate-up
HTTP_ADDR=127.0.0.1:8080 CORS_ALLOWED_ORIGINS=http://localhost:5173 make run
```

The Compose database uses local-only credentials and is bound to the loopback interface. If port 5432 is occupied, set `CHECKCO_POSTGRES_PORT` before running Compose and use that port in `DATABASE_URL`. You can also use an existing PostgreSQL server by supplying its connection URL instead of starting Compose.

When running the [Checklo frontend](https://github.com/nukkua/checklo) locally, set `VITE_API_URL=http://localhost:8080` and open it at `http://localhost:5173`. Change `CORS_ALLOWED_ORIGINS` if you use a different frontend origin.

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
