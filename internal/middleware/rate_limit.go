package middleware

import (
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const maxVisitorsLimit = 100_000

type Visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type RateLimiter struct {
	visitors    map[string]*Visitor
	maxVisitors int
	mutex       sync.Mutex
	limit       rate.Limit
	burst       int
	done        chan struct{}
	stopOnce    sync.Once
}

func NewRateLimiter(limit rate.Limit, burst int, maxVisitors int) (*RateLimiter, error) {
	if limit <= 0 || math.IsNaN(float64(limit)) || math.IsInf(float64(limit), 0) || limit == rate.Inf {
		return nil, errors.New("o limit deve ser maior que zero e finito")
	}

	if burst <= 0 {
		return nil, errors.New("o burst deve ser maior que zero")
	}

	if maxVisitors <= 0 || maxVisitors > maxVisitorsLimit {
		return nil, fmt.Errorf("maxVisitors deve estar entre 1 e %d", maxVisitorsLimit)
	}

	limiter := &RateLimiter{
		visitors:    make(map[string]*Visitor),
		limit:       limit,
		burst:       burst,
		done:        make(chan struct{}),
		maxVisitors: maxVisitors,
	}

	go limiter.startCleanup()

	return limiter, nil
}

func (rl *RateLimiter) getLimiter(ip string) *rate.Limiter {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	visitor, exists := rl.visitors[ip]
	if !exists {
		if len(rl.visitors) >= rl.maxVisitors {
			return nil
		}

		visitor = &Visitor{
			limiter: rate.NewLimiter(rl.limit, rl.burst),
		}

		rl.visitors[ip] = visitor
	}

	visitor.lastSeen = time.Now()

	return visitor.limiter
}

func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "erro ao buscar ip", http.StatusBadRequest)
			return
		}

		limiter := rl.getLimiter(ip)

		if limiter == nil {
			http.Error(w, "servidor temporariamente ocupado", http.StatusServiceUnavailable)
			return
		}

		allowed := limiter.Allow()
		if !allowed {
			http.Error(w, "excesso de requisições", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) cleanupVisitors() {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	for ip, visitor := range rl.visitors {
		if lapse := time.Since(visitor.lastSeen); lapse > 10*time.Minute {
			delete(rl.visitors, ip)
		}
	}
}

func (rl *RateLimiter) startCleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rl.cleanupVisitors()

		case <-rl.done:
			return
		}
	}
}

func (rl *RateLimiter) Stop() {
	rl.stopOnce.Do(func() {
		close(rl.done)
	})
}
