package recraftmath

import (
	"errors"
	"math"
	"testing"
)

// TestLedger reproduces the twenty year cost table from the Durable Picks
// recraft grading of the Danner Mountain Light: $470 boot, $175 placeholder
// recraft, easy cadence four cycles on a five year recraft cycle.
func TestLedger(t *testing.T) {
	easy, err := RebuildableBoot(470, 175, 5, 20)
	if err != nil {
		t.Fatalf("easy cadence: %v", err)
	}
	if easy.TotalOutlay != 1170 {
		t.Fatalf("easy total = %.0f, want 1170", easy.TotalOutlay)
	}
	if math.Abs(easy.CostPerYear-58.5) > 1e-9 {
		t.Fatalf("easy cost per year = %.2f, want 58.50", easy.CostPerYear)
	}
}

// TestHardCadence prices the five cycle path. A four year recraft cycle
// across twenty years spends five rebuilds and lands on $1,345, about $67
// a year.
func TestHardCadence(t *testing.T) {
	hard, err := RebuildableBoot(470, 175, 4, 20)
	if err != nil {
		t.Fatalf("hard cadence: %v", err)
	}
	if hard.TotalOutlay != 1345 {
		t.Fatalf("hard total = %.0f, want 1345", hard.TotalOutlay)
	}
	if math.Abs(hard.CostPerYear-67.25) > 1e-9 {
		t.Fatalf("hard cost per year = %.2f, want 67.25", hard.CostPerYear)
	}
}

// TestCementedBaselines reproduces the replacement rows of the ledger: mid
// range $200 every 3 years, budget $150 every 4 years, premium $260 every
// 2.5 years.
func TestCementedBaselines(t *testing.T) {
	mid, err := CementedBaseline(200, 3, 20)
	if err != nil {
		t.Fatalf("mid: %v", err)
	}
	if mid.TotalOutlay != 1400 || math.Abs(mid.CostPerYear-70) > 1e-9 {
		t.Fatalf("mid = %.0f total %.2f/yr, want 1400 total 70.00/yr", mid.TotalOutlay, mid.CostPerYear)
	}

	budget, err := CementedBaseline(150, 4, 20)
	if err != nil {
		t.Fatalf("budget: %v", err)
	}
	if budget.TotalOutlay != 750 || math.Abs(budget.CostPerYear-37.5) > 1e-9 {
		t.Fatalf("budget = %.0f total %.2f/yr, want 750 total 37.50/yr", budget.TotalOutlay, budget.CostPerYear)
	}

	premium, err := CementedBaseline(260, 2.5, 20)
	if err != nil {
		t.Fatalf("premium: %v", err)
	}
	if premium.TotalOutlay != 2080 || math.Abs(premium.CostPerYear-104) > 1e-9 {
		t.Fatalf("premium = %.0f total %.2f/yr, want 2080 total 104.00/yr", premium.TotalOutlay, premium.CostPerYear)
	}
}

// TestCompare checks the verdict against the source ledger: against premium
// cemented the rebuildable boot wins outright, against budget cemented the
// replacement path is cheaper.
func TestCompare(t *testing.T) {
	hard, _ := RebuildableBoot(470, 175, 5, 20)
	premium, _ := CementedBaseline(260, 2.5, 20)
	budget, _ := CementedBaseline(150, 4, 20)

	if got := Compare(hard, premium); got != "rebuildable" {
		t.Fatalf("hard vs premium = %s, want rebuildable", got)
	}
	if got := Compare(hard, budget); got != "cemented" {
		t.Fatalf("hard vs budget = %s, want cemented", got)
	}
}

// TestTerminalPartDeadline pins the bootie clock: a fifteen year GORE-TEX
// liner ends a twenty year plan at year fifteen, a twenty two year liner is
// truncated by the horizon, and a ten year horizon truncates a longer rated
// liner in turn.
func TestTerminalPartDeadline(t *testing.T) {
	cases := []struct {
		life, years, want float64
	}{
		{15, 20, 15},
		{14, 20, 14},
		{22, 20, 20},
		{30, 20, 20},
		{15, 10, 10},
	}
	for _, c := range cases {
		if got := TerminalPartDeadline(c.life, c.years); got != c.want {
			t.Fatalf("TerminalPartDeadline(%.0f, %.0f) = %.0f, want %.0f", c.life, c.years, got, c.want)
		}
	}
}

// TestCollabDelta records the zero longevity delta of the styling collab.
func TestCollabDelta(t *testing.T) {
	if CollabLongevityDelta() != 0 {
		t.Fatal("collab delta must stay zero")
	}
}

// TestValidation covers the typed errors on bad inputs.
func TestValidation(t *testing.T) {
	if _, err := RebuildableBoot(-1, 175, 4, 20); !errors.Is(err, ErrNegativeOutlay) {
		t.Fatalf("negative purchase: got %v", err)
	}
	if _, err := RebuildableBoot(470, -1, 4, 20); !errors.Is(err, ErrNegativeOutlay) {
		t.Fatalf("negative rebuild: got %v", err)
	}
	if _, err := RebuildableBoot(470, 175, 0, 20); !errors.Is(err, ErrZeroInterval) {
		t.Fatalf("zero interval: got %v", err)
	}
	if _, err := RebuildableBoot(470, 175, 4, 0); !errors.Is(err, ErrZeroHorizon) {
		t.Fatalf("zero horizon: got %v", err)
	}
	if _, err := CementedBaseline(-5, 3, 20); !errors.Is(err, ErrNegativeOutlay) {
		t.Fatalf("cemented negative price: got %v", err)
	}
}
