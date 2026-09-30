package bagua

import (
	"fmt"
	"strings"
)

// CognitiveAct represents a single protocol-governed step according to trigram_mode_protocol v1.9i.
type CognitiveAct struct {
	Glyph    string `json:"glyph"`    // e.g. "☲", "☵", "☰"
	Role     string `json:"role"`     // e.g. "Fire", "Water", "Heaven"
	Op       string `json:"op"`       // e.g. "evidence_based_reasoning", "explicit_uncertainty"
	Subtitle string `json:"subtitle"` // Generative cognitive act subtitle (e.g. "Sensor Telemetry Audit")
	Content  string `json:"content"`  // Explanatory reasoning or operational action
}

// Render returns the formatted line matching BAGUA.yaml strict_false rule:
// "{glyph} [{cognitive_act_subtitle}] — {content}"
func (a CognitiveAct) Render() string {
	return fmt.Sprintf("%s [%s] — %s", a.Glyph, a.Subtitle, a.Content)
}

// Standard Rhythms from BAGUA.yaml v1.9i.
var (
	RhythmVerify       = []string{"☲", "☱", "☲"}
	RhythmResolve      = []string{"☵", "☱", "☲"}
	RhythmAct          = []string{"☲", "☰", "☳"}
	RhythmTerminalVoid = []string{"☵", "☴", "☶"}
	RhythmGroundFlow   = []string{"☱", "☲"}
	RhythmCorrection   = []string{"☶", "☵", "☳"}
)

// ProtocolRegistry defines operator constraints from BAGUA.yaml dictionary.
type ProtocolOperator struct {
	Role       string `json:"role"`
	Op         string `json:"op"`
	Constraint string `json:"constraint"`
	Binary     string `json:"binary"`
}

// TrigramProtocolDictionary contains exact metadata from BAGUA.yaml dictionary.
var TrigramProtocolDictionary = map[string]ProtocolOperator{
	"☰": {Role: "Heaven", Op: "final_assertion", Constraint: "illegal if ☵ active", Binary: "111"},
	"☷": {Role: "Earth", Op: "transmission_end", Constraint: "out_of_band only", Binary: "000"},
	"☲": {Role: "Fire", Op: "evidence_based_reasoning", Constraint: "requires provenance", Binary: "101"},
	"☵": {Role: "Water", Op: "explicit_uncertainty", Constraint: "persists until resolved by ☲ OR ☶", Binary: "010"},
	"☶": {Role: "Mountain", Op: "halt_and_reanchor", Constraint: "terminal state for ☵ if void", Binary: "001"},
	"☳": {Role: "Thunder", Op: "action_and_commit", Constraint: "requires prior ☲ + cleared ☵", Binary: "100"},
	"☴": {Role: "Wind", Op: "persistent_tension", Constraint: "stateful audit of blockage", Binary: "011"},
	"☱": {Role: "Lake", Op: "external_validation", Constraint: "must map to tool or source", Binary: "110"},
}

// ValidationResult reports governance compliance against BAGUA.yaml rules.
type ValidationResult struct {
	Valid              bool     `json:"valid"`
	ActiveUncertainty  bool     `json:"active_uncertainty"`
	ClearedUncertainty bool     `json:"cleared_uncertainty"`
	Violations         []string `json:"violations"`
	MatchedRhythm      string   `json:"matched_rhythm"`
}

// ValidateAuditStream checks an ordered slice of CognitiveActs against the governance rules.
func ValidateAuditStream(acts []CognitiveAct) ValidationResult {
	res := ValidationResult{
		Valid:      true,
		Violations: make([]string, 0),
	}

	uncertaintyActive := false
	hasPriorEvidence := false

	glyphs := make([]string, len(acts))
	for i, act := range acts {
		glyphs[i] = act.Glyph

		// Rule 1: Subtitle must reflect generative cognitive labor (not static role name)
		if strings.EqualFold(strings.TrimSpace(act.Subtitle), act.Role) {
			res.Violations = append(res.Violations,
				fmt.Sprintf("Step %d: Static dictionary role '%s' used as subtitle; generative label required.", i+1, act.Subtitle))
			res.Valid = false
		}

		switch act.Glyph {
		case "☵": // Water: explicit uncertainty begins
			uncertaintyActive = true
		case "☲": // Fire: evidence-based reasoning
			if uncertaintyActive {
				// Resolution gate: in a resolve rhythm, ☲ synthesizes transition from ☵ via ☱
				if i >= 2 && acts[i-1].Glyph == "☱" && acts[i-2].Glyph == "☵" {
					uncertaintyActive = false // Cleared via Resolution Gate!
					res.ClearedUncertainty = true
				}
			}
			hasPriorEvidence = true
		case "☶": // Mountain: halt and reanchor clears void
			if uncertaintyActive {
				uncertaintyActive = false
			}
		case "☰": // Heaven: final assertion -> illegal if ☵ active
			if uncertaintyActive {
				res.Violations = append(res.Violations,
					fmt.Sprintf("Step %d [☰]: Final assertion attempted while explicit uncertainty (☵) is active (illegal under governance).", i+1))
				res.Valid = false
			}
		case "☳": // Thunder: action and commit -> requires prior ☲ + cleared ☵
			if uncertaintyActive {
				res.Violations = append(res.Violations,
					fmt.Sprintf("Step %d [☳]: Action and commit attempted while uncertainty (☵) remains unmitigated.", i+1))
				res.Valid = false
			}
			if !hasPriorEvidence {
				res.Violations = append(res.Violations,
					fmt.Sprintf("Step %d [☳]: Action and commit requires prior evidence-based reasoning (☲).", i+1))
				res.Valid = false
			}
		}
	}

	res.ActiveUncertainty = uncertaintyActive

	// Match against standard rhythms
	seqStr := strings.Join(glyphs, "-")
	switch seqStr {
	case strings.Join(RhythmVerify, "-"):
		res.MatchedRhythm = "verify [☲ → ☱ → ☲]"
	case strings.Join(RhythmResolve, "-"):
		res.MatchedRhythm = "resolve [☵ → ☱ → ☲]"
	case strings.Join(RhythmAct, "-"):
		res.MatchedRhythm = "act [☲ → ☰ → ☳]"
	case strings.Join(RhythmTerminalVoid, "-"):
		res.MatchedRhythm = "terminal_void [☵ → ☴ → ☶]"
	case strings.Join(RhythmGroundFlow, "-"):
		res.MatchedRhythm = "ground_flow [☱ → ☲]"
	case strings.Join(RhythmCorrection, "-"):
		res.MatchedRhythm = "correction [☶ → ☵ → ☳]"
	default:
		res.MatchedRhythm = "custom_rhythm"
	}

	return res
}
