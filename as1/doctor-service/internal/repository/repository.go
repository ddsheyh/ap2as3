package repository

import "doctor-service/internal/model"

type DoctorRepository interface {
	Save(doctor model.Doctor) error
	FindByID(id string) (model.Doctor, error)
	FindAll() ([]model.Doctor, error)
	ExistsByEmail(email string) (bool, error)
}
