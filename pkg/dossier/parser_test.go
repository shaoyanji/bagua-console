package dossier

import (
	"strings"
	"testing"

	"github.com/shaoyanji/bagua-console/pkg/cyber"
)

var sampleMarkdown = `---
id: "TEST-001-XUN"
title: "Offshore Sensor Inversion"
classification: "TOP SECRET // NOFORN // SCI-BAGUA"
date: "2026-09-30"
facility: "Nordsee Alpha"
trigram_macro: "Xun"
trigram_local: "Kan"
wind_telemetry:
  mean_speed: 12.5
  weibull_k: 2.1
  weibull_c: 13.0
  current_ramp_rate: -3.2
  current_power_mw: 6.4
cyber_telemetry:
  threat_vector: "Modbus Desync"
  epistemic_quadrant: "known-unknown"
  mitre_attck_id: "T0812"
  cve_ref: "CVE-2026-8819"
  severity_cvss: 8.9
  status: "ACTIVE_ALERT"
kelly_parameters:
  win_probability: 0.68
  payoff_ratio: 2.5
  bankroll_allocation_usd: 12000000
recon_images:
  - "assets/recon1.svg"
  - "assets/recon2.png"
---

# CLASSIFIED INCIDENT MEMORANDUM

Telemetry desynchronization observed on offshore feeder 4.
`

func TestParseDossier(t *testing.T) {
	d, err := ParseDossier([]byte(sampleMarkdown))
	if err != nil {
		t.Fatalf("unexpected error parsing dossier: %v", err)
	}

	if d.ID != "TEST-001-XUN" {
		t.Errorf("expected ID TEST-001-XUN, got %s", d.ID)
	}
	if d.Classification != cyber.ClassificationTopSecret {
		t.Errorf("expected top secret classification, got %s", d.Classification)
	}
	if d.Hexagram.Number != 59 { // Xun over Kan is Hexagram 59 Huan
		t.Errorf("expected Hexagram 59 (Huan), got %d (%s)", d.Hexagram.Number, d.Hexagram.Name)
	}
	if len(d.ReconImages) != 2 {
		t.Errorf("expected 2 recon images, got %d", len(d.ReconImages))
	}
	if d.KellyEvaluation.Pruned {
		t.Errorf("expected positive Kelly evaluation, but was pruned")
	}
	if d.WindReport.RampRateMWPerMin != -3.2 {
		t.Errorf("expected ramp rate -3.2, got %.2f", d.WindReport.RampRateMWPerMin)
	}
	if !strings.Contains(d.MarkdownBody, "CLASSIFIED INCIDENT MEMORANDUM") {
		t.Errorf("expected markdown body to contain heading")
	}
}

func TestStoreSearchAndFilter(t *testing.T) {
	s := NewStore()
	d, _ := ParseDossier([]byte(sampleMarkdown))
	s.Add(d)

	// List
	all := s.List()
	if len(all) != 1 {
		t.Fatalf("expected 1 dossier in store, got %d", len(all))
	}

	// Search
	results := s.Search("Nordsee")
	if len(results) != 1 {
		t.Errorf("expected 1 search result for 'Nordsee', got %d", len(results))
	}

	noResults := s.Search("NonExistentTerm123")
	if len(noResults) != 0 {
		t.Errorf("expected 0 search results, got %d", len(noResults))
	}

	// Filter by Trigram
	xunDossiers := s.FilterByTrigram("Xun")
	if len(xunDossiers) != 1 {
		t.Errorf("expected 1 dossier for Xun, got %d", len(xunDossiers))
	}
}
