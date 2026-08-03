package backoff

import (
	"testing"
	"time"
)

func TestExponentialNext(t *testing.T) {
	tests := []struct {
		name    string
		initial time.Duration
		max     time.Duration
		factor  float64
		calls   int
		want    []time.Duration
	}{
		{
			name:    "growth then cap",
			initial: 100 * time.Millisecond,
			max:     1 * time.Second,
			factor:  2.0,
			calls:   5,
			want: []time.Duration{
				100 * time.Millisecond,
				200 * time.Millisecond,
				400 * time.Millisecond,
				800 * time.Millisecond,
				1 * time.Second,
			},
		},
		{
			name:    "factor 1 stays constant",
			initial: 50 * time.Millisecond,
			max:     1 * time.Second,
			factor:  1.0,
			calls:   3,
			want: []time.Duration{
				50 * time.Millisecond,
				50 * time.Millisecond,
				50 * time.Millisecond,
			},
		},
		{
			name:    "already at cap",
			initial: 1 * time.Second,
			max:     1 * time.Second,
			factor:  2.0,
			calls:   3,
			want: []time.Duration{
				1 * time.Second,
				1 * time.Second,
				1 * time.Second,
			},
		},
		{
			name:    "fractional factor",
			initial: 100 * time.Millisecond,
			max:     1 * time.Second,
			factor:  1.5,
			calls:   4,
			want: []time.Duration{
				100 * time.Millisecond,
				150 * time.Millisecond,
				225 * time.Millisecond,
				337500000, // 337.5ms
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := NewExponential(tc.initial, tc.max, tc.factor)
			for i := 0; i < tc.calls; i++ {
				got := e.Next()
				if got != tc.want[i] {
					t.Fatalf("call %d: Next() = %v, want %v", i, got, tc.want[i])
				}
			}
		})
	}
}

func TestExponentialReset(t *testing.T) {
	e := NewExponential(100*time.Millisecond, 1*time.Second, 2.0)
	_ = e.Next()
	_ = e.Next()
	_ = e.Next()
	e.Reset()
	got := e.Next()
	if got != 100*time.Millisecond {
		t.Fatalf("after Reset, Next() = %v, want %v", got, 100*time.Millisecond)
	}
}

func TestConstantNext(t *testing.T) {
	tests := []struct {
		name     string
		interval time.Duration
		want     time.Duration
	}{
		{"positive", 250 * time.Millisecond, 250 * time.Millisecond},
		{"zero", 0, 0},
		{"one second", time.Second, time.Second},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := NewConstant(tc.interval)
			for i := 0; i < 3; i++ {
				if got := c.Next(); got != tc.want {
					t.Fatalf("call %d: Next() = %v, want %v", i, got, tc.want)
				}
			}
		})
	}
}

func TestConstantReset(t *testing.T) {
	c := NewConstant(100 * time.Millisecond)
	c.Reset() // no-op, must not panic
	if got := c.Next(); got != 100*time.Millisecond {
		t.Fatalf("Next() = %v, want %v", got, 100*time.Millisecond)
	}
}

func TestWithJitterBounds(t *testing.T) {
	d := 1 * time.Second
	ratio := 0.2
	lower := time.Duration(float64(d) * (1 - ratio))
	upper := time.Duration(float64(d) * (1 + ratio))
	for i := 0; i < 1000; i++ {
		got := WithJitter(d, ratio)
		if got < lower || got > upper {
			t.Fatalf("iteration %d: WithJitter(%v, %v) = %v, want in [%v, %v]", i, d, ratio, got, lower, upper)
		}
	}
}

func TestWithJitterZeroRatio(t *testing.T) {
	d := 500 * time.Millisecond
	for i := 0; i < 100; i++ {
		if got := WithJitter(d, 0); got != d {
			t.Fatalf("WithJitter(%v, 0) = %v, want %v", d, got, d)
		}
	}
}

func TestWithJitterNegativeRatio(t *testing.T) {
	d := 500 * time.Millisecond
	if got := WithJitter(d, -0.5); got != d {
		t.Fatalf("WithJitter(%v, -0.5) = %v, want %v", d, got, d)
	}
}

func TestWithJitterRatioClampedToOne(t *testing.T) {
	d := 500 * time.Millisecond
	for i := 0; i < 1000; i++ {
		got := WithJitter(d, 2.0)
		if got < 0 {
			t.Fatalf("iteration %d: WithJitter(%v, 2.0) = %v, must not be negative", i, d, got)
		}
		if got > 2*d {
			t.Fatalf("iteration %d: WithJitter(%v, 2.0) = %v, must not exceed 2*d", i, d, got)
		}
	}
}

func TestWithJitterZeroDuration(t *testing.T) {
	if got := WithJitter(0, 0.5); got != 0 {
		t.Fatalf("WithJitter(0, 0.5) = %v, want 0", got)
	}
}

func TestDefaultExponential(t *testing.T) {
	e := DefaultExponential()
	want := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		400 * time.Millisecond,
		800 * time.Millisecond,
		1600 * time.Millisecond,
		3200 * time.Millisecond,
		6400 * time.Millisecond,
		10 * time.Second,
		10 * time.Second,
	}
	for i, w := range want {
		if got := e.Next(); got != w {
			t.Fatalf("call %d: Next() = %v, want %v", i, got, w)
		}
	}
}
