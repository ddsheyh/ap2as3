# Assignment 3

## Broker Choice: NATS
NATS was chosen for its ease of setup and stateless notifications. Switching to RabbitMQ would have required replacing nats.go and binding exclusive queues to each subscriber.

## Environment Variables

| Service              | Variable              | Default                                          |
|----------------------|-----------------------|--------------------------------------------------|
| doctor-service       | DATABASE_URL          | required                                         |
| doctor-service       | NATS_URL              | nats://localhost:4222                            |
| doctor-service       | GRPC_PORT             | 50051                                            |
| appointment-service  | DATABASE_URL          | required                                         |
| appointment-service  | NATS_URL              | nats://localhost:4222                            |
| appointment-service  | DOCTOR_SERVICE_ADDR   | localhost:50051                                  |
| appointment-service  | GRPC_PORT             | 50052                                            |
| notification-service | NATS_URL              | nats://localhost:4222                            |

## Infrastructure Setup

```bash
# PostgreSQL
docker run -d --name pg -e POSTGRES_PASSWORD=secret -p 5432:5432 postgres:16
```

```bash
# NATS
docker run -d --name nats -p 4222:4222 nats:latest
```

```bash
docker exec -it pg psql -U postgres -h localhost -c "CREATE DATABASE doctors;"
```

```bash
docker exec -it pg psql -U postgres -h localhost -c "CREATE DATABASE appointments;"
```

## Service Startup Order

```bash
# 1. doctor-service
cd doctor-service
DATABASE_URL="postgres://postgres:secret@localhost:5432/doctors?sslmode=disable" \
NATS_URL="nats://localhost:4222" go run .
```

```bash 
# 2. appointment-service
cd appointment-service
go mod tidy
DATABASE_URL="postgres://postgres:secret@localhost:5432/appointments?sslmode=disable" \
NATS_URL="nats://localhost:4222" go run .
```

```bash
# 3. notification-service
cd notification-service
go mod tidy
NATS_URL="nats://localhost:4222" go run .
```

## grpcurl Commands

```bash
# Create doctor
grpcurl -plaintext -d '{"full_name":"Dr. Aisha","specialization":"Cardiology","email":"aisha@clinic.kz"}' \
  localhost:50051 doctor.DoctorService/CreateDoctor

# Expected notification log:
# {"time":"...","subject":"doctors.created","event":{"event_type":"doctors.created",...}}
```
```bash
#List doctors
grpcurl -plaintext -d '{}' \
  localhost:50051 doctor.DoctorService/ListDoctors
```
```bash
# Create appointment
grpcurl -plaintext -d '{"title":"Consultation","doctor_id":"<id>"}' \
  localhost:50052 appointment.AppointmentService/CreateAppointment
```
```bash
# Update status
grpcurl -plaintext -d '{"id":"<id>","status":"in_progress"}' \
  localhost:50052 appointment.AppointmentService/UpdateAppointmentStatus
```

## Check errors

```bash
# AlreadyExists
grpcurl -plaintext \
  -d '{"full_name":"Another","email":"aisha@clinic.kz"}' \
  localhost:50051 doctor.DoctorService/CreateDoctor
# ERROR: email already exists

# NotFound
grpcurl -plaintext \
  -d '{"id":"fake-id-123"}' \
  localhost:50051 doctor.DoctorService/GetDoctor
# ERROR: doctor not found
```

## Check down migration

```bash
# Install golang-migrate CLI
brew install golang-migrate

# Backup migration
migrate \
  -path doctor-service/migrations \
  -database "postgres://postgres:secret@localhost:5432/doctors?sslmode=disable" \
  down 1

# The doctors table should disappear
docker exec -it pg psql -U postgres -d doctors -c "\dt"
# (0 rows) - tha table deleted

# Up again
migrate \
  -path doctor-service/migrations \
  -database "postgres://postgres:secret@localhost:5432/doctors?sslmode=disable" \
  up
```