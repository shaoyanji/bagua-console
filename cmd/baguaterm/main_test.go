package main

import (
	"testing"

	"github.com/shaoyanji/bagua-console/pkg/dossier"
	"github.com/shaoyanji/bagua-console/pkg/server"
)

func TestCLIScanAndTUI(t *testing.T) {
	store := dossier.NewStore()
	err := store.LoadDirectory("../../dossiers")
	if err != nil {
		t.Fatalf("failed to load dossiers: %v", err)
	}

	dossiers := store.List()
	if len(dossiers) == 0 {
		t.Fatalf("expected dossiers to be loaded")
	}

	// Verify scan summary generation
	scanOut := server.RenderScanSummary(dossiers)
	if len(scanOut) == 0 {
		t.Errorf("expected non-empty scan summary")
	}

	// Verify detail rendering
	detailOut := server.RenderDossierDetail(dossiers[0])
	if len(detailOut) == 0 {
		t.Errorf("expected non-empty dossier detail")
	}
}
