package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Martin4208/Proxy_Go/internal/env"
	"github.com/Martin4208/Proxy_Go/internal/proxy"
	"github.com/Martin4208/Proxy_Go/internal/ratelimit"

	"github.com/redis/go-redis/v9"
)

type Config struct {
	TargetURL string
	Port      string
	RateLimit int
}

func main() {
	fmt.Println("Proxy starting...")

	// 1. Setup Configuration
	cfg := Config{
		TargetURL: env.GetEnv("TARGET_URL", "https://httpbin.org/get"),
		Port:      env.GetEnv("PORT", ":8080"),
		RateLimit: 5,
	}

	// 2. Setup Dependencies
	rdb := redis.NewClient(&redis.Options{Addr: env.GetEnv("REDIS_ADDR", "localhost:6379")})
	limiter := ratelimit.NewLimiter(rdb, cfg.RateLimit)

	// 2. Create the Proxy Handler
	proxyHandler, err := proxy.NewProxyHandler(cfg.TargetURL)
	if err != nil {
		log.Fatal(err)
	}

	// 3. Setup Routes
	mux := http.NewServeMux()
	mux.HandleFunc("/", proxyHandler)

	// 4. Wrap and Start
	s := &http.Server{
		Addr:         cfg.Port,
		Handler:      limiter.Middleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Println("Proxy running on", env.GetEnv("PORT", ""))
	log.Fatal(s.ListenAndServe())
}
