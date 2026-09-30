# PROJECT B.A.G.U.A. // PROJECT XUN (`bagua-console`)
### Neo-CIA Cyber-Physical Risk & Wind Intermittency Intelligence Terminal

> A brutalist, classified Neo-CIA Directorate of Science & Technology (DS&T) tactical console synthesizing **Kelly Criterion capital allocation**, the **Bagua Eight Trigrams (八卦)**, **ICS/SCADA cybersecurity threat modeling**, and **wind energy intermittency stochastics** into a zero-CGO, Go 1.19 dual-modality workstation.

![Go Version](https://img.shields.io/badge/Go-1.19-00ff66?style=flat-square&logo=go)
![Architecture](https://img.shields.io/badge/Architecture-Zero--CGO%20Pure--Go-1f69ff?style=flat-square)
![Qwencode Ready](https://img.shields.io/badge/Qwencode%20PR%20Agent-Compatible-ffb000?style=flat-square)
![Security Clearance](https://img.shields.io/badge/Clearance-TOP%20SECRET%20%2F%2F%20SCI--BAGUA-ff3333?style=flat-square)
![Mathematical Models](https://img.shields.io/badge/Models-Kelly%20%7C%20Weibull%20%7C%20Bagua-blueviolet?style=flat-square)

---

## ⚡ Mathematical & Theoretical Foundations

```
╔══════════════════════════════════════════════════════════════════════════════════════════════╗
║   NEO-CIA DIRECTORATE OF SCIENCE & TECHNOLOGY // PROJECT B.A.G.U.A. (PROJECT XUN)            ║
║   CYBER-PHYSICAL RISK & WIND INTERMITTENCY INTELLIGENCE TERMINAL                            ║
║   CLASSIFICATION: TOP SECRET // NOFORN // SCI-BAGUA                                          ║
╚══════════════════════════════════════════════════════════════════════════════════════════════╝
```

The system acts as a specialized operations terminal monitoring critical renewable energy grids—specifically offshore wind farm clusters facing the dual threats of **meteorological intermittency** and **adversarial cyber-physical penetration**.

### 1. The Bagua Eight Trigrams (八卦) State Space
The eight primordial trigrams are formulated as orthogonal basis vectors in cyber-physical phase space:

| Trigram | Glyph | Element | Cyber-Physical Domain | Epistemic Directive |
|---|---|---|---|---|
| **Qian (乾)** | ☰ | Heaven | Sovereign C2, Cryptographic Root-of-Trust | Maximum Conviction ($f^*_{\max}$) |
| **Kun (坤)** | ☷ | Earth | Physical Substation Busbars, Inertia Base | Capital Preservation Floor |
| **Zhen (震)** | ☳ | Thunder | Kinetic Shock, Ramp Spikes ($\Delta P/\Delta t$), 0-Days | Asymmetric Tail-Risk Hedging |
| **Xun (巽)** | ☴ | Wind | Weibull Velocity Drift, APT Lateral Movement | Fractional Kelly ($f^*/2$), Adaptive Rebalancing |
| **Kan (坎)** | ☵ | Water | The Abyss: Unknown-Unknowns, Cable Sabotage | Epistemic Stasis ($f^* \le 0$) |
| **Li (離)** | ☲ | Fire | Radiant Telemetry, Honeytokens, Flare-ups | Rapid Countermeasure Sizing |
| **Gen (艮)** | ☶ | Mountain | Air-Gap Firewalls, Unidirectional Diodes | Epistemic Gating Lockout |
| **Dui (兌)** | ☱ | Lake | Curtailment Bleed, Battery Reserve Depletion | Reserve Arbitrage Management |

Combining the Macro Grid state (Upper Trigram) and Local Turbine state (Lower Trigram) yields one of **64 operational hexagrams** (e.g., **Hexagram 59: 渙 Huan / Dispersion** = Wind `Xun` over Water `Kan`).

### 2. Kelly Criterion & Epistemic Uncertainty Spreads
For any defensive reserve commitment or grid mitigation bet:
$$f^* = \frac{b \cdot p - (1 - p)}{b} = \frac{(b + 1)p - 1}{b}$$

Where $p$ is the probability of successful containment and $b$ is the payoff odds ratio. Uncertainty spreads ($\sigma$) are determined by the Rumsfeld epistemic quadrant:
- **Known-Known**: $\sigma = \pm 0.05$ (Verified telemetry)
- **Unknown-Known**: $\sigma = \pm 0.15$ (Historical baseline)
- **Known-Unknown**: $\sigma = \pm 0.15$ (Unmeasured parameter)
- **Unknown-Unknown**: $\sigma = \pm 0.25$ (Zero-day exploit / black-box attack)

Quantitative **Risk of Ruin ($R$)** guardrails prevent reserve depletion:
$$R = \left(\frac{1 - p}{p}\right)^{\frac{2K}{f^*}}$$

### 3. Wind Intermittency Physics Engine
- **Weibull Probability Density Function**:
  $$f(v; k, c) = \left(\frac{k}{c}\right) \left(\frac{v}{c}\right)^{k-1} e^{-(v/c)^k}$$
- **Turbine Power Curve**: Models cut-in ($3\text{ m/s}$), rated plateau ($12\text{ m/s}$), and cut-out storm protection ($25\text{ m/s}$).
- **Ramp-Rate Telemetry**: Dynamic evaluation of $\frac{dP}{dt}$ (MW/min) to detect dangerous power drops requiring immediate spinning reserve dispatch.

---

## 🛠 Project Architecture

```
bagua-console/
├── cmd/
│   └── baguaterm/
│       └── main.go                # Unified CLI entrypoint (serve, tui, scan, ingest)
├── pkg/
│   ├── bagua/
│   │   ├── trigram.go             # 8 Trigram archetypes, bitmasks, ASCII renderer
│   │   ├── hexagram.go            # 64 Hexagram synthesis & tactical scenarios
│   │   └── trigram_test.go        # Unit tests
│   ├── kelly/
│   │   ├── criterion.go           # Kelly fraction, Rumsfeld spread, ruin risk
│   │   └── criterion_test.go      # Mathematical tests
│   ├── wind/
│   │   ├── weibull.go             # Weibull PDF, CDF, power curve, ramp rate
│   │   └── wind_test.go           # Wind dynamic calculations tests
│   ├── cyber/
│   │   ├── threats.go             # ICS/SCADA taxonomy, zero-trust SHA-256
│   │   └── cyber_test.go          # Cryptographic tests
│   ├── dossier/
│   │   ├── model.go               # Dossier data structures
│   │   ├── parser.go              # Markdown frontmatter parser
│   │   ├── store.go               # Thread-safe in-memory store & search index
│   │   └── parser_test.go         # Ingestion tests
│   └── server/
│       ├── handlers.go / server.go# REST API & static file dispatch
│       └── tui.go                 # ANSI/ASCII terminal HUD renderer
├── web/
│   ├── static/
│   │   ├── css/brutalist.css      # Amber/Green CRT scanlines & neoCIA styling
│   │   ├── js/app.js              # Live search, theme switch, ingestion controller
│   │   └── js/telemetry.js        # Canvas Weibull, Kelly curve, SVG Bagua radar
│   ├── template.html              # Embedded HTML5 classified terminal shell
│   └── embed.go                   # Go 1.19 embed.FS packaging
├── dossiers/                      # Sample classified intelligence dossiers (*.md)
│   ├── XUN-001-NORDSEE-ALPHA.md   # Offshore wind SCADA anomaly
│   ├── ZHEN-002-BLACK-CASCADE.md  # Frequency ramp surge zero-day exploit
│   ├── KAN-003-LATENT-MALWARE.md  # Subsea cable sensor firmware injection
│   ├── QIAN-004-SYNCHRONOUS-HEAVEN.md # Cryptographic sovereign reference node
│   └── assets/                    # Recon images, radar plots, oscillograms
├── go.mod                         # Go 1.19 module definition
└── Taskfile.yml                   # Build, test, run automation
```

---

## 🚀 Quickstart & Usage

### 1. Run Unit Tests (100% Go 1.19 Standard Library)
```bash
go test -v -race ./pkg/...
```

### 2. High-Contrast Terminal Scan
Render the classified intelligence summary table directly in your ANSI terminal:
```bash
go run ./cmd/baguaterm scan --dir dossiers
```

### 3. Interactive Terminal TUI Mode
Inspect detailed mathematical telemetry and classified incident memos in terminal:
```bash
go run ./cmd/baguaterm tui --dir dossiers
# Or inspect a specific dossier:
go run ./cmd/baguaterm tui --id XUN-001-NORDSEE-ALPHA
```

### 4. Launch Cyberpunk Web Console
Launch the embedded zero-dependency web application on port 8080:
```bash
go run ./cmd/baguaterm serve --port 8080 --dir dossiers
```
Then navigate to **`http://localhost:8080`**.

### 5. Multi-Architecture Cross-Compilation Matrix
Compile static, zero-CGO binaries across all target platforms using either `just` or `task`:

```bash
# Build all target architectures simultaneously
just build-all    # or: task build-all

# Target-specific builds:
just build-windows  # Windows x86_64 and arm64 (.exe)
just build-linux    # Linux x86_64 server
just build-aarch64  # Linux ARM64 (RPi4/5, AWS Graviton, Apple Silicon Linux)
just build-rpi3     # Raspberry Pi 3 (32-bit ARMv7 and 64-bit ARM64)
```

Binaries are emitted to `bin/`:
- `bin/baguaterm-windows-amd64.exe`
- `bin/baguaterm-windows-arm64.exe`
- `bin/baguaterm-linux-amd64`
- `bin/baguaterm-linux-arm64`
- `bin/baguaterm-rpi3-armv7`
- `bin/baguaterm-rpi3-arm64`


---

## 🗂 Dossier Ingestion Format

Dossiers are authored as Markdown documents with YAML frontmatter. Images placed in `dossiers/assets/` are linked automatically:

```markdown
---
id: "XUN-001-NORDSEE-ALPHA"
title: "Project Boreas: Offshore SCADA Telemetry Desynchronization"
classification: "TOP SECRET // NOFORN // SCI-BAGUA"
date: "2026-09-30"
facility: "Nordsee Alpha Substation Cluster"
trigram_macro: "Xun"      # ☴ Wind
trigram_local: "Kan"      # ☵ Water -> Hexagram 59 (Dispersion)
wind_telemetry:
  mean_speed: 12.4        # m/s
  weibull_k: 2.15         # shape factor
  weibull_c: 13.2         # scale factor (m/s)
  current_ramp_rate: -4.8 # MW/min (rapid negative ramp)
  current_power_mw: 64.2
cyber_telemetry:
  threat_vector: "Modbus/TCP MitM Desync"
  epistemic_quadrant: "known-unknown"
  mitre_attck_id: "T0812"
  cve_ref: "CVE-2026-8819"
  severity_cvss: 8.9
  status: "ACTIVE_ALERT"
kelly_parameters:
  win_probability: 0.68
  payoff_ratio: 2.80
  bankroll_allocation_usd: 14500000
recon_images:
  - "assets/nordsee_substation_recon.svg"
  - "assets/subsea_cable_anomaly.svg"
---

# INTELLIGENCE ASSESSMENT & INCIDENT MEMO

Telemetry desynchronization detected across offshore nacelles...
```

To ingest new dossiers from the command line:
```bash
go run ./cmd/baguaterm ingest path/to/new_dossier.md --dir dossiers
```
Or simply drag and drop `.md` dossiers and recon images directly onto the web console dropzone!

---

## 🤖 Qwencode PR Agent Integration

This project is tailored specifically for the **`qwencode`** pull request agent:
- **Go 1.19 Target**: Strict syntax compliance; no Go 1.20+ constructs (`errors.Join`, `min`/`max` built-ins, `context.WithCancelCause`).
- **Zero External CGO**: Self-contained standard library architecture for instant compilation without toolchain friction.
- **Deterministic Unit Tests**: Clean fixtures and mathematical tolerances verified across all platforms.
