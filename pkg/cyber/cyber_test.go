package cyber

import (
	"testing"
)

func TestHashAndVerify(t *testing.T) {
	data := []byte("TOP SECRET // SCI-BAGUA // GRID NODE 44")
	hash := ComputeHash(data)
	if len(hash) != 64 {
		t.Errorf("expected 64 character hex SHA-256 hash, got %d", len(hash))
	}

	if !VerifyHash(data, hash) {
		t.Errorf("hash verification failed for matching payload")
	}

	tampered := []byte("TOP SECRET // SCI-BAGUA // GRID NODE 45")
	if VerifyHash(tampered, hash) {
		t.Errorf("hash verification should have failed for tampered payload")
	}
}

func TestStandardCatalog(t *testing.T) {
	threats := StandardICSThreatCatalog()
	if len(threats) == 0 {
		t.Fatalf("expected non-empty ICS threat catalog")
	}
	for _, tr := range threats {
		if tr.SeverityCVSS <= 0 || tr.SeverityCVSS > 10.0 {
			t.Errorf("invalid CVSS score %.1f for threat %s", tr.SeverityCVSS, tr.ID)
		}
		if tr.MitreICSID == "" {
			t.Errorf("missing MITRE ICS ID for threat %s", tr.ID)
		}
	}
}
