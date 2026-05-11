package main

import (
	"database/sql"
	"log"
	"net"
	"os"

	"doctor-service/internal/event"
	grpchandler "doctor-service/internal/handler"
	"doctor-service/internal/repository"
	"doctor-service/internal/usecase"
	pb "doctor-service/proto"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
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

	var pub event.EventPublisher
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}
	p, err := event.NewNATSPublisher(natsURL)
	if err != nil {
		log.Printf("warn: NATS unavailable (%v), events will be dropped", err)
		pub = &event.NoopPublisher{}
	} else {
		pub = p
		defer p.Close()
	}

	repo := repository.NewDoctorPostgresRepo(db)
	uc := usecase.NewDoctorUseCase(repo, pub)
	h := grpchandler.NewDoctorHandler(uc)

	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50051"
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterDoctorServiceServer(s, h)
	reflection.Register(s)
	log.Printf("doctor-service listening on :%s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
