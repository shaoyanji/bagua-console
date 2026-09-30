// Telemetry & Visual Analytics Engine for BAGUA-BLACK Console

// 1. Draw SVG Bagua Radar Wheel
function renderBaguaRadar(containerId, trigrams, activeTrigram, onSelect) {
  const container = document.getElementById(containerId);
  if (!container) return;

  const size = 220;
  const center = size / 2;
  const radius = 85;
  const innerRadius = 38;

  let svgHtml = `<svg id="bagua-radar-svg" viewBox="0 0 ${size} ${size}">
    <circle cx="${center}" cy="${center}" r="${radius}" fill="none" stroke="var(--panel-border)" stroke-width="1.5" stroke-dasharray="3,3"/>
    <circle cx="${center}" cy="${center}" r="${innerRadius}" fill="#050806" stroke="var(--panel-border)" stroke-width="1.5"/>
    <!-- Central Taiji / Root Indicator -->
    <text x="${center}" y="${center + 4}" font-size="11" fill="var(--text-bright)" text-anchor="middle" font-family="monospace" font-weight="bold">八卦</text>
  `;

  // 8 trigrams positioned radially
  const count = 8;
  for (let i = 0; i < count; i++) {
    const angle = (i * 2 * Math.PI) / count - Math.PI / 2;
    const x = center + radius * 0.72 * Math.cos(angle);
    const y = center + radius * 0.72 * Math.sin(angle);
    const trigram = trigrams[i % trigrams.length] || { name: `T${i}`, symbol: "☰", chinese: "卦" };

    const isActive = activeTrigram && (activeTrigram.toLowerCase() === trigram.name.toLowerCase() || activeTrigram === trigram.chinese);
    const color = isActive ? "var(--accent-amber)" : "var(--text-main)";
    const opacity = isActive ? "1.0" : "0.7";

    svgHtml += `
      <g class="radar-sector" onclick="window.selectTrigramFilter('${trigram.name}')">
        <circle cx="${x}" cy="${y}" r="16" fill="${isActive ? 'rgba(255, 176, 0, 0.15)' : 'rgba(0, 255, 102, 0.05)'}" stroke="${color}" stroke-width="${isActive ? '2' : '1'}"/>
        <text x="${x}" y="${y - 1}" font-size="12" fill="${color}" opacity="${opacity}" text-anchor="middle" font-family="monospace">${trigram.symbol}</text>
        <text x="${x}" y="${y + 10}" font-size="8" fill="${color}" opacity="${opacity}" text-anchor="middle" font-family="monospace">${trigram.name.toUpperCase()}</text>
      </g>
    `;
  }

  svgHtml += `</svg>`;
  container.innerHTML = svgHtml;
}

// 2. Draw Weibull Wind Probability Density Curve
function drawWeibullPlot(canvasId, k, c, currentSpeed) {
  const canvas = document.getElementById(canvasId);
  if (!canvas) return;
  const ctx = canvas.getContext("2d");
  const w = canvas.width = canvas.clientWidth * window.devicePixelRatio;
  const h = canvas.height = canvas.clientHeight * window.devicePixelRatio;

  ctx.clearRect(0, 0, w, h);

  // Background Grid Lines
  ctx.strokeStyle = "#16201b";
  ctx.lineWidth = 1;
  for (let x = 0; x < w; x += 40) {
    ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, h); ctx.stroke();
  }
  for (let y = 0; y < h; y += 30) {
    ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(w, y); ctx.stroke();
  }

  // Weibull PDF: f(v) = (k/c)*(v/c)^(k-1)*exp(-(v/c)^k)
  const maxV = 28.0; // m/s
  let maxPDF = 0.001;
  const points = [];

  for (let v = 0; v <= maxV; v += 0.25) {
    let pdf = 0;
    if (v > 0) {
      const vOverC = v / c;
      pdf = (k / c) * Math.pow(vOverC, k - 1) * Math.exp(-Math.pow(vOverC, k));
    }
    if (pdf > maxPDF) maxPDF = pdf;
    points.push({ v, pdf });
  }

  // Plot Curve
  ctx.beginPath();
  ctx.strokeStyle = "#00ff66";
  ctx.lineWidth = 2 * window.devicePixelRatio;

  for (let i = 0; i < points.length; i++) {
    const px = (points[i].v / maxV) * (w - 20) + 10;
    const py = h - 20 - (points[i].pdf / (maxPDF * 1.15)) * (h - 30);
    if (i === 0) ctx.moveTo(px, py);
    else ctx.lineTo(px, py);
  }
  ctx.stroke();

  // Draw Current Wind Speed Marker
  if (currentSpeed > 0 && currentSpeed <= maxV) {
    const markX = (currentSpeed / maxV) * (w - 20) + 10;
    ctx.strokeStyle = "#ffb000";
    ctx.lineWidth = 1.5 * window.devicePixelRatio;
    ctx.setLineDash([4, 4]);
    ctx.beginPath();
    ctx.moveTo(markX, 10);
    ctx.lineTo(markX, h - 20);
    ctx.stroke();
    ctx.setLineDash([]);

    // Marker Dot
    ctx.fillStyle = "#ffb000";
    ctx.beginPath();
    ctx.arc(markX, h - 20, 4 * window.devicePixelRatio, 0, 2 * Math.PI);
    ctx.fill();

    // Text Label
    ctx.font = `${10 * window.devicePixelRatio}px monospace`;
    ctx.fillText(`${currentSpeed.toFixed(1)} m/s`, markX + 6, 25);
  }

  // Axes labels
  ctx.fillStyle = "#668877";
  ctx.font = `${9 * window.devicePixelRatio}px monospace`;
  ctx.fillText("0 m/s", 10, h - 5);
  ctx.fillText(`${maxV} m/s`, w - 45, h - 5);
  ctx.fillText(`k=${k.toFixed(2)} c=${c.toFixed(1)}`, 15, 20);
}

// 3. Draw Kelly Criterion Growth Curve
function drawKellyPlot(canvasId, p, b, fOptimal) {
  const canvas = document.getElementById(canvasId);
  if (!canvas) return;
  const ctx = canvas.getContext("2d");
  const w = canvas.width = canvas.clientWidth * window.devicePixelRatio;
  const h = canvas.height = canvas.clientHeight * window.devicePixelRatio;

  ctx.clearRect(0, 0, w, h);

  // Background Grid Lines
  ctx.strokeStyle = "#16201b";
  ctx.lineWidth = 1;
  for (let x = 0; x < w; x += 40) {
    ctx.beginPath(); ctx.moveTo(x, 0); ctx.lineTo(x, h); ctx.stroke();
  }

  // Zero utility reference line
  const zeroY = h * 0.65;
  ctx.strokeStyle = "#445544";
  ctx.setLineDash([2, 2]);
  ctx.beginPath();
  ctx.moveTo(0, zeroY);
  ctx.lineTo(w, zeroY);
  ctx.stroke();
  ctx.setLineDash([]);

  // Plot g(f) = p*ln(1 + b*f) + (1-p)*ln(1 - f) from f = 0 to 0.95
  const points = [];
  let maxGrowth = 0.0001;

  for (let f = 0; f <= 0.95; f += 0.01) {
    const termWin = 1 + b * f;
    const termLoss = 1 - f;
    let g = 0;
    if (termWin > 0 && termLoss > 0) {
      g = p * Math.log(termWin) + (1 - p) * Math.log(termLoss);
    } else {
      g = -1;
    }
    if (g > maxGrowth) maxGrowth = g;
    points.push({ f, g });
  }

  // Draw Utility Curve
  ctx.beginPath();
  ctx.strokeStyle = "#00e5ff";
  ctx.lineWidth = 2 * window.devicePixelRatio;

  for (let i = 0; i < points.length; i++) {
    const px = (points[i].f / 1.0) * (w - 20) + 10;
    const py = zeroY - (points[i].g / (maxGrowth * 1.3)) * (h * 0.5);
    if (i === 0) ctx.moveTo(px, py);
    else ctx.lineTo(px, Math.min(h - 5, Math.max(5, py)));
  }
  ctx.stroke();

  // Mark Optimal Kelly f*
  if (fOptimal > 0 && fOptimal <= 1.0) {
    const optX = (fOptimal / 1.0) * (w - 20) + 10;
    ctx.strokeStyle = "#ff3333";
    ctx.lineWidth = 1.5 * window.devicePixelRatio;
    ctx.beginPath();
    ctx.moveTo(optX, 10);
    ctx.lineTo(optX, h - 10);
    ctx.stroke();

    ctx.fillStyle = "#ff3333";
    ctx.font = `${9 * window.devicePixelRatio}px monospace`;
    ctx.fillText(`f*=${(fOptimal * 100).toFixed(1)}%`, optX + 4, 30);
  }

  // Mark Half-Kelly Safe Zone
  if (fOptimal > 0) {
    const halfX = ((fOptimal * 0.5) / 1.0) * (w - 20) + 10;
    ctx.fillStyle = "rgba(0, 255, 102, 0.15)";
    ctx.fillRect(10, 10, halfX - 10, h - 20);
    ctx.fillStyle = "#00ff66";
    ctx.font = `${8 * window.devicePixelRatio}px monospace`;
    ctx.fillText(`HALF-KELLY SAFE ZONE`, 15, h - 15);
  }
}
