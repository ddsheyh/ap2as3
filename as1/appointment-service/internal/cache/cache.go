package cache

import (
	"appointment-service/internal/model"
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheRepository interface {
	GetAppointment(ctx context.Context, id string) (*model.Appointment, bool)
	SetAppointment(ctx context.Context, id string, a model.Appointment, ttl time.Duration)
	DeleteAppointment(ctx context.Context, id string)
	GetAppointmentList(ctx context.Context) ([]model.Appointment, bool)
	SetAppointmentList(ctx context.Context, list []model.Appointment, ttl time.Duration)
	DeleteAppointmentList(ctx context.Context)
}

type redisCache struct{ rdb *redis.Client }

func NewRedisCache(rdb *redis.Client) CacheRepository {
	if rdb == nil {
		return &noopCache{}
	}
	return &redisCache{rdb: rdb}
}

func (c *redisCache) GetAppointment(ctx context.Context, id string) (*model.Appointment, bool) {
	val, err := c.rdb.Get(ctx, "appointment:"+id).Bytes()
	if err != nil {
		return nil, false
	}
	var a model.Appointment
	if err := json.Unmarshal(val, &a); err != nil {
		return nil, false
	}
	return &a, true
}

func (c *redisCache) SetAppointment(ctx context.Context, id string, a model.Appointment, ttl time.Duration) {
	data, _ := json.Marshal(a)
	if err := c.rdb.Set(ctx, "appointment:"+id, data, ttl).Err(); err != nil {
		log.Printf("[cache] set appointment %s: %v", id, err)
	}
}

func (c *redisCache) DeleteAppointment(ctx context.Context, id string) {
	c.rdb.Del(ctx, "appointment:"+id)
}

func (c *redisCache) GetAppointmentList(ctx context.Context) ([]model.Appointment, bool) {
	val, err := c.rdb.Get(ctx, "appointments:list").Bytes()
	if err != nil {
		return nil, false
	}
	var list []model.Appointment
	if err := json.Unmarshal(val, &list); err != nil {
		return nil, false
	}
	return list, true
}

func (c *redisCache) SetAppointmentList(ctx context.Context, list []model.Appointment, ttl time.Duration) {
	data, _ := json.Marshal(list)
	if err := c.rdb.Set(ctx, "appointments:list", data, ttl).Err(); err != nil {
		log.Printf("[cache] set appointment list: %v", err)
	}
}

func (c *redisCache) DeleteAppointmentList(ctx context.Context) {
	c.rdb.Del(ctx, "appointments:list")
}

type noopCache struct{}

func (n *noopCache) GetAppointment(_ context.Context, _ string) (*model.Appointment, bool) {
	return nil, false
}
func (n *noopCache) SetAppointment(_ context.Context, _ string, _ model.Appointment, _ time.Duration) {
}
func (n *noopCache) DeleteAppointment(_ context.Context, _ string) {}
func (n *noopCache) GetAppointmentList(_ context.Context) ([]model.Appointment, bool) {
	return nil, false
}
func (n *noopCache) SetAppointmentList(_ context.Context, _ []model.Appointment, _ time.Duration) {}
func (n *noopCache) DeleteAppointmentList(_ context.Context)                                      {}
