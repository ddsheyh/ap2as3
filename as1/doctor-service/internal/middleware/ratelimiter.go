package middleware

import (
	"context"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// Алгоритм: Sliding Window Counter (скользящее окно) через Redis Sorted Set.
// Ключ: ratelimit:<ip>  |  Score: timestamp в мс  |  Member: уникальный ID запроса
func RateLimiterInterceptor(rdb *redis.Client, rpm int) grpc.UnaryServerInterceptor {
	if rdb == nil {
		return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
			return handler(ctx, req)
		}
	}
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		clientIP := extractIP(ctx)
		key := "ratelimit:" + clientIP
		now := time.Now()
		windowStart := now.Add(-time.Minute).UnixMilli()
		nowMs := now.UnixMilli()
		member := strconv.FormatInt(nowMs, 10)

		pipe := rdb.Pipeline()
		pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart, 10))
		pipe.ZAdd(ctx, key, redis.Z{Score: float64(nowMs), Member: member})
		pipe.ZCard(ctx, key)
		pipe.Expire(ctx, key, 2*time.Minute)
		results, err := pipe.Exec(ctx)
		if err != nil {
			log.Printf("[ratelimit] redis error: %v — allowing", err)
			return handler(ctx, req)
		}

		count := results[2].(*redis.IntCmd).Val()
		if count > int64(rpm) {
			retryAfter := 60 - now.Second()
			return nil, status.Errorf(codes.ResourceExhausted,
				"rate limit exceeded: max %d req/min; retry after %ds", rpm, retryAfter)
		}
		return handler(ctx, req)
	}
}

func extractIP(ctx context.Context) string {
	p, ok := peer.FromContext(ctx)
	if !ok || p.Addr == nil {
		return "unknown"
	}
	addr := p.Addr.String()
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] == ':' {
			return addr[:i]
		}
	}
	return addr
}
