package model

import "errors"

var (
	ErrAppointmentNotFound = errors.New("appointment not found")
	ErrTitleRequired       = errors.New("title is required")
	ErrDoctorIDRequired    = errors.New("doctor_id is required")
	ErrInvalidStatus       = errors.New("invalid status: must be new, in_progress, or done")
	ErrDoctorNotFound      = errors.New("referenced doctor does not exist")
	ErrDoctorServiceDown   = errors.New("doctor service is unavailable, please try again later")
	ErrForbiddenTransition = errors.New("cannot transition from done back to new")
)
