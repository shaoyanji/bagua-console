package bagua

import (
	"testing"
)

func TestAllTrigrams(t *testing.T) {
	trigrams := AllTrigrams()
	if len(trigrams) != 8 {
		t.Fatalf("expected 8 trigrams, got %d", len(trigrams))
	}
}

func TestLookupTrigram(t *testing.T) {
	testCases := []struct {
		query    string
		expected int
	}{
		{"Qian", 1},
		{"qian", 1},
		{"乾", 1},
		{"☰", 1},
		{"heaven", 1},
		{"Xun", 4},
		{"wind", 4},
		{"☴", 4},
		{"Kan", 5},
		{"water", 5},
	}

	for _, tc := range testCases {
		res, err := LookupTrigram(tc.query)
		if err != nil {
			t.Errorf("lookup failed for %s: %v", tc.query, err)
			continue
		}
		if res.ID != tc.expected {
			t.Errorf("expected ID %d for %s, got %d", tc.expected, tc.query, res.ID)
		}
	}
}

func TestSynthesizeHexagram(t *testing.T) {
	// Xun over Kan -> Hexagram 59 (Huan / Dispersion)
	hex := SynthesizeHexagram(Xun, Kan)
	if hex.Number != 59 {
		t.Errorf("expected Hexagram 59 for Xun over Kan, got %d", hex.Number)
	}
	if hex.Name != "Huan" {
		t.Errorf("expected name Huan, got %s", hex.Name)
	}

	// Dynamic synthesis for unlisted pair
	hexDyn := SynthesizeHexagram(Zhen, Qian)
	if hexDyn.Upper.Name != "Zhen" || hexDyn.Lower.Name != "Qian" {
		t.Errorf("failed dynamic hexagram synthesis: upper=%s, lower=%s", hexDyn.Upper.Name, hexDyn.Lower.Name)
	}

	ascii := hex.RenderASCII()
	if len(ascii) == 0 {
		t.Errorf("expected non-empty ASCII representation")
	}
}
