package server

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/shaoyanji/bagua-console/pkg/bagua"
	"github.com/shaoyanji/bagua-console/pkg/cyber"
	"github.com/shaoyanji/bagua-console/pkg/dossier"
)

// ServerConfig configures the Neo-CIA terminal web server.
type ServerConfig struct {
	Port       int
	DossierDir string
	AssetsDir  string
	StaticFS   http.FileSystem
}

// Server handles HTTP requests and API dispatch.
type Server struct {
	cfg   ServerConfig
	store *dossier.Store
	mux   *http.ServeMux
}

// NewServer initializes a new terminal server instance.
func NewServer(cfg ServerConfig, store *dossier.Store) *Server {
	s := &Server{
		cfg:   cfg,
		store: store,
		mux:   http.NewServeMux(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	// API Endpoints
	s.mux.HandleFunc("/api/dossiers", s.handleDossiers)
	s.mux.HandleFunc("/api/dossiers/", s.handleDossierDetail)
	s.mux.HandleFunc("/api/ingest", s.handleIngest)
	s.mux.HandleFunc("/api/stats", s.handleStats)
	s.mux.HandleFunc("/api/trigrams", s.handleTrigrams)

	// Recon Images & Assets
	if s.cfg.AssetsDir != "" {
		s.mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(s.cfg.AssetsDir))))
	}

	// Web UI Static Files
	if s.cfg.StaticFS != nil {
		s.mux.Handle("/static/", http.FileServer(s.cfg.StaticFS))
		s.mux.HandleFunc("/", s.handleIndexFromFS)
	} else {
		// Fallback to local ./web directory
		s.mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
		s.mux.HandleFunc("/", s.handleIndexFromDisk)
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Security & Cyberpunk console headers
	w.Header().Set("X-Neo-CIA-Clearance", "TOP SECRET // SCI-BAGUA")
	w.Header().Set("X-System-Engine", "Go-1.19-Boreas-Kernel")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleIndexFromDisk(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	content, err := ioutil.ReadFile("web/template.html")
	if err != nil {
		http.Error(w, "Failed to load terminal template: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(content)
}

func (s *Server) handleIndexFromFS(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	file, err := s.cfg.StaticFS.Open("web/template.html")
	if err != nil {
		s.handleIndexFromDisk(w, r)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	io.Copy(w, file)
}

// GET /api/dossiers?q=...&trigram=...&classification=...
func (s *Server) handleDossiers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	q := r.URL.Query().Get("q")
	trigram := r.URL.Query().Get("trigram")
	class := r.URL.Query().Get("classification")

	var list []dossier.Dossier
	if trigram != "" {
		list = s.store.FilterByTrigram(trigram)
	} else if class != "" {
		list = s.store.FilterByClassification(cyber.Classification(class))
	} else if q != "" {
		list = s.store.Search(q)
	} else {
		list = s.store.List()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

// GET /api/dossiers/{id}
func (s *Server) handleDossierDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/api/dossiers/")
	d, found := s.store.Get(id)
	if !found {
		http.Error(w, `{"error":"Dossier not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(d)
}

// POST /api/ingest
func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read body (either raw markdown or multipart)
	contentType := r.Header.Get("Content-Type")
	var rawData []byte
	var filename string

	if strings.HasPrefix(contentType, "multipart/form-data") {
		err := r.ParseMultipartForm(32 << 20) // 32MB max
		if err != nil {
			http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
			return
		}
		file, handler, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "Missing file part: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()
		filename = handler.Filename
		rawData, err = ioutil.ReadAll(file)
		if err != nil {
			http.Error(w, "Failed to read uploaded file: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Also handle any uploaded reconnaissance image parts
		if s.cfg.AssetsDir != "" {
			for _, files := range r.MultipartForm.File {
				for _, fHeader := range files {
					if strings.HasSuffix(strings.ToLower(fHeader.Filename), ".png") ||
						strings.HasSuffix(strings.ToLower(fHeader.Filename), ".jpg") ||
						strings.HasSuffix(strings.ToLower(fHeader.Filename), ".svg") {
						imgFile, err := fHeader.Open()
						if err == nil {
							dstPath := filepath.Join(s.cfg.AssetsDir, filepath.Base(fHeader.Filename))
							dst, err := os.Create(dstPath)
							if err == nil {
								io.Copy(dst, imgFile)
								dst.Close()
							}
							imgFile.Close()
						}
					}
				}
			}
		}
	} else {
		var err error
		rawData, err = ioutil.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Failed to read body: "+err.Error(), http.StatusBadRequest)
			return
		}
	}

	if len(rawData) == 0 {
		http.Error(w, "Empty file or payload", http.StatusBadRequest)
		return
	}

	d, err := dossier.ParseDossier(rawData)
	if err != nil {
		http.Error(w, "Dossier parsing error: "+err.Error(), http.StatusUnprocessableEntity)
		return
	}

	// Persist to store
	s.store.Add(d)

	// If a filename is known and dossier dir is configured, write copy to disk
	if s.cfg.DossierDir != "" && filename != "" {
		outPath := filepath.Join(s.cfg.DossierDir, filepath.Base(filename))
		_ = ioutil.WriteFile(outPath, rawData, 0644)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "INGESTED",
		"id":      d.ID,
		"sha256":  d.SHA256,
		"dossier": d,
	})
}

// GET /api/stats
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	dossiers := s.store.List()
	totalUSD := 0.0
	criticalCount := 0
	activeThreats := 0
	totalSpeed := 0.0
	trigramCounts := make(map[string]int)

	for _, d := range dossiers {
		totalUSD += d.KellyParams.BankrollAllocationUSD
		if d.WindReport.AlertLevel == "CRITICAL" || d.CyberTelemetry.SeverityCVSS >= 9.0 {
			criticalCount++
		}
		if d.CyberTelemetry.Status == cyber.StatusActiveAlert {
			activeThreats++
		}
		totalSpeed += d.WindTelemetry.MeanSpeed
		trigramCounts[d.Hexagram.Upper.Name]++
		trigramCounts[d.Hexagram.Lower.Name]++
	}

	avgSpeed := 0.0
	if len(dossiers) > 0 {
		avgSpeed = totalSpeed / float64(len(dossiers))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_dossiers":        len(dossiers),
		"active_threats":        activeThreats,
		"critical_alerts":       criticalCount,
		"total_allocation_usd":  totalUSD,
		"average_wind_speed":    avgSpeed,
		"trigram_distributions": trigramCounts,
		"system_epoch":          "2026-09-30T11:40:00Z",
		"classification_banner": "TOP SECRET // NOFORN // SCI-BAGUA",
	})
}

// GET /api/trigrams
func (s *Server) handleTrigrams(w http.ResponseWriter, r *http.Request) {
	trigrams := bagua.AllTrigrams()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(trigrams)
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	addr := fmt.Sprintf(":%d", s.cfg.Port)
	fmt.Printf("[NEO-CIA] Bagua Console listening on http://localhost%s\n", addr)
	return http.ListenAndServe(addr, s)
}
