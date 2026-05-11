package model

import "errors"

var (
	ErrDoctorNotFound   = errors.New("doctor not found")
	ErrFullNameRequired = errors.New("full_name is required")
	ErrEmailRequired    = errors.New("email is required")
	ErrEmailExists      = errors.New("a doctor with this email already exists")
)
