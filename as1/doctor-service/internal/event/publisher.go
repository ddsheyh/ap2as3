package event

import (
	"encoding/json"
	"log"
	"time"
)

type EventPublisher interface {
	Publish(subject string, payload interface{}) error
	Close()
}

type DoctorCreatedEvent struct {
	EventType      string `json:"event_type"`
	OccurredAt     string `json:"occurred_at"`
	ID             string `json:"id"`
	FullName       string `json:"full_name"`
	Specialization string `json:"specialization"`
	Email          string `json:"email"`
}

func NewDoctorCreatedEvent(id, fullName, specialization, email string) DoctorCreatedEvent {
	return DoctorCreatedEvent{
		EventType:      "doctors.created",
		OccurredAt:     time.Now().UTC().Format(time.RFC3339),
		ID:             id,
		FullName:       fullName,
		Specialization: specialization,
		Email:          email,
	}
}

type NoopPublisher struct{}

func (n *NoopPublisher) Publish(subject string, payload interface{}) error {
	data, _ := json.Marshal(payload)
	log.Printf("[warn] broker unavailable, event dropped: subject=%s payload=%s", subject, data)
	return nil
}
func (n *NoopPublisher) Close() {}
