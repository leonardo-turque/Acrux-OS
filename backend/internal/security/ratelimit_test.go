package security

import (
	"testing"
	"time"
)

func TestLimiter(t *testing.T) {
	limiter := NewLimiter(2, time.Minute, 4, 2*time.Minute)
	now := time.Now()

	if ok, _ := limiter.Allow("k", now); !ok {
		t.Fatal("first request should pass")
	}
	if ok, _ := limiter.Allow("k", now); !ok {
		t.Fatal("second request should pass")
	}
	if ok, _ := limiter.Allow("k", now); ok {
		t.Fatal("third request should block")
	}
}
