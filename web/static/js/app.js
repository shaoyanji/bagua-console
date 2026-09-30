// Neo-CIA Cyberpunk Terminal Application Controller

let allDossiers = [];
let allTrigrams = [];
let currentDossierId = null;
let currentTrigramFilter = null;

document.addEventListener("DOMContentLoaded", async () => {
  initTheme();
  setupEventListeners();
  await loadTrigrams();
  await refreshDashboard();
});

function initTheme() {
  const savedTheme = localStorage.getItem("neo_cia_theme") || "green";
  document.documentElement.setAttribute("data-theme", savedTheme);
  const themeBtn = document.getElementById("btn-toggle-theme");
  if (themeBtn) {
    themeBtn.innerText = savedTheme === "amber" ? "[ THEME: AMBER ]" : "[ THEME: GREEN ]";
  }
}

function toggleTheme() {
  const current = document.documentElement.getAttribute("data-theme") || "green";
  const next = current === "green" ? "amber" : "green";
  document.documentElement.setAttribute("data-theme", next);
  localStorage.setItem("neo_cia_theme", next);
  const themeBtn = document.getElementById("btn-toggle-theme");
  if (themeBtn) {
    themeBtn.innerText = next === "amber" ? "[ THEME: AMBER ]" : "[ THEME: GREEN ]";
  }
  if (currentDossierId) {
    selectDossier(currentDossierId);
  }
}

async function loadTrigrams() {
  try {
    const res = await fetch("/api/trigrams");
    if (res.ok) {
      allTrigrams = await res.json();
    }
  } catch (e) {
    console.error("Error loading trigrams:", e);
  }
}

async function refreshDashboard() {
  await fetchStats();
  await fetchDossiers();
}

async function fetchStats() {
  try {
    const res = await fetch("/api/stats");
    if (!res.ok) return;
    const stats = await res.json();

    document.getElementById("stat-total-dossiers").innerText = stats.total_dossiers;
    document.getElementById("stat-active-threats").innerText = stats.active_threats;
    document.getElementById("stat-critical-alerts").innerText = stats.critical_alerts;
    document.getElementById("stat-total-capital").innerText = "$" + (stats.total_allocation_usd / 1e6).toFixed(1) + "M";
    document.getElementById("stat-avg-wind").innerText = stats.average_wind_speed.toFixed(1) + " m/s";
  } catch (e) {
    console.error("Failed to fetch stats:", e);
  }
}

async function fetchDossiers(query = "") {
  try {
    let url = "/api/dossiers";
    const params = new URLSearchParams();
    if (query) params.append("q", query);
    if (currentTrigramFilter) params.append("trigram", currentTrigramFilter);
    if (params.toString()) url += "?" + params.toString();

    const res = await fetch(url);
    if (!res.ok) return;
    allDossiers = await res.json();
    renderDossierList(allDossiers);

    if (allDossiers.length > 0 && !currentDossierId) {
      selectDossier(allDossiers[0].id);
    } else if (currentDossierId) {
      selectDossier(currentDossierId);
    }
  } catch (e) {
    console.error("Failed to fetch dossiers:", e);
  }
}

function renderDossierList(dossiers) {
  const container = document.getElementById("dossier-list");
  if (!container) return;

  if (dossiers.length === 0) {
    container.innerHTML = `<div style="padding: 15px; color: var(--text-dim); text-align: center;">NO MATCHING CLASSIFIED DOSSIERS</div>`;
    return;
  }

  container.innerHTML = dossiers.map(d => {
    const isSelected = d.id === currentDossierId;
    const badgeColor = d.cyber_telemetry.severity_cvss >= 9 ? "var(--accent-red)" : (d.cyber_telemetry.severity_cvss >= 7 ? "var(--accent-amber)" : "var(--text-main)");
    return `
      <div class="dossier-card ${isSelected ? 'active' : ''}" onclick="selectDossier('${d.id}')">
        <div class="card-id">
          <span>${d.id}</span>
          <span style="color: ${badgeColor}; font-weight: bold;">CVSS ${d.cyber_telemetry.severity_cvss.toFixed(1)}</span>
        </div>
        <div class="card-title">${escapeHtml(d.title)}</div>
        <div class="card-meta">
          <span>${d.hexagram.upper.symbol} ${d.hexagram.name} (#${d.hexagram.number})</span>
          <span>${d.facility || 'CLASSIFIED'}</span>
        </div>
      </div>
    `;
  }).join("");
}

function selectDossier(id) {
  currentDossierId = id;
  const d = allDossiers.find(item => item.id === id);
  if (!d) return;

  // Highlight in list
  document.querySelectorAll(".dossier-card").forEach(c => c.classList.remove("active"));
  const activeCard = Array.from(document.querySelectorAll(".dossier-card")).find(c => c.innerText.includes(id));
  if (activeCard) activeCard.classList.add("active");

  renderDossierReader(d);
  renderTelemetry(d);
}

function renderDossierReader(d) {
  const reader = document.getElementById("dossier-reader-content");
  if (!reader) return;

  // Process markdown body: convert headers, bold, and [REDACTED: text] to redaction pills
  let bodyHtml = escapeHtml(d.markdown_body);
  bodyHtml = bodyHtml.replace(/\[REDACTED:\s*([^\]]+)\]/g, `<span class="redacted" title="CLASSIFIED INFO">$1</span>`);
  bodyHtml = bodyHtml.replace(/^### (.*$)/gim, '<h3>$1</h3>');
  bodyHtml = bodyHtml.replace(/^## (.*$)/gim, '<h2>$1</h2>');
  bodyHtml = bodyHtml.replace(/^# (.*$)/gim, '<h1>$1</h1>');
  bodyHtml = bodyHtml.replace(/\*\*(.*?)\*\*/g, '<strong>$1</strong>');
  bodyHtml = bodyHtml.replace(/\n\n/g, '<p></p>');

  // Recon images
  let imagesHtml = "";
  if (d.recon_images && d.recon_images.length > 0) {
    imagesHtml = `
      <div style="margin-top: 15px;">
        <h4 style="font-size: 11px; color: var(--accent-cyan); text-transform: uppercase; margin-bottom: 8px;">Reconnaissance & Cryptographic Telemetry Artifacts</h4>
        <div class="recon-gallery">
          ${d.recon_images.map(img => `
            <div class="recon-thumb">
              <img src="/${img}" alt="Recon Asset" onerror="this.onerror=null; this.src='data:image/svg+xml;utf8,<svg xmlns=\\'http://www.w3.org/2000/svg\\' width=\\'160\\' height=\\'100\\' viewBox=\\'0 0 160 100\\'><rect width=\\'160\\' height=\\'100\\' fill=\\'%23111\\'/><text x=\\'80\\' y=\\'55\\' fill=\\'%2300ff66\\' font-family=\\'monospace\\' font-size=\\'10\\' text-anchor=\\'middle\\'>RECON ASSET</text></svg>'"/>
              <div class="caption">${escapeHtml(img.split('/').pop())}</div>
            </div>
          `).join("")}
        </div>
      </div>
    `;
  }

  reader.innerHTML = `
    <div class="dossier-header-block">
      <div class="stamp-box">
        <span class="classified-banner">${d.classification}</span>
        <span class="stamp">DIRECTORATE DS&amp;T // B.A.G.U.A.</span>
      </div>
      <div class="dossier-title">${escapeHtml(d.title)}</div>
      <div style="font-size: 10px; color: var(--text-dim); margin-bottom: 8px;">
        ZERO-TRUST SHA256: <code>${d.sha256}</code>
      </div>
      <div class="metadata-grid">
        <div class="metadata-item"><span class="k">Facility / Node</span><span class="v">${escapeHtml(d.facility)}</span></div>
        <div class="metadata-item"><span class="k">Target Layer</span><span class="v">${escapeHtml(d.cyber_telemetry.target_layer || d.cyber_telemetry.threat_vector)}</span></div>
        <div class="metadata-item"><span class="k">MITRE ICS &amp; CVE</span><span class="v">${d.cyber_telemetry.mitre_ics_id || 'N/A'} // ${d.cyber_telemetry.cve_ref || 'N/A'}</span></div>
        <div class="metadata-item"><span class="k">Incident Status</span><span class="v" style="color: var(--accent-amber);">${d.cyber_telemetry.status}</span></div>
      </div>
    </div>

    <div class="dual-engine-box">
      <div class="engine-card">
        <h3>Bagua Hexagram #${d.hexagram.number}: ${d.hexagram.name} (${d.hexagram.chinese})</h3>
        <p style="font-size: 11px; margin-bottom: 6px;"><strong>Archetype:</strong> ${escapeHtml(d.hexagram.english_title)}</p>
        <p style="font-size: 11px; margin-bottom: 6px; color: #bbb;">${escapeHtml(d.hexagram.cyber_scenario)}</p>
        <div class="ascii-box">${d.hexagram.upper.symbol} Upper: ${d.hexagram.upper.name} (${d.hexagram.upper.element})\n${d.hexagram.lower.symbol} Lower: ${d.hexagram.lower.name} (${d.hexagram.lower.element})\nComposite Risk: ${(d.hexagram.composite_risk * 100).toFixed(0)}%</div>
      </div>

      <div class="engine-card">
        <h3>Kelly Decision &amp; Epistemic Spread</h3>
        <p style="font-size: 11px; margin-bottom: 4px;"><strong>Quadrant:</strong> ${d.cyber_telemetry.epistemic_quadrant} (σ = ±${d.kelly_evaluation.spread.toFixed(2)})</p>
        <p style="font-size: 11px; margin-bottom: 4px;"><strong>Win Prob p:</strong> ${(d.kelly_params.win_probability * 100).toFixed(1)}% | <strong>Payoff b:</strong> ${d.kelly_params.payoff_ratio.toFixed(2)}</p>
        <p style="font-size: 11px; margin-bottom: 6px;"><strong>Directive:</strong> <span style="color: var(--accent-bright); font-weight: bold;">${d.kelly_evaluation.recommendation}</span></p>
        <div class="ascii-box">f* Base   : ${(d.kelly_evaluation.base_kelly * 100).toFixed(1)}%\nf* 1/2 Safe: ${(d.kelly_evaluation.half_kelly * 100).toFixed(1)}%\nRuin Risk : ${(d.kelly_evaluation.risk_of_ruin * 100).toFixed(4)}%</div>
      </div>
    </div>

    <div class="markdown-body-render">
      ${bodyHtml}
      ${imagesHtml}
    </div>
  `;
}

function renderTelemetry(d) {
  // 1. Bagua Radar Wheel
  renderBaguaRadar("bagua-radar-container", allTrigrams, d.hexagram.upper.name, (trigramName) => {
    selectTrigramFilter(trigramName);
  });

  // 2. Weibull Wind Plot
  drawWeibullPlot("weibull-canvas", d.wind_telemetry.weibull_k, d.wind_telemetry.weibull_c, d.wind_telemetry.mean_speed);

  // 3. Kelly Growth Curve Plot
  drawKellyPlot("kelly-canvas", d.kelly_params.win_probability, d.kelly_params.payoff_ratio, d.kelly_evaluation.base_kelly);

  // 4. Ramp Rate Telemetry
  document.getElementById("telemetry-power").innerText = d.wind_report.current_power_mw.toFixed(2) + " MW";
  document.getElementById("telemetry-ramp").innerText = d.wind_report.ramp_rate_mw_min.toFixed(2) + " MW/min";
  document.getElementById("telemetry-reserve").innerText = d.wind_report.reserve_deficit_mw.toFixed(2) + " MW";
  document.getElementById("telemetry-alert").innerText = d.wind_report.alert_level;
  document.getElementById("telemetry-alert").style.color = d.wind_report.alert_level === "CRITICAL" ? "var(--accent-red)" : (d.wind_report.alert_level === "WARNING" ? "var(--accent-amber)" : "var(--text-main)");
}

window.selectTrigramFilter = function(name) {
  if (currentTrigramFilter === name) {
    currentTrigramFilter = null; // Toggle off
  } else {
    currentTrigramFilter = name;
  }
  const filterIndicator = document.getElementById("filter-status");
  if (filterIndicator) {
    filterIndicator.innerText = currentTrigramFilter ? `[ FILTER: ${currentTrigramFilter.toUpperCase()} ]` : "";
  }
  fetchDossiers(document.getElementById("search-input").value);
};

function setupEventListeners() {
  const searchInput = document.getElementById("search-input");
  if (searchInput) {
    searchInput.addEventListener("input", (e) => {
      fetchDossiers(e.target.value);
    });
  }

  // Keyboard navigation
  window.addEventListener("keydown", (e) => {
    if (e.target.tagName === "INPUT" || e.target.tagName === "TEXTAREA") return;
    if (e.key === "j" || e.key === "ArrowDown") {
      navigateDossier(1);
    } else if (e.key === "k" || e.key === "ArrowUp") {
      navigateDossier(-1);
    } else if (e.key === "/") {
      e.preventDefault();
      searchInput.focus();
    } else if (e.key === "t") {
      toggleTheme();
    }
  });

  // Drag and Drop Ingestion
  const dropzone = document.getElementById("ingest-dropzone");
  const fileInput = document.getElementById("file-upload-input");

  if (dropzone && fileInput) {
    dropzone.addEventListener("click", () => fileInput.click());

    dropzone.addEventListener("dragover", (e) => {
      e.preventDefault();
      dropzone.classList.add("dragover");
    });

    dropzone.addEventListener("dragleave", () => {
      dropzone.classList.remove("dragover");
    });

    dropzone.addEventListener("drop", async (e) => {
      e.preventDefault();
      dropzone.classList.remove("dragover");
      if (e.dataTransfer.files.length > 0) {
        await uploadDossierFiles(e.dataTransfer.files);
      }
    });

    fileInput.addEventListener("change", async (e) => {
      if (e.target.files.length > 0) {
        await uploadDossierFiles(e.target.files);
      }
    });
  }
}

async function uploadDossierFiles(files) {
  const formData = new FormData();
  let foundMd = false;

  for (let i = 0; i < files.length; i++) {
    const file = files[i];
    if (file.name.endsWith(".md") && !foundMd) {
      formData.append("file", file);
      foundMd = true;
    } else {
      formData.append("assets", file);
    }
  }

  if (!foundMd) {
    alert("Please provide at least one .md Markdown dossier file.");
    return;
  }

  try {
    const res = await fetch("/api/ingest", {
      method: "POST",
      body: formData,
    });
    if (res.ok) {
      const data = await res.json();
      await refreshDashboard();
      selectDossier(data.id);
    } else {
      const err = await res.text();
      alert("Ingestion failed: " + err);
    }
  } catch (e) {
    console.error("Upload failed:", e);
    alert("Network error during ingestion.");
  }
}

function navigateDossier(direction) {
  if (allDossiers.length === 0) return;
  const idx = allDossiers.findIndex(d => d.id === currentDossierId);
  let nextIdx = idx + direction;
  if (nextIdx < 0) nextIdx = 0;
  if (nextIdx >= allDossiers.length) nextIdx = allDossiers.length - 1;
  selectDossier(allDossiers[nextIdx].id);
}

function escapeHtml(str) {
  if (!str) return "";
  return str.replace(/&/g, "&amp;")
            .replace(/</g, "&lt;")
            .replace(/>/g, "&gt;")
            .replace(/"/g, "&quot;")
            .replace(/'/g, "&#039;");
}
