# SpotSync API

SpotSync is a Go REST API for smart parking and EV charging spot reservations at busy venues such as airports and malls. It manages users, parking zones, availability, and reservations while protecting limited-capacity zones from overbooking with PostgreSQL row-level locking.

## Features

- Public user registration and login
- JWT authentication with `user_id` and `role` claims
- Role-based authorization for `driver` and `admin`
- Admin parking-zone create, update, and delete
- Public parking-zone listing with dynamic `available_spots`
- Authenticated reservation creation
- Concurrency-safe capacity checks using GORM transactions and `FOR UPDATE`
- Drivers can view and cancel only their own reservations
- Admins can view all reservations
- Standard success/error JSON response envelopes
- DTO validation using `go-playground/validator/v10`
- PostgreSQL connection pooling and CORS configuration

## Tech Stack

- Go 1.22+
- Echo v4
- GORM with PostgreSQL driver
- PostgreSQL, suitable for NeonDB, Supabase, or Aiven
- JWT using `github.com/golang-jwt/jwt/v5`
- bcrypt password hashing
- `go-playground/validator/v10`

## Architecture

The project follows the same domain-oriented clean architecture style as the reference `gotickets` project:

```text
cmd/main.go
  -> internal/config
  -> internal/server
  -> internal/domain/{user,zone,reservation}
       -> dto
       -> handler
       -> service
       -> repository
       -> entity/model
```

Request flow:

```text
HTTP Handler -> Service -> Repository -> PostgreSQL
```

Handlers bind and validate DTOs, read JWT context, and return JSON. Services contain business rules such as password hashing, JWT generation, ownership checks, and response mapping. Repositories contain all GORM queries, transactions, preloads, and row locks.

## Environment Variables

Create a `.env` file based on `.env.example`:

```env
DSN="host=localhost user=postgres password=postgres dbname=spotsync port=5432 sslmode=disable TimeZone=UTC"
PORT=8080
JWT_SECRET=change_me
ALLOWED_ORIGINS=*
```

## Run Locally

```powershell
go mod tidy
go run ./cmd
```

Health check:

```text
GET /health
```

## API Endpoints

Base path: `/api/v1`

### Auth

- `POST /auth/register` - public user registration
- `POST /auth/login` - public login, returns JWT

### Parking Zones

- `POST /zones` - admin only, create zone
- `GET /zones` - public, list zones with `available_spots`
- `GET /zones/:id` - public, get one zone with `available_spots`
- `PUT /zones/:id` - admin only, update zone
- `DELETE /zones/:id` - admin only, delete zone

### Reservations

- `POST /reservations` - authenticated, create reservation
- `GET /reservations/my-reservations` - authenticated, current user's reservations
- `DELETE /reservations/:id` - authenticated, cancel reservation
- `GET /reservations` - admin only, list all reservations

## Concurrency Safety

Reservation creation is protected in `internal/domain/reservation/repository.go` with a GORM transaction and PostgreSQL row-level lock:

```go
tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&parkingZone, reservation.ZoneID)
```

Inside the same transaction, the repository checks active reservations and creates the reservation only if capacity is still available. This prevents two simultaneous requests from reserving the final spot twice.

## Deployment Notes

Recommended deployment stack:

- API hosting: Render, Railway, or Fly.io
- Database: NeonDB, Supabase, or Aiven PostgreSQL
- Required production env vars: `DSN`, `PORT`, `JWT_SECRET`, `ALLOWED_ORIGINS`

Use a strong `JWT_SECRET` in production and set `ALLOWED_ORIGINS` to your deployed frontend/domain instead of `*`.
