package dossier

import (
	"github.com/shaoyanji/bagua-console/pkg/bagua"
	"github.com/shaoyanji/bagua-console/pkg/cyber"
	"github.com/shaoyanji/bagua-console/pkg/kelly"
	"github.com/shaoyanji/bagua-console/pkg/wind"
)

// WindTelemetryData contains raw wind turbine and anemometer sensor telemetry.
type WindTelemetryData struct {
	MeanSpeed       float64 `json:"mean_speed"`        // m/s
	WeibullK        float64 `json:"weibull_k"`         // shape parameter
	WeibullC        float64 `json:"weibull_c"`         // scale parameter (m/s)
	CurrentRampRate float64 `json:"current_ramp_rate"` // MW/min
	CurrentPowerMW  float64 `json:"current_power_mw"`  // MW
}

// CyberTelemetryData holds ICS/SCADA security threat metadata.
type CyberTelemetryData struct {
	ThreatVector      string                  `json:"threat_vector"`
	EpistemicQuadrant kelly.EpistemicQuadrant `json:"epistemic_quadrant"`
	MitreICSID        string                  `json:"mitre_ics_id"`
	CVERef            string                  `json:"cve_ref"`
	SeverityCVSS      float64                 `json:"severity_cvss"`
	Status            cyber.IncidentStatus    `json:"status"`
}

// KellyInputParams defines raw inputs for Kelly decision pricing.
type KellyInputParams struct {
	WinProbability        float64 `json:"win_probability"`
	PayoffRatio           float64 `json:"payoff_ratio"`
	BankrollAllocationUSD float64 `json:"bankroll_allocation_usd"`
}

// Dossier represents a complete classified Neo-CIA intelligence file.
type Dossier struct {
	ID              string               `json:"id"`
	Title           string               `json:"title"`
	Classification  cyber.Classification `json:"classification"`
	Date            string               `json:"date"`
	Facility        string               `json:"facility"`
	TrigramLocal    string               `json:"trigram_local"`
	TrigramMacro    string               `json:"trigram_macro"`
	Hexagram        bagua.Hexagram       `json:"hexagram"`
	WindTelemetry   WindTelemetryData    `json:"wind_telemetry"`
	WindReport      wind.IntermittencyReport `json:"wind_report"`
	CyberTelemetry  CyberTelemetryData   `json:"cyber_telemetry"`
	KellyParams     KellyInputParams     `json:"kelly_params"`
	KellyEvaluation kelly.KellyEvaluation`json:"kelly_evaluation"`
	ProtocolRhythm  string               `json:"protocol_rhythm"`
	AuditStream     []bagua.CognitiveAct `json:"audit_stream"`
	Governance      bagua.ValidationResult`json:"governance"`
	ReconImages     []string             `json:"recon_images"`
	RawContent      string               `json:"raw_content"`
	MarkdownBody    string               `json:"markdown_body"`
	SHA256          string               `json:"sha256"`
	SourcePath      string               `json:"source_path"`
}
