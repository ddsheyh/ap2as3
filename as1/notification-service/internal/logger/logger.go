package logger

import (
	"encoding/json"
	"log"
	"time"
)

type LogLine struct {
	Time    string          `json:"time"`
	Subject string          `json:"subject"`
	Event   json.RawMessage `json:"event"`
}

func LogEvent(subject string, data []byte) {
	line := LogLine{
		Time:    time.Now().UTC().Format(time.RFC3339),
		Subject: subject,
		Event:   json.RawMessage(data),
	}
	out, _ := json.Marshal(line)
	log.Println(string(out))
}
