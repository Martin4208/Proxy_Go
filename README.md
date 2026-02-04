# Proxy_go

## Features
 - **Reverse Proxy:** Transparently forward traffic to a target backend
 - **Distributed Rate Limiting:** Uses Redis `INCR` and `EXPIRE` for thread-safe, multi-instance rate limiting.
 - **Production Structure:** Follows the Go `internal/` package layout to prevent unauthorized package importing.
 - **Environment Driven:** Fully configurable via environment variables.


 ## Getting Started 

 ### Prerequisites
 - Go 1.21+
 - Redis (Running locally or via Docker)

 ### 1. Start Redis
 ```bash
 docker run -d --name redis-proxy -p 6379:6379 redis