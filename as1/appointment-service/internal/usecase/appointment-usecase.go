package usecase

import (
	"appointment-service/internal/cache"
	"appointment-service/internal/event"
	"appointment-service/internal/model"
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type AppointmentRepository interface {
	Save(appt model.Appointment) error
	FindByID(id string) (model.Appointment, error)
	FindAll() ([]model.Appointment, error)
	UpdateStatus(id string, newStatus model.Status) (model.Appointment, error)
}

type DoctorValidator interface {
	DoctorExists(ctx context.Context, doctorID string) (bool, error)
}

type AppointmentUseCase struct {
	repo      AppointmentRepository
	doctorVal DoctorValidator
	cache     cache.CacheRepository
	publisher event.EventPublisher
	ttl       time.Duration
}

func NewAppointmentUseCase(repo AppointmentRepository, dv DoctorValidator, c cache.CacheRepository, pub event.EventPublisher) *AppointmentUseCase {
	ttl := 60 * time.Second
	if v := os.Getenv("CACHE_TTL_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			ttl = time.Duration(n) * time.Second
		}
	}
	return &AppointmentUseCase{repo: repo, doctorVal: dv, cache: c, publisher: pub, ttl: ttl}
}

func (uc *AppointmentUseCase) CreateAppointment(ctx context.Context, title, description, doctorID string) (model.Appointment, error) {
	if title == "" {
		return model.Appointment{}, model.ErrTitleRequired
	}
	if doctorID == "" {
		return model.Appointment{}, model.ErrDoctorIDRequired
	}
	exists, err := uc.doctorVal.DoctorExists(ctx, doctorID)
	if err != nil {
		return model.Appointment{}, model.ErrDoctorServiceDown
	}
	if !exists {
		return model.Appointment{}, model.ErrDoctorNotFound
	}

	now := time.Now()
	appt := model.Appointment{
		ID: uuid.New().String(), Title: title, Description: description,
		DoctorID: doctorID, Status: model.StatusNew, CreatedAt: now, UpdatedAt: now,
	}
	if err := uc.repo.Save(appt); err != nil {
		return model.Appointment{}, err
	}

	// Write-Around: просто инвалидируем список (не пишем в кэш сам объект)
	uc.cache.DeleteAppointmentList(context.Background())

	ev := event.NewAppointmentCreatedEvent(appt.ID, appt.Title, appt.DoctorID, string(appt.Status))
	if err := uc.publisher.Publish("appointments.created", ev); err != nil {
		log.Printf("warn: publish appointments.created: %v", err)
	}
	return appt, nil
}

func (uc *AppointmentUseCase) UpdateAppointmentStatus(ctx context.Context, id string, newStatus model.Status) (model.Appointment, error) {
	if !model.ValidStatuses[newStatus] {
		return model.Appointment{}, model.ErrInvalidStatus
	}
	old, err := uc.repo.FindByID(id)
	if err != nil {
		return model.Appointment{}, err
	}
	oldStatus := old.Status

	updated, err := uc.repo.UpdateStatus(id, newStatus)
	if err != nil {
		return model.Appointment{}, err
	}

	// Write-Through: обновляем и инвалидируем кэш
	bg := context.Background()
	uc.cache.SetAppointment(bg, id, updated, uc.ttl)
	uc.cache.DeleteAppointmentList(bg)

	ev := event.NewStatusUpdatedEvent(id, string(oldStatus), string(newStatus))
	if err := uc.publisher.Publish("appointments.status_updated", ev); err != nil {
		log.Printf("warn: publish appointments.status_updated: %v", err)
	}
	return updated, nil
}

func (uc *AppointmentUseCase) GetAppointmentByID(id string) (model.Appointment, error) {
	ctx := context.Background()
	if a, ok := uc.cache.GetAppointment(ctx, id); ok {
		return *a, nil
	}
	a, err := uc.repo.FindByID(id)
	if err != nil {
		return model.Appointment{}, err
	}
	uc.cache.SetAppointment(ctx, id, a, uc.ttl)
	return a, nil
}

func (uc *AppointmentUseCase) GetAllAppointments() ([]model.Appointment, error) {
	ctx := context.Background()
	if list, ok := uc.cache.GetAppointmentList(ctx); ok {
		return list, nil
	}
	list, err := uc.repo.FindAll()
	if err != nil {
		return nil, err
	}
	uc.cache.SetAppointmentList(ctx, list, uc.ttl)
	return list, nil
}
