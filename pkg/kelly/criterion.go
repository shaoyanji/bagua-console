package kelly

import (
	"fmt"
	"math"
	"strings"
)

// EpistemicQuadrant classifies the certainty level of the threat or physical model.
type EpistemicQuadrant string

const (
	QuadrantKnownKnown     EpistemicQuadrant = "known-known"     // Verified telemetry, reproduced CVE
	QuadrantUnknownKnown   EpistemicQuadrant = "unknown-known"   // Established historical pattern
	QuadrantKnownUnknown   EpistemicQuadrant = "known-unknown"   // Identified telemetry gap, unmeasured parameter
	QuadrantUnknownUnknown EpistemicQuadrant = "unknown-unknown" // Speculative zero-day, unobservable attack
)

// Spread returns the uncertainty spread (sigma) for the given quadrant.
func (q EpistemicQuadrant) Spread() float64 {
	switch strings.ToLower(string(q)) {
	case "known-known":
		return 0.05
	case "unknown-known":
		return 0.15
	case "known-unknown":
		return 0.15
	case "unknown-unknown":
		return 0.25
	default:
		return 0.15
	}
}

// KellyEvaluation holds the complete risk-adjusted allocation analysis.
type KellyEvaluation struct {
	WinProbability float64           `json:"win_probability"` // p: calibrated probability of successful mitigation
	PayoffRatio    float64           `json:"payoff_ratio"`    // b: payoff odds (benefit / cost)
	Quadrant       EpistemicQuadrant `json:"quadrant"`        // Rumsfeld epistemic category
	Spread         float64           `json:"spread"`          // σ based on quadrant
	BaseKelly      float64           `json:"base_kelly"`      // f* for base p
	Pessimistic    float64           `json:"pessimistic_f"`   // f* for p - σ
	Optimistic     float64           `json:"optimistic_f"`    // f* for p + σ
	HalfKelly      float64           `json:"half_kelly"`      // conservative 0.5 * f*
	QuarterKelly   float64           `json:"quarter_kelly"`   // ultra-conservative 0.25 * f*
	ExpectedGrowth float64           `json:"expected_growth"` // g(f*): log wealth expected growth rate
	RiskOfRuin     float64           `json:"risk_of_ruin"`    // Ruin probability estimate [0.0, 1.0]
	Recommendation string            `json:"recommendation"`  // COMMIT, HEDGE, STASIS, REJECT
	Pruned         bool              `json:"pruned"`          // True if f* <= 0 (negative edge)
	Summary        string            `json:"summary"`
}

// Clamp restricts a float64 within [min, max].
func Clamp(val, min, max float64) float64 {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}

// RawKelly computes the pure Kelly fraction: f* = (b*p - (1-p)) / b = ((b+1)p - 1) / b.
func RawKelly(p, b float64) float64 {
	if b <= 0 {
		return 0.0
	}
	f := ((b+1.0)*p - 1.0) / b
	return f
}

// GrowthRate computes the expected logarithmic utility: g(f) = p*ln(1 + b*f) + (1-p)*ln(1 - f).
func GrowthRate(p, b, f float64) float64 {
	if f <= 0 {
		return 0.0
	}
	if f >= 1.0 {
		return math.Inf(-1)
	}
	termWin := 1.0 + b*f
	termLoss := 1.0 - f
	if termWin <= 0 || termLoss <= 0 {
		return math.Inf(-1)
	}
	return p*math.Log(termWin) + (1.0-p)*math.Log(termLoss)
}

// RiskOfRuin calculates the approximate probability of ruin for a given edge and fractional allocation.
// Formula approximation: R = ((1-p)/p)^(2 * units / f) clamped to [0, 1].
func CalculateRiskOfRuin(p, f float64) float64 {
	if f <= 0 {
		return 0.0 // Zero allocation = zero risk of capital depletion
	}
	if p <= 0.5 {
		return 1.0 // Negative or flat edge with risk leads to certain ruin
	}
	ratio := (1.0 - p) / p
	if ratio >= 1.0 {
		return 1.0
	}
	// For fractional sizing with a reserve cushion of 10 risk units
	exponent := 20.0 / f
	if exponent > 700 { // prevent math.Pow overflow/underflow
		return 0.0
	}
	ruin := math.Pow(ratio, exponent)
	return Clamp(ruin, 0.0, 1.0)
}

// Evaluate computes the complete epistemic Kelly evaluation.
func Evaluate(p, b float64, quad EpistemicQuadrant) KellyEvaluation {
	// Sanitize probability and payoff
	p = Clamp(p, 0.01, 0.99)
	if b <= 0 {
		b = 1.0
	}

	spread := quad.Spread()
	pPes := Clamp(p-spread, 0.01, 0.99)
	pOpt := Clamp(p+spread, 0.01, 0.99)

	fBase := RawKelly(p, b)
	fPes := RawKelly(pPes, b)
	fOpt := RawKelly(pOpt, b)

	eval := KellyEvaluation{
		WinProbability: p,
		PayoffRatio:    b,
		Quadrant:       quad,
		Spread:         spread,
		BaseKelly:      fBase,
		Pessimistic:    fPes,
		Optimistic:     fOpt,
		HalfKelly:      fBase * 0.5,
		QuarterKelly:   fBase * 0.25,
		ExpectedGrowth: GrowthRate(p, b, Clamp(fBase, 0.0, 0.99)),
		RiskOfRuin:     CalculateRiskOfRuin(p, Clamp(fBase, 0.01, 0.99)),
	}

	// Negative edge pruning (Epistemic Pruning Rule: prune immediately if f* <= 0)
	if fBase <= 0 {
		eval.Pruned = true
		eval.Recommendation = "REJECT / STASIS"
		eval.BaseKelly = 0.0
		eval.HalfKelly = 0.0
		eval.QuarterKelly = 0.0
		eval.Summary = fmt.Sprintf("Negative edge detected (f* = %.3f <= 0). Hypothesis pruned: zero capital/spinning reserve allocated.", fBase)
		return eval
	}

	// Sizing recommendations based on epistemic spread and edge
	if fPes > 0 && fBase > 0.40 {
		eval.Recommendation = "FULL/HALF COMMIT"
		eval.Summary = fmt.Sprintf("Robust positive edge across all epistemic scenarios (Pessimistic f*=%.2f). Recommended allocation: %.1f%%.", fPes, eval.HalfKelly*100)
	} else if fPes <= 0 && fBase > 0 {
		eval.Recommendation = "FRACTIONAL HEDGE (1/4 KELLY)"
		eval.Summary = fmt.Sprintf("Vulnerable to epistemic uncertainty spread (Pessimistic f*=%.2f). Apply 1/4-Kelly haircut: allocate %.1f%%.", fPes, eval.QuarterKelly*100)
	} else {
		eval.Recommendation = "HALF KELLY HEDGE"
		eval.Summary = fmt.Sprintf("Moderate edge. Half-Kelly allocation optimal: %.1f%%.", eval.HalfKelly*100)
	}

	return eval
}
