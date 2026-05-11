package usecase

import (
	"context"
	"doctor-service/internal/cache"
	"doctor-service/internal/event"
	"doctor-service/internal/model"
	"doctor-service/internal/repository"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type DoctorUseCase struct {
	repo      repository.DoctorRepository
	cache     cache.CacheRepository
	publisher event.EventPublisher
	ttl       time.Duration
}

func NewDoctorUseCase(repo repository.DoctorRepository, c cache.CacheRepository, pub event.EventPublisher) *DoctorUseCase {
	ttl := 60 * time.Second
	if v := os.Getenv("CACHE_TTL_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			ttl = time.Duration(n) * time.Second
		}
	}
	return &DoctorUseCase{repo: repo, cache: c, publisher: pub, ttl: ttl}
}

func (uc *DoctorUseCase) CreateDoctor(fullName, specialization, email string) (model.Doctor, error) {
	if fullName == "" {
		return model.Doctor{}, model.ErrFullNameRequired
	}
	if email == "" {
		return model.Doctor{}, model.ErrEmailRequired
	}
	exists, err := uc.repo.ExistsByEmail(email)
	if err != nil {
		return model.Doctor{}, err
	}
	if exists {
		return model.Doctor{}, model.ErrEmailExists
	}

	doctor := model.Doctor{
		ID: uuid.New().String(), FullName: fullName,
		Specialization: specialization, Email: email,
	}
	if err := uc.repo.Save(doctor); err != nil {
		return model.Doctor{}, err
	}

	// Write-Through: инвалидируем список после записи в DB
	ctx := context.Background()
	uc.cache.DeleteDoctorList(ctx)

	ev := event.NewDoctorCreatedEvent(doctor.ID, doctor.FullName, doctor.Specialization, doctor.Email)
	if err := uc.publisher.Publish("doctors.created", ev); err != nil {
		log.Printf("warn: publish doctors.created failed: %v", err)
	}
	return doctor, nil
}

func (uc *DoctorUseCase) GetDoctorByID(id string) (model.Doctor, error) {
	ctx := context.Background()
	// Cache-Aside: сначала смотрим в кэш
	if d, ok := uc.cache.GetDoctor(ctx, id); ok {
		return *d, nil
	}
	// Cache miss → идём в DB
	d, err := uc.repo.FindByID(id)
	if err != nil {
		return model.Doctor{}, err
	}
	uc.cache.SetDoctor(ctx, id, d, uc.ttl)
	return d, nil
}

func (uc *DoctorUseCase) GetAllDoctors() ([]model.Doctor, error) {
	ctx := context.Background()
	if list, ok := uc.cache.GetDoctorList(ctx); ok {
		return list, nil
	}
	list, err := uc.repo.FindAll()
	if err != nil {
		return nil, err
	}
	uc.cache.SetDoctorList(ctx, list, uc.ttl)
	return list, nil
}
