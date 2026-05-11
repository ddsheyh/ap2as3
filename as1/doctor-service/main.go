package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"os"
	"strconv"

	"doctor-service/internal/cache"
	"doctor-service/internal/event"
	grpchandler "doctor-service/internal/handler"
	"doctor-service/internal/middleware"
	"doctor-service/internal/repository"
	"doctor-service/internal/usecase"
	pb "doctor-service/proto"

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

	// Redis — best-effort (сервис не падает если Redis недоступен)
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
		log.Printf("warn: NATS unavailable: %v", err)
		pub = &event.NoopPublisher{}
	} else {
		pub = p
		defer p.Close()
	}

	rpm := 100
	if v := os.Getenv("RATE_LIMIT_RPM"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			rpm = n
		}
	}

	repo := repository.NewDoctorPostgresRepo(db)
	doctorCache := cache.NewRedisCache(rdb)
	uc := usecase.NewDoctorUseCase(repo, doctorCache, pub)
	h := grpchandler.NewDoctorHandler(uc)

	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50051"
	}
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer(grpc.UnaryInterceptor(middleware.RateLimiterInterceptor(rdb, rpm)))
	pb.RegisterDoctorServiceServer(s, h)
	reflection.Register(s)
	log.Printf("doctor-service listening on :%s", port)
	s.Serve(lis)
}
