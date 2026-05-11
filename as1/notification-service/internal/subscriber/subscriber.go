package subscriber

import (
	"encoding/json"
	"log"
	"notification-service/internal/jobqueue"
	"notification-service/internal/logger"
	"time"

	"github.com/nats-io/nats.go"
)

type StatusUpdatedEvent struct {
	EventType  string `json:"event_type"`
	OccurredAt string `json:"occurred_at"`
	ID         string `json:"id"`
	OldStatus  string `json:"old_status"`
	NewStatus  string `json:"new_status"`
	DoctorID   string `json:"doctor_id"`
}

func Subscribe(nc *nats.Conn, jq *jobqueue.JobQueue) {
	subjects := []string{"doctors.created", "appointments.created", "appointments.status_updated"}
	for _, subj := range subjects {
		s := subj
		nc.Subscribe(s, func(msg *nats.Msg) {
			logger.LogEvent(s, msg.Data)

			// Только appointments.status_updated с new_status=done
			if s == "appointments.status_updated" {
				var ev StatusUpdatedEvent
				if err := json.Unmarshal(msg.Data, &ev); err != nil {
					log.Printf("[subscriber] unmarshal error: %v", err)
					return
				}
				if ev.NewStatus == "done" {
					occurredAt := ev.OccurredAt
					if occurredAt == "" {
						occurredAt = time.Now().UTC().Format(time.RFC3339)
					}
					key := jobqueue.MakeIdempotencyKey("appointments.status_updated", ev.ID, occurredAt)
					job := jobqueue.Job{
						IdempotencyKey: key,
						AppointmentID:  ev.ID,
						DoctorID:       ev.DoctorID,
						OccurredAt:     occurredAt,
						Channel:        "email",
						Recipient:      "patient@clinic.kz",
						Message:        "Your appointment " + ev.ID + " with doctor " + ev.DoctorID + " is complete.",
					}
					jq.Enqueue(job)
				}
			}
		})
	}
	log.Println("notification-service subscribed")
}
