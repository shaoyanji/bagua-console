package server

import (
	"fmt"
	"strings"

	"github.com/shaoyanji/bagua-console/pkg/cyber"
	"github.com/shaoyanji/bagua-console/pkg/dossier"
)

// ANSI color codes for cyberpunk neo-CIA phosphor aesthetic
const (
	AnsiReset     = "\033[0m"
	AnsiBold      = "\033[1m"
	AnsiDim       = "\033[2m"
	AnsiGreen     = "\033[38;2;0;255;102m"   // #00FF66 Phosphor Green
	AnsiAmber     = "\033[38;2;255;176;0m"   // #FFB000 Classic Amber
	AnsiRed       = "\033[38;2;255;51;51m"   // #FF3333 Threat Red
	AnsiCyan      = "\033[38;2;0;229;255m"   // #00E5FF Telemetry Cyan
	AnsiBgDark    = "\033[48;2;10;14;12m"    // #0A0E0C Dark Phosphor
)

// RenderScanSummary renders an ANSI-colored intelligence telemetry dashboard directly to stdout.
func RenderScanSummary(dossiers []dossier.Dossier) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("%s%s\n", AnsiGreen, AnsiBold))
	sb.WriteString("╔══════════════════════════════════════════════════════════════════════════════════════════════╗\n")
	sb.WriteString("║   NEO-CIA DIRECTORATE OF SCIENCE & TECHNOLOGY // PROJECT B.A.G.U.A. (PROJECT XUN)            ║\n")
	sb.WriteString("║   CYBER-PHYSICAL RISK & WIND INTERMITTENCY INTELLIGENCE TERMINAL                            ║\n")
	sb.WriteString("║   CLASSIFICATION: TOP SECRET // NOFORN // SCI-BAGUA                                          ║\n")
	sb.WriteString("╚══════════════════════════════════════════════════════════════════════════════════════════════╝\n")
	sb.WriteString(AnsiReset)

	sb.WriteString(fmt.Sprintf("\n%s[ ACTIVE CLASSIFIED DOSSIERS: %d ]%s\n", AnsiAmber, len(dossiers), AnsiReset))
	sb.WriteString(strings.Repeat("─", 94) + "\n")
	sb.WriteString(fmt.Sprintf("%-22s %-24s %-12s %-14s %-12s %-8s\n",
		"DOSSIER ID", "FACILITY / SECTOR", "HEXAGRAM", "KELLY STANCE", "WIND SPEED", "CVSS"))
	sb.WriteString(strings.Repeat("─", 94) + "\n")

	for _, d := range dossiers {
		color := AnsiGreen
		if d.CyberTelemetry.SeverityCVSS >= 9.0 {
			color = AnsiRed
		} else if d.CyberTelemetry.SeverityCVSS >= 7.0 {
			color = AnsiAmber
		}

		hexStr := fmt.Sprintf("%s %s (#%d)", d.Hexagram.Upper.Symbol, d.Hexagram.Name, d.Hexagram.Number)
		windStr := fmt.Sprintf("%.1f m/s", d.WindTelemetry.MeanSpeed)
		if d.WindReport.RampRateMWPerMin < -1.0 {
			windStr += fmt.Sprintf(" (%s%.1f%s)", AnsiRed, d.WindReport.RampRateMWPerMin, color)
		}

		sb.WriteString(fmt.Sprintf("%s%-22s%s %-24s %-12s %-14s %-12s %s%.1f%s\n",
			color, d.ID, AnsiReset,
			truncate(d.Facility, 23),
			hexStr,
			truncate(d.KellyEvaluation.Recommendation, 14),
			windStr,
			color, d.CyberTelemetry.SeverityCVSS, AnsiReset))
	}
	sb.WriteString(strings.Repeat("─", 94) + "\n")
	return sb.String()
}

// RenderDossierDetail renders full ANSI detail of a single classified dossier.
func RenderDossierDetail(d dossier.Dossier) string {
	var sb strings.Builder

	banner := cyber.FormatBanner(d.Classification, d.SHA256)
	sb.WriteString(fmt.Sprintf("%s%s%s\n\n", AnsiAmber, banner, AnsiReset))

	sb.WriteString(fmt.Sprintf("%sDOSSIER ID    :%s %s\n", AnsiBold, AnsiReset, d.ID))
	sb.WriteString(fmt.Sprintf("%sTITLE         :%s %s\n", AnsiBold, AnsiReset, d.Title))
	sb.WriteString(fmt.Sprintf("%sFACILITY      :%s %s\n", AnsiBold, AnsiReset, d.Facility))
	sb.WriteString(fmt.Sprintf("%sDATE          :%s %s\n", AnsiBold, AnsiReset, d.Date))
	sb.WriteString(fmt.Sprintf("%sZERO-TRUST HASH:%s %s\n\n", AnsiBold, AnsiReset, d.SHA256))

	sb.WriteString(fmt.Sprintf("%s[ 1. BAGUA HEXAGRAM SYNTHESIS ]%s\n", AnsiCyan, AnsiReset))
	sb.WriteString(fmt.Sprintf("Upper (Macro / Grid)  : %s %s (%s) - %s\n", d.Hexagram.Upper.Symbol, d.Hexagram.Upper.Name, d.Hexagram.Upper.Element, d.Hexagram.Upper.CyberVector))
	sb.WriteString(fmt.Sprintf("Lower (Local / Turbine): %s %s (%s) - %s\n", d.Hexagram.Lower.Symbol, d.Hexagram.Lower.Name, d.Hexagram.Lower.Element, d.Hexagram.Lower.GridRole))
	sb.WriteString(fmt.Sprintf("Synthesized Hexagram   : #%d %s (%s) [%s]\n", d.Hexagram.Number, d.Hexagram.Name, d.Hexagram.EnglishTitle, d.Hexagram.Chinese))
	sb.WriteString(fmt.Sprintf("Tactical Scenario      : %s\n", d.Hexagram.CyberScenario))
	sb.WriteString(fmt.Sprintf("Hexagram ASCII Lines   :\n%s\n\n", d.Hexagram.RenderASCII()))

	sb.WriteString(fmt.Sprintf("%s[ 2. KELLY CRITERION ALLOCATION ]%s\n", AnsiAmber, AnsiReset))
	sb.WriteString(fmt.Sprintf("Win Probability (p)    : %.1f%%\n", d.KellyParams.WinProbability*100))
	sb.WriteString(fmt.Sprintf("Payoff Ratio (b)       : %.2f\n", d.KellyParams.PayoffRatio))
	sb.WriteString(fmt.Sprintf("Epistemic Quadrant     : %s (Uncertainty Spread σ = ±%.2f)\n", d.CyberTelemetry.EpistemicQuadrant, d.KellyEvaluation.Spread))
	sb.WriteString(fmt.Sprintf("Optimal Kelly (f*)     : %.2f%%\n", d.KellyEvaluation.BaseKelly*100))
	sb.WriteString(fmt.Sprintf("Half-Kelly Hedge (f*/2): %.2f%%\n", d.KellyEvaluation.HalfKelly*100))
	sb.WriteString(fmt.Sprintf("Risk of Ruin Estimate  : %.4f%%\n", d.KellyEvaluation.RiskOfRuin*100))
	sb.WriteString(fmt.Sprintf("Recommendation         : %s%s%s\n", AnsiBold, d.KellyEvaluation.Recommendation, AnsiReset))
	sb.WriteString(fmt.Sprintf("Executive Sizing Action: %s\n\n", d.KellyEvaluation.Summary))

	sb.WriteString(fmt.Sprintf("%s[ 3. WIND INTERMITTENCY STOCHASTICS ]%s\n", AnsiGreen, AnsiReset))
	sb.WriteString(fmt.Sprintf("Mean Wind Velocity     : %.2f m/s\n", d.WindTelemetry.MeanSpeed))
	sb.WriteString(fmt.Sprintf("Weibull Parameters     : Shape k = %.2f, Scale c = %.2f m/s\n", d.WindTelemetry.WeibullK, d.WindTelemetry.WeibullC))
	sb.WriteString(fmt.Sprintf("Instantaneous Power    : %.2f MW (Capacity Factor: %.1f%%)\n", d.WindReport.CurrentPowerMW, d.WindReport.CapacityFactor*100))
	sb.WriteString(fmt.Sprintf("Ramp-Rate (ΔP/Δt)      : %.2f MW/min\n", d.WindReport.RampRateMWPerMin))
	sb.WriteString(fmt.Sprintf("Spinning Reserve Req   : %.2f MW\n", d.WindReport.ReserveDeficitMW))
	sb.WriteString(fmt.Sprintf("Intermittency Alert    : %s\n\n", d.WindReport.AlertLevel))

	sb.WriteString(fmt.Sprintf("%s[ 4. TRIGRAM COGNITIVE AUDIT STREAM (v1.9i) ]%s\n", AnsiCyan, AnsiReset))
	govStatus := fmt.Sprintf("%sVALID // COMPLIANT%s", AnsiGreen, AnsiReset)
	if !d.Governance.Valid {
		govStatus = fmt.Sprintf("%sVIOLATION DETECTED%s: %s", AnsiRed, AnsiReset, strings.Join(d.Governance.Violations, "; "))
	}
	sb.WriteString(fmt.Sprintf("Protocol Rhythm        : %s%s%s\n", AnsiBold, d.ProtocolRhythm, AnsiReset))
	sb.WriteString(fmt.Sprintf("Governance Gate        : %s\n\n", govStatus))
	for _, act := range d.AuditStream {
		glyphColor := AnsiAmber
		switch act.Glyph {
		case "☰":
			glyphColor = AnsiCyan
		case "☲":
			glyphColor = AnsiAmber
		case "☵":
			glyphColor = AnsiRed
		case "☳":
			glyphColor = AnsiGreen
		}
		sb.WriteString(fmt.Sprintf("  %s%s%s %s[%s]%s — %s\n",
			glyphColor, act.Glyph, AnsiReset,
			AnsiBold, act.Subtitle, AnsiReset,
			act.Content))
	}
	sb.WriteString("\n")

	sb.WriteString(fmt.Sprintf("%s[ 5. CLASSIFIED BRIEFING MEMORANDUM ]%s\n", AnsiCyan, AnsiReset))
	sb.WriteString(d.MarkdownBody)
	sb.WriteString("\n")

	return sb.String()
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
