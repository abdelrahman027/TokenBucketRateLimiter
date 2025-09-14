package main

import (
	"fmt"
	"time"
)

type myRateLimiter struct {
	token     chan struct{}
	refilTime time.Duration
}

func newRateLimiter(rateLimit int, refillTime time.Duration) *myRateLimiter {
	r1 := &myRateLimiter{
		token:     make(chan struct{}, rateLimit),
		refilTime: refillTime,
	}
	for range rateLimit {
		r1.token <- struct{}{}
	}
	go r1.startRefill()
	return r1
}

func (r1 *myRateLimiter) startRefill() {
	ticker := time.NewTicker(r1.refilTime)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			select {
			case r1.token <- struct{}{}:
			default:
			}
		}
	}
}

func (r1 *myRateLimiter) allow() bool {
	select {
	case <-r1.token:
		return true
	default:
		return false
	}
}
func main() {
	rateLimiter := newRateLimiter(5, time.Second)
	for range 10 {
		if rateLimiter.allow() {
			fmt.Println("Access Allowed")
		} else {
			fmt.Println("Access Denied")
		}
		time.Sleep(200 * time.Millisecond)
	}
}
