package jobqueue

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type Job struct {
	IdempotencyKey string `json:"idempotency_key"`
	AppointmentID  string `json:"appointment_id"`
	DoctorID       string `json:"doctor_id"`
	OccurredAt     string `json:"occurred_at"`
	Channel        string `json:"channel"`
	Recipient      string `json:"recipient"`
	Message        string `json:"message"`
}

type JobQueue struct {
	jobs       chan Job
	rdb        *redis.Client
	gatewayURL string
}

func NewJobQueue(rdb *redis.Client) *JobQueue {
	poolSize := 3
	if v := os.Getenv("WORKER_POOL_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			poolSize = n
		}
	}
	gatewayURL := os.Getenv("GATEWAY_URL")
	if gatewayURL == "" {
		gatewayURL = "http://localhost:8080"
	}

	jq := &JobQueue{
		jobs:       make(chan Job, 100),
		rdb:        rdb,
		gatewayURL: gatewayURL,
	}
	for i := 0; i < poolSize; i++ {
		go jq.worker()
	}
	log.Printf("job queue started with %d workers", poolSize)
	return jq
}

func MakeIdempotencyKey(eventType, id, occurredAt string) string {
	h := sha256.Sum256([]byte(eventType + id + occurredAt))
	return fmt.Sprintf("%x", h)
}

func (jq *JobQueue) Enqueue(job Job) {
	ctx := context.Background()
	// Проверяем — не обработан ли уже
	if jq.rdb != nil {
		val, _ := jq.rdb.Get(ctx, "idempotency:"+job.IdempotencyKey).Result()
		if val == "done" {
			logLine("info", job.IdempotencyKey, 0, "duplicate", "")
			return
		}
	}
	logLine("info", job.IdempotencyKey, 0, "enqueued", "")
	jq.jobs <- job
}

func (jq *JobQueue) worker() {
	for job := range jq.jobs {
		jq.processJob(job)
	}
}

func (jq *JobQueue) processJob(job Job) {
	const maxRetries = 3
	backoffs := []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second}

	for attempt := 1; attempt <= maxRetries; attempt++ {
		logLine("info", job.IdempotencyKey, attempt, "processing", "")
		err := jq.callGateway(job)
		if err == nil {
			// Успех — помечаем в Redis
			if jq.rdb != nil {
				jq.rdb.Set(context.Background(), "idempotency:"+job.IdempotencyKey, "done", 24*time.Hour)
			}
			logLine("info", job.IdempotencyKey, attempt, "success", "")
			return
		}
		logLine("warn", job.IdempotencyKey, attempt, "retry", err.Error())
		if attempt < maxRetries {
			time.Sleep(backoffs[attempt-1])
		}
	}
	// Dead letter
	deadLetter(job, "max retries exceeded")
}

func (jq *JobQueue) callGateway(job Job) error {
	body, _ := json.Marshal(map[string]string{
		"idempotency_key": job.IdempotencyKey,
		"channel":         job.Channel,
		"recipient":       job.Recipient,
		"message":         job.Message,
	})
	resp, err := http.Post(jq.gatewayURL+"/notify", "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusServiceUnavailable {
		return fmt.Errorf("gateway returned 503")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gateway returned %d", resp.StatusCode)
	}
	return nil
}

type logEntry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	JobID   string `json:"job_id"`
	Attempt int    `json:"attempt"`
	Status  string `json:"status"`
	Error   string `json:"error,omitempty"`
}

func logLine(level, jobID string, attempt int, status, errMsg string) {
	entry := logEntry{
		Time:    time.Now().UTC().Format(time.RFC3339),
		Level:   level,
		JobID:   jobID,
		Attempt: attempt,
		Status:  status,
		Error:   errMsg,
	}
	data, _ := json.Marshal(entry)
	if status == "dead_letter" {
		fmt.Fprintln(os.Stderr, string(data))
	} else {
		log.Println(string(data))
	}
}

func deadLetter(job Job, reason string) {
	entry := map[string]interface{}{
		"time":           time.Now().UTC().Format(time.RFC3339),
		"level":          "error",
		"job_id":         job.IdempotencyKey,
		"attempt":        3,
		"status":         "dead_letter",
		"error":          reason,
		"appointment_id": job.AppointmentID,
	}
	data, _ := json.Marshal(entry)
	fmt.Fprintln(os.Stderr, string(data))
}
