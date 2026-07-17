# Ticket System Backend (Go)

A lightweight REST API for a ticket system built in Golang.

## Assignment Coverage

This project implements the required assignment scope:

- User registration and login
- JWT-protected ticket APIs
- Ticket creation
- Logged-in user ticket listing
- Own-ticket-only access by ID
- Own-ticket-only status updates
- Valid status flow: `open` -> `in_progress` -> `closed`
- Dockerized local run

## Design Notes

- Storage supports both `memory` and `sqlite`
- Authentication uses JWT with `Authorization: Bearer <token>`
- Passwords are stored as bcrypt hashes
- Ownership checks prevent users from viewing or updating other users' tickets
- The server listens on `PORT` and defaults to `8080`

## Environment Variables

| Variable | Required | Default | Notes |
| --- | --- | --- | --- |
| `PORT` | No | `8080` | Port the HTTP server listens on |
| `JWT_SECRET` | No | built-in dev secret | Set a real secret for deployment |
| `DB_TYPE` | No | `memory` | Supported values: `memory`, `sqlite` |
| `DB_PATH` | No | `tickets.db` | Used only when `DB_TYPE=sqlite` |
| `LOG_FORMAT` | No | `text` | Supported values: `text`, `json` |

Example local PowerShell setup:

```powershell
$env:PORT="8080"
$env:JWT_SECRET="super-secret-change-me-in-production"
$env:DB_TYPE="sqlite"
$env:DB_PATH="tickets.db"
$env:LOG_FORMAT="text"
```

## Local Run

### Run with Go

Requires Go `1.26+` in this repository setup.

```powershell
cd "C:\Users\br102\OneDrive\Desktop\eva bharat"
$env:PORT="8080"
$env:JWT_SECRET="super-secret-change-me-in-production"
$env:DB_TYPE="sqlite"
$env:DB_PATH="tickets.db"
$env:LOG_FORMAT="text"
go run main.go
```

Health check:

```powershell
Invoke-RestMethod -Method Get http://localhost:8080/health
```

### Run with Docker

Build:

```powershell
docker build -t ticket-system .
```

Run:

```powershell
docker run --rm -p 8080:8080 `
  -e PORT=8080 `
  -e JWT_SECRET=super-secret-change-me-in-production `
  -e DB_TYPE=memory `
  -e LOG_FORMAT=text `
  ticket-system
```

Health check:

```powershell
Invoke-RestMethod -Method Get http://localhost:8080/health
```

## API Contract

### Public Endpoints

#### `GET /health`

Response:

```json
{
  "status": "ok"
}
```

#### `POST /auth/register`

Request:

```json
{
  "username": "john_doe",
  "password": "securepassword123"
}
```

#### `POST /auth/login`

Request:

```json
{
  "username": "john_doe",
  "password": "securepassword123"
}
```

Response:

```json
{
  "token": "<JWT_TOKEN_STRING>"
}
```

### Protected Endpoints

All protected endpoints require:

```text
Authorization: Bearer <JWT_TOKEN_STRING>
```

#### `POST /tickets`

Request:

```json
{
  "title": "Server down",
  "description": "Production API not responding"
}
```

#### `GET /tickets`

Returns only the logged-in user's tickets.

#### `GET /tickets/{id}`

Returns a ticket only if the logged-in user owns it.

#### `PATCH /tickets/{id}/status`

Request:

```json
{
  "status": "in_progress"
}
```

Allowed transitions:

- `open` -> `in_progress`
- `in_progress` -> `closed`

Blocked transitions:

- `in_progress` -> `open`
- `closed` -> `open`
- `closed` -> `in_progress`

## Quick PowerShell API Demo

Register:

```powershell
Invoke-RestMethod -Method Post http://localhost:8080/auth/register `
  -ContentType "application/json" `
  -Body '{"username":"alice","password":"password123"}'
```

Login:

```powershell
$login = Invoke-RestMethod -Method Post http://localhost:8080/auth/login `
  -ContentType "application/json" `
  -Body '{"username":"alice","password":"password123"}'

$token = $login.token
$headers = @{ Authorization = "Bearer $token" }
```

Create ticket:

```powershell
Invoke-RestMethod -Method Post http://localhost:8080/tickets `
  -Headers $headers `
  -ContentType "application/json" `
  -Body '{"title":"Server down","description":"Production API not responding"}'
```

List own tickets:

```powershell
Invoke-RestMethod -Method Get http://localhost:8080/tickets `
  -Headers $headers
```

Get own ticket by ID:

```powershell
Invoke-RestMethod -Method Get http://localhost:8080/tickets/1 `
  -Headers $headers
```

Update status:

```powershell
Invoke-RestMethod -Method Patch http://localhost:8080/tickets/1/status `
  -Headers $headers `
  -ContentType "application/json" `
  -Body '{"status":"closed"}'
```

## Deployment

### Recommended Free Hosting Choice

This project is ready to deploy as a Docker-based web service on Render.

Recommended Render environment variables:

- `PORT=10000`
- `JWT_SECRET=<set-a-real-secret>`
- `DB_TYPE=memory`
- `LOG_FORMAT=text`

Use `DB_TYPE=memory` for free hosting if the platform has an ephemeral filesystem. A local SQLite file such as `tickets.db` is fine for local development, but it is not reliable on free instances that lose local files on restart or idle spin-down.

### Render Deployment Steps

1. Push this project to a GitHub repository.
2. Sign in to Render.
3. Create a new `Web Service`.
4. Connect the GitHub repository.
5. Choose `Docker` as the runtime.
6. Keep the root `Dockerfile`.
7. Add the environment variables listed above.
8. Deploy the service.
9. Verify the public health endpoint.

### Submission URLs

Fill these after deployment:

- GitHub Repository: `https://github.com/<your-username>/<your-repo>`
- Deployed Base URL: `https://<your-service>.onrender.com`
- Public Health URL: `https://<your-service>.onrender.com/health`

## Testing

Run the test suite:

```powershell
go test -v ./...
```

## Submission Checklist

- Working source code in a public GitHub repository
- Working `Dockerfile`
- README with local run and Docker run instructions
- Deployed public service URL
- Public `/health` endpoint URL
- `.env.example` included
