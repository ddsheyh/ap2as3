# Assignment 4 — Caching & Background Jobs

Medical Scheduling Platform Extension: Redis cache, rate limiter, background job queue, mock notification gateway
## Caching strategies

| Service     | Operation               | Strategy      | Key                             | Why                                                                |
|-------------|-------------------------|---------------|---------------------------------|--------------------------------------------------------------------|
| Doctor      | GetDoctor               | Cache-Aside   | `doctor:<id>`                   | Doctor data changes rarely - cache reduces the load on the database         |
| Doctor      | ListDoctors             | Cache-Aside   | `doctors:list`                  | The list is frequently requested and is invalidated upon creation.            |
| Doctor      | CreateDoctor            | Write-Through | `doctors:list` (del)            | Invalidate a list immediately after writing - no stale reads            |
| Appointment | GetAppointment          | Cache-Aside   | `appointment:<id>`              | Standard read-through, DB as a source of truth                   |
| Appointment | ListAppointments        | Cache-Aside   | `appointments:list`             | Similar to the list of doctors                                         |
| Appointment | CreateAppointment       | Write-Around  | `appointments:list` (del)       | A new entry is not immediately needed in the cache - Write-Around saves resources |
| Appointment | UpdateAppointmentStatus | Write-Through | `appointment:<id>` + list (del) | Update the cache and invalidate the list atomically after writing to the DB     |

## Infrastructure Setup

```bash
# PostgreSQL
docker run -d --name pg \
  -e POSTGRES_PASSWORD=secret \
  -p 5432:5432 postgres:16
```

```bash
# Redis
docker run -d --name redis \
  -p 6379:6379 redis:7-alpine
```

```bash
# NATS
docker run -d --name nats \
  -p 4222:4222 nats:latest
```

```bash
# Create DataBase
docker exec -it pg psql -U postgres -c "CREATE DATABASE doctors;"
```

```bash
docker exec -it pg psql -U postgres -c "CREATE DATABASE appointments;"
```
 
---

## The order of launching services

```bash
# 1. Mock Gateway
cd mock-gateway
GATEWAY_PORT=8080 go run .
```

```bash
# 2. Doctor Service
cd doctor-service
DATABASE_URL="postgres://postgres:secret@localhost:5432/doctors?sslmode=disable" \
NATS_URL="nats://localhost:4222" \
REDIS_URL="redis://localhost:6379" \
CACHE_TTL_SECONDS=60 \
RATE_LIMIT_RPM=100 \
GRPC_PORT=50051 \
go run .
```

```bash
# 3. Appointment Service
cd appointment-service
DATABASE_URL="postgres://postgres:secret@localhost:5432/appointments?sslmode=disable" \
NATS_URL="nats://localhost:4222" \
REDIS_URL="redis://localhost:6379" \
CACHE_TTL_SECONDS=60 \
RATE_LIMIT_RPM=100 \
DOCTOR_SERVICE_ADDR=localhost:50051 \
GRPC_PORT=50052 \
go run .
```

```bash
# 4. Notification Service
cd notification-service
NATS_URL="nats://localhost:4222" \
REDIS_URL="redis://localhost:6379" \
GATEWAY_URL="http://localhost:8080" \
WORKER_POOL_SIZE=3 \
go run .
```
 
---

## Demonstration commands

### Create doctor

```bash
grpcurl -plaintext \
  -d '{"full_name":"Dr. Daniyal","specialization":"Dantist","email":"daniyal@clinic.kz"}' \
  localhost:50051 doctor.DoctorService/CreateDoctor
```

### Checkpoint 1 — Cache Hit

```bash
# Run Redis monitoring in a separate terminal
redis-cli MONITOR
 
# The first call is cache miss: GET miss + SET
grpcurl -plaintext -d '{"id":"<doctor_id>"}' localhost:50051 doctor.DoctorService/GetDoctor
 
# Second call - cache hit: only GET, no query to the DB
grpcurl -plaintext -d '{"id":"<doctor_id>"}' localhost:50051 doctor.DoctorService/GetDoctor
```

### Checkpoint 2 — Rate Limiter

```bash
# Send 110 requests in a row (limit 100/min)
for i in $(seq 1 110); do
  grpcurl -plaintext -d '{}' localhost:50051 doctor.DoctorService/ListDoctors 2>&1 | tail -1
done
```

### Checkpoint 3 — Job Queue & Gateway

```bash
# Create appointment
grpcurl -plaintext \
  -d '{"title":"Consultation","doctor_id":"<doctor_id>"}' \
  localhost:50052 appointment.AppointmentService/CreateAppointment
 
# Update status to done - job queue trigger
grpcurl -plaintext \
  -d '{"id":"<appointment_id>","status":"done"}' \
  localhost:50052 appointment.AppointmentService/UpdateAppointmentStatus
```

### Checkpoint 4 — Idempotency

```bash
# Check a key in Redis
redis-cli GET "idempotency:<sha256_key>"
# → "done"
 
# Republish the same event in NATS
nats pub appointments.status_updated '{"event_type":"appointments.status_updated","id":"<id>","occurred_at":"<same_time>","old_status":"in_progress","new_status":"done","doctor_id":"<doctor_id>"}'
```

### Checkpoint 5 — Dead Letter

```bash
# Stop mock-gateway (Control+C)
 
# Update the status of the new appointment to done
grpcurl -plaintext \
  -d '{"id":"<new_appointment_id>","status":"done"}' \
  localhost:50052 appointment.AppointmentService/UpdateAppointmentStatus
```

## Checking the cache via Redis CLI

```bash
# View all keys
redis-cli KEYS "*"
 
# View a specific doctor's cache
redis-cli GET "doctor:<id>"
 
# View TTL
redis-cli TTL "doctor:<id>"
 
# Real-time command monitoring
redis-cli MONITOR
```