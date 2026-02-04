package ratelimit

import (
	"net"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
)

type Limiter struct {
	rdb   *redis.Client
	limit int
}

func NewLimiter(rdb *redis.Client, limit int) *Limiter {
	return &Limiter{
		rdb:   rdb,
		limit: limit,
	}
}

func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			panic(err)
			return
		}

		ctx := r.Context()

		val, err := l.rdb.Incr(ctx, ip).Result()
		if err != nil {
			panic(err)
			return
		}

		if val == 1 {
			l.rdb.Expire(ctx, ip, 10*time.Second)
		}
		if int(val) > l.limit {
			http.Error(w, "Too many requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
