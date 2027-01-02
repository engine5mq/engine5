package server

import (
	"math/rand"
	"testing"
	"time"
)

func TestRateLimiterSlidingWindow(t *testing.T) {
	for _, limit := range []int{0, 1, 3, 60} {
		rl := NewRateLimiter(limit)
		var accepted []time.Duration
		now := time.Duration(0)
		random := rand.New(rand.NewSource(1))
		for i := 0; i < 20_000; i++ {
			now += time.Duration(random.Int63n(int64(3 * time.Second)))
			recent := 0
			for j := len(accepted) - 1; j >= 0 && now-accepted[j] < time.Minute; j-- {
				recent++
			}
			want := recent < limit
			if got := rl.allowAt(now); got != want {
				t.Fatalf("limit %d, request %d: got %v, want %v", limit, i, got, want)
			}
			if want {
				accepted = append(accepted, now)
			}
		}
		if cap(rl.accepted) > 4*limit+8 {
			t.Fatalf("limit %d: buffer grew to %d", limit, cap(rl.accepted))
		}
	}
}
