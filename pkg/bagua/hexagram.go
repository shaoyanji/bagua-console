package bagua

import (
	"fmt"
	"strings"
)

// Hexagram represents the dual-level cyber-physical state synthesized from Upper (Grid Macro) and Lower (Local Asset) trigrams.
type Hexagram struct {
	Number           int     `json:"number"`            // 1 to 64
	Name             string  `json:"name"`              // Traditional Pinyin Name (e.g., Huan)
	EnglishTitle     string  `json:"english_title"`     // English archetype (e.g., Dispersion)
	Chinese          string  `json:"chinese"`           // Chinese character (e.g., 渙)
	Upper            Trigram `json:"upper"`             // Macro / Grid / External State
	Lower            Trigram `json:"lower"`             // Local / Turbine / Internal Asset State
	CyberScenario    string  `json:"cyber_scenario"`    // Classified tactical scenario description
	KellyDirective   string  `json:"kelly_directive"`   // Epistemic betting directive
	CompositeRisk    float64 `json:"composite_risk"`    // Normalized risk index [0.0, 1.0]
}

// HexagramKey generates a lookup key from upper and lower trigram IDs.
func HexagramKey(upperID, lowerID int) int {
	return upperID*10 + lowerID
}

// SynthesizeHexagram computes the operational hexagram from upper and lower trigrams.
func SynthesizeHexagram(upper, lower Trigram) Hexagram {
	// Calculate combined risk index weighted towards the higher risk trigram
	risk := (upper.DefaultRiskWeight*0.55 + lower.DefaultRiskWeight*0.45)
	if upper.DefaultRiskWeight > 0.8 || lower.DefaultRiskWeight > 0.8 {
		risk = (upper.DefaultRiskWeight + lower.DefaultRiskWeight) / 2.0
		if risk > 0.95 {
			risk = 0.95
		}
	}

	key := HexagramKey(upper.ID, lower.ID)
	known, exists := canonicalHexagramCatalog[key]
	if exists {
		known.Upper = upper
		known.Lower = lower
		known.CompositeRisk = risk
		return known
	}

	// Dynamic fallback synthesis for combinations not explicitly pre-cataloged
	title := fmt.Sprintf("%s over %s", upper.Element, lower.Element)
	scenario := fmt.Sprintf("Macro environmental state [%s: %s] coupled with local asset posture [%s: %s].",
		upper.Name, upper.CyberVector, lower.Name, lower.GridRole)
	directive := fmt.Sprintf("Balance Kelly sizing between upper directive (%s) and lower base (%s).",
		upper.EpistemicDirection, lower.EpistemicDirection)

	return Hexagram{
		Number:         (upper.ID-1)*8 + lower.ID,
		Name:           fmt.Sprintf("%s-%s", upper.Name, lower.Name),
		EnglishTitle:   title,
		Chinese:        upper.Chinese + lower.Chinese,
		Upper:          upper,
		Lower:          lower,
		CyberScenario:  scenario,
		KellyDirective: directive,
		CompositeRisk:  risk,
	}
}

// RenderASCII returns an ASCII representation of the 6 lines (bottom to top).
func (h Hexagram) RenderASCII() string {
	var sb strings.Builder
	// Upper trigram lines (top down: 2, 1, 0)
	for i := 2; i >= 0; i-- {
		if h.Upper.Lines[i] == Yang {
			sb.WriteString("───────  [UPPER: ")
			sb.WriteString(h.Upper.Name)
			sb.WriteString("]\n")
		} else {
			sb.WriteString("─── ───  [UPPER: ")
			sb.WriteString(h.Upper.Name)
			sb.WriteString("]\n")
		}
	}
	sb.WriteString("·······  ───────\n")
	// Lower trigram lines (top down: 2, 1, 0)
	for i := 2; i >= 0; i-- {
		if h.Lower.Lines[i] == Yang {
			sb.WriteString("───────  [LOWER: ")
			sb.WriteString(h.Lower.Name)
			sb.WriteString("]\n")
		} else {
			sb.WriteString("─── ───  [LOWER: ")
			sb.WriteString(h.Lower.Name)
			sb.WriteString("]\n")
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}

var canonicalHexagramCatalog = map[int]Hexagram{
	HexagramKey(1, 1): { // Qian / Qian
		Number:         1,
		Name:           "Qian",
		EnglishTitle:   "The Creative Sovereign",
		Chinese:        "乾",
		CyberScenario:  "Full cryptographic sovereignty across national grid C2. All cryptographic synchrophasors verified; baseload stable.",
		KellyDirective: "Max optimal fractional Kelly (f* = 0.85); offensive infrastructure hardening authorized.",
	},
	HexagramKey(2, 2): { // Kun / Kun
		Number:         2,
		Name:           "Kun",
		EnglishTitle:   "The Receptive Ground",
		Chinese:        "坤",
		CyberScenario:  "Passive baseload grounding. Grid operating under heavy thermal inertia. No kinetic perturbation detected.",
		KellyDirective: "Conservative allocation (f* = 0.15); prioritize physical substation asset maintenance over dynamic trading.",
	},
	HexagramKey(4, 5): { // Xun / Kan (Wind over Water) -> Hexagram 59
		Number:         59,
		Name:           "Huan",
		EnglishTitle:   "Dispersion / Latent Infiltration",
		Chinese:        "渙",
		CyberScenario:  "High Weibull wind intermittency coupled with stealth lateral intrusion in offshore collector substations.",
		KellyDirective: "Half-Kelly sizing (f*/2); defensive reserve spin mandatory to absorb stochastic power drops during threat purge.",
	},
	HexagramKey(3, 3): { // Zhen / Zhen
		Number:         51,
		Name:           "Zhen",
		EnglishTitle:   "The Arousing Shock",
		Chinese:        "震",
		CyberScenario:  "Sudden kinetic cascade: simultaneous ramp rate collapse (-15 MW/min) and SCADA command flooding.",
		KellyDirective: "Zero unhedged bet (f* <= 0); immediate tripwire activation into autonomous islanding mode.",
	},
	HexagramKey(4, 4): { // Xun / Xun
		Number:         57,
		Name:           "Xun",
		EnglishTitle:   "The Gentle Penetration",
		Chinese:        "巽",
		CyberScenario:  "Continuous stochastic wind velocity fluctuations matching stealth APT beacon intervals.",
		KellyDirective: "Dynamic adaptive Kelly (f* = 0.35); continuous micro-hedging against wind forecast uncertainty.",
	},
	HexagramKey(5, 5): { // Kan / Kan
		Number:         29,
		Name:           "Kan",
		EnglishTitle:   "The Abysmal Danger",
		Chinese:        "坎",
		CyberScenario:  "Subsea cable zero-day exploitation; sensor blackout with unknown-unknown epistemic status.",
		KellyDirective: "Complete stasis; zero resource allocation to speculative interventions until telemetry root of trust is restored.",
	},
	HexagramKey(6, 6): { // Li / Li
		Number:         30,
		Name:           "Li",
		EnglishTitle:   "The Clinging Fire",
		Chinese:        "離",
		CyberScenario:  "Active telemetry surveillance honeytoken tripped; adversary location pinpointed in real-time.",
		KellyDirective: "Aggressive countermeasure sizing (f* = 0.70); direct forensic interception and firewall blackholing.",
	},
	HexagramKey(7, 7): { // Gen / Gen
		Number:         52,
		Name:           "Gen",
		EnglishTitle:   "Keeping Still / Mountain",
		Chinese:        "艮",
		CyberScenario:  "Total air-gap perimeter engaged. Unidirectional data diodes preventing ingress. Telemetry isolated.",
		KellyDirective: "Zero external exposure; local deterministic execution only.",
	},
	HexagramKey(8, 8): { // Dui / Dui
		Number:         58,
		Name:           "Dui",
		EnglishTitle:   "The Joyous / Lake Reservoir",
		Chinese:        "兌",
		CyberScenario:  "High excess wind generation triggering curtailment; battery energy storage operating at 98% capacity.",
		KellyDirective: "Controlled reserve bleed; allocate capital to dynamic frequency regulation and green hydrogen electrolysis.",
	},
	HexagramKey(4, 2): { // Xun / Kun (Wind over Earth) -> Hexagram 20
		Number:         20,
		Name:           "Guan",
		EnglishTitle:   "Contemplation / Surveillance",
		Chinese:        "觀",
		CyberScenario:  "Long-baseline Weibull statistical surveillance across regional wind farms to detect firmware deviation patterns.",
		KellyDirective: "Allocate compute to high-depth telemetry analytics; Kelly fraction f* = 0.40.",
	},
	HexagramKey(2, 3): { // Kun / Zhen (Earth over Thunder) -> Hexagram 24
		Number:         24,
		Name:           "Fu",
		EnglishTitle:   "Return / Black Start",
		Chinese:        "復",
		CyberScenario:  "Black start recovery sequence following kinetic grid disruption. Initial busbar energization underway.",
		KellyDirective: "Strict stepwise sizing; hedge each incremental feeder energization against second-wave malware triggers.",
	},
	HexagramKey(2, 6): { // Kun / Li (Earth over Fire) -> Hexagram 36
		Number:         36,
		Name:           "Ming Yi",
		EnglishTitle:   "Darkening of the Light",
		Chinese:        "明夷",
		CyberScenario:  "Covert grid subversion: malicious curtailment commands disguised as legitimate environmental feathering.",
		KellyDirective: "High suspicion; discount reported generation telemetry by 35% and verify physical busbar voltages.",
	},
}
