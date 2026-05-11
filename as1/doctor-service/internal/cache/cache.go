package cache

import (
	"context"
	"doctor-service/internal/model"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheRepository interface {
	GetDoctor(ctx context.Context, id string) (*model.Doctor, bool)
	SetDoctor(ctx context.Context, id string, d model.Doctor, ttl time.Duration)
	DeleteDoctor(ctx context.Context, id string)
	GetDoctorList(ctx context.Context) ([]model.Doctor, bool)
	SetDoctorList(ctx context.Context, list []model.Doctor, ttl time.Duration)
	DeleteDoctorList(ctx context.Context)
}

type redisCache struct{ rdb *redis.Client }

func NewRedisCache(rdb *redis.Client) CacheRepository {
	if rdb == nil {
		return &noopCache{}
	}
	return &redisCache{rdb: rdb}
}

func (c *redisCache) GetDoctor(ctx context.Context, id string) (*model.Doctor, bool) {
	val, err := c.rdb.Get(ctx, "doctor:"+id).Bytes()
	if err != nil {
		return nil, false
	}
	var d model.Doctor
	if err := json.Unmarshal(val, &d); err != nil {
		return nil, false
	}
	return &d, true
}

func (c *redisCache) SetDoctor(ctx context.Context, id string, d model.Doctor, ttl time.Duration) {
	data, _ := json.Marshal(d)
	if err := c.rdb.Set(ctx, "doctor:"+id, data, ttl).Err(); err != nil {
		log.Printf("[cache] set doctor %s: %v", id, err)
	}
}

func (c *redisCache) DeleteDoctor(ctx context.Context, id string) {
	c.rdb.Del(ctx, "doctor:"+id)
}

func (c *redisCache) GetDoctorList(ctx context.Context) ([]model.Doctor, bool) {
	val, err := c.rdb.Get(ctx, "doctors:list").Bytes()
	if err != nil {
		return nil, false
	}
	var list []model.Doctor
	if err := json.Unmarshal(val, &list); err != nil {
		return nil, false
	}
	return list, true
}

func (c *redisCache) SetDoctorList(ctx context.Context, list []model.Doctor, ttl time.Duration) {
	data, _ := json.Marshal(list)
	if err := c.rdb.Set(ctx, "doctors:list", data, ttl).Err(); err != nil {
		log.Printf("[cache] set doctor list: %v", err)
	}
}

func (c *redisCache) DeleteDoctorList(ctx context.Context) {
	c.rdb.Del(ctx, "doctors:list")
}

// noopCache — используется когда Redis недоступен
type noopCache struct{}

func (n *noopCache) GetDoctor(_ context.Context, _ string) (*model.Doctor, bool)            { return nil, false }
func (n *noopCache) SetDoctor(_ context.Context, _ string, _ model.Doctor, _ time.Duration) {}
func (n *noopCache) DeleteDoctor(_ context.Context, _ string)                               {}
func (n *noopCache) GetDoctorList(_ context.Context) ([]model.Doctor, bool)                 { return nil, false }
func (n *noopCache) SetDoctorList(_ context.Context, _ []model.Doctor, _ time.Duration)     {}
func (n *noopCache) DeleteDoctorList(_ context.Context)                                     {}
