package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/shaoyanji/bagua-console/pkg/dossier"
	"github.com/shaoyanji/bagua-console/pkg/server"
	"github.com/shaoyanji/bagua-console/web"
)

const version = "1.0.0-DS&T"

func main() {
	if len(os.Args) < 2 {
		printHelp()
		os.Exit(0)
	}

	subcmd := os.Args[1]
	switch subcmd {
	case "serve":
		runServe(os.Args[2:])
	case "scan":
		runScan(os.Args[2:])
	case "tui":
		runTUI(os.Args[2:])
	case "ingest":
		runIngest(os.Args[2:])
	case "version":
		fmt.Printf("BAGUA-BLACK Neo-CIA Terminal v%s (Go 1.19 Kernel)\n", version)
	case "help", "-h", "--help":
		printHelp()
	default:
		fmt.Printf("Unknown subcommand '%s'. Run 'baguaterm help' for usage.\n", subcmd)
		os.Exit(1)
	}
}

func printHelp() {
	fmt.Print(`
BAGUA-BLACK (PROJECT XUN) // NEO-CIA CYBER-PHYSICAL TERMINAL
Classified Wind Intermittency & ICS Security Console

USAGE:
  baguaterm <command> [options]

COMMANDS:
  serve      Launch the Neo-CIA Cyberpunk Web Console HTTP server
  scan       Render a high-contrast ANSI classified telemetry report
  tui        Interactive classified dossier inspector in terminal
  ingest     Ingest a Markdown dossier file into the local registry
  version    Show version and build specifications
  help       Display this manual

FLAGS:
  --port <int>       HTTP port for web server (default: 8080)
  --dir <path>       Dossiers directory (default: "dossiers")
  --assets <path>    Reconnaissance assets directory (default: "dossiers/assets")
`)
}

func runServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	port := fs.Int("port", 8080, "HTTP port")
	dossierDir := fs.String("dir", "dossiers", "Directory containing dossiers")
	assetsDir := fs.String("assets", filepath.Join("dossiers", "assets"), "Assets directory")
	fs.Parse(args)

	store := dossier.NewStore()
	if err := store.LoadDirectory(*dossierDir); err != nil {
		fmt.Printf("[INFO] Initializing new dossier directory at %s\n", *dossierDir)
		_ = os.MkdirAll(*dossierDir, 0755)
		_ = os.MkdirAll(*assetsDir, 0755)
	}

	cfg := server.ServerConfig{
		Port:       *port,
		DossierDir: *dossierDir,
		AssetsDir:  *assetsDir,
		StaticFS:   web.FS,
	}

	srv := server.NewServer(cfg, store)
	fmt.Printf("[NEO-CIA] Loaded %d classified dossiers from %s\n", len(store.List()), *dossierDir)
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func runScan(args []string) {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	dossierDir := fs.String("dir", "dossiers", "Directory containing dossiers")
	fs.Parse(args)

	store := dossier.NewStore()
	_ = store.LoadDirectory(*dossierDir)

	dossiers := store.List()
	output := server.RenderScanSummary(dossiers)
	fmt.Print(output)
}

func runTUI(args []string) {
	fs := flag.NewFlagSet("tui", flag.ExitOnError)
	dossierDir := fs.String("dir", "dossiers", "Directory containing dossiers")
	id := fs.String("id", "", "Specific dossier ID to inspect")
	fs.Parse(args)

	store := dossier.NewStore()
	_ = store.LoadDirectory(*dossierDir)

	if *id != "" {
		d, found := store.Get(*id)
		if !found {
			fmt.Printf("Dossier '%s' not found.\n", *id)
			os.Exit(1)
		}
		fmt.Print(server.RenderDossierDetail(d))
		return
	}

	dossiers := store.List()
	if len(dossiers) == 0 {
		fmt.Println("No classified dossiers found in", *dossierDir)
		return
	}

	fmt.Print(server.RenderScanSummary(dossiers))
	fmt.Printf("\nInspecting primary active threat vector:\n\n")
	fmt.Print(server.RenderDossierDetail(dossiers[0]))
}

func runIngest(args []string) {
	fs := flag.NewFlagSet("ingest", flag.ExitOnError)
	dossierDir := fs.String("dir", "dossiers", "Target dossiers directory")
	fs.Parse(args)

	files := fs.Args()
	if len(files) == 0 {
		fmt.Println("Error: specify at least one Markdown dossier file to ingest.")
		os.Exit(1)
	}

	_ = os.MkdirAll(*dossierDir, 0755)

	for _, file := range files {
		d, err := dossier.ParseDossierFile(file)
		if err != nil {
			fmt.Printf("[FAIL] Ingestion error on %s: %v\n", file, err)
			continue
		}

		dest := filepath.Join(*dossierDir, filepath.Base(file))
		data, _ := os.ReadFile(file)
		_ = os.WriteFile(dest, data, 0644)

		fmt.Printf("[INGESTED] ID: %s | Hexagram: #%d %s | SHA256: %s...\n",
			d.ID, d.Hexagram.Number, d.Hexagram.Name, d.SHA256[:16])
	}
}
