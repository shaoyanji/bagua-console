package dossier

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/shaoyanji/bagua-console/pkg/cyber"
)

// Store provides an in-memory thread-safe repository for classified dossiers.
type Store struct {
	mu       sync.RWMutex
	dossiers map[string]Dossier
	order    []string
}

// NewStore initializes a new classified intelligence store.
func NewStore() *Store {
	return &Store{
		dossiers: make(map[string]Dossier),
		order:    make([]string, 0),
	}
}

// Add inserts or updates a dossier in the store.
func (s *Store) Add(d Dossier) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.dossiers[d.ID]; !exists {
		s.order = append(s.order, d.ID)
	}
	s.dossiers[d.ID] = d
}

// Get retrieves a dossier by its unique ID.
func (s *Store) Get(id string) (Dossier, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	d, found := s.dossiers[id]
	return d, found
}

// List returns all dossiers ordered chronologically / insertion order.
func (s *Store) List() []Dossier {
	s.mu.RLock()
	defer s.mu.RUnlock()

	res := make([]Dossier, 0, len(s.order))
	for _, id := range s.order {
		if d, ok := s.dossiers[id]; ok {
			res = append(res, d)
		}
	}
	return res
}

// Search performs full-text matching against title, facility, threat vector, and body text.
func (s *Store) Search(query string) []Dossier {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return s.List()
	}

	var matched []Dossier
	for _, id := range s.order {
		d := s.dossiers[id]
		if strings.Contains(strings.ToLower(d.ID), q) ||
			strings.Contains(strings.ToLower(d.Title), q) ||
			strings.Contains(strings.ToLower(d.Facility), q) ||
			strings.Contains(strings.ToLower(d.CyberTelemetry.ThreatVector), q) ||
			strings.Contains(strings.ToLower(d.Hexagram.Name), q) ||
			strings.Contains(strings.ToLower(d.TrigramLocal), q) ||
			strings.Contains(strings.ToLower(d.MarkdownBody), q) {
			matched = append(matched, d)
		}
	}
	return matched
}

// FilterByTrigram retrieves dossiers matching a local or macro trigram.
func (s *Store) FilterByTrigram(trigramName string) []Dossier {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.TrimSpace(strings.ToLower(trigramName))
	var matched []Dossier
	for _, id := range s.order {
		d := s.dossiers[id]
		if strings.EqualFold(d.TrigramLocal, q) || strings.EqualFold(d.TrigramMacro, q) {
			matched = append(matched, d)
		}
	}
	return matched
}

// FilterByClassification filters dossiers by clearance classification.
func (s *Store) FilterByClassification(classification cyber.Classification) []Dossier {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var matched []Dossier
	for _, id := range s.order {
		d := s.dossiers[id]
		if d.Classification == classification {
			matched = append(matched, d)
		}
	}
	return matched
}

// LoadDirectory scans a directory and ingests all .md files.
func (s *Store) LoadDirectory(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return fmt.Errorf("directory %s does not exist", dir)
	}

	entries, err := ioutil.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("failed to read directory %s: %w", dir, err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			continue
		}
		filePath := filepath.Join(dir, entry.Name())
		dossier, err := ParseDossierFile(filePath)
		if err != nil {
			fmt.Printf("[WARN] Failed to parse dossier %s: %v\n", filePath, err)
			continue
		}
		s.Add(dossier)
	}
	return nil
}
