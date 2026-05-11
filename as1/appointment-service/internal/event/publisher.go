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

type AppointmentCreatedEvent struct {
	EventType  string `json:"event_type"`
	OccurredAt string `json:"occurred_at"`
	ID         string `json:"id"`
	Title      string `json:"title"`
	DoctorID   string `json:"doctor_id"`
	Status     string `json:"status"`
}

type AppointmentStatusUpdatedEvent struct {
	EventType  string `json:"event_type"`
	OccurredAt string `json:"occurred_at"`
	ID         string `json:"id"`
	OldStatus  string `json:"old_status"`
	NewStatus  string `json:"new_status"`
}

func NewAppointmentCreatedEvent(id, title, doctorID, status string) AppointmentCreatedEvent {
	return AppointmentCreatedEvent{
		EventType:  "appointments.created",
		OccurredAt: time.Now().UTC().Format(time.RFC3339),
		ID:         id, Title: title, DoctorID: doctorID, Status: status,
	}
}

func NewStatusUpdatedEvent(id, oldStatus, newStatus string) AppointmentStatusUpdatedEvent {
	return AppointmentStatusUpdatedEvent{
		EventType:  "appointments.status_updated",
		OccurredAt: time.Now().UTC().Format(time.RFC3339),
		ID:         id, OldStatus: oldStatus, NewStatus: newStatus,
	}
}

type NoopPublisher struct{}

func (n *NoopPublisher) Publish(subject string, payload interface{}) error {
	data, _ := json.Marshal(payload)
	log.Printf("[warn] broker unavailable, event dropped: %s %s", subject, data)
	return nil
}
func (n *NoopPublisher) Close() {}
