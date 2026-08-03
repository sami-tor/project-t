package time

import (
	"testing"
	"time"
)

func TestSystemClockNow(t *testing.T) {
	clock := SystemClock{}
	before := time.Now()
	now := clock.Now()
	after := time.Now()
	if now.Before(before) {
		t.Fatalf("SystemClock.Now() = %v, before before = %v", now, before)
	}
	if now.After(after) {
		t.Fatalf("SystemClock.Now() = %v, after after = %v", now, after)
	}
}

func TestSystemClockSatisfiesClock(t *testing.T) {
	var c Clock = SystemClock{}
	if c.Now().IsZero() {
		t.Fatal("Clock.Now() returned zero time")
	}
}

func TestMockClockSetTime(t *testing.T) {
	fixed := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := NewMockClock(fixed)
	if !clock.Now().Equal(fixed) {
		t.Fatalf("MockClock.Now() = %v, want %v", clock.Now(), fixed)
	}
}

func TestMockClockSetTimeOverwrites(t *testing.T) {
	clock := NewMockClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	newTime := time.Date(2025, 6, 15, 10, 30, 0, 0, time.UTC)
	clock.SetTime(newTime)
	if !clock.Now().Equal(newTime) {
		t.Fatalf("MockClock.Now() = %v, want %v", clock.Now(), newTime)
	}
}

func TestMockClockAdvance(t *testing.T) {
	tests := []struct {
		name      string
		start     time.Time
		delta     time.Duration
		wantDelta time.Duration
	}{
		{"forward 5s", time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), 5 * time.Second, 5 * time.Second},
		{"forward 1h", time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), time.Hour, time.Hour},
		{"backward 5s", time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), -5 * time.Second, -5 * time.Second},
		{"zero", time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC), 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clock := NewMockClock(tc.start)
			clock.Advance(tc.delta)
			want := tc.start.Add(tc.wantDelta)
			if !clock.Now().Equal(want) {
				t.Fatalf("MockClock.Now() = %v, want %v", clock.Now(), want)
			}
		})
	}
}

func TestMockClockAdvanceSequential(t *testing.T) {
	clock := NewMockClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	clock.Advance(1 * time.Second)
	clock.Advance(2 * time.Second)
	clock.Advance(3 * time.Second)
	want := time.Date(2024, 1, 1, 0, 0, 6, 0, time.UTC)
	if !clock.Now().Equal(want) {
		t.Fatalf("MockClock.Now() = %v, want %v", clock.Now(), want)
	}
}

func TestMockClockSatisfiesClock(t *testing.T) {
	var c Clock = NewMockClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	if c.Now().IsZero() {
		t.Fatal("Clock.Now() returned zero time")
	}
}
