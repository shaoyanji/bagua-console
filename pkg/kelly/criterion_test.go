package kelly

import (
	"math"
	"testing"
)

func TestRawKelly(t *testing.T) {
	// Standard coin toss with 60% win prob and 1:1 odds (b = 1.0)
	// f* = (1*0.6 - 0.4)/1 = 0.20
	f := RawKelly(0.60, 1.0)
	if math.Abs(f-0.20) > 1e-6 {
		t.Errorf("expected 0.20, got %.4f", f)
	}

	// 50% win prob with 1:1 odds -> edge = 0 -> f* = 0.0
	fZero := RawKelly(0.50, 1.0)
	if math.Abs(fZero-0.0) > 1e-6 {
		t.Errorf("expected 0.0, got %.4f", fZero)
	}

	// Negative edge: 40% win prob with 1:1 odds -> f* = -0.20
	fNeg := RawKelly(0.40, 1.0)
	if fNeg >= 0 {
		t.Errorf("expected negative Kelly, got %.4f", fNeg)
	}
}

func TestEpistemicEvaluate(t *testing.T) {
	// Known-Known with high edge: p = 0.70, b = 2.0 (spread = 0.05)
	eval := Evaluate(0.70, 2.0, QuadrantKnownKnown)
	if eval.Pruned {
		t.Errorf("expected positive edge, but was pruned")
	}
	if eval.Spread != 0.05 {
		t.Errorf("expected spread 0.05, got %.2f", eval.Spread)
	}
	if eval.BaseKelly <= 0 {
		t.Errorf("expected base Kelly > 0, got %.4f", eval.BaseKelly)
	}
	if eval.HalfKelly != eval.BaseKelly*0.5 {
		t.Errorf("expected half kelly to be half of base kelly")
	}

	// Unknown-Unknown with weak edge: p = 0.52, b = 1.0 (spread = 0.25)
	// Pessimistic p = 0.52 - 0.25 = 0.27 -> Pessimistic f* < 0
	evalUncertain := Evaluate(0.52, 1.0, QuadrantUnknownUnknown)
	if evalUncertain.Pessimistic >= 0 {
		t.Errorf("expected pessimistic f* < 0 due to wide spread, got %.4f", evalUncertain.Pessimistic)
	}
	if evalUncertain.Recommendation != "FRACTIONAL HEDGE (1/4 KELLY)" {
		t.Errorf("expected fractional hedge recommendation, got %s", evalUncertain.Recommendation)
	}

	// Definite Negative edge: p = 0.30, b = 1.0 -> must be pruned immediately
	evalPruned := Evaluate(0.30, 1.0, QuadrantKnownKnown)
	if !evalPruned.Pruned {
		t.Errorf("expected negative edge to be pruned immediately per epistemic rules")
	}
	if evalPruned.BaseKelly != 0.0 {
		t.Errorf("expected base Kelly to be 0 for pruned hypothesis")
	}
}

func TestRiskOfRuin(t *testing.T) {
	// High win rate (p = 0.70) with modest stake (f = 0.20)
	ruinLow := CalculateRiskOfRuin(0.70, 0.20)
	if ruinLow > 0.01 {
		t.Errorf("expected very low risk of ruin, got %.6f", ruinLow)
	}

	// Coin toss with zero edge (p = 0.50) -> ruin is certain (1.0)
	ruinHigh := CalculateRiskOfRuin(0.50, 0.20)
	if ruinHigh != 1.0 {
		t.Errorf("expected risk of ruin 1.0 for flat edge, got %.4f", ruinHigh)
	}
}
