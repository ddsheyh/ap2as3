package repository

import (
	"appointment-service/internal/model"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type AppointmentPostgresRepo struct{ db *sql.DB }

func NewAppointmentPostgresRepo(db *sql.DB) *AppointmentPostgresRepo {
	return &AppointmentPostgresRepo{db: db}
}

func (r *AppointmentPostgresRepo) Save(a model.Appointment) error {
	_, err := r.db.Exec(
		`INSERT INTO appointments (id,title,description,doctor_id,status,created_at,updated_at)
         VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		a.ID, a.Title, a.Description, a.DoctorID, string(a.Status), a.CreatedAt, a.UpdatedAt,
	)
	return err
}

func (r *AppointmentPostgresRepo) FindByID(id string) (model.Appointment, error) {
	var a model.Appointment
	var status string
	err := r.db.QueryRow(
		`SELECT id,title,description,doctor_id,status,created_at,updated_at
         FROM appointments WHERE id=$1`, id,
	).Scan(&a.ID, &a.Title, &a.Description, &a.DoctorID, &status, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Appointment{}, model.ErrAppointmentNotFound
	}
	a.Status = model.Status(status)
	return a, err
}

func (r *AppointmentPostgresRepo) FindAll() ([]model.Appointment, error) {
	rows, err := r.db.Query(
		`SELECT id,title,description,doctor_id,status,created_at,updated_at FROM appointments`)
	if err != nil {
		return nil, fmt.Errorf("list appointments: %w", err)
	}
	defer rows.Close()
	var result []model.Appointment
	for rows.Next() {
		var a model.Appointment
		var status string
		if err := rows.Scan(&a.ID, &a.Title, &a.Description, &a.DoctorID, &status,
			&a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		a.Status = model.Status(status)
		result = append(result, a)
	}
	return result, rows.Err()
}

func (r *AppointmentPostgresRepo) UpdateStatus(id string, newStatus model.Status) (model.Appointment, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return model.Appointment{}, err
	}
	defer tx.Rollback()

	var a model.Appointment
	var oldStatus string
	err = tx.QueryRow(
		`SELECT id,title,description,doctor_id,status,created_at,updated_at
         FROM appointments WHERE id=$1 FOR UPDATE`, id,
	).Scan(&a.ID, &a.Title, &a.Description, &a.DoctorID, &oldStatus, &a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Appointment{}, model.ErrAppointmentNotFound
	}
	if err != nil {
		return model.Appointment{}, err
	}

	now := time.Now()
	_, err = tx.Exec(
		`UPDATE appointments SET status=$1, updated_at=$2 WHERE id=$3`,
		string(newStatus), now, id,
	)
	if err != nil {
		return model.Appointment{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Appointment{}, err
	}

	a.Status = newStatus
	a.UpdatedAt = now
	return a, nil
}
