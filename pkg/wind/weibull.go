package wind

import (
	"errors"
	"fmt"
	"math"
)

// TurbineSpecs defines physical and operational parameters of an offshore wind turbine.
type TurbineSpecs struct {
	ModelName      string  `json:"model_name"`       // e.g., "SG 8.0-167 DD"
	RatedCapacityMW float64 `json:"rated_capacity_mw"`// e.g., 8.0 MW
	RotorDiameterM float64 `json:"rotor_diameter_m"` // e.g., 167.0 meters
	CutInSpeed     float64 `json:"cut_in_speed"`     // m/s (typically 3.0)
	RatedSpeed     float64 `json:"rated_speed"`      // m/s (typically 12.0)
	CutOutSpeed    float64 `json:"cut_out_speed"`    // m/s (typically 25.0)
}

// DefaultOffshoreTurbine returns reference specifications for an 8MW offshore unit.
func DefaultOffshoreTurbine() TurbineSpecs {
	return TurbineSpecs{
		ModelName:       "Boreas-8000 CyberPhysical Edition",
		RatedCapacityMW: 8.0,
		RotorDiameterM:  167.0,
		CutInSpeed:      3.0,
		RatedSpeed:      12.0,
		CutOutSpeed:     25.0,
	}
}

// WeibullDistribution models wind velocity probability distribution.
type WeibullDistribution struct {
	ShapeK float64 `json:"shape_k"` // k: dimensionless shape parameter (typically 1.8 - 2.5)
	ScaleC float64 `json:"scale_c"` // c: scale parameter in m/s (proxy for mean speed)
}

// PDF computes the probability density at wind speed v (m/s).
// f(v; k, c) = (k/c) * (v/c)^(k-1) * exp(-(v/c)^k)
func (w WeibullDistribution) PDF(v float64) float64 {
	if v <= 0 || w.ShapeK <= 0 || w.ScaleC <= 0 {
		return 0.0
	}
	vOverC := v / w.ScaleC
	term1 := (w.ShapeK / w.ScaleC)
	term2 := math.Pow(vOverC, w.ShapeK-1.0)
	term3 := math.Exp(-math.Pow(vOverC, w.ShapeK))
	return term1 * term2 * term3
}

// CDF computes the cumulative probability that wind speed is <= v.
// F(v; k, c) = 1 - exp(-(v/c)^k)
func (w WeibullDistribution) CDF(v float64) float64 {
	if v <= 0 {
		return 0.0
	}
	if w.ShapeK <= 0 || w.ScaleC <= 0 {
		return 0.0
	}
	return 1.0 - math.Exp(-math.Pow(v/w.ScaleC, w.ShapeK))
}

// MeanSpeed calculates the expected wind speed E[V] = c * Gamma(1 + 1/k).
func (w WeibullDistribution) MeanSpeed() float64 {
	if w.ShapeK <= 0 || w.ScaleC <= 0 {
		return 0.0
	}
	// Gamma(1 + x) via math.Gamma
	return w.ScaleC * math.Gamma(1.0+1.0/w.ShapeK)
}

// PowerOutputMW computes the instantaneous turbine power output for a given wind speed v (m/s).
func (s TurbineSpecs) PowerOutputMW(v float64) float64 {
	if v < s.CutInSpeed || v >= s.CutOutSpeed {
		return 0.0 // Below cut-in or cut-out shutdown
	}
	if v >= s.RatedSpeed {
		return s.RatedCapacityMW // Rated power flat plateau
	}
	// Cubic transition between cut-in and rated speed
	ratio := (math.Pow(v, 3) - math.Pow(s.CutInSpeed, 3)) / (math.Pow(s.RatedSpeed, 3) - math.Pow(s.CutInSpeed, 3))
	if ratio < 0 {
		return 0.0
	}
	if ratio > 1.0 {
		return s.RatedCapacityMW
	}
	return ratio * s.RatedCapacityMW
}

// IntermittencyReport summarizes wind variability, power volatility, and spinning reserve requirements.
type IntermittencyReport struct {
	CurrentWindSpeed float64 `json:"current_wind_speed"` // m/s
	CurrentPowerMW   float64 `json:"current_power_mw"`   // MW
	CapacityFactor   float64 `json:"capacity_factor"`    // fraction [0.0, 1.0]
	RampRateMWPerMin float64 `json:"ramp_rate_mw_min"`   // ΔP/Δt
	ReserveDeficitMW float64 `json:"reserve_deficit_mw"` // spinning reserve required to cover 3-sigma drop
	VolatilityIndex  float64 `json:"volatility_index"`   // 0.0 (smooth) to 1.0 (extreme gusting/drop)
	AlertLevel       string  `json:"alert_level"`        // NOMINAL, ADVISORY, WARNING, CRITICAL
	Description      string  `json:"description"`
}

// AnalyzeIntermittency computes operational intermittency telemetry given current conditions and Weibull stats.
func AnalyzeIntermittency(specs TurbineSpecs, dist WeibullDistribution, currentSpeed, prevPowerMW, currentPowerMW, deltaMinutes float64) (IntermittencyReport, error) {
	if deltaMinutes <= 0 {
		return IntermittencyReport{}, errors.New("deltaMinutes must be greater than zero")
	}

	power := specs.PowerOutputMW(currentSpeed)
	if currentPowerMW > 0 {
		power = currentPowerMW
	}

	capFactor := power / specs.RatedCapacityMW
	rampRate := (power - prevPowerMW) / deltaMinutes

	// Volatility index based on Weibull shape k (low k = high volatility) and magnitude of ramp rate
	kFactor := 0.0
	if dist.ShapeK < 2.0 {
		kFactor = (2.0 - dist.ShapeK) * 0.35
	}
	rampFactor := math.Abs(rampRate) / (specs.RatedCapacityMW * 0.25)
	if rampFactor > 0.65 {
		rampFactor = 0.65
	}
	volatility := kFactor + rampFactor
	if volatility > 1.0 {
		volatility = 1.0
	}

	// Spinning reserve needed to cover sudden negative wind ramp event
	reserveNeeded := 0.0
	if rampRate < 0 {
		reserveNeeded = math.Abs(rampRate) * 15.0 // 15-minute response window
	} else if power > 0 {
		reserveNeeded = power * 0.20 // 20% contingency reserve
	}

	alert := "NOMINAL"
	desc := "Wind generation within standard operational envelope."

	if rampRate < -1.5 || volatility > 0.70 {
		alert = "CRITICAL"
		desc = fmt.Sprintf("Severe negative ramp rate detected (%.2f MW/min). Immediate spinning reserve activation required.", rampRate)
	} else if rampRate < -0.8 || volatility > 0.45 {
		alert = "WARNING"
		desc = fmt.Sprintf("Elevated intermittency gradient (%.2f MW/min). Frequency deviation hazard.", rampRate)
	} else if volatility > 0.30 {
		alert = "ADVISORY"
		desc = "Moderate Weibull dispersion; wind speed fluctuating near cubic transition boundary."
	}

	return IntermittencyReport{
		CurrentWindSpeed: currentSpeed,
		CurrentPowerMW:   power,
		CapacityFactor:   capFactor,
		RampRateMWPerMin: rampRate,
		ReserveDeficitMW: reserveNeeded,
		VolatilityIndex:  volatility,
		AlertLevel:       alert,
		Description:      desc,
	}, nil
}
