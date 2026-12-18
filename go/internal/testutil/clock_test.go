package testutil

import (
	"sync"
	"testing"
	"time"
)

var (
	_ Clock = RealClock{}
	_ Clock = (*FakeClock)(nil)
)

var t0 = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func TestRealClock_Now(t *testing.T) {
	before := time.Now()
	got := RealClock{}.Now()
	after := time.Now()
	if got.Before(before) || got.After(after) {
		t.Fatalf("Now() = %v, not in [%v, %v]", got, before, after)
	}
}

func TestFakeClock_NowReturnsStart(t *testing.T) {
	c := NewFakeClock(t0)
	first, second := c.Now(), c.Now()
	if !first.Equal(t0) || !second.Equal(t0) {
		t.Fatalf("Now() = %v then %v, want %v both times", first, second, t0)
	}
}

func TestFakeClock_Advance(t *testing.T) {
	c := NewFakeClock(t0)
	c.Advance(90 * time.Second)
	if want := t0.Add(90 * time.Second); !c.Now().Equal(want) {
		t.Fatalf("Now() = %v, want %v", c.Now(), want)
	}
}

func TestFakeClock_Set(t *testing.T) {
	c := NewFakeClock(t0)
	later := t0.Add(48 * time.Hour)
	c.Set(later)
	if !c.Now().Equal(later) {
		t.Fatalf("Now() = %v, want %v", c.Now(), later)
	}
}

func TestFakeClock_ConcurrentUse(t *testing.T) {
	c := NewFakeClock(t0)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for range 1000 {
				c.Advance(time.Millisecond)
			}
		}()
		go func() {
			defer wg.Done()
			for range 1000 {
				_ = c.Now()
			}
		}()
	}
	wg.Wait()
	if want := t0.Add(8000 * time.Millisecond); !c.Now().Equal(want) {
		t.Fatalf("Now() = %v, want %v", c.Now(), want)
	}
}
