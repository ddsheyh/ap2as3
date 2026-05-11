package usecase

import (
	"appointment-service/internal/event"
	"appointment-service/internal/model"
	"context"
	"log"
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
	publisher event.EventPublisher
}

func NewAppointmentUseCase(repo AppointmentRepository, doctorVal DoctorValidator, publisher event.EventPublisher) *AppointmentUseCase {
	return &AppointmentUseCase{repo: repo, doctorVal: doctorVal, publisher: publisher}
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

	ev := event.NewAppointmentCreatedEvent(appt.ID, appt.Title, appt.DoctorID, string(appt.Status))
	if err := uc.publisher.Publish("appointments.created", ev); err != nil {
		log.Printf("warn: publish appointments.created failed: %v", err)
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

	ev := event.NewStatusUpdatedEvent(id, string(oldStatus), string(newStatus))
	if err := uc.publisher.Publish("appointments.status_updated", ev); err != nil {
		log.Printf("warn: publish appointments.status_updated failed: %v", err)
	}
	return updated, nil
}

func (uc *AppointmentUseCase) GetAppointmentByID(id string) (model.Appointment, error) {
	return uc.repo.FindByID(id)
}

func (uc *AppointmentUseCase) GetAllAppointments() ([]model.Appointment, error) {
	return uc.repo.FindAll()
}
