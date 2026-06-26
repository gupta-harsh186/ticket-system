# Ticket System — Backend

A minimal REST API for a ticket management system built in **Go 1.22** with **JWT authentication** and **in-memory storage**.

---

## Tech Stack

| Concern | Choice |
|---|---|
| Language | Go 1.22 |
| Auth | JWT (HS256) via `golang-jwt/jwt` |
| Password hashing | `bcrypt` |
| Storage | Thread-safe in-memory store |
| Router | Go 1.22 stdlib `net/http` (method+path patterns) |
| Containerisation | Docker (multi-stage, non-root Alpine image) |

---

## Local Development

### Prerequisites
- Go 1.22+
- Git

```bash
# Clone the repo
git clone <your-repo-url>
cd Backend

# Install dependencies
go mod tidy

# Run the server (default port 8080)
go run .

# Verify
curl http://localhost:8080/health
```

### With a custom JWT secret
```bash
JWT_SECRET=my-super-secret go run .
```

---

## Docker

### Build and run locally
```bash
docker build -t ticket-system .
docker run -p 8080:8080 ticket-system

# Verify
curl http://localhost:8080/health
```

### With environment variables
```bash
docker run -p 8080:8080 \
  -e JWT_SECRET=my-super-secret \
  ticket-system
```

---

## API Reference

### Health Check
```
GET /health
```
Response `200 OK`:
```json
{ "status": "ok" }
```

---

### Register
```
POST /auth/register
Content-Type: application/json

{
  "username": "alice",
  "email":    "alice@example.com",
  "password": "secret123"
}
```
Response `201 Created`:
```json
{
  "id":         "uuid",
  "username":   "alice",
  "email":      "alice@example.com",
  "created_at": "2024-01-01T00:00:00Z"
}
```

---

### Login
```
POST /auth/login
Content-Type: application/json

{
  "email":    "alice@example.com",
  "password": "secret123"
}
```
Response `200 OK`:
```json
{ "token": "<JWT>" }
```

---

### Create Ticket *(protected)*
```
POST /tickets
Authorization: Bearer <token>
Content-Type: application/json

{
  "title":       "Login button broken",
  "description": "Users cannot log in on Safari"
}
```
Response `201 Created`:
```json
{
  "id":          "uuid",
  "title":       "Login button broken",
  "description": "Users cannot log in on Safari",
  "status":      "open",
  "user_id":     "uuid",
  "created_at":  "2024-01-01T00:00:00Z",
  "updated_at":  "2024-01-01T00:00:00Z"
}
```

---

### List My Tickets *(protected)*
```
GET /tickets
Authorization: Bearer <token>
```
Response `200 OK`: array of ticket objects (only the caller's tickets).

---

### Get Ticket by ID *(protected)*
```
GET /tickets/{id}
Authorization: Bearer <token>
```
Response `200 OK`: ticket object. Returns `403` if the ticket belongs to another user.

---

### Update Ticket Status *(protected)*
```
PATCH /tickets/{id}/status
Authorization: Bearer <token>
Content-Type: application/json

{ "status": "in_progress" }
```
Response `200 OK`: updated ticket object.

**Valid transitions:**
```
open → in_progress → closed
```
Attempting to move a closed ticket or skip a step returns `422 Unprocessable Entity`.

---

## Status Flow

```
┌──────┐     ┌─────────────┐     ┌────────┐
│ open │────▶│ in_progress │────▶│ closed │
└──────┘     └─────────────┘     └────────┘
                                      │
                              (no transition out)
```

---

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `JWT_SECRET` | `change-me-in-production-secret-key` | HMAC signing secret |
| `PORT` | `8080` | HTTP listen port |

Copy `.env.example` → `.env` and fill in your values before running in production.

---

## Deployment

The service is deployed at: **`<YOUR_DEPLOYED_URL>`**

Public health check: `GET <YOUR_DEPLOYED_URL>/health`

### Deploy on Render (free tier — recommended)
1. Push this repo to GitHub.
2. Create a new **Web Service** on [render.com](https://render.com) pointing to the repo.
3. Set **Runtime** to `Docker`.
4. Add environment variable `JWT_SECRET` in the Render dashboard.
5. Render will build and deploy automatically. The public URL is your `<YOUR_DEPLOYED_URL>`.

---

## Assumptions

- Storage is **in-memory**; all data is lost on restart. This satisfies the assignment's "simple store" requirement. Swap `store.go` for a SQLite/Postgres adapter to persist data.
- Tokens expire after **24 hours**.
- A user can only see and update **their own** tickets — enforced at the handler level, not just the store.
- The status transition is strictly linear: `open → in_progress → closed`. Attempting any other transition (including reopening a closed ticket) returns `422`.
