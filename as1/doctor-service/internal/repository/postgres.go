package repository

import (
	"database/sql"
	"doctor-service/internal/model"
	"errors"
	"fmt"
)

type DoctorPostgresRepo struct {
	db *sql.DB
}

func NewDoctorPostgresRepo(db *sql.DB) *DoctorPostgresRepo {
	return &DoctorPostgresRepo{db: db}
}

func (r *DoctorPostgresRepo) Save(doctor model.Doctor) error {
	_, err := r.db.Exec(
		`INSERT INTO doctors (id, full_name, specialization, email) VALUES ($1,$2,$3,$4)`,
		doctor.ID, doctor.FullName, doctor.Specialization, doctor.Email,
	)
	return err
}

func (r *DoctorPostgresRepo) FindByID(id string) (model.Doctor, error) {
	var d model.Doctor
	err := r.db.QueryRow(
		`SELECT id, full_name, specialization, email FROM doctors WHERE id=$1`, id,
	).Scan(&d.ID, &d.FullName, &d.Specialization, &d.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Doctor{}, model.ErrDoctorNotFound
	}
	return d, err
}

func (r *DoctorPostgresRepo) FindAll() ([]model.Doctor, error) {
	rows, err := r.db.Query(`SELECT id, full_name, specialization, email FROM doctors`)
	if err != nil {
		return nil, fmt.Errorf("list doctors: %w", err)
	}
	defer rows.Close()
	var result []model.Doctor
	for rows.Next() {
		var d model.Doctor
		if err := rows.Scan(&d.ID, &d.FullName, &d.Specialization, &d.Email); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

func (r *DoctorPostgresRepo) ExistsByEmail(email string) (bool, error) {
	var count int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM doctors WHERE email=$1`, email).Scan(&count)
	return count > 0, err
}
