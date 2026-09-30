package dossier

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/shaoyanji/bagua-console/pkg/bagua"
	"github.com/shaoyanji/bagua-console/pkg/cyber"
	"github.com/shaoyanji/bagua-console/pkg/kelly"
	"github.com/shaoyanji/bagua-console/pkg/wind"
)

// ParseDossierFile reads and parses a Markdown dossier file with YAML frontmatter.
func ParseDossierFile(filePath string) (Dossier, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return Dossier{}, fmt.Errorf("failed to read dossier file %s: %w", filePath, err)
	}
	d, err := ParseDossier(data)
	if err != nil {
		return Dossier{}, fmt.Errorf("error in file %s: %w", filePath, err)
	}
	d.SourcePath = filePath
	return d, nil
}

// ParseDossier parses raw bytes containing YAML frontmatter and Markdown body.
func ParseDossier(data []byte) (Dossier, error) {
	d := Dossier{
		Classification: cyber.ClassificationSecret,
		RawContent:     string(data),
		SHA256:         cyber.ComputeHash(data),
		WindTelemetry: WindTelemetryData{
			WeibullK: 2.0,
			WeibullC: 10.0,
		},
		CyberTelemetry: CyberTelemetryData{
			EpistemicQuadrant: kelly.QuadrantKnownUnknown,
			SeverityCVSS:      7.0,
			Status:            cyber.StatusActiveAlert,
		},
		KellyParams: KellyInputParams{
			WinProbability: 0.60,
			PayoffRatio:    2.0,
		},
	}

	reader := bufio.NewReader(bytes.NewReader(data))
	firstLine, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return d, err
	}

	trimmedFirst := strings.TrimSpace(firstLine)
	var bodyBuilder strings.Builder

	if trimmedFirst == "---" {
		// Frontmatter detected
		var currentSection string
		for {
			line, err := reader.ReadString('\n')
			trimmed := strings.TrimSpace(line)
			if trimmed == "---" {
				// End of frontmatter
				break
			}
			if err != nil {
				break
			}

			// Check for section headers (e.g. "wind_telemetry:")
			if strings.HasSuffix(trimmed, ":") && !strings.HasPrefix(trimmed, "-") {
				currentSection = strings.TrimSuffix(trimmed, ":")
				continue
			}

			// Check for list items (e.g. - "assets/recon.svg")
			if strings.HasPrefix(trimmed, "-") {
				item := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
				item = strings.Trim(item, `"'`)
				if currentSection == "recon_images" {
					d.ReconImages = append(d.ReconImages, item)
				}
				continue
			}

			// Key-value pairs
			parts := strings.SplitN(trimmed, ":", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				val := strings.TrimSpace(parts[1])
				// Strip comments and quotes
				if idx := strings.Index(val, "#"); idx != -1 {
					val = strings.TrimSpace(val[:idx])
				}
				val = strings.Trim(val, `"'`)

				switch currentSection {
				case "wind_telemetry":
					parseWindKey(&d.WindTelemetry, key, val)
				case "cyber_telemetry":
					parseCyberKey(&d.CyberTelemetry, key, val)
				case "kelly_parameters":
					parseKellyKey(&d.KellyParams, key, val)
				default:
					parseRootKey(&d, key, val)
				}
			}
		}
	} else {
		bodyBuilder.WriteString(firstLine)
	}

	// Read remainder as Markdown body
	for {
		line, err := reader.ReadString('\n')
		bodyBuilder.WriteString(line)
		if err != nil {
			break
		}
	}
	d.MarkdownBody = strings.TrimSpace(bodyBuilder.String())

	// Defaults if missing
	if d.ID == "" {
		d.ID = fmt.Sprintf("DOSSIER-%s", d.SHA256[:8])
	}
	if d.Title == "" {
		d.Title = "Untitled Classified Assessment"
	}

	// 1. Resolve Bagua Trigrams and Synthesize Hexagram
	localTrigram, errLocal := bagua.LookupTrigram(d.TrigramLocal)
	if errLocal != nil {
		localTrigram = bagua.Xun // Default to Wind (Xun)
	}
	macroTrigram, errMacro := bagua.LookupTrigram(d.TrigramMacro)
	if errMacro != nil {
		macroTrigram = bagua.Kan // Default to Water / Abyss (Kan)
	}
	d.Hexagram = bagua.SynthesizeHexagram(macroTrigram, localTrigram)

	// 2. Perform Wind Dynamics Analysis
	turbSpecs := wind.DefaultOffshoreTurbine()
	weibullDist := wind.WeibullDistribution{
		ShapeK: d.WindTelemetry.WeibullK,
		ScaleC: d.WindTelemetry.WeibullC,
	}
	windRep, errWind := wind.AnalyzeIntermittency(turbSpecs, weibullDist, d.WindTelemetry.MeanSpeed, 0, d.WindTelemetry.CurrentPowerMW, 10.0)
	if errWind == nil {
		if d.WindTelemetry.CurrentRampRate != 0 {
			windRep.RampRateMWPerMin = d.WindTelemetry.CurrentRampRate
		}
		d.WindReport = windRep
	}

	// 3. Compute Kelly Criterion Risk Sizing
	eval := kelly.Evaluate(d.KellyParams.WinProbability, d.KellyParams.PayoffRatio, d.CyberTelemetry.EpistemicQuadrant)
	d.KellyEvaluation = eval

	// 4. Extract Trigram Cognitive Acts (BAGUA.yaml protocol v1.9i)
	d.AuditStream = extractCognitiveActs(d.MarkdownBody)
	if len(d.AuditStream) == 0 {
		d.AuditStream = generateDefaultAuditStream(d)
	}
	d.Governance = bagua.ValidateAuditStream(d.AuditStream)
	if d.ProtocolRhythm == "" {
		d.ProtocolRhythm = d.Governance.MatchedRhythm
	}

	return d, nil
}

func extractCognitiveActs(markdown string) []bagua.CognitiveAct {
	var acts []bagua.CognitiveAct
	lines := strings.Split(markdown, "\n")
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if len(line) < 4 {
			continue
		}
		for glyph, opMeta := range bagua.TrigramProtocolDictionary {
			if strings.HasPrefix(line, glyph) {
				rem := strings.TrimSpace(strings.TrimPrefix(line, glyph))
				if strings.HasPrefix(rem, "[") {
					closeIdx := strings.Index(rem, "]")
					if closeIdx != -1 {
						sub := rem[1:closeIdx]
						contentPart := strings.TrimSpace(rem[closeIdx+1:])
						contentPart = strings.TrimPrefix(contentPart, "—")
						contentPart = strings.TrimPrefix(contentPart, "--")
						contentPart = strings.TrimPrefix(contentPart, "-")
						content := strings.TrimSpace(contentPart)

						acts = append(acts, bagua.CognitiveAct{
							Glyph:    glyph,
							Role:     opMeta.Role,
							Op:       opMeta.Op,
							Subtitle: sub,
							Content:  content,
						})
					}
				}
				break
			}
		}
	}
	return acts
}

func generateDefaultAuditStream(d Dossier) []bagua.CognitiveAct {
	// Synthesize valid canon rhythm based on threat posture
	switch d.CyberTelemetry.Status {
	case cyber.StatusActiveAlert:
		// Resolve rhythm: ☵ -> ☱ -> ☲
		return []bagua.CognitiveAct{
			{Glyph: "☵", Role: "Water", Op: "explicit_uncertainty", Subtitle: "Telemetry Dispersion Signal", Content: fmt.Sprintf("Uncertainty active: %s detected with CVSS %.1f.", d.CyberTelemetry.ThreatVector, d.CyberTelemetry.SeverityCVSS)},
			{Glyph: "☱", Role: "Lake", Op: "external_validation", Subtitle: "SCADA Busbar Probe", Content: fmt.Sprintf("Querying cross-intertie telemetry at %s.", d.Facility)},
			{Glyph: "☲", Role: "Fire", Op: "evidence_based_reasoning", Subtitle: "Dynamic Risk Proof Synthesis", Content: fmt.Sprintf("Resolution gate satisfied: Half-Kelly allocation %.1f%% recommended.", d.KellyEvaluation.HalfKelly*100)},
		}
	case cyber.StatusMitigated:
		// Act rhythm: ☲ -> ☰ -> ☳
		return []bagua.CognitiveAct{
			{Glyph: "☲", Role: "Fire", Op: "evidence_based_reasoning", Subtitle: "Cryptographic Provenance Verified", Content: fmt.Sprintf("Hardware attestation confirmed on all %s nodes.", d.Facility)},
			{Glyph: "☰", Role: "Heaven", Op: "final_assertion", Subtitle: "Sovereign Baseload Declaration", Content: "Zero active uncertainty; root of trust restored across all PMUs."},
			{Glyph: "☳", Role: "Thunder", Op: "action_and_commit", Subtitle: "Grid Stabilization Execution", Content: "Re-energizing busbars and committing full dispatch."},
		}
	default:
		// Verify rhythm: ☲ -> ☱ -> ☲
		return []bagua.CognitiveAct{
			{Glyph: "☲", Role: "Fire", Op: "evidence_based_reasoning", Subtitle: "Telemetry Baseline Scan", Content: fmt.Sprintf("Monitoring %s for intermittent Weibull drift.", d.Facility)},
			{Glyph: "☱", Role: "Lake", Op: "external_validation", Subtitle: "Cross-Reference MITRE ICS", Content: fmt.Sprintf("Mapping observed vectors against %s (%s).", d.CyberTelemetry.MitreICSID, d.CyberTelemetry.CVERef)},
			{Glyph: "☲", Role: "Fire", Op: "evidence_based_reasoning", Subtitle: "Epistemic Spread Verification", Content: fmt.Sprintf("Quadrant %s validated with spread σ=±%.2f.", d.CyberTelemetry.EpistemicQuadrant, d.KellyEvaluation.Spread)},
		}
	}
}


func parseRootKey(d *Dossier, key, val string) {
	switch strings.ToLower(key) {
	case "id":
		d.ID = val
	case "title":
		d.Title = val
	case "classification":
		d.Classification = cyber.Classification(val)
	case "date":
		d.Date = val
	case "facility", "location":
		d.Facility = val
	case "trigram_local", "local_trigram":
		d.TrigramLocal = val
	case "trigram_macro", "macro_trigram":
		d.TrigramMacro = val
	}
}

func parseWindKey(w *WindTelemetryData, key, val string) {
	f, _ := strconv.ParseFloat(val, 64)
	switch strings.ToLower(key) {
	case "mean_speed", "wind_speed":
		w.MeanSpeed = f
	case "weibull_k", "k":
		w.WeibullK = f
	case "weibull_c", "c":
		w.WeibullC = f
	case "current_ramp_rate", "ramp_rate":
		w.CurrentRampRate = f
	case "current_power_mw", "power_mw":
		w.CurrentPowerMW = f
	}
}

func parseCyberKey(c *CyberTelemetryData, key, val string) {
	switch strings.ToLower(key) {
	case "threat_vector":
		c.ThreatVector = val
	case "epistemic_quadrant":
		c.EpistemicQuadrant = kelly.EpistemicQuadrant(val)
	case "mitre_attck_id", "mitre_ics_id":
		c.MitreICSID = val
	case "cve_ref", "cve":
		c.CVERef = val
	case "severity_cvss", "cvss":
		f, _ := strconv.ParseFloat(val, 64)
		c.SeverityCVSS = f
	case "status":
		c.Status = cyber.IncidentStatus(val)
	}
}

func parseKellyKey(k *KellyInputParams, key, val string) {
	f, _ := strconv.ParseFloat(val, 64)
	switch strings.ToLower(key) {
	case "win_probability", "p":
		k.WinProbability = f
	case "payoff_ratio", "b":
		k.PayoffRatio = f
	case "bankroll_allocation_usd", "allocation":
		k.BankrollAllocationUSD = f
	}
}
