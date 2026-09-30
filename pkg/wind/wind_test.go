package wind

import (
	"math"
	"testing"
)

func TestWeibullMath(t *testing.T) {
	dist := WeibullDistribution{
		ShapeK: 2.0, // Rayleigh distribution
		ScaleC: 10.0,
	}

	// At v = 0, PDF must be 0
	if dist.PDF(0) != 0.0 {
		t.Errorf("expected PDF(0) == 0, got %.4f", dist.PDF(0))
	}

	// At v = 10, PDF = (2/10) * (1) * exp(-1) = 0.2 * 0.367879 = 0.073575
	pdf10 := dist.PDF(10.0)
	expectedPDF10 := 0.2 * math.Exp(-1.0)
	if math.Abs(pdf10-expectedPDF10) > 1e-4 {
		t.Errorf("expected PDF(10) == %.4f, got %.4f", expectedPDF10, pdf10)
	}

	// CDF at v = 10: 1 - exp(-1) = 0.63212
	cdf10 := dist.CDF(10.0)
	expectedCDF10 := 1.0 - math.Exp(-1.0)
	if math.Abs(cdf10-expectedCDF10) > 1e-4 {
		t.Errorf("expected CDF(10) == %.4f, got %.4f", expectedCDF10, cdf10)
	}

	// Mean speed for k=2, c=10: c * Gamma(1.5) = 10 * (sqrt(pi)/2) ≈ 8.862 m/s
	mean := dist.MeanSpeed()
	if math.Abs(mean-8.862) > 0.1 {
		t.Errorf("expected mean ~ 8.862, got %.4f", mean)
	}
}

func TestPowerOutputCurve(t *testing.T) {
	turb := DefaultOffshoreTurbine()

	// Below cut-in (v = 2.0 m/s) -> Power = 0
	if p := turb.PowerOutputMW(2.0); p != 0.0 {
		t.Errorf("expected 0 MW below cut-in, got %.2f", p)
	}

	// At rated speed (v = 12.0 m/s) -> Power = 8.0 MW
	if p := turb.PowerOutputMW(12.0); p != 8.0 {
		t.Errorf("expected 8.0 MW at rated, got %.2f", p)
	}

	// Above rated speed (v = 18.0 m/s) -> Power = 8.0 MW plateau
	if p := turb.PowerOutputMW(18.0); p != 8.0 {
		t.Errorf("expected 8.0 MW plateau, got %.2f", p)
	}

	// Beyond cut-out speed (v = 26.0 m/s) -> Power = 0 (Storm protection shutoff)
	if p := turb.PowerOutputMW(26.0); p != 0.0 {
		t.Errorf("expected 0 MW beyond cut-out, got %.2f", p)
	}

	// In cubic region (v = 8.0 m/s) -> 0 < Power < 8.0
	pMid := turb.PowerOutputMW(8.0)
	if pMid <= 0.0 || pMid >= 8.0 {
		t.Errorf("expected 0 < pMid < 8.0, got %.2f", pMid)
	}
}

func TestAnalyzeIntermittency(t *testing.T) {
	turb := DefaultOffshoreTurbine()
	dist := WeibullDistribution{ShapeK: 2.1, ScaleC: 11.0}

	// Sudden negative ramp: dropping from 8MW to 2MW over 2 minutes (-3.0 MW/min)
	rep, err := AnalyzeIntermittency(turb, dist, 5.0, 8.0, 2.0, 2.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if rep.RampRateMWPerMin != -3.0 {
		t.Errorf("expected ramp rate -3.0 MW/min, got %.2f", rep.RampRateMWPerMin)
	}
	if rep.AlertLevel != "CRITICAL" {
		t.Errorf("expected CRITICAL alert for -3.0 MW/min drop, got %s", rep.AlertLevel)
	}
	if rep.ReserveDeficitMW <= 0 {
		t.Errorf("expected positive spinning reserve deficit, got %.2f", rep.ReserveDeficitMW)
	}
}
