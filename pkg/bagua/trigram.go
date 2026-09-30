package bagua

import (
	"fmt"
	"strings"
)

// Line represents a single Yao (爻): 0 for Yin (broken line), 1 for Yang (solid line).
type Line int

const (
	Yin  Line = 0 // ☷ Broken: receptive, negative, passive, grounded
	Yang Line = 1 // ☰ Solid: active, positive, assertive, sovereign
)

// Trigram represents one of the 8 fundamental Bagua trigrams (八卦).
type Trigram struct {
	ID                 int      `json:"id"`                  // 0 to 7
	Name               string   `json:"name"`                // English Pinyin (e.g., Qian, Xun)
	Chinese            string   `json:"chinese"`             // Chinese character (e.g., 乾, 巽)
	Symbol             string   `json:"symbol"`              // Unicode glyph (e.g., ☰, ☴)
	Element            string   `json:"element"`             // Nature archetype (e.g., Heaven, Wind)
	Lines              [3]Line  `json:"lines"`               // Bottom to top [bottom, middle, top]
	Bitmask            uint8    `json:"bitmask"`             // Binary representation (0b000 to 0b111)
	CyberVector        string   `json:"cyber_vector"`        // Domain in cyber-physical security
	GridRole           string   `json:"grid_role"`           // Role in wind microgrid telemetry
	EpistemicDirection string   `json:"epistemic_direction"` // Epistemic & Kelly operational guideline
	DefaultRiskWeight  float64  `json:"default_risk_weight"` // Baseline risk multiplier (0.1 to 1.0)
}

// Canonical Eight Trigrams (Later Heaven Sequence / King Wen alignment).
var (
	Qian = Trigram{
		ID:                 1,
		Name:               "Qian",
		Chinese:            "乾",
		Symbol:             "☰",
		Element:            "Heaven",
		Lines:              [3]Line{Yang, Yang, Yang},
		Bitmask:            0b111,
		CyberVector:        "Root-of-Trust C2 & Cryptographic Sovereignty",
		GridRole:           "Central Dispatch Authority & Synchronous Interconnect",
		EpistemicDirection: "Full conviction sizing (f*_max); proactive systemic leadership",
		DefaultRiskWeight:  0.20,
	}

	Kun = Trigram{
		ID:                 2,
		Name:               "Kun",
		Chinese:            "坤",
		Symbol:             "☷",
		Element:            "Earth",
		Lines:              [3]Line{Yin, Yin, Yin},
		Bitmask:            0b000,
		CyberVector:        "Physical Hardware Busbars & Immutable Substation Substratum",
		GridRole:           "Baseload Inertia, Grounding Topology & Transformer Banks",
		EpistemicDirection: "Capital preservation floor; maximum absorption of shocks",
		DefaultRiskWeight:  0.15,
	}

	Zhen = Trigram{
		ID:                 3,
		Name:               "Zhen",
		Chinese:            "震",
		Symbol:             "☳",
		Element:            "Thunder",
		Lines:              [3]Line{Yang, Yin, Yin},
		Bitmask:            0b001,
		CyberVector:        "Zero-Day Kinetic Shock & Fast Frequency Attack Injections",
		GridRole:           "Ramp-Rate Surge (ΔP/Δt Spike) & Critical Fault Surges",
		EpistemicDirection: "Asymmetric shock containment; trigger rapid reserve mobilization",
		DefaultRiskWeight:  0.85,
	}

	Xun = Trigram{
		ID:                 4,
		Name:               "Xun",
		Chinese:            "巽",
		Symbol:             "☴",
		Element:            "Wind",
		Lines:              [3]Line{Yin, Yang, Yang},
		Bitmask:            0b110,
		CyberVector:        "Stealth Lateral Movement & Protocol Drift Infiltration",
		GridRole:           "Stochastic Wind Intermittency & Weibull Velocity Deviations",
		EpistemicDirection: "Fractional Kelly (f*/2); continuous dynamic rebalancing",
		DefaultRiskWeight:  0.65,
	}

	Kan = Trigram{
		ID:                 5,
		Name:               "Kan",
		Chinese:            "坎",
		Symbol:             "☵",
		Element:            "Water",
		Lines:              [3]Line{Yin, Yang, Yin},
		Bitmask:            0b010,
		CyberVector:        "The Abyss: Deep Unknown-Unknown Exploits & Supply Chain Malware",
		GridRole:           "Subsea Interconnector Cable Failures & Severe Blackout Cascades",
		EpistemicDirection: "Defensive preservation (f* <= 0 floor); zero unhedged exposure",
		DefaultRiskWeight:  0.90,
	}

	Li = Trigram{
		ID:                 6,
		Name:               "Li",
		Chinese:            "離",
		Symbol:             "☲",
		Element:            "Fire",
		Lines:              [3]Line{Yang, Yin, Yang},
		Bitmask:            0b101,
		CyberVector:        "Radiant Telemetry, Honeytokens & Real-Time Incident Flare-Up",
		GridRole:           "High Thermal Peaker Generation & Visible Inverter Overheating",
		EpistemicDirection: "High-conviction rapid counter-action; illuminate stealth vectors",
		DefaultRiskWeight:  0.55,
	}

	Gen = Trigram{
		ID:                 7,
		Name:               "Gen",
		Chinese:            "艮",
		Symbol:             "☶",
		Element:            "Mountain",
		Lines:              [3]Line{Yin, Yin, Yang},
		Bitmask:            0b100,
		CyberVector:        "Air-Gapped Firewalls, Unidirectional Diodes & Isolation Bounds",
		GridRole:           "Perimeter Substation Lockout & Islanding Mode Activation",
		EpistemicDirection: "Epistemic gating stasis; reject ambiguous external inputs",
		DefaultRiskWeight:  0.30,
	}

	Dui = Trigram{
		ID:                 8,
		Name:               "Dui",
		Chinese:            "兌",
		Symbol:             "☱",
		Element:            "Lake",
		Lines:              [3]Line{Yang, Yang, Yin},
		Bitmask:            0b011,
		CyberVector:        "Data Exfiltration Spillway & Covert Buffer Overflows",
		GridRole:           "Wind Curtailment Spillover & Battery Energy Storage Exhaustion",
		EpistemicDirection: "Controlled bleed management; reservoir capacity monitoring",
		DefaultRiskWeight:  0.45,
	}
)

var canonicalTrigrams = []Trigram{Qian, Kun, Zhen, Xun, Kan, Li, Gen, Dui}

// AllTrigrams returns the 8 canonical trigrams.
func AllTrigrams() []Trigram {
	out := make([]Trigram, len(canonicalTrigrams))
	copy(out, canonicalTrigrams)
	return out
}

// LookupTrigram finds a trigram by case-insensitive name or Chinese character.
func LookupTrigram(query string) (Trigram, error) {
	q := strings.TrimSpace(strings.ToLower(query))
	for _, t := range canonicalTrigrams {
		if strings.ToLower(t.Name) == q || t.Chinese == query || t.Symbol == query {
			return t, nil
		}
	}
	// Fallback alias mappings
	switch q {
	case "heaven", "sky":
		return Qian, nil
	case "earth", "ground":
		return Kun, nil
	case "thunder", "shock":
		return Zhen, nil
	case "wind", "air":
		return Xun, nil
	case "water", "abyss":
		return Kan, nil
	case "fire", "flame":
		return Li, nil
	case "mountain", "rock":
		return Gen, nil
	case "lake", "marsh":
		return Dui, nil
	}
	return Trigram{}, fmt.Errorf("unknown trigram identifier: %s", query)
}

// RenderASCII returns an ASCII representation of the 3 lines.
func (t Trigram) RenderASCII() string {
	var sb strings.Builder
	for i := 2; i >= 0; i-- { // Top down
		if t.Lines[i] == Yang {
			sb.WriteString("───────\n")
		} else {
			sb.WriteString("─── ───\n")
		}
	}
	return strings.TrimRight(sb.String(), "\n")
}
