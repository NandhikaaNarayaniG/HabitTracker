# Focus Tracker – Backend (Golang)

REST API for the Focus Tracker application. Authentication is implemented with clean architecture: thin controllers, services for business logic, and appropriate HTTP status codes.

## Auth API

### Base URL

- Local: `http://localhost:8080/api/v1`

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/auth/register` | Register with name, mobile, password; sends OTP to mobile |
| POST | `/auth/verify-otp` | Verify OTP and mark mobile as verified |
| POST | `/auth/login` | Login with mobile and password; returns JWT and user |
| GET | `/health` | Health check |

### Request/Response Examples

**Register** – `POST /api/v1/auth/register`

```json
// Request
{
  "name": "John Doe",
  "mobile": "9876543210",
  "password": "securepass123"
}

// Response 201
{
  "success": true,
  "data": {
    "message": "OTP sent to mobile number",
    "mobile": "9876543210",
    "otp": "123456"   // Only in dev (no JWT_SECRET); omit in production
  }
}
```

**Verify OTP** – `POST /api/v1/auth/verify-otp`

```json
// Request
{
  "mobile": "9876543210",
  "otp": "123456"
}

// Response 200
{
  "success": true,
  "data": { "message": "mobile number verified successfully" }
}
```

**Login** – `POST /api/v1/auth/login`

```json
// Request
{
  "mobile": "9876543210",
  "password": "securepass123"
}

// Response 200
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": "...",
      "name": "John Doe",
      "mobile": "9876543210",
      "mobile_verified": true,
      "created_at": "...",
      "updated_at": "..."
    }
  }
}
```

### Validation

- **name**: required, 1–100 characters  
- **mobile**: required, exactly 10 characters (digits recommended)  
- **password**: required, min 8 characters (register/login)  
- **otp**: required, exactly 6 characters  

### HTTP Status Codes

- `200` – OK (login, verify-otp success)  
- `201` – Created (register success)  
- `400` – Bad Request (invalid body, invalid OTP)  
- `401` – Unauthorized (invalid credentials)  
- `403` – Forbidden (mobile not verified)  
- `404` – Not Found (user not found)  
- `409` – Conflict (mobile already registered)  
- `422` – Unprocessable Entity (validation errors)  
- `500` – Internal Server Error  

---

## Focus Session API

All session endpoints require **Authorization: Bearer &lt;token&gt;** (JWT from login).

| Method | Path | Description |
|--------|------|-------------|
| POST | `/sessions` | Start a focus session (focusive or monitored) |
| GET | `/sessions/active` | Get current active session (if any) |
| GET | `/sessions` | List session history (query: `limit`, `offset`) |
| GET | `/sessions/{id}` | Get a session by ID |
| POST | `/sessions/{id}/complete` | Mark session as COMPLETED |
| POST | `/sessions/{id}/fail` | Mark session as FAILED |

### Modes

- **Focusive mode**: Self-managed. Omit `nominee_id` in start body.
- **Monitored mode**: Link to a nominee. Send `nominee_id` in start body (optional, extendable).

### State transitions

- **STARTED** → **COMPLETED** (via complete) or **STARTED** → **FAILED** (via fail).
- Duration is set when a session is completed or failed.

### Request/Response examples

**Start session** – `POST /api/v1/sessions`

```json
// Request (focusive)
{}

// Request (monitored)
{
  "nominee_id": "user-id-of-nominee",
  "planned_duration_mins": 25
}

// Response 201
{
  "success": true,
  "data": {
    "id": "...",
    "user_id": "...",
    "nominee_id": "user-id-of-nominee",
    "state": "STARTED",
    "planned_duration_mins": 25,
    "started_at": "2025-02-01T10:00:00Z",
    "created_at": "...",
    "updated_at": "..."
  }
}
```

**Complete** – `POST /api/v1/sessions/{id}/complete` → 200, session with `state: "COMPLETED"`, `ended_at`, `duration_seconds`.

**Fail** – `POST /api/v1/sessions/{id}/fail` → 200, session with `state: "FAILED"`, `ended_at`, `duration_seconds`.

**List history** – `GET /api/v1/sessions?limit=20&offset=0` → 200, `{ "sessions": [ ... ] }`.

### Session errors

- `409` – User already has an active session (cannot start another).
- `404` – Session not found or no active session.
- `400` – Session not active (e.g. complete/fail on already completed session).

---

## Accountability & Gamification API

All endpoints below require **Authorization: Bearer &lt;token&gt;** (JWT).

### Nominee setup and linking

| Method | Path | Description |
|--------|------|-------------|
| GET | `/users/me` | Get current user (includes `nominee_id` if set) |
| PATCH | `/users/me/nominee` | Link or unlink default nominee (body: `{ "nominee_id": "user-id" }` or `{}` to unlink) |

- **Failure detection**: When a **monitored** session is failed (`POST /sessions/{id}/fail`), the nominee receives a simulated notification (stored; no push/email).
- **Default nominee**: If you set a default nominee via `PATCH /users/me/nominee`, you can start a monitored session without sending `nominee_id` in the body; the server uses your linked nominee.

### Notifications (simulated nominee inbox)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/notifications` | List notifications for current user (query: `limit`, `offset`) |
| PATCH | `/notifications/{id}/read` | Mark notification as read |

### Streak and badges

| Method | Path | Description |
|--------|------|-------------|
| GET | `/streak` | Get current user's streak: `current_streak`, `longest_streak` |
| GET | `/badges` | List badges earned by current user (with `earned_at`) |
| GET | `/badges/rules` | List configurable badge rules (streak milestones) |

- **Streak**: One completion per calendar day (UTC) counts; multiple completions on the same day do not increase the streak (idempotent).
- **Badges**: Granted when the user's current streak reaches configurable milestones (e.g. 3, 7, 14, 30 days). Rules are configurable in code (`badge.NewService(repo, rules)`); no user-specific logic.

---

## Run locally

```bash
cd backend
go mod tidy
go run ./cmd/server
```

Server listens on `:8080` (or `PORT` env). Set `JWT_SECRET` in production; if unset, a dev secret is used and OTP is returned in register response for testing.

## Project layout (clean architecture)

```
backend/
├── cmd/server/          # Entry point
├── internal/
│   ├── domain/          # Entities, errors, repository interfaces (user, session, notification, streak, badge)
│   ├── repository/      # In-memory repos (user, session, notification, streak, badge)
│   ├── auth/            # Auth service + HTTP handler (thin)
│   ├── session/         # Focus session service + HTTP handler (thin); wires notification, streak, badge
│   ├── user/            # Nominee linking (profile) service + handler
│   ├── notification/    # Simulated nominee notifications (on monitored session fail)
│   ├── streak/          # Idempotent daily streak tracking
│   ├── badge/           # Configurable streak-milestone badges
│   └── otp/             # OTP generation, store, verify
└── pkg/
    ├── response/        # Standard JSON response helpers
    └── middleware/      # JWT auth middleware (user ID in context)
```

- **Controllers (handlers)**: Parse request, validate input, call service, write response.  
- **Services**: Business logic (auth, session, user/nominee, notification, streak, badge).  
- **Repositories**: Data access; implement `domain.*Repository` interfaces.  

Password hashing uses **bcrypt** (cost 12). OTP is 6-digit, 5-minute TTL; storage is in-memory (replace with Redis/SMS gateway for production).
