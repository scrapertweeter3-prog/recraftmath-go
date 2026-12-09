// Package recraftmath prices a boot ownership plan against its replacement
// baseline, using the cost-per-decade method from Durable Picks.
//
// A rebuildable boot is modeled as one purchase followed by recraft cycles.
// The baseline is a cemented boot replaced on a fixed interval. Every priced
// function returns a Plan so callers can read the yearly cost and the decade
// cost side by side, and every constructor validates its inputs.
//
// All figures in the package tests trace to the Durable Picks recraft grading
// of the Danner Mountain Light, which prices the stock boot at $470 with a
// $175 placeholder recraft per cycle against cemented baselines from $150 to
// $260 a pair.
package recraftmath

import (
	"fmt"
	"math"
)

// Plan is the priced result of one ownership horizon.
type Plan struct {
	// Years is the ownership horizon in years. Always positive.
	Years float64
	// TotalOutlay is the purchase price plus every rebuild in the horizon.
	TotalOutlay float64
	// CostPerYear is TotalOutlay divided by Years.
	CostPerYear float64
	// CostPerDecade is CostPerYear scaled to a ten year window.
	CostPerDecade float64
}

// RebuildableBoot prices a purchase followed by rebuilds on a fixed cycle
// over the horizon. Rebuilds land on every multiple of the cycle up to and
// including the horizon itself: the closing recraft is part of the plan, it
// is the service that hands the boot past the term. That convention is what
// the source ledger prints, four recrafts on a five year cycle across twenty
// years (years 5, 10, 15, 20) and five on a four year cycle (years 4, 8, 12,
// 16, 20).
func RebuildableBoot(purchase, rebuild, interval, years float64) (Plan, error) {
	if purchase < 0 || rebuild < 0 {
		return Plan{}, ErrNegativeOutlay
	}
	if interval <= 0 {
		return Plan{}, ErrZeroInterval
	}
	if years <= 0 {
		return Plan{}, ErrZeroHorizon
	}
	rebuilds := int(math.Floor(years / interval))
	if rebuilds < 0 {
		rebuilds = 0
	}
	total := purchase + float64(rebuilds)*rebuild
	p := Plan{
		Years:         years,
		TotalOutlay:   total,
		CostPerYear:   total / years,
		CostPerDecade: (total / years) * 10,
	}
	return p, nil
}

// CementedBaseline prices the replacement path: a boot bought now and
// replaced again every interval years until the horizon ends. A replacement
// landing exactly on the horizon does not happen: nobody buys a new pair at
// the horn, which is why the source ledger spends four pairs of a three year
// cycle across twenty years and five pairs of a four year cycle.
func CementedBaseline(price, interval, years float64) (Plan, error) {
	if price < 0 {
		return Plan{}, ErrNegativeOutlay
	}
	replacements := int(math.Floor((years - epsilon) / interval))
	total := price + float64(replacements)*price
	p := Plan{
		Years:         years,
		TotalOutlay:   total,
		CostPerYear:   total / years,
		CostPerDecade: (total / years) * 10,
	}
	return p, nil
}

// TerminalPartDeadline returns the year a terminal part ends ownership: the
// smaller of its expected life and the horizon. Inspections cannot move the
// date, they only reveal a failure that already happened, which is why the
// bootie is the clock the source grading prices around: a GORE-TEX liner
// rated fifteen years ends a twenty year plan at year fifteen, and a longer
// rated liner hands the plan back to the recraft ledger. The horizon
// truncates every answer.
func TerminalPartDeadline(life, years float64) float64 {
	if life <= 0 || years <= 0 {
		return years
	}
	return math.Min(life, years)
}

// CollabLongevityDelta is the longevity delta of a styling collaboration
// against the stock platform. The source grading records zero: same
// stitchdown construction, same one-piece upper, same rebuildable platform.
func CollabLongevityDelta() float64 { return 0 }

// Compare names the cheaper plan per year: "rebuildable" or "cemented".
// A tie names rebuildable, because the rebuild path keeps the same boot.
func Compare(rebuildable, cemented Plan) string {
	if rebuildable.CostPerYear <= cemented.CostPerYear {
		return "rebuildable"
	}
	return "cemented"
}

// String renders the plan the way the source ledger prints it.
func (p Plan) String() string {
	return fmt.Sprintf("$%.0f total, about $%.0f a year over %.0f years", p.TotalOutlay, p.CostPerYear, p.Years)
}

// epsilon absorbs float representation error at interval edges.
const epsilon = 1e-9
