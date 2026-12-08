package main

import (
	"math"
	"testing"

	"gambit/engine"
)

func TestOpeningsAreLegal(t *testing.T) {
	if err := validateOpenings(openings); err != nil {
		t.Fatal(err)
	}
}

func TestEloDiff(t *testing.T) {
	cases := []struct {
		score float64
		want  float64
	}{
		{0.5, 0},
		{0.75, 190.8},
		{0.25, -190.8},
		{0.6, 70.4},
	}
	for _, tc := range cases {
		if got := eloDiff(tc.score); math.Abs(got-tc.want) > 0.1 {
			t.Errorf("eloDiff(%v) = %.1f, want %.1f", tc.score, got, tc.want)
		}
	}
}

func TestScoreSE(t *testing.T) {
	// 10 wins and 10 losses: score is 50% but the interval is wide.
	scores := make([]float64, 20)
	for i := range scores {
		if i%2 == 0 {
			scores[i] = 1
		}
	}
	se := scoreSE(scores)
	if math.Abs(se-0.1147) > 0.001 {
		t.Fatalf("scoreSE = %.4f, want 0.1147", se)
	}
	if se := scoreSE([]float64{0.5, 0.5, 0.5}); se != 0 {
		t.Fatalf("all draws should have zero standard error, got %v", se)
	}
}

func TestPositionKeyIgnoresClocks(t *testing.T) {
	a, err := engine.ParseFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1")
	if err != nil {
		t.Fatal(err)
	}
	b, err := engine.ParseFEN("rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 5 9")
	if err != nil {
		t.Fatal(err)
	}
	if positionKey(a) != positionKey(b) {
		t.Fatalf("keys differ: %q vs %q", positionKey(a), positionKey(b))
	}
}

func TestInsufficientMaterial(t *testing.T) {
	cases := []struct {
		fen  string
		want bool
	}{
		{"4k3/8/8/8/8/8/8/4K3 w - - 0 1", true},
		{"4k3/8/8/8/8/8/8/3BK3 w - - 0 1", true},
		{"4k3/8/8/8/8/8/8/3RK3 w - - 0 1", false},
		{"4k3/8/8/8/8/8/8/3QK3 w - - 0 1", false},
		{"4k3/8/8/8/8/8/4P3/3BK3 w - - 0 1", false},
	}
	for _, tc := range cases {
		p, err := engine.ParseFEN(tc.fen)
		if err != nil {
			t.Fatal(err)
		}
		if got := insufficientMaterial(p); got != tc.want {
			t.Errorf("insufficientMaterial(%s) = %v, want %v", tc.fen, got, tc.want)
		}
	}
}
