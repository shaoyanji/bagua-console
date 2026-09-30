package cyber

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Classification defines Neo-CIA classified intelligence clearance stamps.
type Classification string

const (
	ClassificationUnclassified Classification = "UNCLASSIFIED"
	ClassificationConfidential Classification = "CONFIDENTIAL"
	ClassificationSecret       Classification = "SECRET"
	ClassificationTopSecret    Classification = "TOP SECRET // NOFORN // SCI-BAGUA"
)

// IncidentStatus represents the tactical containment phase of an attack.
type IncidentStatus string

const (
	StatusActiveAlert       IncidentStatus = "ACTIVE_ALERT"
	StatusUnderSurveillance IncidentStatus = "UNDER_SURVEILLANCE"
	StatusContained         IncidentStatus = "CONTAINED"
	StatusMitigated         IncidentStatus = "MITIGATED"
)

// ICSThreatVector details specific industrial control system attack vectors.
type ICSThreatVector struct {
	ID             string         `json:"id"`              // e.g., "THREAT-MODBUS-01"
	Name           string         `json:"name"`            // Descriptive tactical label
	MitreICSID     string         `json:"mitre_ics_id"`    // MITRE ATT&CK for ICS (e.g. T0812)
	CVEReference   string         `json:"cve_reference"`   // CVE identifier if public
	TargetLayer    string         `json:"target_layer"`    // Nacelle PLC, Substation RTU, PMU Synchrophasor, C2 SCADA
	SeverityCVSS   float64        `json:"severity_cvss"`   // 0.0 to 10.0
	Status         IncidentStatus `json:"status"`          // ACTIVE_ALERT, etc.
	ContainmentCmd string         `json:"containment_cmd"` // Suggested defensive mitigation
}

// ComputeHash generates a deterministic SHA-256 hex string for cryptographic zero-trust validation.
func ComputeHash(payload []byte) string {
	h := sha256.Sum256(payload)
	return hex.EncodeToString(h[:])
}

// VerifyHash checks if data matches an expected SHA-256 hash.
func VerifyHash(payload []byte, expectedHash string) bool {
	computed := ComputeHash(payload)
	return strings.EqualFold(computed, strings.TrimSpace(expectedHash))
}

// StandardICSThreatCatalog returns pre-indexed threat vectors common in wind cyber-physical defense.
func StandardICSThreatCatalog() []ICSThreatVector {
	return []ICSThreatVector{
		{
			ID:             "THREAT-SCADA-01",
			Name:           "Modbus/TCP MitM Desynchronization",
			MitreICSID:     "T0812", // Impair Process Control
			CVEReference:   "CVE-2026-8819",
			TargetLayer:    "Collector Substation RTU",
			SeverityCVSS:   8.9,
			Status:         StatusActiveAlert,
			ContainmentCmd: "Enforce cryptographically signed Modbus encapsulations & isolate affected RTU subnet.",
		},
		{
			ID:             "THREAT-PMU-02",
			Name:           "Synchrophasor GPS Spoofing Attack",
			MitreICSID:     "T0855", // Unauthorized Command Message
			CVEReference:   "CVE-2025-4412",
			TargetLayer:    "PMU / Synchrophasor Busbar",
			SeverityCVSS:   9.4,
			Status:         StatusUnderSurveillance,
			ContainmentCmd: "Switch phase-angle verification to terrestrial PTP IEEE 1588 secondary master.",
		},
		{
			ID:             "THREAT-FW-03",
			Name:           "Nacelle Pitch-Control Firmware Trojan",
			MitreICSID:     "T0839", // Modify Controller Tasking
			CVEReference:   "CVE-2026-1049",
			TargetLayer:    "Nacelle PLC (Turbine Local)",
			SeverityCVSS:   7.8,
			Status:         StatusContained,
			ContainmentCmd: "Reflash secure ROM bootloader via hardware jtag lockout.",
		},
		{
			ID:             "THREAT-SUBSEA-04",
			Name:           "Subsea HVDC Interconnector Telemetry Tampering",
			MitreICSID:     "T0882", // Internet Accessible Device
			CVEReference:   "CVE-2026-3091",
			TargetLayer:    "Offshore HVDC Converter Station",
			SeverityCVSS:   9.8,
			Status:         StatusActiveAlert,
			ContainmentCmd: "Drop external gateway; activate Gen (Mountain) air-gap physical data diode.",
		},
	}
}

// FormatBanner outputs the Neo-CIA classified header with cryptographic verification stamp.
func FormatBanner(classification Classification, hash string) string {
	return fmt.Sprintf("╔══════════════════════════════════════════════════════════════════════════════╗\n"+
		"║  %s\n"+
		"║  INTELLIGENCE DIRECTORY DS&T // ZERO-TRUST SHA256: %s\n"+
		"╚══════════════════════════════════════════════════════════════════════════════╝",
		classification, hash[:16]+"...")
}
