package or

import (
	"testing"
	"time"
)

func TestOr(t *testing.T) {
	sig := func(after time.Duration) <-chan any {
		c := make(chan any)
		go func() {
			defer close(c)
			time.Sleep(after)
		}()
		return c
	}

	t.Run("single channel", func(t *testing.T) {
		start := time.Now()
		<-Or(sig(100 * time.Millisecond))
		if time.Since(start) < 100*time.Millisecond {
			t.Error("expected to wait at least 100ms")
		}
	})

	t.Run("multiple channels", func(t *testing.T) {
		start := time.Now()
		<-Or(
			sig(1*time.Hour),
			sig(1*time.Minute),
			sig(100*time.Millisecond),
		)
		if time.Since(start) >= 1*time.Minute {
			t.Error("expected to finish around 100ms, took too long")
		}
	})

	t.Run("empty channels", func(t *testing.T) {
		done := make(chan struct{})
		go func() {
			<-Or()
			close(done)
		}()

		select {
		case <-done:
			t.Error("expected Or() to not close immediately")
		case <-time.After(100 * time.Millisecond):
			// Success
		}
	})

	t.Run("many channels", func(t *testing.T) {
		channels := make([]<-chan any, 100)
		for i := 0; i < 100; i++ {
			channels[i] = sig(1 * time.Hour)
		}
		channels[50] = sig(10 * time.Millisecond)

		start := time.Now()
		<-Or(channels...)
		if time.Since(start) > 500*time.Millisecond {
			t.Error("took too long for many channels")
		}
	})
}
