package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"os"
	"strconv"

	"appointment-service/internal/cache"
	"appointment-service/internal/client"
	"appointment-service/internal/event"
	grpchandler "appointment-service/internal/handler"
	"appointment-service/internal/middleware"
	"appointment-service/internal/repository"
	"appointment-service/internal/usecase"
	pb "appointment-service/proto"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	driver, _ := postgres.WithInstance(db, &postgres.Config{})
	m, err := migrate.NewWithDatabaseInstance("file://migrations", "postgres", driver)
	if err != nil {
		log.Fatalf("migrate init: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("migrate up: %v", err)
	}
	log.Println("migrations applied successfully")

	var rdb *redis.Client
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}
	if opt, err := redis.ParseURL(redisURL); err != nil {
		log.Printf("warn: invalid REDIS_URL: %v — caching disabled", err)
	} else {
		rdb = redis.NewClient(opt)
		if err := rdb.Ping(context.Background()).Err(); err != nil {
			log.Printf("warn: Redis unavailable (%v) — caching disabled", err)
			rdb = nil
		} else {
			log.Println("Redis connected")
		}
	}

	var pub event.EventPublisher
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}
	p, err := event.NewNATSPublisher(natsURL)
	if err != nil {
		log.Printf("warn: NATS unavailable (%v)", err)
		pub = &event.NoopPublisher{}
	} else {
		pub = p
		defer p.Close()
	}

	doctorAddr := os.Getenv("DOCTOR_SERVICE_ADDR")
	if doctorAddr == "" {
		doctorAddr = "localhost:50051"
	}
	dc, err := client.NewDoctorClient(doctorAddr)
	if err != nil {
		log.Fatalf("doctor client: %v", err)
	}
	defer dc.Close()

	rpm := 100
	if v := os.Getenv("RATE_LIMIT_RPM"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			rpm = n
		}
	}

	repo := repository.NewAppointmentPostgresRepo(db)
	apptCache := cache.NewRedisCache(rdb)
	uc := usecase.NewAppointmentUseCase(repo, dc, apptCache, pub)
	h := grpchandler.NewAppointmentHandler(uc)

	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50052"
	}
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer(grpc.UnaryInterceptor(middleware.RateLimiterInterceptor(rdb, rpm)))
	pb.RegisterAppointmentServiceServer(s, h)
	reflection.Register(s)
	log.Printf("appointment-service listening on :%s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
