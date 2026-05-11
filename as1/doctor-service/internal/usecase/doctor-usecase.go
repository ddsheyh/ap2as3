package usecase

import (
	"doctor-service/internal/event"
	"doctor-service/internal/model"
	"doctor-service/internal/repository"
	"log"

	"github.com/google/uuid"
)

type DoctorUseCase struct {
	repo      repository.DoctorRepository
	publisher event.EventPublisher
}

func NewDoctorUseCase(repo repository.DoctorRepository, publisher event.EventPublisher) *DoctorUseCase {
	return &DoctorUseCase{repo: repo, publisher: publisher}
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

	ev := event.NewDoctorCreatedEvent(doctor.ID, doctor.FullName, doctor.Specialization, doctor.Email)
	if err := uc.publisher.Publish("doctors.created", ev); err != nil {
		log.Printf("warn: publish doctors.created failed: %v", err)
	}
	return doctor, nil
}

func (uc *DoctorUseCase) GetDoctorByID(id string) (model.Doctor, error) {
	return uc.repo.FindByID(id)
}

func (uc *DoctorUseCase) GetAllDoctors() ([]model.Doctor, error) {
	return uc.repo.FindAll()
}
