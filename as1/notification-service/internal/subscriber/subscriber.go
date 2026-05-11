package subscriber

import (
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

type LogLine struct {
	Time    string          `json:"time"`
	Subject string          `json:"subject"`
	Event   json.RawMessage `json:"event"`
}

func Subscribe(nc *nats.Conn) {
	subjects := []string{"doctors.created", "appointments.created", "appointments.status_updated"}
	for _, subj := range subjects {
		s := subj
		nc.Subscribe(s, func(msg *nats.Msg) {
			line := LogLine{
				Time:    time.Now().UTC().Format(time.RFC3339),
				Subject: s,
				Event:   json.RawMessage(msg.Data),
			}
			out, err := json.Marshal(line)
			if err != nil {
				log.Printf("[error] failed to marshal log line for %s: %v", s, err)
				return
			}
			log.Println(string(out))
		})
	}
	log.Println("notification-service subscribed to all subjects")
}
