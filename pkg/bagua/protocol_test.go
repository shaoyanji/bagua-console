package bagua

import (
	"strings"
	"testing"
)

func TestCognitiveActRender(t *testing.T) {
	act := CognitiveAct{
		Glyph:    "☲",
		Role:     "Fire",
		Op:       "evidence_based_reasoning",
		Subtitle: "SCADA Telemetry Discrepancy",
		Content:  "Sensor registers indicate 4.8 MW negative deviation.",
	}

	rendered := act.Render()
	expected := "☲ [SCADA Telemetry Discrepancy] — Sensor registers indicate 4.8 MW negative deviation."
	if rendered != expected {
		t.Errorf("expected '%s', got '%s'", expected, rendered)
	}
}

func TestResolveRhythmGate(t *testing.T) {
	// Standard resolve rhythm: ☵ (Water) -> ☱ (Lake) -> ☲ (Fire)
	acts := []CognitiveAct{
		{Glyph: "☵", Role: "Water", Subtitle: "Uncertain Phase Angle Decay", Content: "PMU readings diverging without apparent grid fault."},
		{Glyph: "☱", Role: "Lake", Subtitle: "IEEE 1588 Source Telemetry Probe", Content: "Querying secondary terrestrial master clock."},
		{Glyph: "☲", Role: "Fire", Subtitle: "GPS Spoofing Provenance Synthesis", Content: "Spoofing confirmed: +2.1ms offset injected on primary GPS."},
	}

	res := ValidateAuditStream(acts)
	if !res.Valid {
		t.Errorf("expected resolve rhythm to be valid, got violations: %v", res.Violations)
	}
	if res.ActiveUncertainty {
		t.Errorf("expected uncertainty to be cleared via resolution gate, but remained active")
	}
	if !res.ClearedUncertainty {
		t.Errorf("expected ClearedUncertainty to be true")
	}
}

func TestIllegalAssertionWhenWaterActive(t *testing.T) {
	// Illegal attempt: ☵ (Water active) followed immediately by ☰ (Heaven final assertion)
	acts := []CognitiveAct{
		{Glyph: "☵", Role: "Water", Subtitle: "Unknown Subsea Cable Fault", Content: "Zero visibility into converter station."},
		{Glyph: "☰", Role: "Heaven", Subtitle: "Premature Sovereign Assertion", Content: "Asserting grid stability despite complete blackout."},
	}

	res := ValidateAuditStream(acts)
	if res.Valid {
		t.Errorf("expected validation to fail when ☰ is attempted while ☵ is active")
	}
	if len(res.Violations) == 0 {
		t.Fatalf("expected at least one violation")
	}
	if !strings.Contains(res.Violations[0], "illegal under governance") {
		t.Errorf("expected violation message about governance, got: %s", res.Violations[0])
	}
}
